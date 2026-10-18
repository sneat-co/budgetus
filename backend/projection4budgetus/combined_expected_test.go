package projection4budgetus

import (
	"testing"

	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
)

func TestCombineExpectedOutlookKeepsStagesAndCurrenciesSeparate(t *testing.T) {
	manual := []ManualCurrencyOutlook{
		{Currency: "EUR", ManualStateOutlook: ManualStateOutlook{Expected: ManualStateTotals{IncomeMinor: 200000}, Actual: ManualStateTotals{IncomeMinor: 199000}, Planned: ManualStateTotals{ExpenseMinor: 50000}}},
		{Currency: "USD", ManualStateOutlook: ManualStateOutlook{Expected: ManualStateTotals{IncomeMinor: 10000}}},
	}
	zero, classes := int64(0), int64(4000)
	source := []CurrencySourceTotals{{Currency: "EUR", KnownExpectedIncomeMinor: &zero, KnownExpectedMinor: &classes, Status: "complete"}}
	got, err := CombineExpectedOutlook(manual, source, true, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Currency != "EUR" || *got[0].IncomeMinor != 200000 || *got[0].CommitmentsMinor != 4000 || *got[0].PositionMinor != 196000 || got[0].MatchingStatus != "not_needed" {
		t.Fatalf("EUR expected-only outlook = %+v", got)
	}
	if got[1].Currency != "USD" || *got[1].PositionMinor != 10000 {
		t.Fatalf("currencies were mixed: %+v", got)
	}
}

func TestCombineExpectedOutlookWithholdsIncompleteAndOverflow(t *testing.T) {
	manual := []ManualCurrencyOutlook{{Currency: "EUR", ManualStateOutlook: ManualStateOutlook{Expected: ManualStateTotals{IncomeMinor: 1}}}}
	got, err := CombineExpectedOutlook(manual, nil, true, false)
	if err != nil || len(got) != 1 || got[0].Status != "incomplete" || got[0].PositionMinor != nil {
		t.Fatalf("incomplete = %+v, %v", got, err)
	}
	max, one := dbo4budgetus.MaxSafeMoneyMinor, int64(1)
	_, err = CombineExpectedOutlook([]ManualCurrencyOutlook{{Currency: "EUR", ManualStateOutlook: ManualStateOutlook{Expected: ManualStateTotals{IncomeMinor: max}}}}, []CurrencySourceTotals{{Currency: "EUR", KnownExpectedIncomeMinor: &one, KnownExpectedMinor: new(int64), Status: "complete"}}, true, true)
	if err == nil {
		t.Fatal("expected safe-range overflow")
	}
}

func TestCombineExpectedOutlookFlagsOnlySameDirectionOverlap(t *testing.T) {
	zero, sourceExpense := int64(0), int64(4000)
	source := []CurrencySourceTotals{{Currency: "EUR", KnownExpectedIncomeMinor: &zero, KnownExpectedMinor: &sourceExpense, Status: "complete"}}
	manual := []ManualCurrencyOutlook{{Currency: "EUR", ManualStateOutlook: ManualStateOutlook{Expected: ManualStateTotals{IncomeMinor: 200000}}}}
	got, _ := CombineExpectedOutlook(manual, source, true, true)
	if got[0].MatchingStatus != "not_needed" {
		t.Fatalf("opposite directions cannot overlap: %+v", got[0])
	}
	manual[0].Expected.ExpenseMinor = 1000
	got, _ = CombineExpectedOutlook(manual, source, true, true)
	if got[0].MatchingStatus != "not_available" {
		t.Fatalf("same-direction overlap not disclosed: %+v", got[0])
	}
}

func TestCombineExpectedOutlookAdditionalBranches(t *testing.T) {
	zero := int64(0)
	one := int64(1)
	max := dbo4budgetus.MaxSafeMoneyMinor

	// 1. Source currency not in manual
	sourceOnly := []CurrencySourceTotals{{Currency: "GBP", KnownExpectedIncomeMinor: &zero, KnownExpectedMinor: &zero, Status: "complete"}}
	got, err := CombineExpectedOutlook(nil, sourceOnly, true, true)
	if err != nil || len(got) != 1 || got[0].Currency != "GBP" {
		t.Fatalf("expected source-only currency: %+v, %v", got, err)
	}

	// 2. hasSourceCurrency returns true when value.sourceUsable is false
	sourceIncomplete := []CurrencySourceTotals{{Currency: "USD", Status: "incomplete"}}
	got, err = CombineExpectedOutlook(nil, sourceIncomplete, true, true)
	if err != nil || len(got) != 1 || got[0].Status != "incomplete" {
		t.Fatalf("expected incomplete USD status: %+v, %v", got, err)
	}

	// 3. Expense overflow
	manualExpenseOverflow := []ManualCurrencyOutlook{{Currency: "EUR", ManualStateOutlook: ManualStateOutlook{Expected: ManualStateTotals{ExpenseMinor: max}}}}
	sourceExpenseOverflow := []CurrencySourceTotals{{Currency: "EUR", KnownExpectedIncomeMinor: new(int64), KnownExpectedMinor: &one, Status: "complete"}}
	if _, err := CombineExpectedOutlook(manualExpenseOverflow, sourceExpenseOverflow, true, true); err == nil {
		t.Fatal("expected expense overflow error")
	}
}
