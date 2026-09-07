package dal4budgetus

import (
	"testing"

	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

func TestEntryKeysAreSpaceBounded(t *testing.T) {
	spaceID := coretypes.SpaceID("space1")
	if got, want := NewEntryKey(spaceID, "salary").String(), "spaces/space1/ext/budgetus/entries/salary"; got != want {
		t.Fatalf("entry key = %q, want %q", got, want)
	}
	if got, want := NewEntryRevisionRecord(spaceID, "salary", 2, nil).Key().String(), "spaces/space1/ext/budgetus/entries/salary/revisions/2"; got != want {
		t.Fatalf("revision key = %q, want %q", got, want)
	}
	if got, want := NewEntryOperationRecord(spaceID, "salary", "op-2", nil).Key().String(), "spaces/space1/ext/budgetus/entries/salary/operations/op-2"; got != want {
		t.Fatalf("operation key = %q, want %q", got, want)
	}
	if got := NewEntryRecord(spaceID, "salary", &dbo4budgetus.EntryDbo{}); got.Data() == nil {
		t.Fatal("entry record lost supplied data")
	}
	if got := NewEntryRecord(spaceID, "salary", nil); got.Data() == nil {
		t.Fatal("entry record did not allocate data")
	}
	if got := NewEntryRevisionRecord(spaceID, "salary", 3, &dbo4budgetus.EntryRevisionDbo{}); got.Data() == nil {
		t.Fatal("revision record lost supplied data")
	}
	if got := NewEntryOperationRecord(spaceID, "salary", "op-3", &dbo4budgetus.EntryOperationDbo{}); got.Data() == nil {
		t.Fatal("operation record lost supplied data")
	}
}
