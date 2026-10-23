package dal4budgetus

import (
	"strconv"

	"github.com/dal-go/record"
	"github.com/sneat-co/budgetus/backend/const4budgetus"
	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

func NewEntryKey(spaceID coretypes.SpaceID, entryID string) *record.Key {
	return dbo4spaceus.NewSpaceModuleItemKey(spaceID, const4budgetus.ExtensionID, const4budgetus.EntriesCollection, entryID)
}

func NewEntryRecord(spaceID coretypes.SpaceID, entryID string, data *dbo4budgetus.EntryDbo) record.Record {
	if data == nil {
		data = new(dbo4budgetus.EntryDbo)
	}
	return record.NewRecordWithData(NewEntryKey(spaceID, entryID), data)
}

func NewEntryRevisionRecord(spaceID coretypes.SpaceID, entryID string, revision int64, data *dbo4budgetus.EntryRevisionDbo) record.Record {
	if data == nil {
		data = new(dbo4budgetus.EntryRevisionDbo)
	}
	return record.NewRecordWithData(record.NewKeyWithParentAndID(NewEntryKey(spaceID, entryID), const4budgetus.RevisionsCollection, strconv.FormatInt(revision, 10)), data)
}

func NewEntryOperationRecord(spaceID coretypes.SpaceID, entryID, operationID string, data *dbo4budgetus.EntryOperationDbo) record.Record {
	if data == nil {
		data = new(dbo4budgetus.EntryOperationDbo)
	}
	return record.NewRecordWithData(record.NewKeyWithParentAndID(NewEntryKey(spaceID, entryID), const4budgetus.OperationsCollection, operationID), data)
}
