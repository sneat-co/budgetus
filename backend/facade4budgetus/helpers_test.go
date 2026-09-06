package facade4budgetus

import (
	"context"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/budgetus/backend/dal4budgetus"
	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-core-modules/userus/dbo4userus"
	"github.com/sneat-co/sneat-ext-contracts/contactus/contactusmodels/briefs4contactus"
	"github.com/sneat-co/sneat-ext-contracts/contactus/contactusmodels/const4contactus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/strongo/strongoapp/person"
	"github.com/strongo/strongoapp/with"
)

const (
	testSpaceID = coretypes.SpaceID("space1")
	testUserID  = "user1"
	// otherUserID is authenticated but is NOT a member of testSpaceID.
	otherUserID = "user2"
)

// newTestDBWithSpace builds an in-memory dalgo DB seeded with one Space whose
// members are userIDs, and returns a context bound to that DB.
//
// This is a real database, not a double: the override facades are money code,
// and a stubbed store would let a write that Firestore would reject pass here.
func newTestDBWithSpace(t *testing.T, userIDs ...string) (context.Context, dal.DB) {
	t.Helper()
	db := sneatcoretesting.NewMemoryDB()
	now := time.Now()
	space := dbo4spaceus.NewSpaceEntry(testSpaceID)
	space.Data.Type = coretypes.SpaceTypeFamily
	space.Data.Title = "Test family space"
	space.Data.Status = dbmodels.StatusActive
	space.Data.CreatedAt = now
	space.Data.CreatedBy = "seed"
	space.Data.IncreaseVersion(now, "seed")
	space.Data.UserIDs = userIDs
	if err := space.Data.Validate(); err != nil {
		t.Fatalf("seed space invalid: %v", err)
	}
	ctx := context.Background()
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		if err := tx.Insert(ctx, space.Record); err != nil {
			return err
		}
		for _, userID := range userIDs {
			user := dbo4userus.NewUserEntry(userID)
			user.Data.Type = briefs4contactus.ContactTypePerson
			user.Data.Status = dbmodels.StatusActive
			user.Data.Names = &person.NameFields{FirstName: "Test", LastName: userID}
			user.Data.Gender = "unknown"
			user.Data.AgeGroup = "unknown"
			user.Data.CountryID = with.UnknownCountryID
			user.Data.CreatedAt = now
			user.Data.CreatedBy = "seed"
			user.Data.Created = dbmodels.CreatedInfo{Client: dbmodels.RemoteClientInfo{HostOrApp: "unit-test", RemoteAddr: "127.0.0.1"}}
			user.Data.Spaces = map[string]*dbo4userus.UserSpaceBrief{string(testSpaceID): {SpaceBrief: space.Data.SpaceBrief, UserContactID: userID + "_contact", Roles: []string{const4contactus.SpaceMemberRoleOwner}}}
			user.Data.SpaceIDs = []string{string(testSpaceID)}
			if err := tx.Insert(ctx, user.Record); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("failed to seed space: %v", err)
	}
	return facade.WithSneatDB(ctx, db), db
}

// userCtx returns a ContextWithUser for the given user.
func userCtx(ctx context.Context, userID string) facade.ContextWithUser {
	return facade.NewContextWithUserID(ctx, userID)
}

// readOverride loads one override straight from the DB, bypassing the facade,
// so an assertion sees what was actually persisted rather than what the facade
// says it persisted.
func readOverride(t *testing.T, ctx context.Context, db dal.DB, overrideID string) (*dbo4budgetus.BudgetOverrideDbo, bool) {
	t.Helper()
	entry := dal4budgetus.NewOverrideEntry(testSpaceID, overrideID)
	err := db.Get(ctx, entry.Record)
	if record.IsNotFound(err) {
		return nil, false
	}
	if err != nil {
		t.Fatalf("failed to read override %q: %v", overrideID, err)
	}
	return entry.Data, true
}
