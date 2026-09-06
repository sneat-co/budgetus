package dto4budgetus

import (
	"errors"
	"fmt"
	"sort"

	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
)

type EntryAllocationIntent struct {
	PreviousAmountMinor int64                 `json:"previousAmountMinor"`
	Contacts            []SaveEntryAllocation `json:"contacts,omitempty"`
	Assets              []SaveEntryAllocation `json:"assets,omitempty"`
}

type PreviewEntryAllocationsRequest struct {
	dto4spaceus.SpaceRequest
	EntryID          string                 `json:"entryID"`
	ExpectedRevision int64                  `json:"expectedRevision"`
	AmountMinor      int64                  `json:"amountMinor"`
	Currency         string                 `json:"currency"`
	ContactIDs       []string               `json:"contactIDs,omitempty"`
	AssetIDs         []string               `json:"assetIDs,omitempty"`
	Intent           *EntryAllocationIntent `json:"intent,omitempty"`
}

type EntryAllocationStrategies struct {
	Contacts string `json:"contacts"`
	Assets   string `json:"assets"`
}

type PreviewEntryAllocationsResponse struct {
	EntryID         string                    `json:"entryID"`
	BasedOnRevision int64                     `json:"basedOnRevision"`
	AmountMinor     int64                     `json:"amountMinor"`
	Currency        string                    `json:"currency"`
	Allocations     SaveEntryAllocations      `json:"allocations"`
	Strategies      EntryAllocationStrategies `json:"strategies"`
}

// Empty allocation dimensions are omitted on the wire, matching SaveEntry's
// optional allocation object. Consumers must interpret absence as no selected
// allocations, not as an unavailable preview.

func (v PreviewEntryAllocationsRequest) Validate() error {
	if err := v.SpaceRequest.Validate(); err != nil {
		return err
	}
	if err := validateID("entryID", v.EntryID); err != nil {
		return err
	}
	if v.ExpectedRevision < 0 || v.ExpectedRevision >= MaxEntryRevisions {
		return errors.New("expectedRevision is out of range")
	}
	if v.AmountMinor <= 0 || v.AmountMinor > dbo4budgetus.MaxSafeMoneyMinor {
		return errors.New("amountMinor must be a positive JavaScript-safe integer")
	}
	if v.Currency != "EUR" && v.Currency != "GBP" && v.Currency != "USD" {
		return errors.New("currency must be EUR, GBP, or USD")
	}
	if err := validatePreviewIDs("contactIDs", v.ContactIDs); err != nil {
		return err
	}
	if err := validatePreviewIDs("assetIDs", v.AssetIDs); err != nil {
		return err
	}
	if v.Intent == nil {
		return nil
	}
	if v.Intent.PreviousAmountMinor <= 0 || v.Intent.PreviousAmountMinor > dbo4budgetus.MaxSafeMoneyMinor {
		return errors.New("intent.previousAmountMinor must be a positive JavaScript-safe integer")
	}
	if err := validatePreviewIntent("contacts", v.ContactIDs, v.Intent.Contacts, v.Intent.PreviousAmountMinor); err != nil {
		return err
	}
	return validatePreviewIntent("assets", v.AssetIDs, v.Intent.Assets, v.Intent.PreviousAmountMinor)
}

func validatePreviewIDs(name string, values []string) error {
	if len(values) > dbo4budgetus.MaxEntryAllocations {
		return fmt.Errorf("%s exceed %d", name, dbo4budgetus.MaxEntryAllocations)
	}
	seen := make(map[string]bool, len(values))
	for _, id := range values {
		if err := validateID(name, id); err != nil {
			return err
		}
		if seen[id] {
			return fmt.Errorf("%s contain duplicate id %q", name, id)
		}
		seen[id] = true
	}
	return nil
}

func validatePreviewIntent(name string, selected []string, values []SaveEntryAllocation, total int64) error {
	if len(values) == 0 {
		return nil
	}
	if len(values) > dbo4budgetus.MaxEntryAllocations || len(values) != len(selected) {
		return fmt.Errorf("intent.%s must describe exactly the selected IDs", name)
	}
	selectedCopy := append([]string(nil), selected...)
	sort.Strings(selectedCopy)
	ids := make([]string, len(values))
	sum := int64(0)
	for i, allocation := range values {
		if allocation.AmountMinor <= 0 || allocation.AmountMinor > dbo4budgetus.MaxSafeMoneyMinor-sum {
			return fmt.Errorf("intent.%s amount is invalid", name)
		}
		ids[i] = allocation.ID
		sum += allocation.AmountMinor
	}
	sort.Strings(ids)
	for i := range ids {
		if ids[i] != selectedCopy[i] || i > 0 && ids[i] == ids[i-1] {
			return fmt.Errorf("intent.%s must describe exactly the selected IDs", name)
		}
	}
	if sum != total {
		return fmt.Errorf("intent.%s must total previousAmountMinor", name)
	}
	return nil
}
