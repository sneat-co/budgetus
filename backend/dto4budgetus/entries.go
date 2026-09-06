package dto4budgetus

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
)

const MaxSafeInteger int64 = dbo4budgetus.MaxSafeMoneyMinor
const MaxEntryRevisions int64 = 10000

type SaveEntryAllocation struct {
	ID          string `json:"id"`
	AmountMinor int64  `json:"amountMinor"`
}
type SaveEntryAllocations struct {
	Contacts []SaveEntryAllocation `json:"contacts,omitempty"`
	Assets   []SaveEntryAllocation `json:"assets,omitempty"`
}

type SaveEntryRequest struct {
	dto4spaceus.SpaceRequest
	EntryID          string               `json:"entryID"`
	OperationID      string               `json:"operationID"`
	ExpectedRevision int64                `json:"expectedRevision"`
	Reason           string               `json:"reason,omitempty"`
	Title            string               `json:"title"`
	Direction        string               `json:"direction"`
	State            string               `json:"state"`
	AmountMinor      int64                `json:"amountMinor"`
	Currency         string               `json:"currency"`
	Frequency        string               `json:"frequency"`
	StartDate        string               `json:"startDate"`
	EndDate          string               `json:"endDate,omitempty"`
	Archived         bool                 `json:"archived,omitempty"`
	Allocations      SaveEntryAllocations `json:"allocations,omitempty"`
	Category         string               `json:"category,omitempty"`
}

type SaveEntryResponse struct {
	EntryID   string    `json:"entryID"`
	Revision  int64     `json:"revision"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (v SaveEntryRequest) Validate() error {
	if err := v.SpaceRequest.Validate(); err != nil {
		return err
	}
	for name, value := range map[string]string{"entryID": v.EntryID, "operationID": v.OperationID} {
		if err := validateID(name, value); err != nil {
			return err
		}
	}
	if v.ExpectedRevision < 0 || v.ExpectedRevision >= MaxEntryRevisions {
		return errors.New("expectedRevision is out of range")
	}
	if err := validateText("reason", v.Reason, 500, false); err != nil {
		return err
	}
	return v.Snapshot().Validate()
}

func (v SaveEntryRequest) Snapshot() dbo4budgetus.EntrySnapshot {
	convert := func(values []SaveEntryAllocation) []dbo4budgetus.Allocation {
		out := make([]dbo4budgetus.Allocation, len(values))
		for i, a := range values {
			out[i] = dbo4budgetus.Allocation{ID: a.ID, AmountMinor: a.AmountMinor}
		}
		return out
	}
	return dbo4budgetus.EntrySnapshot{Title: v.Title, Direction: v.Direction, State: v.State, AmountMinor: v.AmountMinor, Currency: v.Currency, Frequency: v.Frequency, StartDate: v.StartDate, EndDate: v.EndDate, Archived: v.Archived, Allocations: dbo4budgetus.Allocations{Contacts: convert(v.Allocations.Contacts), Assets: convert(v.Allocations.Assets)}, Category: v.Category}
}

func validateID(name, value string) error {
	if err := validateText(name, value, 200, true); err != nil {
		return err
	}
	if strings.Contains(value, "/") || value == "." || value == ".." || (strings.HasPrefix(value, "__") && strings.HasSuffix(value, "__")) {
		return fmt.Errorf("%s is not storage-safe", name)
	}
	return nil
}
func validateText(name, value string, max int, required bool) error {
	if !utf8.ValidString(value) || len(value) > max || strings.TrimSpace(value) != value || (required && value == "") {
		return fmt.Errorf("%s is empty, padded, invalid, or too long", name)
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("%s contains a control character", name)
		}
	}
	return nil
}
