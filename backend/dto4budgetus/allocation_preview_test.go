package dto4budgetus

import (
	"fmt"
	"testing"

	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
)

func validAllocationPreviewRequest() PreviewEntryAllocationsRequest {
	return PreviewEntryAllocationsRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: "space1"}, EntryID: "entry1", AmountMinor: 121, Currency: "EUR",
		ContactIDs: []string{"a", "b"},
	}
}

func TestPreviewEntryAllocationsRequestValidatesIntent(t *testing.T) {
	v := validAllocationPreviewRequest()
	if err := v.Validate(); err != nil {
		t.Fatalf("valid request without intent: %v", err)
	}
	v.Intent = &EntryAllocationIntent{PreviousAmountMinor: 100, Contacts: []SaveEntryAllocation{{ID: "a", AmountMinor: 70}, {ID: "b", AmountMinor: 30}}}
	if err := v.Validate(); err != nil {
		t.Fatal(err)
	}
	v.Intent.Contacts[1].AmountMinor = 29
	if err := v.Validate(); err == nil {
		t.Fatal("expected non-conserved intent to fail")
	}
}

func TestPreviewEntryAllocationsRequestValidatesCurrencyAndIDs(t *testing.T) {
	for name, change := range map[string]func(*PreviewEntryAllocationsRequest){
		"space":      func(v *PreviewEntryAllocationsRequest) { v.SpaceID = "" },
		"entry":      func(v *PreviewEntryAllocationsRequest) { v.EntryID = "" },
		"revision":   func(v *PreviewEntryAllocationsRequest) { v.ExpectedRevision = -1 },
		"amount":     func(v *PreviewEntryAllocationsRequest) { v.AmountMinor = 0 },
		"currency":   func(v *PreviewEntryAllocationsRequest) { v.Currency = "" },
		"duplicate":  func(v *PreviewEntryAllocationsRequest) { v.ContactIDs = []string{"a", "a"} },
		"invalid id": func(v *PreviewEntryAllocationsRequest) { v.AssetIDs = []string{""} },
		"too many ids": func(v *PreviewEntryAllocationsRequest) {
			v.AssetIDs = make([]string, dbo4budgetus.MaxEntryAllocations+1)
			for i := range v.AssetIDs {
				v.AssetIDs[i] = fmt.Sprintf("asset-%d", i)
			}
		},
		"invalid previous amount": func(v *PreviewEntryAllocationsRequest) {
			v.Intent = &EntryAllocationIntent{PreviousAmountMinor: 0}
		},
		"foreign intent id": func(v *PreviewEntryAllocationsRequest) {
			v.Intent = &EntryAllocationIntent{PreviousAmountMinor: 1, Contacts: []SaveEntryAllocation{{ID: "z", AmountMinor: 1}}}
		},
		"duplicate intent id": func(v *PreviewEntryAllocationsRequest) {
			v.Intent = &EntryAllocationIntent{PreviousAmountMinor: 2, Contacts: []SaveEntryAllocation{{ID: "a", AmountMinor: 1}, {ID: "a", AmountMinor: 1}}}
		},
		"invalid intent amount": func(v *PreviewEntryAllocationsRequest) {
			v.Intent = &EntryAllocationIntent{PreviousAmountMinor: 2, Contacts: []SaveEntryAllocation{{ID: "a", AmountMinor: 2}, {ID: "b", AmountMinor: 0}}}
		},
		"asset intent mismatch": func(v *PreviewEntryAllocationsRequest) {
			v.AssetIDs = []string{"asset"}
			v.Intent = &EntryAllocationIntent{PreviousAmountMinor: 1, Assets: []SaveEntryAllocation{{ID: "other", AmountMinor: 1}}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			v := validAllocationPreviewRequest()
			change(&v)
			if err := v.Validate(); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestPreviewEntryAllocationsRequestBoundsIntentBeforeSumming(t *testing.T) {
	v := validAllocationPreviewRequest()
	v.ContactIDs = make([]string, 100)
	for i := range v.ContactIDs {
		v.ContactIDs[i] = fmt.Sprintf("contact-%03d", i)
	}
	v.Intent = &EntryAllocationIntent{PreviousAmountMinor: 100, Contacts: make([]SaveEntryAllocation, 101)}
	if err := v.Validate(); err == nil {
		t.Fatal("expected oversized intent to fail")
	}
}
