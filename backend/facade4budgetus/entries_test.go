package facade4budgetus

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/budgetus/backend/dal4budgetus"
	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
	"github.com/sneat-co/budgetus/backend/dto4budgetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/sneat-co/sneat-core-modules/userus/dbo4userus"
	"github.com/sneat-co/sneat-ext-contracts/contactus/contactusmodels/const4contactus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
)

func validEntryRequest() dto4budgetus.SaveEntryRequest {
	return dto4budgetus.SaveEntryRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: testSpaceID},
		EntryID:      "salary", OperationID: "create-salary", Title: "Salary",
		Direction: "income", State: "expected", AmountMinor: 300000,
		Currency: "EUR", Frequency: "monthly", StartDate: "2026-09-01",
	}
}

func TestSaveEntryAdditionalFailureBoundaries(t *testing.T) {
	t.Run("invalid request", func(t *testing.T) {
		ctx, _ := newTestDBWithSpace(t, testUserID)
		request := validEntryRequest()
		request.AmountMinor = 0
		if _, err := SaveEntry(userCtx(ctx, testUserID), request); !errors.Is(err, ErrInvalidEntryRequest) {
			t.Fatalf("invalid error = %v", err)
		}
	})
	t.Run("revision on absent entry", func(t *testing.T) {
		ctx, _ := newTestDBWithSpace(t, testUserID)
		request := validEntryRequest()
		request.ExpectedRevision = 1
		if _, err := SaveEntry(userCtx(ctx, testUserID), request); !errors.Is(err, ErrEntryConflict) {
			t.Fatalf("conflict error = %v", err)
		}
	})
	t.Run("missing actor record", func(t *testing.T) {
		ctx, db := newTestDBWithSpace(t, testUserID)
		actor := dbo4userus.NewUserEntry(testUserID)
		if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error { return tx.Delete(ctx, actor.Key) }); err != nil {
			t.Fatal(err)
		}
		if _, err := SaveEntry(userCtx(ctx, testUserID), validEntryRequest()); !errors.Is(err, facade.ErrUnauthorized) {
			t.Fatalf("missing actor error = %v", err)
		}
	})
	for name, failedPath := range map[string]string{"actor outage": "users/user1", "entry outage": "entries/salary", "operation outage": "operations/create-salary"} {
		t.Run(name, func(t *testing.T) {
			ctx, db := newTestDBWithSpace(t, testUserID)
			boom := errors.New("read unavailable")
			ctx = facade.WithSneatDB(ctx, failingWriteDB{DB: db, failGet: func(r record.Record) error {
				if strings.Contains(r.Key().String(), failedPath) {
					return boom
				}
				return nil
			}})
			if _, err := SaveEntry(userCtx(ctx, testUserID), validEntryRequest()); !errors.Is(err, boom) {
				t.Fatalf("read error = %v", err)
			}
		})
	}
	t.Run("allocation outage", func(t *testing.T) {
		// A blanket failGetMulti would also fail the space-worker's own
		// upfront GetMulti (Space + module document), so the boom would
		// never reach loadAllocationReferences's own GetMulti call. Fail
		// only the batch that reads the allocation reference (contactus)
		// records so the allocation-read path itself is exercised.
		ctx, db := newTestDBWithSpace(t, testUserID)
		boom := errors.New("allocation read unavailable")
		ctx = facade.WithSneatDB(ctx, failingWriteDB{DB: db, failGetMultiIf: func(records []record.Record) error {
			for _, r := range records {
				if strings.Contains(r.Key().String(), "contactus") {
					return boom
				}
			}
			return nil
		}})
		request := validEntryRequest()
		request.Allocations.Contacts = []dto4budgetus.SaveEntryAllocation{{ID: "u1", AmountMinor: request.AmountMinor}}
		if _, err := SaveEntry(userCtx(ctx, testUserID), request); !errors.Is(err, boom) || errors.Is(err, ErrEntryReferenceNotFound) {
			t.Fatalf("allocation outage error = %v", err)
		}
	})
}

func TestSaveEntryCreateReplayAndAuditedCorrection(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	request := validEntryRequest()
	first, err := SaveEntry(userCtx(ctx, testUserID), request)
	if err != nil {
		t.Fatal(err)
	}
	if first.Revision != 1 || first.EntryID != request.EntryID {
		t.Fatalf("unexpected create result: %+v", first)
	}
	replay, err := SaveEntry(userCtx(ctx, testUserID), request)
	if err != nil || replay != first {
		t.Fatalf("replay = %+v, %v; want %+v", replay, err, first)
	}

	changedReplay := request
	changedReplay.Title = "Different"
	if _, err = SaveEntry(userCtx(ctx, testUserID), changedReplay); !errors.Is(err, ErrEntryConflict) {
		t.Fatalf("changed operation replay error = %v", err)
	}

	correction := request
	correction.OperationID, correction.ExpectedRevision = "correct-salary", 1
	correction.AmountMinor, correction.Reason = 310000, "Payslip correction"
	second, err := SaveEntry(userCtx(ctx, testUserID), correction)
	if err != nil || second.Revision != 2 {
		t.Fatalf("correction = %+v, %v", second, err)
	}

	entry := new(dbo4budgetus.EntryDbo)
	if err = db.Get(ctx, dal4budgetus.NewEntryRecord(testSpaceID, request.EntryID, entry)); err != nil {
		t.Fatal(err)
	}
	if entry.AmountMinor != 310000 || entry.Revision != 2 || entry.CreatedBy != testUserID || entry.UpdatedBy != testUserID {
		t.Fatalf("stored entry = %+v", entry)
	}
	operation := new(dbo4budgetus.EntryOperationDbo)
	if err = db.Get(ctx, dal4budgetus.NewEntryOperationRecord(testSpaceID, request.EntryID, request.OperationID, operation)); err != nil {
		t.Fatal(err)
	}
	if operation.CommandVersion != entryCommandVersion {
		t.Fatalf("operation command version = %d", operation.CommandVersion)
	}
	revision := new(dbo4budgetus.EntryRevisionDbo)
	if err = db.Get(ctx, dal4budgetus.NewEntryRevisionRecord(testSpaceID, request.EntryID, 2, revision)); err != nil {
		t.Fatal(err)
	}
	if revision.Before == nil || revision.Before.AmountMinor != 300000 || revision.After.AmountMinor != 310000 || revision.Reason != correction.Reason {
		t.Fatalf("revision = %+v", revision)
	}
}

func TestSaveEntryChecksMembershipOnReplay(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	request := validEntryRequest()
	if _, err := SaveEntry(userCtx(ctx, testUserID), request); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveEntry(userCtx(ctx, otherUserID), request); !errors.Is(err, facade.ErrUnauthorized) {
		t.Fatalf("non-member replay error = %v", err)
	}
}

func TestSaveEntryDeniesReplayAfterRoleDemotion(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	request := validEntryRequest()
	if _, err := SaveEntry(userCtx(ctx, testUserID), request); err != nil {
		t.Fatal(err)
	}
	actor := dbo4userus.NewUserEntry(testUserID)
	if err := db.Get(ctx, actor.Record); err != nil {
		t.Fatal(err)
	}
	actor.Data.Spaces[string(testSpaceID)].Roles = []string{const4contactus.SpaceMemberRoleMember}
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error { return tx.Set(ctx, actor.Record) }); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveEntry(userCtx(ctx, testUserID), request); !errors.Is(err, facade.ErrUnauthorized) {
		t.Fatalf("demoted replay error = %v", err)
	}
	entry := new(dbo4budgetus.EntryDbo)
	if err := db.Get(ctx, dal4budgetus.NewEntryRecord(testSpaceID, request.EntryID, entry)); err != nil || entry.Revision != 1 {
		t.Fatalf("entry changed: %+v %v", entry, err)
	}
	operation := new(dbo4budgetus.EntryOperationDbo)
	if err := db.Get(ctx, dal4budgetus.NewEntryOperationRecord(testSpaceID, request.EntryID, request.OperationID, operation)); err != nil || operation.Revision != 1 {
		t.Fatalf("receipt changed: %+v %v", operation, err)
	}
}

func TestEntryFingerprintCanonicalizesEmptyOptionalSlices(t *testing.T) {
	a := validEntryRequest()
	b := a
	b.Allocations.Contacts = []dto4budgetus.SaveEntryAllocation{}
	b.Allocations.Assets = []dto4budgetus.SaveEntryAllocation{}
	if entryRequestFingerprint(a) != entryRequestFingerprint(b) {
		t.Fatal("empty optional slices changed fingerprint")
	}
}

func TestSaveEntrySurfacesDefensiveDboValidation(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	oldEntry, oldRevision := validateEntryDbo, validateEntryRevisionDbo
	t.Cleanup(func() { validateEntryDbo, validateEntryRevisionDbo = oldEntry, oldRevision })
	boom := errors.New("invalid persisted model")
	validateEntryDbo = func(*dbo4budgetus.EntryDbo) error { return boom }
	if _, err := SaveEntry(userCtx(ctx, testUserID), validEntryRequest()); !errors.Is(err, boom) {
		t.Fatalf("entry validation error = %v", err)
	}
	validateEntryDbo = oldEntry
	validateEntryRevisionDbo = func(*dbo4budgetus.EntryRevisionDbo) error { return boom }
	if _, err := SaveEntry(userCtx(ctx, testUserID), validEntryRequest()); !errors.Is(err, boom) {
		t.Fatalf("revision validation error = %v", err)
	}
}

func TestSaveEntryRequiresOwnerOrAdminRole(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	actor := dbo4userus.NewUserEntry(testUserID)
	if err := db.Get(ctx, actor.Record); err != nil {
		t.Fatal(err)
	}
	actor.Data.Spaces[string(testSpaceID)].Roles = []string{const4contactus.SpaceMemberRoleMember}
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error { return tx.Set(ctx, actor.Record) }); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveEntry(userCtx(ctx, testUserID), validEntryRequest()); !errors.Is(err, facade.ErrUnauthorized) {
		t.Fatalf("member write error = %v", err)
	}
}

func TestSaveEntryDoesNotMutateExpectedIntoActual(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	request := validEntryRequest()
	if _, err := SaveEntry(userCtx(ctx, testUserID), request); err != nil {
		t.Fatal(err)
	}
	request.OperationID, request.ExpectedRevision = "actualize", 1
	request.State, request.Frequency = "actual", "once"
	if _, err := SaveEntry(userCtx(ctx, testUserID), request); !errors.Is(err, ErrEntryConflict) {
		t.Fatalf("state mutation error = %v", err)
	}
}

func TestSaveEntryRejectsStaleRevisionWithoutWriting(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	request := validEntryRequest()
	if _, err := SaveEntry(userCtx(ctx, testUserID), request); err != nil {
		t.Fatal(err)
	}
	request.OperationID, request.ExpectedRevision, request.AmountMinor = "stale", 2, 1
	if _, err := SaveEntry(userCtx(ctx, testUserID), request); !errors.Is(err, ErrEntryConflict) {
		t.Fatalf("stale error = %v", err)
	}
	if err := db.Get(ctx, dal4budgetus.NewEntryOperationRecord(testSpaceID, request.EntryID, request.OperationID, nil)); !record.IsNotFound(err) {
		t.Fatalf("stale operation unexpectedly persisted: %v", err)
	}
}

func TestSaveEntryWriteFailureRollsBackCurrentHistoryAndReceipt(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	ctx = facade.WithSneatDB(ctx, failingWriteDB{DB: db, failSetMulti: errors.New("storage unavailable")})
	request := validEntryRequest()
	if _, err := SaveEntry(userCtx(ctx, testUserID), request); err == nil {
		t.Fatal("expected storage failure")
	}
	for name, entry := range map[string]record.Record{
		"current entry": dal4budgetus.NewEntryRecord(testSpaceID, request.EntryID, nil),
		"revision":      dal4budgetus.NewEntryRevisionRecord(testSpaceID, request.EntryID, 1, nil),
		"operation":     dal4budgetus.NewEntryOperationRecord(testSpaceID, request.EntryID, request.OperationID, nil),
	} {
		if err := db.Get(ctx, entry); !record.IsNotFound(err) {
			t.Fatalf("%s unexpectedly persisted: %v", name, err)
		}
	}
}

func TestSaveEntryValidatesSameSpaceAllocationReferences(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	insertReference := func(extension, collection, id string) {
		r := record.NewRecordWithData(dbo4spaceus.NewSpaceModuleItemKey(testSpaceID, coretypes.ExtID(extension), collection, id), new(allocationReferenceDbo))
		if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error { return tx.Insert(ctx, r) }); err != nil {
			t.Fatal(err)
		}
	}
	insertReference("contactus", "contacts", "alex")
	insertReference("assetus", "assets", "home")
	request := validEntryRequest()
	request.Allocations.Contacts = []dto4budgetus.SaveEntryAllocation{{ID: "alex", AmountMinor: 300000}}
	request.Allocations.Assets = []dto4budgetus.SaveEntryAllocation{{ID: "home", AmountMinor: 300000}}
	if _, err := SaveEntry(userCtx(ctx, testUserID), request); err != nil {
		t.Fatal(err)
	}
	missing := validEntryRequest()
	missing.EntryID, missing.OperationID = "other", "missing-ref"
	missing.Allocations.Contacts = []dto4budgetus.SaveEntryAllocation{{ID: "missing", AmountMinor: 300000}}
	if _, err := SaveEntry(userCtx(ctx, testUserID), missing); !errors.Is(err, ErrEntryReferenceNotFound) {
		t.Fatalf("missing reference error = %v", err)
	}
}
