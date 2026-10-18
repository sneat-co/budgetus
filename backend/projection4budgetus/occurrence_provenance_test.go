package projection4budgetus

import (
	"fmt"
	"testing"

	"github.com/sneat-co/sneat-ext-contracts/calendarius/calendariusmodels"
)

func TestSummarizeOccurrenceProvenanceComplete(t *testing.T) {
	fact, price := provenanceFact([]calendariusmodels.FinancialCommitmentOccurrenceFact{
		provenanceOccurrence("occurrence-b", "2026-09-08"),
		provenanceOccurrence("occurrence-a", "2026-09-01"),
	})
	price.ExpenseQuantity = 2

	got, err := SummarizeOccurrenceProvenance(fact, price)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != OccurrenceProvenanceComplete || got.ScheduledCount != 2 || got.CanceledCount != 0 || got.AdjustedCount != 0 {
		t.Fatalf("unexpected complete provenance: %+v", got)
	}
	if got.PriceQuantity != 2 || got.EstimateBasis != "owner_issued_occurrences" {
		t.Fatalf("selected price was not preserved: %+v", got)
	}
	if fmt.Sprint(got.StableOccurrenceIDs) != "[occurrence-a occurrence-b]" || got.Uncertainties == nil {
		t.Fatalf("expected deterministic non-nil output: %+v", got)
	}
}

func TestSummarizeOccurrenceProvenanceExplicitUncertainty(t *testing.T) {
	occurrence1 := provenanceOccurrence("occurrence-2", "2026-09-02")
	occurrence1.CancellationFinancialEffect = "unknown"

	occurrence2 := provenanceOccurrence("occurrence-1", "2026-09-01")
	occurrence2.EffectiveDate = "2026-09-02"
	occurrence2.CancellationFinancialEffect = "unknown"
	occurrence2.DateAdjustmentFinancialEffect = "unknown"
	fact, price := provenanceFact([]calendariusmodels.FinancialCommitmentOccurrenceFact{occurrence1, occurrence2})

	got, err := SummarizeOccurrenceProvenance(fact, price)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != OccurrenceProvenanceIncomplete {
		t.Fatalf("expected Incomplete status: %+v", got)
	}
	want := fmt.Sprint([]OccurrenceProvenanceUncertainty{
		{Code: CancellationFinancialEffectUnknown, OccurrenceID: "occurrence-1"},
		{Code: DateAdjustmentFinancialEffectUnknown, OccurrenceID: "occurrence-1"},
		{Code: CancellationFinancialEffectUnknown, OccurrenceID: "occurrence-2"},
	})
	if fmt.Sprint(got.Uncertainties) != want {
		t.Fatalf("uncertainties=%v, want %v", got.Uncertainties, want)
	}
}

func TestSummarizeOccurrenceProvenanceDoesNotInferMissingOccurrences(t *testing.T) {
	occurrences := make([]calendariusmodels.FinancialCommitmentOccurrenceFact, calendariusmodels.MaxFinancialCommitmentOccurrencesPerFact)
	for i := range occurrences {
		occurrences[i] = provenanceOccurrence(fmt.Sprintf("occurrence-%04d", i), "2026-09-01")
	}
	fact, price := provenanceFact(occurrences)
	fact.OccurrencesIncompleteReason = "occurrence_limit"

	got, err := SummarizeOccurrenceProvenance(fact, price)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != OccurrenceProvenanceIncomplete || got.ScheduledCount != len(occurrences) {
		t.Fatalf("expected observed count with incomplete status: %+v", got)
	}
	if got.CanceledCount != 0 || got.AdjustedCount != 0 {
		t.Fatalf("missing rows must not be inferred as canceled or adjusted: %+v", got)
	}
	if len(got.Uncertainties) != 1 || got.Uncertainties[0].Code != OccurrenceListIncomplete {
		t.Fatalf("unexpected incompleteness: %+v", got.Uncertainties)
	}
}

func TestSummarizeOccurrenceProvenanceRejectsInvalidOwnerFactsAndSelectedPrice(t *testing.T) {
	fact, price := provenanceFact([]calendariusmodels.FinancialCommitmentOccurrenceFact{
		provenanceOccurrence("occurrence-1", "2026-09-01"),
	})
	fact.Occurrences[0].ScheduledDate = ""
	if _, err := SummarizeOccurrenceProvenance(fact, price); err == nil {
		t.Fatal("expected invalid owner fact to fail")
	}

	fact, price = provenanceFact(nil)
	price.ExpenseQuantity = 0
	if _, err := SummarizeOccurrenceProvenance(fact, price); err == nil {
		t.Fatal("expected invalid selected price to fail")
	}
}

func provenanceFact(occurrences []calendariusmodels.FinancialCommitmentOccurrenceFact) (calendariusmodels.FinancialCommitmentFact, calendariusmodels.FinancialCommitmentPriceFact) {
	if occurrences == nil {
		occurrences = []calendariusmodels.FinancialCommitmentOccurrenceFact{}
	}
	price := calendariusmodels.FinancialCommitmentPriceFact{
		PriceID:         "price-1",
		AmountMinor:     1500,
		Currency:        "EUR",
		ExpenseQuantity: 1,
		Term:            calendariusmodels.FinancialCommitmentTerm{Unit: "event", Length: 1},
		Periods:         []calendariusmodels.FinancialCommitmentPeriodFact{},
	}
	return calendariusmodels.FinancialCommitmentFact{
		SpaceID:       "space-1",
		HappeningID:   "happening-1",
		Title:         "Music lesson",
		PriceRevision: 1,
		Prices:        []calendariusmodels.FinancialCommitmentPriceFact{price},
		Occurrences:   occurrences,
	}, price
}

func provenanceOccurrence(id, date string) calendariusmodels.FinancialCommitmentOccurrenceFact {
	return calendariusmodels.FinancialCommitmentOccurrenceFact{
		OccurrenceID:  id,
		ScheduledDate: date,
		EffectiveDate: date,
	}
}
