package dal4budgetus

import (
	"testing"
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
