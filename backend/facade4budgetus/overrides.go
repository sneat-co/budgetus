// Package facade4budgetus holds the budgetus business logic: the operations the
// HTTP API and any other caller go through, with authorization and validation
// enforced in one place rather than at each entry point.
package facade4budgetus

import (
	"fmt"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/budgetus/backend/const4budgetus"
	"github.com/sneat-co/budgetus/backend/dal4budgetus"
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
// The write is an upsert on a deterministic key. An immediate same-value retry
// is a true no-op and does not append history or change UpdatedAt. This legacy
// contract has no operation ID, however, so a delayed old request after a newer
// edit can still restore the old value; callers must not claim exactly-once
// semantics. New financial commands use explicit operation receipts.
func SetOverride(ctx facade.ContextWithUser, request dto4budgetus.SetOverrideRequest) (response dto4budgetus.SetOverrideResponse, err error) {
	if err = request.Validate(); err != nil {
		return response, err
	}
	err = runOverrideWorker(ctx, request.SpaceRequest, request.OverrideID,
		func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *overrideWorkerParams) error {
			currentFound, err := getOptional(ctx, tx, params.SpaceItem.Record)
			if err != nil {
				return fmt.Errorf("failed to load budget override record: %w", err)
			}
			head := new(dbo4budgetus.BudgetOverrideAuditHeadDbo)
			headRecord := dal4budgetus.NewOverrideAuditHeadRecord(request.SpaceID, request.OverrideID, head)
			if _, err = getOptional(ctx, tx, headRecord); err != nil {
				return fmt.Errorf("failed to load budget override audit head: %w", err)
			}
			if currentFound && params.SpaceItem.Data.TargetAmountMinor == request.TargetAmountMinor && params.SpaceItem.Data.Currency == request.NormalizedCurrency() {
				response.OverrideID = params.SpaceItem.ID
				response.UpdatedAt = normalizeStoredTime(params.SpaceItem.Data.UpdatedAt)
				return nil
			}
			override := &dbo4budgetus.BudgetOverrideDbo{TargetAmountMinor: request.TargetAmountMinor, Currency: request.NormalizedCurrency(), UpdatedAt: normalizeStoredTime(params.Started), UpdatedBy: params.UserID()}
			if err := override.Validate(); err != nil {
				return fmt.Errorf("formed budget override is not valid: %w", err)
			}
			var before *dbo4budgetus.BudgetOverrideDbo
			if currentFound {
				copy := *params.SpaceItem.Data
				before = &copy
			}
			revision := head.Revision + 1
			if revision > dto4budgetus.MaxEntryRevisions {
				return fmt.Errorf("budget override audit history exceeds %d revisions", dto4budgetus.MaxEntryRevisions)
			}
			after := *override
			head.Revision = revision
			*params.SpaceItem.Data = *override
			revisionRecord := dal4budgetus.NewOverrideRevisionRecord(request.SpaceID, request.OverrideID, revision, &dbo4budgetus.BudgetOverrideRevisionDbo{Revision: revision, Before: before, After: &after, Actor: params.UserID(), At: normalizeStoredTime(params.Started), Reason: request.Reason})
			if err := tx.SetMulti(ctx, []record.Record{params.SpaceItem.Record, headRecord, revisionRecord}); err != nil {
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
			currentFound, err := getOptional(ctx, tx, params.SpaceItem.Record)
			if err != nil {
				return fmt.Errorf("failed to load budget override record: %w", err)
			}
			if !currentFound {
				return nil
			}
			head := new(dbo4budgetus.BudgetOverrideAuditHeadDbo)
			headRecord := dal4budgetus.NewOverrideAuditHeadRecord(request.SpaceID, request.OverrideID, head)
			if _, err = getOptional(ctx, tx, headRecord); err != nil {
				return fmt.Errorf("failed to load budget override audit head: %w", err)
			}
			revision := head.Revision + 1
			if revision > dto4budgetus.MaxEntryRevisions {
				return fmt.Errorf("budget override audit history exceeds %d revisions", dto4budgetus.MaxEntryRevisions)
			}
			before := *params.SpaceItem.Data
			head.Revision = revision
			revisionRecord := dal4budgetus.NewOverrideRevisionRecord(request.SpaceID, request.OverrideID, revision, &dbo4budgetus.BudgetOverrideRevisionDbo{Revision: revision, Before: &before, Actor: params.UserID(), At: normalizeStoredTime(params.Started), Reason: request.Reason})
			if err := tx.Delete(ctx, params.SpaceItem.Key); err != nil {
				return fmt.Errorf("failed to delete budget override record: %w", err)
			}
			if err := tx.SetMulti(ctx, []record.Record{headRecord, revisionRecord}); err != nil {
				return fmt.Errorf("failed to persist budget override deletion history: %w", err)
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
