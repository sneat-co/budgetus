package facade4budgetus

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/budgetus/backend/const4budgetus"
	"github.com/sneat-co/budgetus/backend/dal4budgetus"
	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
	"github.com/sneat-co/budgetus/backend/dto4budgetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dal4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/sneat-co/sneat-core-modules/userus/dbo4userus"
	"github.com/sneat-co/sneat-ext-contracts/contactus/contactusmodels/const4contactus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
)

var (
	ErrEntryConflict          = errors.New("budget entry conflict")
	ErrEntryReferenceNotFound = errors.New("budget entry allocation reference not found")
	ErrInvalidEntryRequest    = errors.New("invalid budget entry request")
)

type entryWorkerParams = dal4spaceus.SpaceItemWorkerParams[*dbo4budgetus.BudgetusSpaceDbo, *dbo4budgetus.EntryDbo]

var entryNow = time.Now
var normalizeStoredTime = func(t time.Time) time.Time { return t.UTC().Truncate(time.Microsecond) }
var validateEntryDbo = func(v *dbo4budgetus.EntryDbo) error { return v.Validate() }
var validateEntryRevisionDbo = func(v *dbo4budgetus.EntryRevisionDbo) error { return v.Validate() }

const entryCommandVersion = 1

// SaveEntry persists one source-owned known income or expense and an immutable
// before/after revision. It is intentionally not a generic transaction ledger:
// projections, bank imports, debts, and reconciliation remain separate facts.
func SaveEntry(ctx facade.ContextWithUser, request dto4budgetus.SaveEntryRequest) (response dto4budgetus.SaveEntryResponse, err error) {
	if err = request.Validate(); err != nil {
		return response, fmt.Errorf("%w: %v", ErrInvalidEntryRequest, err)
	}
	fingerprint := entryRequestFingerprint(request)
	spaceRequest := dto4spaceus.SpaceRequest{SpaceID: request.SpaceID}
	itemRequest := dto4spaceus.SpaceItemRequest{SpaceRequest: spaceRequest, ID: request.EntryID}
	err = dal4spaceus.RunSpaceItemWorker(ctx, itemRequest, const4budgetus.ExtensionID, new(dbo4budgetus.BudgetusSpaceDbo), const4budgetus.EntriesCollection, new(dbo4budgetus.EntryDbo),
		func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *entryWorkerParams) error {
			// Salaries and revision history are recursively readable by every Space
			// member under the current rules. Restrict mutation to the established
			// owner/admin roles; this is not a separate financial ACL.
			actorRecord := dbo4userus.NewUserEntry(params.UserID())
			if e := tx.Get(ctx, actorRecord.Record); e != nil {
				if record.IsNotFound(e) {
					return facade.ErrUnauthorized
				}
				return fmt.Errorf("load Budgetus actor roles: %w", e)
			}
			brief := actorRecord.Data.Spaces[string(request.SpaceID)]
			if brief == nil || !brief.HasRole(const4contactus.SpaceMemberRoleOwner) && !brief.HasRole(const4contactus.SpaceMemberRoleAdmin) {
				return facade.ErrUnauthorized
			}
			// RunSpaceItemWorker authenticates membership but deliberately does not
			// load the item. Load current state and replay receipt explicitly.
			entryFound, e := getOptional(ctx, tx, params.SpaceItem.Record)
			if e != nil {
				return fmt.Errorf("load budget entry: %w", e)
			}
			operation := new(dbo4budgetus.EntryOperationDbo)
			operationRecord := dal4budgetus.NewEntryOperationRecord(request.SpaceID, request.EntryID, request.OperationID, operation)
			operationFound, e := getOptional(ctx, tx, operationRecord)
			if e != nil {
				return fmt.Errorf("load budget entry operation: %w", e)
			}
			if operationFound {
				if operation.CommandVersion != entryCommandVersion || operation.Fingerprint != fingerprint || operation.EntryID != request.EntryID {
					return ErrEntryConflict
				}
				response = dto4budgetus.SaveEntryResponse{EntryID: operation.EntryID, Revision: operation.Revision, UpdatedAt: normalizeStoredTime(operation.UpdatedAt)}
				return nil
			}
			if !entryFound {
				if request.ExpectedRevision != 0 {
					return ErrEntryConflict
				}
			} else if request.ExpectedRevision == 0 || params.SpaceItem.Data.Revision != request.ExpectedRevision {
				return ErrEntryConflict
			}
			if entryFound && params.SpaceItem.Data.State != request.State {
				return fmt.Errorf("%w: state is immutable; record expected and actual as distinct entries", ErrEntryConflict)
			}

			// Every allocation target is read from its owning extension in this same
			// Space. Complete all reads before any write to satisfy Firestore.
			if e = loadAllocationReferences(ctx, tx, request); e != nil {
				return e
			}
			now := normalizeStoredTime(entryNow())
			actor := params.UserID()
			var before *dbo4budgetus.EntrySnapshot
			createdAt, createdBy := now, actor
			if entryFound {
				copy := params.SpaceItem.Data.EntrySnapshot
				copy.Allocations.Contacts = append([]dbo4budgetus.Allocation(nil), copy.Allocations.Contacts...)
				copy.Allocations.Assets = append([]dbo4budgetus.Allocation(nil), copy.Allocations.Assets...)
				before = &copy
				createdAt, createdBy = params.SpaceItem.Data.CreatedAt, params.SpaceItem.Data.CreatedBy
			}
			revision := request.ExpectedRevision + 1
			after := request.Snapshot()
			entry := &dbo4budgetus.EntryDbo{EntrySnapshot: after, Revision: revision, CreatedBy: createdBy, CreatedAt: createdAt, UpdatedBy: actor, UpdatedAt: now}
			// Request validation plus the transaction-derived actor/timestamps form
			// the write boundary. EntryDbo.Validate remains a defensive decoder check.
			revisionData := &dbo4budgetus.EntryRevisionDbo{Revision: revision, Before: before, After: after, Actor: actor, At: now, Reason: request.Reason, OperationID: request.OperationID}
			if e = validateEntryDbo(entry); e != nil {
				return fmt.Errorf("validate persisted budget entry: %w", e)
			}
			if e = validateEntryRevisionDbo(revisionData); e != nil {
				return fmt.Errorf("validate budget entry revision: %w", e)
			}
			operationData := &dbo4budgetus.EntryOperationDbo{CommandVersion: entryCommandVersion, Fingerprint: fingerprint, EntryID: request.EntryID, Revision: revision, UpdatedAt: now}
			*params.SpaceItem.Data = *entry
			writes := []record.Record{
				params.SpaceItem.Record,
				dal4budgetus.NewEntryRevisionRecord(request.SpaceID, request.EntryID, revision, revisionData),
				dal4budgetus.NewEntryOperationRecord(request.SpaceID, request.EntryID, request.OperationID, operationData),
			}
			if e = tx.SetMulti(ctx, writes); e != nil {
				return fmt.Errorf("persist budget entry revision: %w", e)
			}
			response = dto4budgetus.SaveEntryResponse{EntryID: request.EntryID, Revision: revision, UpdatedAt: normalizeStoredTime(now)}
			return nil
		})
	if err != nil {
		return dto4budgetus.SaveEntryResponse{}, err
	}
	return response, nil
}

func entryRequestFingerprint(request dto4budgetus.SaveEntryRequest) string {
	// Version the canonical payload before the first stored receipt so future
	// schema changes cannot silently reinterpret an old operation identifier.
	b, _ := json.Marshal(struct {
		SchemaVersion int                           `json:"schemaVersion"`
		Request       dto4budgetus.SaveEntryRequest `json:"request"`
	}{SchemaVersion: entryCommandVersion, Request: request})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func getOptional(ctx context.Context, tx dal.ReadSession, r record.Record) (bool, error) {
	err := tx.Get(ctx, r)
	if record.IsNotFound(err) {
		return false, nil
	}
	return err == nil, err
}

type allocationReferenceDbo struct{}

func (*allocationReferenceDbo) Validate() error { return nil }

func loadAllocationReferences(ctx context.Context, tx dal.ReadSession, request dto4budgetus.SaveEntryRequest) error {
	refs := make([]record.Record, 0, len(request.Allocations.Contacts)+len(request.Allocations.Assets))
	add := func(extension coretypes.ExtID, collection, id string) {
		key := dbo4spaceus.NewSpaceModuleItemKey(request.SpaceID, extension, collection, id)
		refs = append(refs, record.NewRecordWithData(key, new(allocationReferenceDbo)))
	}
	for _, a := range request.Allocations.Contacts {
		add("contactus", "contacts", a.ID)
	}
	for _, a := range request.Allocations.Assets {
		add("assetus", "assets", a.ID)
	}
	if len(refs) == 0 {
		return nil
	}
	if err := tx.GetMulti(ctx, refs); err != nil {
		return fmt.Errorf("load budget entry allocation references: %w", err)
	}
	for _, ref := range refs {
		if !ref.Exists() {
			return fmt.Errorf("%w: %s", ErrEntryReferenceNotFound, ref.Key())
		}
	}
	return nil
}
