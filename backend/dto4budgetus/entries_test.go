package dto4budgetus

import (
	"strings"
	"testing"

	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

func validSaveEntryRequest() SaveEntryRequest {
	return SaveEntryRequest{SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: coretypes.SpaceID("space1")}, EntryID: "mortgage", OperationID: "op-1", Title: "Mortgage", Direction: "expense", State: "expected", AmountMinor: 12345, Currency: "EUR", Frequency: "monthly", StartDate: "2026-09-01"}
}

func TestSaveEntryRequestValidateFinancialBoundaries(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*SaveEntryRequest)
	}{
		{"actual monthly", func(v *SaveEntryRequest) { v.State = "actual" }},
		{"zero amount", func(v *SaveEntryRequest) { v.AmountMinor = 0 }},
		{"unsafe integer", func(v *SaveEntryRequest) { v.AmountMinor = MaxSafeInteger + 1 }},
		{"unsupported currency", func(v *SaveEntryRequest) { v.Currency = "JPY" }},
		{"invalid date", func(v *SaveEntryRequest) { v.StartDate = "2026-02-29" }},
		{"date before supported range", func(v *SaveEntryRequest) { v.StartDate = "1899-12-31" }},
		{"backwards range", func(v *SaveEntryRequest) { v.EndDate = "2026-08-31" }},
		{"contact allocation mismatch", func(v *SaveEntryRequest) {
			v.Allocations.Contacts = []SaveEntryAllocation{{ID: "a", AmountMinor: 12344}}
		}},
		{"duplicate asset allocation", func(v *SaveEntryRequest) {
			v.Allocations.Assets = []SaveEntryAllocation{{ID: "a", AmountMinor: 6000}, {ID: "a", AmountMinor: 6345}}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			v := validSaveEntryRequest()
			test.mutate(&v)
			if err := v.Validate(); err == nil {
				t.Fatal("Validate() accepted invalid request")
			}
		})
	}
}

func TestSaveEntryRequestValidateIndependentAllocationDimensions(t *testing.T) {
	v := validSaveEntryRequest()
	v.Allocations.Contacts = []SaveEntryAllocation{{ID: "adult", AmountMinor: 12345}}
	v.Allocations.Assets = []SaveEntryAllocation{{ID: "home", AmountMinor: 10000}, {ID: "personal", AmountMinor: 2345}}
	if err := v.Validate(); err != nil {
		t.Fatalf("Validate() = %v", err)
	}
}

func TestSaveEntryRequestValidationPaths(t *testing.T) {
	tests := map[string]func(*SaveEntryRequest){
		"space":             func(v *SaveEntryRequest) { v.SpaceID = "" },
		"entry slash":       func(v *SaveEntryRequest) { v.EntryID = "a/b" },
		"entry dot":         func(v *SaveEntryRequest) { v.EntryID = "." },
		"entry reserved":    func(v *SaveEntryRequest) { v.EntryID = "__x__" },
		"operation empty":   func(v *SaveEntryRequest) { v.OperationID = "" },
		"revision negative": func(v *SaveEntryRequest) { v.ExpectedRevision = -1 },
		"revision cap":      func(v *SaveEntryRequest) { v.ExpectedRevision = MaxEntryRevisions },
		"title padded":      func(v *SaveEntryRequest) { v.Title = " title" },
		"reason control":    func(v *SaveEntryRequest) { v.Reason = "bad\nreason" },
		"category long":     func(v *SaveEntryRequest) { v.Category = strings.Repeat("x", 101) },
		"direction":         func(v *SaveEntryRequest) { v.Direction = "transfer" },
		"state":             func(v *SaveEntryRequest) { v.State = "paid" },
		"currency":          func(v *SaveEntryRequest) { v.Currency = "CAD" },
		"frequency":         func(v *SaveEntryRequest) { v.Frequency = "weekly" },
		"end invalid":       func(v *SaveEntryRequest) { v.EndDate = "2026-02-29" },
		"date shape":        func(v *SaveEntryRequest) { v.StartDate = "2026-9-1" },
		"too many contacts": func(v *SaveEntryRequest) {
			v.Allocations.Contacts = make([]SaveEntryAllocation, 101)
		},
		"allocation id": func(v *SaveEntryRequest) {
			v.Allocations.Contacts = []SaveEntryAllocation{{ID: "a/b", AmountMinor: v.AmountMinor}}
		},
		"allocation negative": func(v *SaveEntryRequest) {
			v.Allocations.Contacts = []SaveEntryAllocation{{ID: "a", AmountMinor: -1}}
		},
		"allocation overflow": func(v *SaveEntryRequest) {
			v.AmountMinor = MaxSafeInteger
			v.Allocations.Contacts = []SaveEntryAllocation{{ID: "a", AmountMinor: MaxSafeInteger}, {ID: "b", AmountMinor: 1}}
		},
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			v := validSaveEntryRequest()
			mutate(&v)
			if err := v.Validate(); err == nil {
				t.Fatal("invalid request accepted")
			}
		})
	}
}

func TestSaveEntryRequestSnapshotCopiesAllocations(t *testing.T) {
	v := validSaveEntryRequest()
	v.EndDate, v.Category, v.Archived = "2026-12-31", "home", true
	v.Allocations.Contacts = []SaveEntryAllocation{{ID: "u1", AmountMinor: v.AmountMinor}}
	v.Allocations.Assets = []SaveEntryAllocation{{ID: "home", AmountMinor: v.AmountMinor}}
	snapshot := v.Snapshot()
	if snapshot.Title != v.Title || snapshot.EndDate != v.EndDate || !snapshot.Archived || snapshot.Category != "home" || snapshot.Allocations.Contacts[0].ID != "u1" || snapshot.Allocations.Assets[0].ID != "home" {
		t.Fatalf("snapshot = %+v", snapshot)
	}
	v.Allocations.Contacts[0].ID = "changed"
	if snapshot.Allocations.Contacts[0].ID != "u1" {
		t.Fatal("snapshot aliases request allocations")
	}
}
