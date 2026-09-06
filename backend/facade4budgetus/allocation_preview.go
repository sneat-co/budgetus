package facade4budgetus

import (
	"context"
	"fmt"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/budgetus/backend/dal4budgetus"
	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
	"github.com/sneat-co/budgetus/backend/dto4budgetus"
	"github.com/sneat-co/budgetus/backend/projection4budgetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-core-modules/userus/dbo4userus"
	"github.com/sneat-co/sneat-ext-contracts/contactus/contactusmodels/const4contactus"
	"github.com/sneat-co/sneat-go-core/facade"
)

// PreviewEntryAllocations returns a deterministic allocation proposal without
// writing. SaveEntry remains the authority that revalidates the submitted
// allocation, revision, references and actor.
func PreviewEntryAllocations(ctx facade.ContextWithUser, request dto4budgetus.PreviewEntryAllocationsRequest) (response dto4budgetus.PreviewEntryAllocationsResponse, err error) {
	if err = request.Validate(); err != nil {
		return response, fmt.Errorf("%w: %v", ErrInvalidEntryRequest, err)
	}
	db, err := facade.GetSneatDB(ctx)
	if err != nil {
		return response, fmt.Errorf("get Budgetus database: %w", err)
	}
	actorUserID := ctx.User().GetUserID()
	err = db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		space := dbo4spaceus.NewSpaceEntry(request.SpaceID)
		if e := tx.Get(ctx, space.Record); e != nil {
			if record.IsNotFound(e) {
				return facade.ErrUnauthorized
			}
			return fmt.Errorf("load Budgetus Space membership: %w", e)
		}
		isMember := false
		for _, userID := range space.Data.UserIDs {
			if userID == actorUserID {
				isMember = true
				break
			}
		}
		if !isMember {
			return facade.ErrUnauthorized
		}
		actor := dbo4userus.NewUserEntry(actorUserID)
		if e := tx.Get(ctx, actor.Record); e != nil {
			if record.IsNotFound(e) {
				return facade.ErrUnauthorized
			}
			return fmt.Errorf("load Budgetus actor roles: %w", e)
		}
		brief := actor.Data.Spaces[string(request.SpaceID)]
		if brief == nil || !brief.HasRole(const4contactus.SpaceMemberRoleOwner) && !brief.HasRole(const4contactus.SpaceMemberRoleAdmin) {
			return facade.ErrUnauthorized
		}
		current := new(dbo4budgetus.EntryDbo)
		currentRecord := dal4budgetus.NewEntryRecord(request.SpaceID, request.EntryID, current)
		found, e := getOptional(ctx, tx, currentRecord)
		if e != nil {
			return fmt.Errorf("load budget entry: %w", e)
		}
		if request.ExpectedRevision == 0 {
			if found {
				return ErrEntryConflict
			}
		} else if !found || current.Revision != request.ExpectedRevision {
			return ErrEntryConflict
		}

		contactWeights, assetWeights := current.Allocations.Contacts, current.Allocations.Assets
		if request.Intent != nil {
			if len(request.Intent.Contacts) > 0 {
				contactWeights = previewDboAllocations(request.Intent.Contacts)
			}
			if len(request.Intent.Assets) > 0 {
				assetWeights = previewDboAllocations(request.Intent.Assets)
			}
		}
		contacts, contactStrategy, e := projection4budgetus.RebalanceEntryAllocations(request.AmountMinor, request.ContactIDs, contactWeights)
		if e != nil {
			return fmt.Errorf("%w: contact allocations: %v", ErrInvalidEntryRequest, e)
		}
		assets, assetStrategy, e := projection4budgetus.RebalanceEntryAllocations(request.AmountMinor, request.AssetIDs, assetWeights)
		if e != nil {
			return fmt.Errorf("%w: asset allocations: %v", ErrInvalidEntryRequest, e)
		}
		refsRequest := dto4budgetus.SaveEntryRequest{SpaceRequest: request.SpaceRequest, Allocations: dto4budgetus.SaveEntryAllocations{Contacts: previewDtoAllocations(contacts), Assets: previewDtoAllocations(assets)}}
		if e = loadAllocationReferences(ctx, tx, refsRequest); e != nil {
			return e
		}
		response = dto4budgetus.PreviewEntryAllocationsResponse{
			EntryID: request.EntryID, BasedOnRevision: request.ExpectedRevision, AmountMinor: request.AmountMinor, Currency: request.Currency,
			Allocations: refsRequest.Allocations,
			Strategies:  dto4budgetus.EntryAllocationStrategies{Contacts: contactStrategy, Assets: assetStrategy},
		}
		return nil
	})
	if err != nil {
		return dto4budgetus.PreviewEntryAllocationsResponse{}, err
	}
	return response, nil
}

func previewDboAllocations(values []dto4budgetus.SaveEntryAllocation) []dbo4budgetus.Allocation {
	result := make([]dbo4budgetus.Allocation, len(values))
	for i, value := range values {
		result[i] = dbo4budgetus.Allocation{ID: value.ID, AmountMinor: value.AmountMinor}
	}
	return result
}

func previewDtoAllocations(values []dbo4budgetus.Allocation) []dto4budgetus.SaveEntryAllocation {
	result := make([]dto4budgetus.SaveEntryAllocation, len(values))
	for i, value := range values {
		result[i] = dto4budgetus.SaveEntryAllocation{ID: value.ID, AmountMinor: value.AmountMinor}
	}
	return result
}
