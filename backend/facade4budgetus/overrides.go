// Package facade4budgetus holds the budgetus business logic: the operations the
// HTTP API and any other caller go through, with authorization and validation
// enforced in one place rather than at each entry point.
package facade4budgetus

import (
	"fmt"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/budgetus/backend/const4budgetus"
	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
	"github.com/sneat-co/budgetus/backend/dto4budgetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dal4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/sneat-co/sneat-go-core/facade"
)

// overrideWorkerParams is the worker params for one override document.
type overrideWorkerParams = dal4spaceus.SpaceItemWorkerParams[*dbo4budgetus.BudgetusSpaceDbo, *dbo4budgetus.BudgetOverrideDbo]

// SetOverride writes one budget override for a Space.
//
// Membership is enforced before any write: the space item worker loads the
// Space record and rejects a caller who is not a member with
// facade.ErrUnauthorized, so a non-member's write never reaches the
// transaction.
//
// The write is an upsert on a deterministic key, which makes it idempotent —
// the same request applied twice leaves exactly one document holding exactly
// the requested amount. That matters more here than it sounds: a client that
// retries after a timeout must not end up with two targets for one line, and a
// budget page that re-sends the value it is already showing must not be a
// change.
func SetOverride(ctx facade.ContextWithUser, request dto4budgetus.SetOverrideRequest) (response dto4budgetus.SetOverrideResponse, err error) {
	if err = request.Validate(); err != nil {
		return response, err
	}
	err = runOverrideWorker(ctx, request.SpaceRequest, request.OverrideID,
		func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *overrideWorkerParams) error {
			override := params.SpaceItem.Data
			override.TargetAmountMinor = request.TargetAmountMinor
			override.Currency = request.NormalizedCurrency()
			override.UpdatedAt = params.Started
			override.UpdatedBy = params.UserID()
			if err := override.Validate(); err != nil {
				return fmt.Errorf("formed budget override is not valid: %w", err)
			}
			// Set, not Insert: the key is deterministic, so a repeat of this
			// request must overwrite rather than collide.
			if err := tx.Set(ctx, params.SpaceItem.Record); err != nil {
				return fmt.Errorf("failed to set budget override record: %w", err)
			}
			response.OverrideID = params.SpaceItem.ID
			response.UpdatedAt = override.UpdatedAt
			return nil
		})
	if err != nil {
		return dto4budgetus.SetOverrideResponse{}, err
	}
	return response, nil
}

// DeleteOverride removes one budget override for a Space, restoring the
// projected amount on that line.
//
// Membership is enforced the same way as for a set. Deleting an override that
// does not exist succeeds rather than erroring: the caller's intent is that the
// override is gone, and reporting "not found" would only make a retry after a
// dropped response look like a failure.
func DeleteOverride(ctx facade.ContextWithUser, request dto4budgetus.DeleteOverrideRequest) (err error) {
	if err = request.Validate(); err != nil {
		return err
	}
	return runOverrideWorker(ctx, request.SpaceRequest, request.OverrideID,
		func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *overrideWorkerParams) error {
			if err := tx.Delete(ctx, params.SpaceItem.Key); err != nil {
				return fmt.Errorf("failed to delete budget override record: %w", err)
			}
			return nil
		})
}

// runOverrideWorker runs worker against one override document inside the
// membership-gated space item worker.
func runOverrideWorker(
	ctx facade.ContextWithUser,
	spaceRequest dto4spaceus.SpaceRequest,
	overrideID string,
	worker func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *overrideWorkerParams) error,
) error {
	request := dto4spaceus.SpaceItemRequest{SpaceRequest: spaceRequest, ID: overrideID}
	return dal4spaceus.RunSpaceItemWorker(ctx, request, const4budgetus.ExtensionID,
		new(dbo4budgetus.BudgetusSpaceDbo), const4budgetus.OverridesCollection, new(dbo4budgetus.BudgetOverrideDbo),
		worker,
	)
}
