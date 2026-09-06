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
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/sneat-co/sneat-go-core/facade"
)

func setRequest(overrideID string, amountMinor int64) dto4budgetus.SetOverrideRequest {
	return dto4budgetus.SetOverrideRequest{
		SpaceRequest:      dto4spaceus.SpaceRequest{SpaceID: testSpaceID},
		OverrideID:        overrideID,
		TargetAmountMinor: amountMinor,
		Currency:          "EUR",
	}
}

func deleteRequest(overrideID string) dto4budgetus.DeleteOverrideRequest {
	return dto4budgetus.DeleteOverrideRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: testSpaceID},
		OverrideID:   overrideID,
	}
}

// --- SetOverride: happy path ------------------------------------------------

func TestSetOverride_storesTheTargetForAMember(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)

	id := dbo4budgetus.NewHappeningSeriesOverrideID("hap1", "single1")
	response, err := SetOverride(userCtx(ctx, testUserID), setRequest(id, 7000))
	if err != nil {
		t.Fatalf("SetOverride() = %v, want nil", err)
	}
	if response.OverrideID != id {
		t.Errorf("response.OverrideID = %q, want %q", response.OverrideID, id)
	}
	if response.UpdatedAt.IsZero() {
		t.Error("response.UpdatedAt is zero; the migration resolves conflicts by this value")
	}

	stored, found := readOverride(t, ctx, db, id)
	if !found {
		t.Fatalf("no override stored at %q", id)
	}
	if stored.TargetAmountMinor != 7000 {
		t.Errorf("stored.TargetAmountMinor = %d, want 7000", stored.TargetAmountMinor)
	}
	if stored.Currency != "EUR" {
		t.Errorf("stored.Currency = %q, want %q", stored.Currency, "EUR")
	}
	if stored.UpdatedBy != testUserID {
		t.Errorf("stored.UpdatedBy = %q, want %q", stored.UpdatedBy, testUserID)
	}
	if stored.UpdatedAt.IsZero() {
		t.Error("stored.UpdatedAt is zero")
	}
}

func TestSetOverride_storesAtTheDocumentedPath(t *testing.T) {
	// The path is the contract with the frontend, which reads this collection
	// directly through client Firestore. If the worker ever builds a different
	// key, reads go silently empty rather than failing loudly.
	ctx, db := newTestDBWithSpace(t, testUserID)

	id := "asset-renewal:car-1:insurance:2026-03-01"
	if _, err := SetOverride(userCtx(ctx, testUserID), setRequest(id, 62000)); err != nil {
		t.Fatalf("SetOverride() = %v, want nil", err)
	}
	if _, found := readOverride(t, ctx, db, id); !found {
		t.Fatalf("nothing stored at spaces/%s/ext/budgetus/overrides/%s", testSpaceID, id)
	}
}

func TestSetOverride_normalizesTheCurrency(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)

	id := "subscription:netflix"
	request := setRequest(id, 1599)
	request.Currency = " eur "
	if _, err := SetOverride(userCtx(ctx, testUserID), request); err != nil {
		t.Fatalf("SetOverride() = %v, want nil", err)
	}
	stored, found := readOverride(t, ctx, db, id)
	if !found {
		t.Fatal("no override stored")
	}
	if stored.Currency != "EUR" {
		t.Errorf("stored.Currency = %q, want %q — one space must not end up with two spellings of one currency", stored.Currency, "EUR")
	}
}

func TestSetOverride_storesAZeroTarget(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)

	id := "happening:hap1:month1"
	if _, err := SetOverride(userCtx(ctx, testUserID), setRequest(id, 0)); err != nil {
		t.Fatalf("SetOverride() = %v, want nil", err)
	}
	stored, found := readOverride(t, ctx, db, id)
	if !found {
		t.Fatal("a zero target must be stored: budgeting nothing is not the same as having no override")
	}
	if stored.TargetAmountMinor != 0 {
		t.Errorf("stored.TargetAmountMinor = %d, want 0", stored.TargetAmountMinor)
	}
}

// --- SetOverride: idempotency ----------------------------------------------

func TestSetOverride_isIdempotentForTheSameRequest(t *testing.T) {
	// The id is chosen by the caller and the write is an upsert, so a client
	// retrying after a dropped response must not end up with two targets on
	// one line.
	ctx, db := newTestDBWithSpace(t, testUserID)

	id := dbo4budgetus.NewHappeningSeriesOverrideID("hap1", "single1")
	request := setRequest(id, 7000)

	first, err := SetOverride(userCtx(ctx, testUserID), request)
	if err != nil {
		t.Fatalf("first SetOverride() = %v, want nil", err)
	}
	second, err := SetOverride(userCtx(ctx, testUserID), request)
	if err != nil {
		t.Fatalf("second SetOverride() = %v, want nil — a repeat must not collide", err)
	}
	if first.OverrideID != second.OverrideID {
		t.Errorf("override id changed between calls: %q then %q", first.OverrideID, second.OverrideID)
	}
	if !first.UpdatedAt.Equal(second.UpdatedAt) {
		t.Errorf("same-value retry retimestamped override: %v then %v", first.UpdatedAt, second.UpdatedAt)
	}
	head := new(dbo4budgetus.BudgetOverrideAuditHeadDbo)
	if err := db.Get(ctx, dal4budgetus.NewOverrideAuditHeadRecord(testSpaceID, id, head)); err != nil || head.Revision != 1 {
		t.Fatalf("same-value retry history head = %+v, %v; want revision 1", head, err)
	}

	stored, found := readOverride(t, ctx, db, id)
	if !found {
		t.Fatal("no override stored")
	}
	if stored.TargetAmountMinor != 7000 {
		t.Errorf("stored.TargetAmountMinor = %d, want 7000 — a repeat must not double the amount", stored.TargetAmountMinor)
	}
}

func TestSetOverride_overwritesAnEarlierTargetOnTheSameLine(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)

	id := dbo4budgetus.NewHappeningSeriesOverrideID("hap1", "single1")
	if _, err := SetOverride(userCtx(ctx, testUserID), setRequest(id, 7000)); err != nil {
		t.Fatalf("SetOverride() = %v, want nil", err)
	}
	if _, err := SetOverride(userCtx(ctx, testUserID), setRequest(id, 9000)); err != nil {
		t.Fatalf("SetOverride() = %v, want nil", err)
	}
	stored, _ := readOverride(t, ctx, db, id)
	if stored.TargetAmountMinor != 9000 {
		t.Errorf("stored.TargetAmountMinor = %d, want 9000", stored.TargetAmountMinor)
	}
	revision := new(dbo4budgetus.BudgetOverrideRevisionDbo)
	if err := db.Get(ctx, dal4budgetus.NewOverrideRevisionRecord(testSpaceID, id, 2, revision)); err != nil {
		t.Fatal(err)
	}
	if revision.Before == nil || revision.Before.TargetAmountMinor != 7000 || revision.After == nil || revision.After.TargetAmountMinor != 9000 || revision.Actor != testUserID || revision.At.IsZero() {
		t.Fatalf("change revision = %+v", revision)
	}
}

func TestSetOverride_keepsDistinctLinesApart(t *testing.T) {
	// A shared id once made saving a target on one line silently rewrite
	// another. Two prices on one happening are two lines.
	ctx, db := newTestDBWithSpace(t, testUserID)

	single := dbo4budgetus.NewHappeningSeriesOverrideID("hap1", "single1")
	monthly := dbo4budgetus.NewHappeningSeriesOverrideID("hap1", "month1")
	if _, err := SetOverride(userCtx(ctx, testUserID), setRequest(single, 1200)); err != nil {
		t.Fatalf("SetOverride() = %v, want nil", err)
	}
	if _, err := SetOverride(userCtx(ctx, testUserID), setRequest(monthly, 6000)); err != nil {
		t.Fatalf("SetOverride() = %v, want nil", err)
	}
	storedSingle, _ := readOverride(t, ctx, db, single)
	storedMonthly, _ := readOverride(t, ctx, db, monthly)
	if storedSingle.TargetAmountMinor != 1200 {
		t.Errorf("%q = %d, want 1200", single, storedSingle.TargetAmountMinor)
	}
	if storedMonthly.TargetAmountMinor != 6000 {
		t.Errorf("%q = %d, want 6000", monthly, storedMonthly.TargetAmountMinor)
	}
}

// --- SetOverride: authorization --------------------------------------------

func TestSetOverride_rejectsANonMemberAndWritesNothing(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)

	id := dbo4budgetus.NewHappeningSeriesOverrideID("hap1", "single1")
	_, err := SetOverride(userCtx(ctx, otherUserID), setRequest(id, 7000))
	if err == nil {
		t.Fatal("SetOverride() = nil, want an error for a non-member")
	}
	if !errors.Is(err, facade.ErrUnauthorized) {
		t.Errorf("SetOverride() = %v, want it to wrap facade.ErrUnauthorized", err)
	}
	if _, found := readOverride(t, ctx, db, id); found {
		t.Error("a non-member's rejected write still reached the database")
	}
}

func TestSetOverride_rejectsAWriteToAnotherSpace(t *testing.T) {
	// The seeded member of space1 is not a member of a space that does not
	// exist either — a member of one space must not be able to write to another
	// just by changing the id in the request body.
	ctx, _ := newTestDBWithSpace(t, testUserID)

	request := setRequest(dbo4budgetus.NewHappeningSeriesOverrideID("hap1", "single1"), 7000)
	request.SpaceID = "space2"
	if _, err := SetOverride(userCtx(ctx, testUserID), request); err == nil {
		t.Fatal("SetOverride() = nil, want an error writing to a foreign space")
	}
}

func TestSetOverride_rejectsAMalformedSpaceIDInsteadOfPanicking(t *testing.T) {
	// coretypes.NewSpaceKey panics on a space id containing anything but
	// lower-case alphanumerics and underscores, and dto4spaceus's own Validate
	// only rejects an empty one. Without the extra check this request body
	// takes the route down instead of returning a 400.
	ctx, _ := newTestDBWithSpace(t, testUserID)

	request := setRequest(dbo4budgetus.NewHappeningSeriesOverrideID("hap1", "single1"), 7000)
	request.SpaceID = "space-not-mine"
	_, err := SetOverride(userCtx(ctx, testUserID), request)
	if err == nil {
		t.Fatal("SetOverride() = nil, want an error for a malformed spaceID")
	}
	if !strings.Contains(err.Error(), "spaceID") {
		t.Errorf("error %q does not name the spaceID field", err)
	}
}

func TestDeleteOverride_rejectsAMalformedSpaceIDInsteadOfPanicking(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)

	request := deleteRequest(dbo4budgetus.NewHappeningSeriesOverrideID("hap1", "single1"))
	request.SpaceID = "space-not-mine"
	if err := DeleteOverride(userCtx(ctx, testUserID), request); err == nil {
		t.Fatal("DeleteOverride() = nil, want an error for a malformed spaceID")
	}
}

// --- SetOverride: validation ------------------------------------------------

func TestSetOverride_rejectsAnInvalidRequestBeforeTouchingTheDatabase(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)

	for name, request := range map[string]dto4budgetus.SetOverrideRequest{
		"per-month happening id": setRequest("happening:hap1:single1:2026-01", 7000),
		"empty override id":      setRequest("", 7000),
		"negative amount":        setRequest("happening:hap1:single1", -1),
		"over the cap":           setRequest("happening:hap1:single1", dbo4budgetus.MaxTargetAmountMinor+1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := SetOverride(userCtx(ctx, testUserID), request); err == nil {
				t.Fatalf("SetOverride() = nil, want an error for %s", name)
			}
			if request.OverrideID != "" {
				if _, found := readOverride(t, ctx, db, request.OverrideID); found {
					t.Errorf("a rejected %s still reached the database", name)
				}
			}
		})
	}
}

func TestSetOverride_rejectsAMissingCurrency(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)

	request := setRequest("happening:hap1:single1", 7000)
	request.Currency = ""
	_, err := SetOverride(userCtx(ctx, testUserID), request)
	if err == nil {
		t.Fatal("SetOverride() = nil, want an error for a missing currency")
	}
	if !strings.Contains(err.Error(), "currency") {
		t.Errorf("error %q does not name the currency field", err)
	}
	if _, found := readOverride(t, ctx, db, request.OverrideID); found {
		t.Error("an amount with no currency reached the database")
	}
}

// --- DeleteOverride ---------------------------------------------------------

func TestDeleteOverride_removesTheTargetForAMember(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)

	id := dbo4budgetus.NewHappeningSeriesOverrideID("hap1", "single1")
	if _, err := SetOverride(userCtx(ctx, testUserID), setRequest(id, 7000)); err != nil {
		t.Fatalf("SetOverride() = %v, want nil", err)
	}
	if err := DeleteOverride(userCtx(ctx, testUserID), deleteRequest(id)); err != nil {
		t.Fatalf("DeleteOverride() = %v, want nil", err)
	}
	if _, found := readOverride(t, ctx, db, id); found {
		t.Error("the override is still stored after a delete")
	}
}

func TestDeleteOverride_succeedsWhenThereIsNothingToDelete(t *testing.T) {
	// The caller asked for the override to be gone, and it is. Reporting "not
	// found" would make a retry after a dropped response look like a failure.
	ctx, _ := newTestDBWithSpace(t, testUserID)

	if err := DeleteOverride(userCtx(ctx, testUserID), deleteRequest("happening:never:set")); err != nil {
		t.Fatalf("DeleteOverride() = %v, want nil for an absent override", err)
	}
}

func TestDeleteOverride_isIdempotent(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)

	id := dbo4budgetus.NewHappeningSeriesOverrideID("hap1", "single1")
	if _, err := SetOverride(userCtx(ctx, testUserID), setRequest(id, 7000)); err != nil {
		t.Fatalf("SetOverride() = %v, want nil", err)
	}
	for i := range 2 {
		if err := DeleteOverride(userCtx(ctx, testUserID), deleteRequest(id)); err != nil {
			t.Fatalf("DeleteOverride() call %d = %v, want nil", i+1, err)
		}
	}
	head := new(dbo4budgetus.BudgetOverrideAuditHeadDbo)
	if err := db.Get(ctx, dal4budgetus.NewOverrideAuditHeadRecord(testSpaceID, id, head)); err != nil || head.Revision != 2 {
		t.Fatalf("delete retry history head = %+v, %v; want revision 2", head, err)
	}
}

func TestDeleteThenRecreatePreservesHistory(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	id := dbo4budgetus.NewHappeningSeriesOverrideID("hap1", "single1")
	if _, err := SetOverride(userCtx(ctx, testUserID), setRequest(id, 1000)); err != nil {
		t.Fatal(err)
	}
	deleteReq := deleteRequest(id)
	deleteReq.Reason = "No longer expected"
	if err := DeleteOverride(userCtx(ctx, testUserID), deleteReq); err != nil {
		t.Fatal(err)
	}
	setReq := setRequest(id, 1200)
	setReq.Reason = "Expected again"
	if _, err := SetOverride(userCtx(ctx, testUserID), setReq); err != nil {
		t.Fatal(err)
	}
	for revisionNumber, want := range map[int64]struct{ before, after *int64 }{
		1: {nil, int64Pointer(1000)},
		2: {int64Pointer(1000), nil},
		3: {nil, int64Pointer(1200)},
	} {
		revision := new(dbo4budgetus.BudgetOverrideRevisionDbo)
		if err := db.Get(ctx, dal4budgetus.NewOverrideRevisionRecord(testSpaceID, id, revisionNumber, revision)); err != nil {
			t.Fatalf("revision %d: %v", revisionNumber, err)
		}
		if (revision.Before == nil) != (want.before == nil) || (revision.After == nil) != (want.after == nil) {
			t.Fatalf("revision %d shape = %+v", revisionNumber, revision)
		}
		if want.before != nil && revision.Before.TargetAmountMinor != *want.before {
			t.Fatalf("revision %d before = %d", revisionNumber, revision.Before.TargetAmountMinor)
		}
		if want.after != nil && revision.After.TargetAmountMinor != *want.after {
			t.Fatalf("revision %d after = %d", revisionNumber, revision.After.TargetAmountMinor)
		}
	}
}

func int64Pointer(value int64) *int64 { return &value }

func TestDeleteOverride_leavesOtherLinesAlone(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)

	kept := dbo4budgetus.NewHappeningSeriesOverrideID("hap1", "month1")
	removed := dbo4budgetus.NewHappeningSeriesOverrideID("hap1", "single1")
	if _, err := SetOverride(userCtx(ctx, testUserID), setRequest(kept, 6000)); err != nil {
		t.Fatalf("SetOverride() = %v, want nil", err)
	}
	if _, err := SetOverride(userCtx(ctx, testUserID), setRequest(removed, 1200)); err != nil {
		t.Fatalf("SetOverride() = %v, want nil", err)
	}
	if err := DeleteOverride(userCtx(ctx, testUserID), deleteRequest(removed)); err != nil {
		t.Fatalf("DeleteOverride() = %v, want nil", err)
	}
	if _, found := readOverride(t, ctx, db, kept); !found {
		t.Error("deleting one override removed another")
	}
}

func TestDeleteOverride_rejectsANonMemberAndKeepsTheRecord(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)

	id := dbo4budgetus.NewHappeningSeriesOverrideID("hap1", "single1")
	if _, err := SetOverride(userCtx(ctx, testUserID), setRequest(id, 7000)); err != nil {
		t.Fatalf("SetOverride() = %v, want nil", err)
	}
	err := DeleteOverride(userCtx(ctx, otherUserID), deleteRequest(id))
	if err == nil {
		t.Fatal("DeleteOverride() = nil, want an error for a non-member")
	}
	if !errors.Is(err, facade.ErrUnauthorized) {
		t.Errorf("DeleteOverride() = %v, want it to wrap facade.ErrUnauthorized", err)
	}
	if _, found := readOverride(t, ctx, db, id); !found {
		t.Error("a non-member's rejected delete still removed the record")
	}
}

func TestDeleteOverride_rejectsAnInvalidRequest(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)

	for name, request := range map[string]dto4budgetus.DeleteOverrideRequest{
		"empty override id":      deleteRequest(""),
		"per-month happening id": deleteRequest("happening:hap1:single1:2026-01"),
	} {
		t.Run(name, func(t *testing.T) {
			if err := DeleteOverride(userCtx(ctx, testUserID), request); err == nil {
				t.Fatalf("DeleteOverride() = nil, want an error for %s", name)
			}
		})
	}
}

func TestDeleteOverride_rejectsAMissingSpaceID(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)

	request := deleteRequest("happening:hap1:single1")
	request.SpaceID = ""
	if err := DeleteOverride(userCtx(ctx, testUserID), request); err == nil {
		t.Fatal("DeleteOverride() = nil, want an error for a missing spaceID")
	}
}

// --- Failure paths ----------------------------------------------------------

func TestSetOverride_refusesToStoreAnOverrideWithNoAuthor(t *testing.T) {
	// facade.SpaceAccessAuthorizedByCaller is a supported platform context with
	// a deliberately empty user id: it opts a transaction out of the DAL's
	// membership gate for maintenance jobs, invite claims and moderation. A
	// caller reaching this facade under it therefore passes authorization and
	// arrives with nobody to record as the author.
	//
	// The record check is what stops that becoming a stored money value signed
	// by no one — which would then win or lose the migration's newest-wins
	// comparison at random, with nobody to ask about it.
	ctx, db := newTestDBWithSpace(t, testUserID)

	id := dbo4budgetus.NewHappeningSeriesOverrideID("hap1", "single1")
	_, err := SetOverride(facade.SpaceAccessAuthorizedByCaller(ctx), setRequest(id, 7000))
	if err == nil {
		t.Fatal("SetOverride() = nil, want an error when there is no author to record")
	}
	if !strings.Contains(err.Error(), "updatedBy") {
		t.Errorf("error %q does not name the missing author field", err)
	}
	if _, found := readOverride(t, ctx, db, id); found {
		t.Error("an override with no author reached the database")
	}
}

func TestSetOverride_reportsAStorageWriteFailure(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	boom := errors.New("storage is unavailable")
	failingCtx := facade.WithSneatDB(ctx, failingWriteDB{DB: db, failSetMulti: boom})

	id := dbo4budgetus.NewHappeningSeriesOverrideID("hap1", "single1")
	_, err := SetOverride(userCtx(failingCtx, testUserID), setRequest(id, 7000))
	if err == nil {
		t.Fatal("SetOverride() = nil, want the storage failure surfaced")
	}
	if !errors.Is(err, boom) {
		t.Errorf("SetOverride() = %v, want it to wrap the storage error", err)
	}
	if _, found := readOverride(t, ctx, db, id); found {
		t.Error("a failed write left a record behind")
	}
}

func TestDeleteOverride_rollsBackWhenHistoryWriteFails(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	id := dbo4budgetus.NewHappeningSeriesOverrideID("hap1", "single1")
	if _, err := SetOverride(userCtx(ctx, testUserID), setRequest(id, 7000)); err != nil {
		t.Fatal(err)
	}
	boom := errors.New("history storage unavailable")
	failingCtx := facade.WithSneatDB(ctx, failingWriteDB{DB: db, failSetMulti: boom})
	if err := DeleteOverride(userCtx(failingCtx, testUserID), deleteRequest(id)); !errors.Is(err, boom) {
		t.Fatalf("DeleteOverride() = %v, want %v", err, boom)
	}
	if _, found := readOverride(t, ctx, db, id); !found {
		t.Fatal("failed audit write committed the live deletion")
	}
	if err := db.Get(ctx, dal4budgetus.NewOverrideRevisionRecord(testSpaceID, id, 2, nil)); !record.IsNotFound(err) {
		t.Fatalf("failed delete revision unexpectedly persisted: %v", err)
	}
}

func TestDeleteOverride_reportsAStorageDeleteFailure(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)

	id := dbo4budgetus.NewHappeningSeriesOverrideID("hap1", "single1")
	if _, err := SetOverride(userCtx(ctx, testUserID), setRequest(id, 7000)); err != nil {
		t.Fatalf("SetOverride() = %v, want nil", err)
	}

	boom := errors.New("storage is unavailable")
	failingCtx := facade.WithSneatDB(ctx, failingWriteDB{DB: db, failDelete: boom})
	err := DeleteOverride(userCtx(failingCtx, testUserID), deleteRequest(id))
	if err == nil {
		t.Fatal("DeleteOverride() = nil, want the storage failure surfaced")
	}
	if !errors.Is(err, boom) {
		t.Errorf("DeleteOverride() = %v, want it to wrap the storage error", err)
	}
	// The override must still be there: a delete that failed must not be
	// reported as having removed anything.
	if _, found := readOverride(t, ctx, db, id); !found {
		t.Error("a failed delete removed the record anyway")
	}
}

func TestOverrideAuditReadAndRevisionLimitFailures(t *testing.T) {
	id := dbo4budgetus.NewHappeningSeriesOverrideID("hap1", "single1")
	for _, operation := range []string{"set", "delete"} {
		for _, failedPath := range []string{"overrides/" + id, "overrideAudit/" + id} {
			t.Run(operation+" "+failedPath, func(t *testing.T) {
				ctx, db := newTestDBWithSpace(t, testUserID)
				if strings.Contains(failedPath, "overrideAudit") || operation == "delete" {
					if _, err := SetOverride(userCtx(ctx, testUserID), setRequest(id, 7000)); err != nil {
						t.Fatal(err)
					}
				}
				boom := errors.New("read unavailable")
				ctx = facade.WithSneatDB(ctx, failingWriteDB{DB: db, failGet: func(r record.Record) error {
					if strings.Contains(r.Key().String(), failedPath) {
						return boom
					}
					return nil
				}})
				var err error
				if operation == "set" {
					_, err = SetOverride(userCtx(ctx, testUserID), setRequest(id, 9000))
				} else {
					err = DeleteOverride(userCtx(ctx, testUserID), deleteRequest(id))
				}
				if !errors.Is(err, boom) {
					t.Fatalf("error = %v, want %v", err, boom)
				}
			})
		}
	}
	for _, operation := range []string{"set", "delete"} {
		t.Run(operation+" revision cap", func(t *testing.T) {
			ctx, db := newTestDBWithSpace(t, testUserID)
			if _, err := SetOverride(userCtx(ctx, testUserID), setRequest(id, 7000)); err != nil {
				t.Fatal(err)
			}
			head := &dbo4budgetus.BudgetOverrideAuditHeadDbo{Revision: dto4budgetus.MaxEntryRevisions}
			if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
				return tx.Set(ctx, dal4budgetus.NewOverrideAuditHeadRecord(testSpaceID, id, head))
			}); err != nil {
				t.Fatal(err)
			}
			var err error
			if operation == "set" {
				_, err = SetOverride(userCtx(ctx, testUserID), setRequest(id, 9000))
			} else {
				err = DeleteOverride(userCtx(ctx, testUserID), deleteRequest(id))
			}
			if err == nil || !strings.Contains(err.Error(), "history exceeds") {
				t.Fatalf("revision cap error = %v", err)
			}
		})
	}
}
