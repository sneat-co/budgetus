package dbo4budgetus

import (
	"errors"
	"time"
)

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
	return nil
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

type EntryOperationDbo struct {
	Fingerprint string    `json:"fingerprint" firestore:"fingerprint"`
	EntryID     string    `json:"entryID" firestore:"entryID"`
	Revision    int64     `json:"revision" firestore:"revision"`
	UpdatedAt   time.Time `json:"updatedAt" firestore:"updatedAt"`
}
