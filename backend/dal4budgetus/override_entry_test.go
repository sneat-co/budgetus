package dal4budgetus

import (
	"testing"

	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
)

// The storage path is the contract with the frontend, which reads this
// collection directly through client Firestore (rules grant a space member a
// recursive read under /spaces/{spaceID}). If the key ever moves, reads go
// silently empty rather than failing loudly — so it is asserted literally.
func TestNewOverrideKey_buildsTheDocumentedPath(t *testing.T) {
	key := NewOverrideKey("space1", "happening:hap1:single1")

	const want = "spaces/space1/ext/budgetus/overrides/happening:hap1:single1"
	if got := key.String(); got != want {
		t.Fatalf("NewOverrideKey().String() = %q, want %q", got, want)
	}
}

func TestOverrideAuditRecordsUseDurableSeparatePath(t *testing.T) {
	head := NewOverrideAuditHeadRecord("space1", "line1", nil)
	if got, want := head.Key().String(), "spaces/space1/ext/budgetus/overrideAudit/line1"; got != want {
		t.Fatalf("head path = %q, want %q", got, want)
	}
	if NewOverrideAuditHeadRecord("space1", "line1", &dbo4budgetus.BudgetOverrideAuditHeadDbo{}).Data() == nil {
		t.Fatal("head lost supplied data")
	}
	if got, want := NewOverrideRevisionRecord("space1", "line1", 2, nil).Key().String(), "spaces/space1/ext/budgetus/overrideAudit/line1/revisions/2"; got != want {
		t.Fatalf("revision path = %q, want %q", got, want)
	}
	if NewOverrideRevisionRecord("space1", "line1", 2, &dbo4budgetus.BudgetOverrideRevisionDbo{}).Data() == nil {
		t.Fatal("revision lost supplied data")
	}
}

func TestNewOverrideEntry_carriesTheIDAndAnEmptyRecord(t *testing.T) {
	entry := NewOverrideEntry("space1", "asset-renewal:car-1:insurance:2026-03-01")

	if entry.ID != "asset-renewal:car-1:insurance:2026-03-01" {
		t.Errorf("entry.ID = %q", entry.ID)
	}
	if entry.Data == nil {
		t.Fatal("entry.Data is nil; the record has nowhere to load into")
	}
	if entry.Data.TargetAmountMinor != 0 || entry.Data.Currency != "" {
		t.Errorf("a fresh entry already holds data: %+v", entry.Data)
	}
	if entry.Record == nil {
		t.Fatal("entry.Record is nil")
	}
}
