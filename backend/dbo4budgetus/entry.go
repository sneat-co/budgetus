package dbo4budgetus

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const MaxSafeMoneyMinor int64 = 9007199254740991
const MaxEntryAllocations = 100

type Allocation struct {
	ID          string `json:"id" firestore:"id"`
	AmountMinor int64  `json:"amountMinor" firestore:"amountMinor"`
}

type Allocations struct {
	Contacts []Allocation `json:"contacts,omitempty" firestore:"contacts,omitempty"`
	Assets   []Allocation `json:"assets,omitempty" firestore:"assets,omitempty"`
}

// EntrySnapshot is the effective, user-authored financial fact. It deliberately
// does not model bank transactions, debts, or derived projections.
type EntrySnapshot struct {
	Title       string      `json:"title" firestore:"title"`
	Direction   string      `json:"direction" firestore:"direction"`
	State       string      `json:"state" firestore:"state"`
	AmountMinor int64       `json:"amountMinor" firestore:"amountMinor"`
	Currency    string      `json:"currency" firestore:"currency"`
	Frequency   string      `json:"frequency" firestore:"frequency"`
	StartDate   string      `json:"startDate" firestore:"startDate"`
	EndDate     string      `json:"endDate,omitempty" firestore:"endDate,omitempty"`
	Archived    bool        `json:"archived,omitempty" firestore:"archived,omitempty"`
	Allocations Allocations `json:"allocations,omitempty" firestore:"allocations,omitempty"`
	Category    string      `json:"category,omitempty" firestore:"category,omitempty"`
}

// Validate enforces persisted financial invariants independently of the HTTP
// DTO, so migrations and future DALgo writers cannot bypass them.
func (v EntrySnapshot) Validate() error {
	if err := validateEntryText("title", v.Title, 200, true); err != nil {
		return err
	}
	if err := validateEntryText("category", v.Category, 100, false); err != nil {
		return err
	}
	if v.Direction != "income" && v.Direction != "expense" {
		return errors.New("direction must be income or expense")
	}
	if v.State != "planned" && v.State != "expected" && v.State != "actual" {
		return errors.New("state must be planned, expected, or actual")
	}
	if v.AmountMinor <= 0 || v.AmountMinor > MaxSafeMoneyMinor {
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
	start, err := validateEntryDate("startDate", v.StartDate)
	if err != nil {
		return err
	}
	if v.EndDate != "" {
		end, err := validateEntryDate("endDate", v.EndDate)
		if err != nil {
			return err
		}
		if end.Before(start) {
			return errors.New("endDate must not precede startDate")
		}
	}
	if err := validateEntryAllocations("contacts", v.Allocations.Contacts, v.AmountMinor); err != nil {
		return err
	}
	return validateEntryAllocations("assets", v.Allocations.Assets, v.AmountMinor)
}

func validateEntryText(name, value string, max int, required bool) error {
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

func validateEntryID(name, value string) error {
	if err := validateEntryText(name, value, 200, true); err != nil {
		return err
	}
	if strings.Contains(value, "/") || value == "." || value == ".." || (strings.HasPrefix(value, "__") && strings.HasSuffix(value, "__")) {
		return fmt.Errorf("%s is not storage-safe", name)
	}
	return nil
}

func validateEntryDate(name, value string) (time.Time, error) {
	if len(value) != 10 {
		return time.Time{}, fmt.Errorf("%s must be YYYY-MM-DD", name)
	}
	d, err := time.Parse("2006-01-02", value)
	if err != nil || d.Year() < 1900 || d.Year() > 9999 || d.Format("2006-01-02") != value {
		return time.Time{}, fmt.Errorf("%s must be a real date from 1900 through 9999", name)
	}
	return d, nil
}

func validateEntryAllocations(name string, values []Allocation, total int64) error {
	if len(values) > MaxEntryAllocations {
		return fmt.Errorf("%s allocations exceed %d", name, MaxEntryAllocations)
	}
	if len(values) == 0 {
		return nil
	}
	seen, sum := map[string]bool{}, int64(0)
	for _, a := range values {
		if err := validateEntryID(name+" allocation id", a.ID); err != nil {
			return err
		}
		if seen[a.ID] {
			return fmt.Errorf("%s allocations contain duplicate id %q", name, a.ID)
		}
		seen[a.ID] = true
		if a.AmountMinor <= 0 || a.AmountMinor > MaxSafeMoneyMinor || sum > MaxSafeMoneyMinor-a.AmountMinor {
			return fmt.Errorf("%s allocation amount is invalid", name)
		}
		sum += a.AmountMinor
	}
	if sum != total {
		return fmt.Errorf("%s allocations must total amountMinor", name)
	}
	return nil
}

type EntryDbo struct {
	EntrySnapshot
	Revision  int64     `json:"revision" firestore:"revision"`
	CreatedBy string    `json:"createdBy" firestore:"createdBy"`
	CreatedAt time.Time `json:"createdAt" firestore:"createdAt"`
	UpdatedBy string    `json:"updatedBy" firestore:"updatedBy"`
	UpdatedAt time.Time `json:"updatedAt" firestore:"updatedAt"`
}

func (v *EntryDbo) Validate() error {
	if v == nil || v.Revision <= 0 || v.CreatedBy == "" || v.UpdatedBy == "" || v.CreatedAt.IsZero() || v.UpdatedAt.IsZero() {
		return errors.New("budget entry audit metadata is incomplete")
	}
	return v.EntrySnapshot.Validate()
}

type EntryRevisionDbo struct {
	Revision    int64          `json:"revision" firestore:"revision"`
	Before      *EntrySnapshot `json:"before,omitempty" firestore:"before,omitempty"`
	After       EntrySnapshot  `json:"after" firestore:"after"`
	Actor       string         `json:"actor" firestore:"actor"`
	At          time.Time      `json:"at" firestore:"at"`
	Reason      string         `json:"reason,omitempty" firestore:"reason,omitempty"`
	OperationID string         `json:"operationID" firestore:"operationID"`
}

func (v *EntryRevisionDbo) Validate() error {
	if v == nil || v.Revision <= 0 || v.Actor == "" || v.At.IsZero() || v.OperationID == "" {
		return errors.New("budget entry revision metadata is incomplete")
	}
	if v.Before != nil {
		if err := v.Before.Validate(); err != nil {
			return err
		}
	}
	return v.After.Validate()
}

type EntryOperationDbo struct {
	CommandVersion int       `json:"commandVersion" firestore:"commandVersion"`
	Fingerprint    string    `json:"fingerprint" firestore:"fingerprint"`
	EntryID        string    `json:"entryID" firestore:"entryID"`
	Revision       int64     `json:"revision" firestore:"revision"`
	UpdatedAt      time.Time `json:"updatedAt" firestore:"updatedAt"`
}
