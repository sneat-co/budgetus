package projection4budgetus

import (
	"testing"

	"github.com/sneat-co/sneat-ext-contracts/calendarius/calendariusmodels"
)

func TestProjectFinancialCommitmentsPreservesExactTermTotalAndAttendance(t *testing.T) {
	periods := make([]calendariusmodels.FinancialCommitmentPeriodFact, 12)
	for i := range periods {
		month := i + 1
		periods[i] = calendariusmodels.FinancialCommitmentPeriodFact{OccurrenceID: "annual@2026-" + twoDigits(month), PeriodStartDate: "2026-" + twoDigits(month) + "-01", PeriodEndDate: monthEnd2026(month)}
	}
	fact := calendariusmodels.FinancialCommitmentFact{
		SpaceID: "space1", HappeningID: "lesson", Title: "Lesson", PriceRevision: 2,
		Prices: []calendariusmodels.FinancialCommitmentPriceFact{
			{PriceID: "annual", AmountMinor: 1, Currency: "EUR", ExpenseQuantity: 1, Term: calendariusmodels.FinancialCommitmentTerm{Unit: "year", Length: 1}, Periods: periods},
			{PriceID: "attendance", AmountMinor: 1200, Currency: "EUR", ExpenseQuantity: 2, Term: calendariusmodels.FinancialCommitmentTerm{Unit: "single", Length: 1}, Periods: []calendariusmodels.FinancialCommitmentPeriodFact{}},
		},
		Occurrences: []calendariusmodels.FinancialCommitmentOccurrenceFact{{OccurrenceID: "slot@2026-01-06", SlotID: "slot", ScheduledDate: "2026-01-06", EffectiveDate: "2026-01-06"}},
	}
	got, diagnostics, err := ProjectFinancialCommitments([]calendariusmodels.FinancialCommitmentFact{fact})
	if err != nil || len(diagnostics) != 0 || len(got) != 13 {
		t.Fatalf("projection=%+v diagnostics=%v err=%v", got, diagnostics, err)
	}
	var annualTotal, attendance int64
	for _, candidate := range got {
		if candidate.PriceID == "annual" {
			annualTotal += *candidate.ExpectedMinor
		} else {
			attendance += *candidate.ExpectedMinor
		}
	}
	if annualTotal != 1 || attendance != 2400 {
		t.Fatalf("annual=%d attendance=%d", annualTotal, attendance)
	}
}

func TestProjectFinancialCommitmentsKeepsZeroAndRejectsUnsupportedCurrencyAsTrusted(t *testing.T) {
	fact := calendariusmodels.FinancialCommitmentFact{
		SpaceID: "space1", HappeningID: "fee", Title: "Fee", Prices: []calendariusmodels.FinancialCommitmentPriceFact{
			{PriceID: "zero", AmountMinor: 0, Currency: "EUR", ExpenseQuantity: 1, Term: calendariusmodels.FinancialCommitmentTerm{Unit: "single", Length: 1}, Periods: []calendariusmodels.FinancialCommitmentPeriodFact{}},
			{PriceID: "cad", AmountMinor: 100, Currency: "CAD", ExpenseQuantity: 1, Term: calendariusmodels.FinancialCommitmentTerm{Unit: "single", Length: 1}, Periods: []calendariusmodels.FinancialCommitmentPeriodFact{}},
			{PriceID: "single2", AmountMinor: 100, Currency: "EUR", ExpenseQuantity: 1, Term: calendariusmodels.FinancialCommitmentTerm{Unit: "single", Length: 2}, Periods: []calendariusmodels.FinancialCommitmentPeriodFact{}},
		}, Occurrences: []calendariusmodels.FinancialCommitmentOccurrenceFact{{OccurrenceID: "slot@2026-09-01", ScheduledDate: "2026-09-01", EffectiveDate: "2026-09-01"}},
	}
	got, _, err := ProjectFinancialCommitments([]calendariusmodels.FinancialCommitmentFact{fact})
	if err != nil || len(got) != 3 {
		t.Fatalf("got=%+v err=%v", got, err)
	}
	if got[2].PriceID != "zero" || got[2].ExpectedMinor == nil || *got[2].ExpectedMinor != 0 {
		t.Fatalf("zero price = %+v", got[2])
	}
	if got[0].PriceID != "cad" || got[0].ExpectedMinor != nil || got[0].PricingAvailability != calendariusmodels.FinancialPricingUnsupported || got[0].PricingUnavailableReason != "unsupported_currency" {
		t.Fatalf("unsupported currency = %+v", got[0])
	}
	if got[1].PriceID != "single2" || got[1].ExpectedMinor != nil || got[1].PricingUnavailableReason != "unsupported_term" {
		t.Fatalf("unsupported single length = %+v", got[1])
	}
}

func TestProjectFinancialCommitmentsCarriesOwnerOccurrenceProvenanceByExactIdentity(t *testing.T) {
	fact := calendariusmodels.FinancialCommitmentFact{
		SpaceID: "space1", HappeningID: "lesson", Title: "Lesson",
		Prices: []calendariusmodels.FinancialCommitmentPriceFact{{
			PriceID: "attendance", AmountMinor: 1500, Currency: "EUR", ExpenseQuantity: 2,
			Term: calendariusmodels.FinancialCommitmentTerm{Unit: "single", Length: 1}, Periods: []calendariusmodels.FinancialCommitmentPeriodFact{},
		}},
		Occurrences: []calendariusmodels.FinancialCommitmentOccurrenceFact{
			{OccurrenceID: "slot@2026-09-01", ScheduledDate: "2026-09-01", EffectiveDate: "2026-09-01"},
			{OccurrenceID: "slot@2026-09-08", ScheduledDate: "2026-09-08", EffectiveDate: "2026-09-09", DateAdjustmentFinancialEffect: "unknown"},
		},
	}
	candidates, provenance, diagnostics, err := ProjectFinancialCommitmentsWithProvenance([]calendariusmodels.FinancialCommitmentFact{fact})
	if err != nil || len(diagnostics) != 0 || len(candidates) != 2 || len(provenance) != 2 {
		t.Fatalf("candidates=%+v provenance=%+v diagnostics=%v err=%v", candidates, provenance, diagnostics, err)
	}
	for _, candidate := range candidates {
		value, ok := provenance[SourceIdentity{HappeningID: "lesson", OccurrenceID: candidate.OccurrenceID, PriceID: "attendance"}]
		if !ok || value.ScheduledCount != 2 || value.AdjustedCount != 1 || value.PriceQuantity != 2 || value.Status != OccurrenceProvenanceIncomplete {
			t.Fatalf("candidate=%+v provenance=%+v", candidate, value)
		}
	}
}

func twoDigits(value int) string {
	if value < 10 {
		return "0" + string(rune('0'+value))
	}
	return "" + string(rune('0'+value/10)) + string(rune('0'+value%10))
}

func monthEnd2026(month int) string {
	days := []int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	return "2026-" + twoDigits(month) + "-" + twoDigits(days[month-1])
}
