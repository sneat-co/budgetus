// Package dal4budgetus holds budgetus data-access helpers: record keys and
// entries for the documents budgetus owns under a Space.
package dal4budgetus

import (
	"strconv"

	"github.com/dal-go/record"
	"github.com/sneat-co/budgetus/backend/const4budgetus"
	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

// OverrideEntry is a loaded budget override document.
type OverrideEntry = record.DataWithID[string, *dbo4budgetus.BudgetOverrideDbo]

// NewOverrideKey returns the record key for one override:
//
//	spaces/{spaceID}/ext/budgetus/overrides/{overrideID}
//
// The space module worker builds the same key internally when it runs a worker
// for this collection. This constructor exists so the path is written down once,
// in a place a test can assert against — a storage path that only exists as an
// emergent property of a generic helper is a path nobody notices moving.
func NewOverrideKey(spaceID coretypes.SpaceID, overrideID string) *record.Key {
	return dbo4spaceus.NewSpaceModuleItemKey(spaceID, const4budgetus.ExtensionID, const4budgetus.OverridesCollection, overrideID)
}

func NewOverrideAuditHeadRecord(spaceID coretypes.SpaceID, overrideID string, data *dbo4budgetus.BudgetOverrideAuditHeadDbo) record.Record {
	if data == nil {
		data = new(dbo4budgetus.BudgetOverrideAuditHeadDbo)
	}
	key := dbo4spaceus.NewSpaceModuleItemKey(spaceID, const4budgetus.ExtensionID, const4budgetus.OverrideAuditCollection, overrideID)
	return record.NewRecordWithData(key, data)
}

func NewOverrideRevisionRecord(spaceID coretypes.SpaceID, overrideID string, revision int64, data *dbo4budgetus.BudgetOverrideRevisionDbo) record.Record {
	head := NewOverrideAuditHeadRecord(spaceID, overrideID, nil)
	if data == nil {
		data = new(dbo4budgetus.BudgetOverrideRevisionDbo)
	}
	key := record.NewKeyWithParentAndID(head.Key(), const4budgetus.OverrideRevisionsCollection, strconv.FormatInt(revision, 10))
	return record.NewRecordWithData(key, data)
}

// NewOverrideEntry returns an unloaded entry for one override.
func NewOverrideEntry(spaceID coretypes.SpaceID, overrideID string) OverrideEntry {
	return record.NewDataWithID(overrideID, NewOverrideKey(spaceID, overrideID), new(dbo4budgetus.BudgetOverrideDbo))
}
