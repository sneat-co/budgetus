package projection4budgetus

import (
	"strconv"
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
	annual, lesson := fact, fact
	annual.HappeningID, annual.Prices = "annual-fee", fact.Prices[:1]
	lesson.Prices = fact.Prices[1:]
	got, diagnostics, err := ProjectFinancialCommitments([]calendariusmodels.FinancialCommitmentFact{annual, lesson})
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
	// These independent monetary edge cases are separate happenings, each with
	// one known legacy price, rather than alternatives on the same happening.
	facts := make([]calendariusmodels.FinancialCommitmentFact, 0, len(fact.Prices))
	for _, price := range fact.Prices {
		one := fact
		one.HappeningID, one.Prices = price.PriceID, []calendariusmodels.FinancialCommitmentPriceFact{price}
		facts = append(facts, one)
	}
	got, _, err := ProjectFinancialCommitments(facts)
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

func TestLegacyPricingAlternativesNeverBecomeAdditiveCommitments(t *testing.T) {
	fact := calendariusmodels.FinancialCommitmentFact{
		SpaceID: "family", HappeningID: "music", Title: "Music lesson",
		Prices: []calendariusmodels.FinancialCommitmentPriceFact{
			{PriceID: "per-lesson", AmountMinor: 1500, Currency: "EUR", ExpenseQuantity: 1, Term: calendariusmodels.FinancialCommitmentTerm{Unit: "single", Length: 1}, Periods: []calendariusmodels.FinancialCommitmentPeriodFact{}},
			{PriceID: "monthly", AmountMinor: 4000, Currency: "EUR", ExpenseQuantity: 1, Term: calendariusmodels.FinancialCommitmentTerm{Unit: "month", Length: 1}, Periods: []calendariusmodels.FinancialCommitmentPeriodFact{{OccurrenceID: "month:2026-09", PeriodStartDate: "2026-09-01", PeriodEndDate: "2026-09-30"}}},
		},
		Occurrences: []calendariusmodels.FinancialCommitmentOccurrenceFact{{OccurrenceID: "lesson@2026-09-02", ScheduledDate: "2026-09-02", EffectiveDate: "2026-09-02"}},
	}
	for _, reversed := range []bool{false, true} {
		if reversed {
			fact.Prices[0], fact.Prices[1] = fact.Prices[1], fact.Prices[0]
		}
		items, provenance, diagnostics, err := ProjectFinancialCommitmentsWithProvenance([]calendariusmodels.FinancialCommitmentFact{fact})
		if err != nil || len(items) != 0 || len(provenance) != 0 || len(diagnostics) != 1 || diagnostics[0] != "pricing_option_not_selected:music" {
			t.Fatalf("alternatives produced obligations: items=%+v provenance=%+v diagnostics=%v err=%v", items, provenance, diagnostics, err)
		}
		if len(fact.Prices) != 2 {
			t.Fatal("projection mutated the source catalog")
		}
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

func TestProjectFinancialCommitmentsAdditionalBranches(t *testing.T) {
	// 1. Invalid fact Validate error (line 27)
	badFact := calendariusmodels.FinancialCommitmentFact{SpaceID: ""}
	if _, _, err := ProjectFinancialCommitments([]calendariusmodels.FinancialCommitmentFact{badFact}); err == nil {
		t.Fatal("expected validation error on invalid fact")
	}

	// 2. Duplicate fact error (line 31)
	validFact := calendariusmodels.FinancialCommitmentFact{
		SpaceID: "s1", HappeningID: "h1", Title: "T1",
		Prices:      []calendariusmodels.FinancialCommitmentPriceFact{},
		Occurrences: []calendariusmodels.FinancialCommitmentOccurrenceFact{},
	}
	if _, _, err := ProjectFinancialCommitments([]calendariusmodels.FinancialCommitmentFact{validFact, validFact}); err == nil {
		t.Fatal("expected duplicate fact error")
	}

	// 3. Unsupported term unit (default in switch, lines 92-99)
	unknownTermFact := calendariusmodels.FinancialCommitmentFact{
		SpaceID: "s1", HappeningID: "h_unknown", Title: "T",
		Occurrences: []calendariusmodels.FinancialCommitmentOccurrenceFact{},
		Prices: []calendariusmodels.FinancialCommitmentPriceFact{{
			PriceID: "p_unknown", AmountMinor: 100, Currency: "EUR", ExpenseQuantity: 1, Term: calendariusmodels.FinancialCommitmentTerm{Unit: "decade", Length: 1},
			Periods: []calendariusmodels.FinancialCommitmentPeriodFact{{OccurrenceID: "o1", PeriodStartDate: "2026-01-01", PeriodEndDate: "2026-01-31"}},
		}},
	}
	got, diag, err := ProjectFinancialCommitments([]calendariusmodels.FinancialCommitmentFact{unknownTermFact})
	if err != nil || len(got) != 1 || got[0].PricingAvailability != calendariusmodels.FinancialPricingUnsupported || len(diag) != 1 {
		t.Fatalf("expected unsupported term candidate, got: %+v, diag: %v, err: %v", got, diag, err)
	}

	// 4. Term cost with unsupported currency (line 86) and contact links (line 132)
	termCADFact := calendariusmodels.FinancialCommitmentFact{
		SpaceID: "s1", HappeningID: "h_cad", Title: "T",
		ContactLinks: []calendariusmodels.FinancialCommitmentContactLink{{ContactID: "contact1", Roles: []string{"payer"}}},
		Occurrences:  []calendariusmodels.FinancialCommitmentOccurrenceFact{},
		Prices: []calendariusmodels.FinancialCommitmentPriceFact{{
			PriceID: "p_cad", AmountMinor: 100, Currency: "CAD", ExpenseQuantity: 1,
			Term:    calendariusmodels.FinancialCommitmentTerm{Unit: "month", Length: 1},
			Periods: []calendariusmodels.FinancialCommitmentPeriodFact{{OccurrenceID: "o_cad", PeriodStartDate: "2026-01-01", PeriodEndDate: "2026-01-31"}},
		}},
	}
	gotCAD, _, err := ProjectFinancialCommitments([]calendariusmodels.FinancialCommitmentFact{termCADFact})
	if err != nil || len(gotCAD) != 1 || gotCAD[0].PricingUnavailableReason != "unsupported_currency" || len(gotCAD[0].ContactLinks) != 1 {
		t.Fatalf("expected unsupported currency for term with contact links, got: %+v, err: %v", gotCAD, err)
	}

	// 5. Fact with OccurrencesIncompleteReason (line 103) and Diagnostics (line 106)
	occs := make([]calendariusmodels.FinancialCommitmentOccurrenceFact, calendariusmodels.MaxFinancialCommitmentOccurrencesPerFact)
	for i := range occs {
		occs[i] = calendariusmodels.FinancialCommitmentOccurrenceFact{OccurrenceID: "occ-" + strconv.Itoa(i), ScheduledDate: "2026-01-01", EffectiveDate: "2026-01-01"}
	}
	diagFact := calendariusmodels.FinancialCommitmentFact{
		SpaceID: "s1", HappeningID: "h_diag", Title: "T",
		OccurrencesIncompleteReason: "occurrence_limit",
		Diagnostics:                 []string{"warn_test"},
		Prices:                      []calendariusmodels.FinancialCommitmentPriceFact{},
		Occurrences:                 occs,
	}
	_, diagGot, err := ProjectFinancialCommitments([]calendariusmodels.FinancialCommitmentFact{diagFact})
	if err != nil || len(diagGot) != 2 {
		t.Fatalf("expected 2 diagnostics, got: %v, err: %v", diagGot, err)
	}

	// 6. Sorting ties on same PeriodStartDate & HappeningID with different OccurrenceID and PriceID (lines 116-119)
	tieFact1 := calendariusmodels.FinancialCommitmentFact{
		SpaceID: "s1", HappeningID: "h_tie", Title: "T",
		Prices: []calendariusmodels.FinancialCommitmentPriceFact{{
			PriceID: "p2", AmountMinor: 100, Currency: "EUR", ExpenseQuantity: 1,
			Term:    calendariusmodels.FinancialCommitmentTerm{Unit: "single", Length: 1},
			Periods: []calendariusmodels.FinancialCommitmentPeriodFact{},
		}},
		Occurrences: []calendariusmodels.FinancialCommitmentOccurrenceFact{
			{OccurrenceID: "o2", ScheduledDate: "2026-01-01", EffectiveDate: "2026-01-01"},
			{OccurrenceID: "o1", ScheduledDate: "2026-01-01", EffectiveDate: "2026-01-01"},
		},
	}
	tieFact2 := calendariusmodels.FinancialCommitmentFact{
		SpaceID: "s2", HappeningID: "h_tie", Title: "T",
		Prices: []calendariusmodels.FinancialCommitmentPriceFact{{
			PriceID: "p1", AmountMinor: 100, Currency: "EUR", ExpenseQuantity: 1,
			Term:    calendariusmodels.FinancialCommitmentTerm{Unit: "single", Length: 1},
			Periods: []calendariusmodels.FinancialCommitmentPeriodFact{},
		}},
		Occurrences: []calendariusmodels.FinancialCommitmentOccurrenceFact{
			{OccurrenceID: "o1", ScheduledDate: "2026-01-01", EffectiveDate: "2026-01-01"},
		},
	}
	sortedGot, _, err := ProjectFinancialCommitments([]calendariusmodels.FinancialCommitmentFact{tieFact1, tieFact2})
	if err != nil || len(sortedGot) != 3 {
		t.Fatalf("expected sorted candidates: %+v, err: %v", sortedGot, err)
	}

	// 7. checkedProduct error helper (line 144)
	if _, err := checkedProduct(-1, 1); err == nil {
		t.Fatal("expected error on negative checkedProduct")
	}
	if _, err := checkedProduct(maxTermCostMinor, 2); err == nil {
		t.Fatal("expected error on overflow checkedProduct")
	}

	// 8. AllocateTermCost error during term pricing (line 79)
	termErrFact := calendariusmodels.FinancialCommitmentFact{
		SpaceID: "s1", HappeningID: "h_err", Title: "T",
		Occurrences: []calendariusmodels.FinancialCommitmentOccurrenceFact{},
		Prices: []calendariusmodels.FinancialCommitmentPriceFact{{
			PriceID: "p_err", AmountMinor: maxTermCostMinor, Currency: "EUR", ExpenseQuantity: 2,
			Term:    calendariusmodels.FinancialCommitmentTerm{Unit: "month", Length: 1},
			Periods: []calendariusmodels.FinancialCommitmentPeriodFact{{OccurrenceID: "o", PeriodStartDate: "2026-01-01", PeriodEndDate: "2026-01-31"}},
		}},
	}
	if _, _, err := ProjectFinancialCommitments([]calendariusmodels.FinancialCommitmentFact{termErrFact}); err == nil {
		t.Fatal("expected AllocateTermCost error in term projection")
	}

	// 9. checkedProduct error during single pricing (line 60)
	singleErrFact := calendariusmodels.FinancialCommitmentFact{
		SpaceID: "s1", HappeningID: "h_single_err", Title: "T",
		Prices: []calendariusmodels.FinancialCommitmentPriceFact{{
			PriceID: "p_single_err", AmountMinor: maxTermCostMinor, Currency: "EUR", ExpenseQuantity: 2,
			Term:    calendariusmodels.FinancialCommitmentTerm{Unit: "single", Length: 1},
			Periods: []calendariusmodels.FinancialCommitmentPeriodFact{},
		}},
		Occurrences: []calendariusmodels.FinancialCommitmentOccurrenceFact{{OccurrenceID: "o", ScheduledDate: "2026-01-01", EffectiveDate: "2026-01-01"}},
	}
	if _, _, err := ProjectFinancialCommitments([]calendariusmodels.FinancialCommitmentFact{singleErrFact}); err == nil {
		t.Fatal("expected checkedProduct error in single projection")
	}
}
