package facade4budgetus

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/budgetus/backend/dal4budgetus"
	"github.com/sneat-co/budgetus/backend/dto4budgetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-core-modules/userus/dbo4userus"
	"github.com/sneat-co/sneat-ext-contracts/contactus/contactusmodels/const4contactus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
)

func seedAllocationReference(t *testing.T, ctx context.Context, db dal.DB, extension, collection, id string) {
	t.Helper()
	r := record.NewRecordWithData(dbo4spaceus.NewSpaceModuleItemKey(testSpaceID, coretypes.ExtID(extension), collection, id), new(allocationReferenceDbo))
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error { return tx.Insert(ctx, r) }); err != nil {
		t.Fatal(err)
	}
}

func previewRequest() dto4budgetus.PreviewEntryAllocationsRequest {
	return dto4budgetus.PreviewEntryAllocationsRequest{SpaceRequest: validEntryRequest().SpaceRequest, EntryID: "preview-entry", AmountMinor: 121, Currency: "EUR", ContactIDs: []string{"a", "b"}}
}

func TestPreviewEntryAllocationsUsesUntrustedExactIntentWithoutWriting(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	seedAllocationReference(t, ctx, db, "contactus", "contacts", "a")
	seedAllocationReference(t, ctx, db, "contactus", "contacts", "b")
	request := previewRequest()
	request.Intent = &dto4budgetus.EntryAllocationIntent{PreviousAmountMinor: 100, Contacts: []dto4budgetus.SaveEntryAllocation{{ID: "a", AmountMinor: 70}, {ID: "b", AmountMinor: 30}}}
	response, err := PreviewEntryAllocations(userCtx(ctx, testUserID), request)
	if err != nil {
		t.Fatal(err)
	}
	if response.Strategies.Contacts != "preserved_proportion" || response.Allocations.Contacts[0].ID != "a" || response.Allocations.Contacts[0].AmountMinor != 85 || response.Allocations.Contacts[1].AmountMinor != 36 {
		t.Fatalf("response = %+v", response)
	}
	if err := db.Get(ctx, dal4budgetus.NewEntryRecord(testSpaceID, request.EntryID, nil)); !record.IsNotFound(err) {
		t.Fatalf("preview wrote entry: %v", err)
	}
	if err := db.Get(ctx, dal4budgetus.NewEntryRevisionRecord(testSpaceID, request.EntryID, 1, nil)); !record.IsNotFound(err) {
		t.Fatalf("preview wrote revision: %v", err)
	}
}

func TestPreviewEntryAllocationsUsesPersistedWeightsAndRejectsStaleRevision(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	seedAllocationReference(t, ctx, db, "contactus", "contacts", "a")
	seedAllocationReference(t, ctx, db, "contactus", "contacts", "b")
	save := validEntryRequest()
	save.EntryID, save.AmountMinor = "preview-entry", 100
	save.Allocations.Contacts = []dto4budgetus.SaveEntryAllocation{{ID: "a", AmountMinor: 70}, {ID: "b", AmountMinor: 30}}
	if _, err := SaveEntry(userCtx(ctx, testUserID), save); err != nil {
		t.Fatal(err)
	}
	request := previewRequest()
	if _, err := PreviewEntryAllocations(userCtx(ctx, testUserID), request); !errors.Is(err, ErrEntryConflict) {
		t.Fatalf("create preview over existing entry error = %v", err)
	}
	request.ExpectedRevision = 1
	response, err := PreviewEntryAllocations(userCtx(ctx, testUserID), request)
	if err != nil {
		t.Fatal(err)
	}
	if response.BasedOnRevision != 1 || response.Allocations.Contacts[0].AmountMinor != 85 {
		t.Fatalf("response = %+v", response)
	}
	request.ExpectedRevision = 2
	if _, err := PreviewEntryAllocations(userCtx(ctx, testUserID), request); !errors.Is(err, ErrEntryConflict) {
		t.Fatalf("stale revision error = %v", err)
	}
}

func TestPreviewEntryAllocationsRequiresEditorAndSameSpaceReferences(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	request := previewRequest()
	if _, err := PreviewEntryAllocations(userCtx(ctx, otherUserID), request); !errors.Is(err, facade.ErrUnauthorized) {
		t.Fatalf("nonmember error = %v", err)
	}
	seedAllocationReference(t, ctx, db, "contactus", "contacts", "a")
	if _, err := PreviewEntryAllocations(userCtx(ctx, testUserID), request); !errors.Is(err, ErrEntryReferenceNotFound) {
		t.Fatalf("missing same-Space reference error = %v", err)
	}
}

func TestPreviewEntryAllocationsAllowsAdminAndDeniesOrdinaryMember(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	actor := dbo4userus.NewUserEntry(testUserID)
	if err := db.Get(ctx, actor.Record); err != nil {
		t.Fatal(err)
	}
	setRole := func(role string) {
		actor.Data.Spaces[string(testSpaceID)].Roles = []string{role}
		if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error { return tx.Set(ctx, actor.Record) }); err != nil {
			t.Fatal(err)
		}
	}
	request := previewRequest()
	request.ContactIDs = nil
	setRole(const4contactus.SpaceMemberRoleAdmin)
	if _, err := PreviewEntryAllocations(userCtx(ctx, testUserID), request); err != nil {
		t.Fatalf("admin preview: %v", err)
	}
	setRole(const4contactus.SpaceMemberRoleMember)
	if _, err := PreviewEntryAllocations(userCtx(ctx, testUserID), request); !errors.Is(err, facade.ErrUnauthorized) {
		t.Fatalf("member error = %v", err)
	}
}

func TestPreviewEntryAllocationsDeniesStaleRoleAfterSpaceRevocation(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	space := dbo4spaceus.NewSpaceEntry(testSpaceID)
	if err := db.Get(ctx, space.Record); err != nil {
		t.Fatal(err)
	}
	space.Data.UserIDs = nil
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error { return tx.Set(ctx, space.Record) }); err != nil {
		t.Fatal(err)
	}
	if _, err := PreviewEntryAllocations(userCtx(ctx, testUserID), dto4budgetus.PreviewEntryAllocationsRequest{SpaceRequest: validEntryRequest().SpaceRequest, EntryID: "entry", AmountMinor: 1, Currency: "EUR"}); !errors.Is(err, facade.ErrUnauthorized) {
		t.Fatalf("revoked member error = %v", err)
	}
}

func TestPreviewEntryAllocationsDeniesMissingSpace(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	space := dbo4spaceus.NewSpaceEntry(testSpaceID)
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error { return tx.Delete(ctx, space.Key) }); err != nil {
		t.Fatal(err)
	}
	if _, err := PreviewEntryAllocations(userCtx(ctx, testUserID), dto4budgetus.PreviewEntryAllocationsRequest{SpaceRequest: validEntryRequest().SpaceRequest, EntryID: "entry", AmountMinor: 1, Currency: "EUR"}); !errors.Is(err, facade.ErrUnauthorized) {
		t.Fatalf("missing Space error = %v", err)
	}
}

func TestPreviewEntryAllocationsFailureBoundaries(t *testing.T) {
	t.Run("invalid request", func(t *testing.T) {
		ctx, _ := newTestDBWithSpace(t, testUserID)
		request := previewRequest()
		request.AmountMinor = 0
		if _, err := PreviewEntryAllocations(userCtx(ctx, testUserID), request); !errors.Is(err, ErrInvalidEntryRequest) {
			t.Fatalf("invalid request error = %v", err)
		}
	})
	t.Run("database missing", func(t *testing.T) {
		boom := errors.New("database unavailable")
		ctx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) { return nil, boom })
		if _, err := PreviewEntryAllocations(userCtx(ctx, testUserID), previewRequest()); !errors.Is(err, boom) {
			t.Fatal("expected database provider error")
		}
	})
	t.Run("missing actor", func(t *testing.T) {
		ctx, db := newTestDBWithSpace(t, testUserID)
		actor := dbo4userus.NewUserEntry(testUserID)
		if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error { return tx.Delete(ctx, actor.Key) }); err != nil {
			t.Fatal(err)
		}
		if _, err := PreviewEntryAllocations(userCtx(ctx, testUserID), previewRequest()); !errors.Is(err, facade.ErrUnauthorized) {
			t.Fatalf("missing actor error = %v", err)
		}
	})
	for name, failedPath := range map[string]string{"Space outage": "spaces/space1", "actor outage": "users/user1", "entry outage": "entries/preview-entry"} {
		t.Run(name, func(t *testing.T) {
			ctx, db := newTestDBWithSpace(t, testUserID)
			boom := errors.New("read unavailable")
			ctx = facade.WithSneatDB(ctx, failingWriteDB{DB: db, failGet: func(r record.Record) error {
				if strings.Contains(r.Key().String(), failedPath) {
					return boom
				}
				return nil
			}})
			if _, err := PreviewEntryAllocations(userCtx(ctx, testUserID), previewRequest()); !errors.Is(err, boom) {
				t.Fatalf("outage error = %v", err)
			}
		})
	}
}

func TestPreviewEntryAllocationsCoversAssetIntentAndAllocationFailures(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	seedAllocationReference(t, ctx, db, "assetus", "assets", "house")
	request := previewRequest()
	request.ContactIDs = nil
	request.AssetIDs = []string{"house"}
	request.Intent = &dto4budgetus.EntryAllocationIntent{PreviousAmountMinor: 100, Assets: []dto4budgetus.SaveEntryAllocation{{ID: "house", AmountMinor: 100}}}
	response, err := PreviewEntryAllocations(userCtx(ctx, testUserID), request)
	if err != nil || response.Strategies.Assets != "preserved_proportion" || response.Allocations.Assets[0].AmountMinor != 121 {
		t.Fatalf("asset preview = %+v, %v", response, err)
	}

	request.Intent = nil
	request.AmountMinor = 1
	request.ContactIDs = []string{"a", "b"}
	request.AssetIDs = nil
	if _, err := PreviewEntryAllocations(userCtx(ctx, testUserID), request); !errors.Is(err, ErrInvalidEntryRequest) {
		t.Fatalf("contact projection error = %v", err)
	}
	request.ContactIDs = nil
	request.AssetIDs = []string{"house", "car"}
	if _, err := PreviewEntryAllocations(userCtx(ctx, testUserID), request); !errors.Is(err, ErrInvalidEntryRequest) {
		t.Fatalf("asset projection error = %v", err)
	}
}
