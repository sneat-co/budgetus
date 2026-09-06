package dal4budgetus

import (
	"testing"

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
}
