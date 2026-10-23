package projection4budgetus

import (
	"strings"
	"testing"

	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
)

func manualEntry(overrides ...func(*dbo4budgetus.EntrySnapshot)) dbo4budgetus.EntrySnapshot {
	entry := dbo4budgetus.EntrySnapshot{
		Title: "Salary", Direction: "income", State: "expected",
		AmountMinor: 300000, Currency: "EUR", Frequency: "monthly", StartDate: "2026-01-31",
	}
	for _, override := range overrides {
		override(&entry)
	}
	return entry
}

func TestProjectManualEntriesClampsMonthlyAnchorAndHonorsInclusiveEnd(t *testing.T) {
	entries := []dbo4budgetus.EntrySnapshot{
		manualEntry(),
		manualEntry(func(v *dbo4budgetus.EntrySnapshot) {
			v.Title, v.Direction, v.AmountMinor, v.EndDate = "Mortgage", "expense", 120000, "2026-03-18"
		}),
	}
	got, err := ProjectManualEntries(entries, ManualEntryWindow{FromMonth: "2026-01", Months: 3})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("currencies = %d, want 1", len(got))
	}
	if got[0].Expected.IncomeMinor != 900000 || got[0].Expected.ExpenseMinor != 240000 || got[0].Expected.LikelyPositionMinor != 660000 {
		t.Fatalf("unexpected expected totals: %+v", got[0].Expected)
	}
	if len(got[0].Months) != 3 || got[0].Months[0].MonthISO != "2026-01" || got[0].Months[0].Expected.ExpenseMinor != 120000 || got[0].Months[1].Expected.ExpenseMinor != 120000 || got[0].Months[2].Expected.ExpenseMinor != 0 {
		t.Fatalf("monthly totals did not honor the clipped inclusive end: %+v", got[0].Months)
	}
}

func TestProjectManualEntriesHandlesLeapDayAndOnceDateInclusion(t *testing.T) {
	leap := manualEntry(func(v *dbo4budgetus.EntrySnapshot) {
		v.StartDate = "2028-01-31"
	})
	once := manualEntry(func(v *dbo4budgetus.EntrySnapshot) {
		v.Title, v.Direction, v.State, v.Frequency, v.StartDate, v.AmountMinor = "Paid", "expense", "actual", "once", "2028-02-29", 13700
	})
	got, err := ProjectManualEntries([]dbo4budgetus.EntrySnapshot{leap, once}, ManualEntryWindow{FromMonth: "2028-02", Months: 1})
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Expected.IncomeMinor != 300000 || got[0].Actual.ExpenseMinor != 13700 {
		t.Fatalf("unexpected leap-month totals: %+v", got[0])
	}
	if len(got[0].Months) != 1 || got[0].Months[0].MonthISO != "2028-02" || got[0].Months[0].Expected.IncomeMinor != 300000 || got[0].Months[0].Actual.ExpenseMinor != 13700 {
		t.Fatalf("leap-month detail is wrong: %+v", got[0].Months)
	}

	outside, err := ProjectManualEntries([]dbo4budgetus.EntrySnapshot{once}, ManualEntryWindow{FromMonth: "2028-03", Months: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(outside) != 0 {
		t.Fatalf("once entry outside window was projected: %+v", outside)
	}
}

func TestProjectManualEntriesSeparatesStateAndCurrencyAndSkipsArchived(t *testing.T) {
	entries := []dbo4budgetus.EntrySnapshot{
		manualEntry(),
		manualEntry(func(v *dbo4budgetus.EntrySnapshot) {
			v.Title, v.Direction, v.State, v.Frequency, v.StartDate, v.AmountMinor = "Trip", "expense", "planned", "once", "2026-02-01", 50000
		}),
		manualEntry(func(v *dbo4budgetus.EntrySnapshot) {
			v.Title, v.Direction, v.State, v.Frequency, v.StartDate, v.AmountMinor = "Paid", "expense", "actual", "once", "2026-01-03", 13700
		}),
		manualEntry(func(v *dbo4budgetus.EntrySnapshot) {
			v.Title, v.Currency, v.AmountMinor = "GBP salary", "GBP", 100000
		}),
		manualEntry(func(v *dbo4budgetus.EntrySnapshot) {
			v.Title, v.Archived, v.AmountMinor = "Old expense", true, 0
		}),
	}
	got, err := ProjectManualEntries(entries, ManualEntryWindow{FromMonth: "2026-01", Months: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Currency != "EUR" || got[1].Currency != "GBP" {
		t.Fatalf("currencies are not deterministically separated: %+v", got)
	}
	if got[0].Expected.IncomeMinor != 600000 || got[0].Planned.ExpenseMinor != 50000 || got[0].Actual.ExpenseMinor != 13700 {
		t.Fatalf("evidence states were combined: %+v", got[0])
	}
	if len(got[0].Months) != 2 || got[0].Months[0].MonthISO != "2026-01" || got[0].Months[0].Expected.IncomeMinor != 300000 || got[0].Months[0].Actual.ExpenseMinor != 13700 || got[0].Months[1].MonthISO != "2026-02" || got[0].Months[1].Expected.IncomeMinor != 300000 || got[0].Months[1].Planned.ExpenseMinor != 50000 {
		t.Fatalf("mixed once/monthly state detail is wrong: %+v", got[0].Months)
	}
}

func TestProjectManualEntriesProjectsExactContactAndAssetAllocations(t *testing.T) {
	entry := manualEntry(func(v *dbo4budgetus.EntrySnapshot) {
		v.Title, v.Direction, v.AmountMinor = "Household cost", "expense", 10000
		v.Allocations.Contacts = []dbo4budgetus.Allocation{{ID: "bob", AmountMinor: 4000}, {ID: "alice", AmountMinor: 6000}}
		v.Allocations.Assets = []dbo4budgetus.Allocation{{ID: "personal", AmountMinor: 3000}, {ID: "house", AmountMinor: 7000}}
	})
	got, err := ProjectManualEntries([]dbo4budgetus.EntrySnapshot{entry}, ManualEntryWindow{FromMonth: "2026-01", Months: 2})
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Contacts[0].ID != "alice" || got[0].Contacts[0].Expected.ExpenseMinor != 12000 || got[0].Contacts[1].ID != "bob" || got[0].Contacts[1].Expected.ExpenseMinor != 8000 {
		t.Fatalf("contact attribution is wrong or unsorted: %+v", got[0].Contacts)
	}
	if got[0].Assets[0].ID != "house" || got[0].Assets[0].Expected.ExpenseMinor != 14000 || got[0].Assets[1].ID != "personal" || got[0].Assets[1].Expected.ExpenseMinor != 6000 {
		t.Fatalf("asset attribution is wrong or unsorted: %+v", got[0].Assets)
	}
	if len(got[0].Contacts[0].Months) != 2 || got[0].Contacts[0].Months[0].MonthISO != "2026-01" || got[0].Contacts[0].Months[0].Expected.ExpenseMinor != 6000 || got[0].Contacts[0].Months[1].Expected.ExpenseMinor != 6000 {
		t.Fatalf("contact monthly attribution is wrong: %+v", got[0].Contacts[0].Months)
	}
	if len(got[0].Assets[0].Months) != 2 || got[0].Assets[0].Months[0].Expected.ExpenseMinor != 7000 || got[0].Assets[0].Months[1].Expected.ExpenseMinor != 7000 {
		t.Fatalf("asset monthly attribution is wrong: %+v", got[0].Assets[0].Months)
	}
}

func TestProjectManualEntriesRejectsInvalidWindowsEntriesAndOverflow(t *testing.T) {
	tests := []struct {
		name    string
		entries []dbo4budgetus.EntrySnapshot
		window  ManualEntryWindow
		want    string
	}{
		{name: "month", entries: []dbo4budgetus.EntrySnapshot{manualEntry()}, window: ManualEntryWindow{FromMonth: "2026-13", Months: 1}, want: "real month"},
		{name: "zero months", entries: []dbo4budgetus.EntrySnapshot{manualEntry()}, window: ManualEntryWindow{FromMonth: "2026-01", Months: 0}, want: "months"},
		{name: "unbounded", entries: []dbo4budgetus.EntrySnapshot{manualEntry()}, window: ManualEntryWindow{FromMonth: "2026-01", Months: 121}, want: "months"},
		{name: "recurring actual", entries: []dbo4budgetus.EntrySnapshot{manualEntry(func(v *dbo4budgetus.EntrySnapshot) { v.State = "actual" })}, window: ManualEntryWindow{FromMonth: "2026-01", Months: 1}, want: "actual entry"},
		{name: "invalid allocation", entries: []dbo4budgetus.EntrySnapshot{manualEntry(func(v *dbo4budgetus.EntrySnapshot) {
			v.Allocations.Contacts = []dbo4budgetus.Allocation{{ID: "a", AmountMinor: 1}}
		})}, window: ManualEntryWindow{FromMonth: "2026-01", Months: 1}, want: "allocations must total"},
		{name: "product overflow", entries: []dbo4budgetus.EntrySnapshot{manualEntry(func(v *dbo4budgetus.EntrySnapshot) { v.AmountMinor = dbo4budgetus.MaxSafeMoneyMinor })}, window: ManualEntryWindow{FromMonth: "2026-01", Months: 2}, want: "safe minor-unit range"},
		{name: "aggregate overflow", entries: []dbo4budgetus.EntrySnapshot{manualEntry(func(v *dbo4budgetus.EntrySnapshot) { v.AmountMinor = dbo4budgetus.MaxSafeMoneyMinor }), manualEntry(func(v *dbo4budgetus.EntrySnapshot) { v.AmountMinor = 1 })}, window: ManualEntryWindow{FromMonth: "2026-01", Months: 1}, want: "safe minor-unit range"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := ProjectManualEntries(test.entries, test.window)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want containing %q", err, test.want)
			}
		})
	}
}

func TestProjectManualEntriesRejectsWindowPastSupportedCalendarWithNoEntries(t *testing.T) {
	got, err := ProjectManualEntries(nil, ManualEntryWindow{FromMonth: "9999-12", Months: 1})
	if err != nil || len(got) != 0 {
		t.Fatalf("last supported month: result=%v error=%v", got, err)
	}
	_, err = ProjectManualEntries(nil, ManualEntryWindow{FromMonth: "9999-12", Months: 2})
	if err == nil || !strings.Contains(err.Error(), "end by 9999-12") {
		t.Fatalf("cross-calendar window error = %v", err)
	}
}

func TestManualEntriesHelperErrors(t *testing.T) {
	// 1. parseManualMonth with length != 7
	_, err := parseManualMonth("short")
	if err == nil {
		t.Fatal("expected error on short month")
	}

	// 2. addManualAmount with unsupported state
	var outlook ManualStateOutlook
	err = addManualAmount(&outlook, "unsupported_state", "income", 100)
	if err == nil || !strings.Contains(err.Error(), "unsupported state") {
		t.Fatalf("expected unsupported state error, got %v", err)
	}

	// 3. addManualAmount with unsupported direction
	err = addManualAmount(&outlook, "planned", "unsupported_dir", 100)
	if err == nil || !strings.Contains(err.Error(), "unsupported direction") {
		t.Fatalf("expected unsupported direction error, got %v", err)
	}

	// 4. addManualAllocations coverage
	target := make(map[string]*manualBreakdownAccumulator)
	allocs := []dbo4budgetus.Allocation{{ID: "c1", AmountMinor: 10}}
	entry := dbo4budgetus.EntrySnapshot{State: "expected", Direction: "income"}
	addManualAllocations(target, allocs, entry, "2026-01")
	if target["c1"] == nil {
		t.Fatal("expected target to have c1 breakdown")
	}
}
