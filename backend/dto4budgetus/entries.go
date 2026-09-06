package dto4budgetus

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
)

const MaxSafeInteger int64 = 9007199254740991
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
	if v.ExpectedRevision < 0 || v.ExpectedRevision >= MaxEntryRevisions || v.ExpectedRevision == math.MaxInt64 {
		return errors.New("expectedRevision is out of range")
	}
	if err := validateText("title", v.Title, 200, true); err != nil {
		return err
	}
	if err := validateText("reason", v.Reason, 500, false); err != nil {
		return err
	}
	if err := validateText("category", v.Category, 100, false); err != nil {
		return err
	}
	if v.Direction != "income" && v.Direction != "expense" {
		return errors.New("direction must be income or expense")
	}
	if v.State != "planned" && v.State != "expected" && v.State != "actual" {
		return errors.New("state must be planned, expected, or actual")
	}
	if v.AmountMinor <= 0 || v.AmountMinor > MaxSafeInteger {
		return errors.New("amountMinor must be a positive JavaScript-safe integer")
	}
	if v.Currency != "EUR" && v.Currency != "GBP" && v.Currency != "USD" {
		return errors.New("currency must be EUR, GBP, or USD")
	}
	if v.Frequency != "once" && v.Frequency != "monthly" {
		return errors.New("frequency must be once or monthly")
	}
	if v.State == "actual" && v.Frequency != "once" {
		return errors.New("an actual entry must have frequency once")
	}
	start, err := parseDate("startDate", v.StartDate)
	if err != nil {
		return err
	}
	if v.EndDate != "" {
		end, e := parseDate("endDate", v.EndDate)
		if e != nil {
			return e
		}
		if end.Before(start) {
			return errors.New("endDate must not precede startDate")
		}
	}
	if err = validateAllocations("contacts", v.Allocations.Contacts, v.AmountMinor); err != nil {
		return err
	}
	return validateAllocations("assets", v.Allocations.Assets, v.AmountMinor)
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
func parseDate(name, value string) (time.Time, error) {
	if len(value) != 10 {
		return time.Time{}, fmt.Errorf("%s must be YYYY-MM-DD", name)
	}
	d, err := time.Parse("2006-01-02", value)
	if err != nil || d.Year() < 1900 || d.Year() > 9999 || d.Format("2006-01-02") != value {
		return time.Time{}, fmt.Errorf("%s must be a real date from 1900 through 9999", name)
	}
	return d, nil
}
func validateAllocations(name string, values []SaveEntryAllocation, total int64) error {
	if len(values) > 100 {
		return fmt.Errorf("%s allocations exceed 100", name)
	}
	if len(values) == 0 {
		return nil
	}
	seen := map[string]bool{}
	var sum int64
	for _, a := range values {
		if err := validateID(name+" allocation id", a.ID); err != nil {
			return err
		}
		if seen[a.ID] {
			return fmt.Errorf("%s allocations contain duplicate id %q", name, a.ID)
		}
		seen[a.ID] = true
		if a.AmountMinor <= 0 || a.AmountMinor > MaxSafeInteger || sum > MaxSafeInteger-a.AmountMinor {
			return fmt.Errorf("%s allocation amount is invalid", name)
		}
		sum += a.AmountMinor
	}
	if sum != total {
		return fmt.Errorf("%s allocations must total amountMinor", name)
	}
	return nil
}
