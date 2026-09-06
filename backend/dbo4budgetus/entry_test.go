package dbo4budgetus

import (
	"testing"
	"time"
)

func TestEntryDboValidateAuditMetadata(t *testing.T) {
	if err := (*EntryDbo)(nil).Validate(); err == nil {
		t.Fatal("nil entry accepted")
	}
	valid := EntryDbo{EntrySnapshot: validEntrySnapshot(), Revision: 1, CreatedBy: "u1", UpdatedBy: "u1", CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*EntryDbo){
		"revision":   func(v *EntryDbo) { v.Revision = 0 },
		"created by": func(v *EntryDbo) { v.CreatedBy = "" },
		"updated by": func(v *EntryDbo) { v.UpdatedBy = "" },
		"created at": func(v *EntryDbo) { v.CreatedAt = time.Time{} },
		"updated at": func(v *EntryDbo) { v.UpdatedAt = time.Time{} },
	} {
		t.Run(name, func(t *testing.T) {
			value := valid
			mutate(&value)
			if err := value.Validate(); err == nil {
				t.Fatal("invalid audit metadata accepted")
			}
		})
	}
}

func validEntrySnapshot() EntrySnapshot {
	return EntrySnapshot{Title: "Mortgage", Direction: "expense", State: "expected", AmountMinor: 120000, Currency: "EUR", Frequency: "monthly", StartDate: "2026-09-01"}
}

func TestEntrySnapshotValidatePersistenceInvariants(t *testing.T) {
	if err := validEntrySnapshot().Validate(); err != nil {
		t.Fatal(err)
	}
	mutations := map[string]func(*EntrySnapshot){
		"title":                func(v *EntrySnapshot) { v.Title = "" },
		"category":             func(v *EntrySnapshot) { v.Category = " bad" },
		"category control":     func(v *EntrySnapshot) { v.Category = "bad\nx" },
		"direction":            func(v *EntrySnapshot) { v.Direction = "transfer" },
		"state":                func(v *EntrySnapshot) { v.State = "paid" },
		"amount":               func(v *EntrySnapshot) { v.AmountMinor = 0 },
		"currency":             func(v *EntrySnapshot) { v.Currency = "CAD" },
		"frequency":            func(v *EntrySnapshot) { v.Frequency = "weekly" },
		"actual monthly":       func(v *EntrySnapshot) { v.State = "actual" },
		"start shape":          func(v *EntrySnapshot) { v.StartDate = "2026-9-1" },
		"start invalid":        func(v *EntrySnapshot) { v.StartDate = "2026-02-29" },
		"end invalid":          func(v *EntrySnapshot) { v.EndDate = "2026-02-29" },
		"range":                func(v *EntrySnapshot) { v.EndDate = "2026-08-01" },
		"too many allocations": func(v *EntrySnapshot) { v.Allocations.Contacts = make([]Allocation, 101) },
		"allocation id":        func(v *EntrySnapshot) { v.Allocations.Contacts = []Allocation{{ID: "a/b", AmountMinor: v.AmountMinor}} },
		"allocation empty id":  func(v *EntrySnapshot) { v.Allocations.Contacts = []Allocation{{ID: "", AmountMinor: v.AmountMinor}} },
		"allocation dot":       func(v *EntrySnapshot) { v.Allocations.Contacts = []Allocation{{ID: ".", AmountMinor: v.AmountMinor}} },
		"allocation duplicate": func(v *EntrySnapshot) {
			v.Allocations.Contacts = []Allocation{{ID: "a", AmountMinor: 60000}, {ID: "a", AmountMinor: 60000}}
		},
		"allocation amount": func(v *EntrySnapshot) { v.Allocations.Contacts = []Allocation{{ID: "a", AmountMinor: -1}} },
		"allocation overflow": func(v *EntrySnapshot) {
			v.AmountMinor = MaxSafeMoneyMinor
			v.Allocations.Contacts = []Allocation{{ID: "a", AmountMinor: MaxSafeMoneyMinor}, {ID: "b", AmountMinor: 1}}
		},
		"allocation total": func(v *EntrySnapshot) { v.Allocations.Assets = []Allocation{{ID: "a", AmountMinor: 1}} },
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			v := validEntrySnapshot()
			mutate(&v)
			if err := v.Validate(); err == nil {
				t.Fatal("invalid snapshot accepted")
			}
		})
	}
	validAllocated := validEntrySnapshot()
	validAllocated.Allocations.Contacts = []Allocation{{ID: "u1", AmountMinor: validAllocated.AmountMinor}}
	if err := validAllocated.Validate(); err != nil {
		t.Fatalf("valid allocation: %v", err)
	}
}

func TestEntryRevisionValidate(t *testing.T) {
	valid := EntryRevisionDbo{Revision: 1, After: validEntrySnapshot(), Actor: "u1", At: time.Now(), OperationID: "op1"}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	before := validEntrySnapshot()
	valid.Before = &before
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (*EntryRevisionDbo)(nil).Validate(); err == nil {
		t.Fatal("nil revision accepted")
	}
	invalidBefore := before
	invalidBefore.AmountMinor = 0
	valid.Before = &invalidBefore
	if err := valid.Validate(); err == nil {
		t.Fatal("invalid before accepted")
	}
	valid.Before = nil
	valid.After.AmountMinor = 0
	if err := valid.Validate(); err == nil {
		t.Fatal("invalid after accepted")
	}
}
