package projection4budgetus

import (
	"fmt"
	"sort"

	"github.com/sneat-co/sneat-ext-contracts/calendarius/calendariusmodels"
)

type OccurrenceProvenanceStatus string

const (
	OccurrenceProvenanceComplete   OccurrenceProvenanceStatus = "complete"
	OccurrenceProvenanceIncomplete OccurrenceProvenanceStatus = "incomplete"
)

type OccurrenceProvenanceUncertaintyCode string

const (
	OccurrenceListIncomplete             OccurrenceProvenanceUncertaintyCode = "occurrences_incomplete"
	CancellationFinancialEffectUnknown   OccurrenceProvenanceUncertaintyCode = "cancellation_financial_effect_unknown"
	DateAdjustmentFinancialEffectUnknown OccurrenceProvenanceUncertaintyCode = "date_adjustment_financial_effect_unknown"
)

type OccurrenceProvenanceUncertainty struct {
	Code         OccurrenceProvenanceUncertaintyCode `json:"code"`
	OccurrenceID string                              `json:"occurrenceID,omitempty"`
}

// OccurrenceProvenance explains the owner-issued occurrence evidence behind a
// projection. Counts are observations of rows supplied by Calendarius. They do
// not recreate a recurrence or infer an omitted occurrence.
type OccurrenceProvenance struct {
	ScheduledCount      int                               `json:"scheduledCount"`
	CanceledCount       int                               `json:"canceledCount"`
	AdjustedCount       int                               `json:"adjustedCount"`
	PriceQuantity       int64                             `json:"priceQuantity"`
	EstimateBasis       string                            `json:"estimateBasis"`
	Status              OccurrenceProvenanceStatus        `json:"status"`
	StableOccurrenceIDs []string                          `json:"stableOccurrenceIDs"`
	Uncertainties       []OccurrenceProvenanceUncertainty `json:"uncertainties"`
}

// SummarizeOccurrenceProvenance consumes a price that the caller has already
// selected. It deliberately does not choose or combine alternatives from the
// happening's price catalog.
func SummarizeOccurrenceProvenance(
	fact calendariusmodels.FinancialCommitmentFact,
	selectedPrice calendariusmodels.FinancialCommitmentPriceFact,
) (OccurrenceProvenance, error) {
	if err := fact.Validate(); err != nil {
		return OccurrenceProvenance{}, fmt.Errorf("invalid financial commitment fact: %w", err)
	}
	if err := selectedPrice.Validate(); err != nil {
		return OccurrenceProvenance{}, fmt.Errorf("invalid selected financial commitment price: %w", err)
	}

	result := OccurrenceProvenance{
		ScheduledCount:      len(fact.Occurrences),
		PriceQuantity:       selectedPrice.ExpenseQuantity,
		EstimateBasis:       "owner_issued_occurrences",
		Status:              OccurrenceProvenanceComplete,
		StableOccurrenceIDs: make([]string, 0, len(fact.Occurrences)),
		Uncertainties:       make([]OccurrenceProvenanceUncertainty, 0),
	}
	if fact.OccurrencesIncompleteReason != "" {
		result.Status = OccurrenceProvenanceIncomplete
		result.Uncertainties = append(result.Uncertainties, OccurrenceProvenanceUncertainty{Code: OccurrenceListIncomplete})
	}
	for _, occurrence := range fact.Occurrences {
		result.StableOccurrenceIDs = append(result.StableOccurrenceIDs, occurrence.OccurrenceID)
		// The current owner contract uses "unknown" only on a row explicitly
		// marked canceled. It says the fee effect is unresolved; it does not say
		// the fee was waived or charged.
		if occurrence.CancellationFinancialEffect == "unknown" {
			result.CanceledCount++
			result.Status = OccurrenceProvenanceIncomplete
			result.Uncertainties = append(result.Uncertainties, OccurrenceProvenanceUncertainty{
				Code:         CancellationFinancialEffectUnknown,
				OccurrenceID: occurrence.OccurrenceID,
			})
		}
		if occurrence.EffectiveDate != occurrence.ScheduledDate {
			result.AdjustedCount++
		}
		if occurrence.DateAdjustmentFinancialEffect == "unknown" {
			result.Status = OccurrenceProvenanceIncomplete
			result.Uncertainties = append(result.Uncertainties, OccurrenceProvenanceUncertainty{
				Code:         DateAdjustmentFinancialEffectUnknown,
				OccurrenceID: occurrence.OccurrenceID,
			})
		}
	}
	sort.Strings(result.StableOccurrenceIDs)
	sort.Slice(result.Uncertainties, func(i, j int) bool {
		if result.Uncertainties[i].OccurrenceID == result.Uncertainties[j].OccurrenceID {
			return result.Uncertainties[i].Code < result.Uncertainties[j].Code
		}
		return result.Uncertainties[i].OccurrenceID < result.Uncertainties[j].OccurrenceID
	})
	return result, nil
}
