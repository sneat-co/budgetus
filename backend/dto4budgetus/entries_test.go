package dto4budgetus

import (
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
