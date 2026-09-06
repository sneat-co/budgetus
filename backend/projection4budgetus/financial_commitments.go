package projection4budgetus

import (
	"errors"
	"fmt"
	"sort"

	"github.com/sneat-co/sneat-ext-contracts/calendarius/calendariusmodels"
)

func ProjectFinancialCommitments(facts []calendariusmodels.FinancialCommitmentFact) ([]calendariusmodels.FinancialOccurrenceCandidate, []string, error) {
	result := make([]calendariusmodels.FinancialOccurrenceCandidate, 0)
	diagnostics := make([]string, 0)
	seenFacts := make(map[string]struct{}, len(facts))
	for i := range facts {
		fact := facts[i]
		if err := fact.Validate(); err != nil {
			return nil, nil, fmt.Errorf("invalid financial commitment fact: %w", err)
		}
		key := fact.SpaceID + "\x00" + fact.HappeningID
		if _, exists := seenFacts[key]; exists {
			return nil, nil, errors.New("duplicate financial commitment fact")
		}
		seenFacts[key] = struct{}{}
		for _, price := range fact.Prices {
			currencySupported := price.Currency == "EUR" || price.Currency == "GBP" || price.Currency == "USD"
			switch price.Term.Unit {
			case "single":
				for _, occurrence := range fact.Occurrences {
					if price.Term.Length != 1 {
						candidate := commitmentCandidate(fact, price, occurrence.OccurrenceID, occurrence.ScheduledDate, occurrence.ScheduledDate, nil, occurrence.ContactLinks)
						candidate.SlotID, candidate.ScheduledDate = occurrence.SlotID, occurrence.ScheduledDate
						markCommitmentUnavailable(&candidate, "unsupported_term")
						result = append(result, candidate)
						continue
					}
					expected, err := checkedProduct(price.AmountMinor, price.ExpenseQuantity)
					if err != nil {
						return nil, nil, err
					}
					candidate := commitmentCandidate(fact, price, occurrence.OccurrenceID, occurrence.ScheduledDate, occurrence.ScheduledDate, &expected, occurrence.ContactLinks)
					if !currencySupported {
						markCommitmentUnavailable(&candidate, "unsupported_currency")
					}
					candidate.SlotID, candidate.ScheduledDate = occurrence.SlotID, occurrence.ScheduledDate
					if occurrence.CancellationFinancialEffect != "" || occurrence.DateAdjustmentFinancialEffect != "" {
						candidate.CancellationFinancialEffect = calendariusmodels.CancellationFinancialEffectUnknown
					}
					result = append(result, candidate)
				}
			case "week", "month", "quarter", "year":
				amounts := make([]int64, len(price.Periods))
				if price.AmountMinor > 0 {
					var err error
					amounts, err = AllocateTermCost(price.AmountMinor, price.ExpenseQuantity, price.Term.Unit, price.Term.Length, len(price.Periods))
					if err != nil {
						return nil, nil, err
					}
				}
				for periodIndex, period := range price.Periods {
					amount := amounts[periodIndex]
					candidate := commitmentCandidate(fact, price, period.OccurrenceID, period.PeriodStartDate, period.PeriodEndDate, &amount, fact.ContactLinks)
					if !currencySupported {
						markCommitmentUnavailable(&candidate, "unsupported_currency")
					}
					result = append(result, candidate)
				}
			default:
				diagnostics = append(diagnostics, "unsupported_term:"+fact.HappeningID+":"+price.PriceID)
				for _, period := range price.Periods {
					candidate := commitmentCandidate(fact, price, period.OccurrenceID, period.PeriodStartDate, period.PeriodEndDate, nil, fact.ContactLinks)
					candidate.PricingAvailability = calendariusmodels.FinancialPricingUnsupported
					candidate.PricingUnavailableReason = "unsupported_term"
					result = append(result, candidate)
				}
			}
		}
		if fact.OccurrencesIncompleteReason != "" {
			diagnostics = append(diagnostics, fact.OccurrencesIncompleteReason+":"+fact.HappeningID)
		}
		for _, diagnostic := range fact.Diagnostics {
			diagnostics = append(diagnostics, diagnostic+":"+fact.HappeningID)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].PeriodStartDate != result[j].PeriodStartDate {
			return result[i].PeriodStartDate < result[j].PeriodStartDate
		}
		if result[i].HappeningID != result[j].HappeningID {
			return result[i].HappeningID < result[j].HappeningID
		}
		if result[i].OccurrenceID != result[j].OccurrenceID {
			return result[i].OccurrenceID < result[j].OccurrenceID
		}
		return result[i].PriceID < result[j].PriceID
	})
	sort.Strings(diagnostics)
	return result, diagnostics, nil
}

func commitmentCandidate(fact calendariusmodels.FinancialCommitmentFact, price calendariusmodels.FinancialCommitmentPriceFact, occurrenceID, periodStart, periodEnd string, expected *int64, links []calendariusmodels.FinancialCommitmentContactLink) calendariusmodels.FinancialOccurrenceCandidate {
	contactLinks := make([]calendariusmodels.FinancialOccurrenceContactLink, len(links))
	for i, link := range links {
		contactLinks[i] = calendariusmodels.FinancialOccurrenceContactLink{ContactID: link.ContactID, Roles: append([]string(nil), link.Roles...)}
	}
	return calendariusmodels.FinancialOccurrenceCandidate{
		HappeningID: fact.HappeningID, OccurrenceID: occurrenceID, PeriodStartDate: periodStart, PeriodEndDate: periodEnd,
		Title: fact.Title, PriceID: price.PriceID, PriceRevision: int64(fact.PriceRevision), Currency: price.Currency,
		ExpectedMinor: expected, AssetIDs: append([]string(nil), fact.AssetIDs...), ContactLinks: contactLinks,
		PricingAvailability: calendariusmodels.FinancialPricingAvailable,
	}
}

func checkedProduct(amount, quantity int64) (int64, error) {
	if amount < 0 || quantity <= 0 || amount > maxTermCostMinor || quantity > maxTermCostMinor || amount > 0 && amount > maxTermCostMinor/quantity {
		return 0, errors.New("financial commitment amount exceeds safe minor units")
	}
	return amount * quantity, nil
}

func markCommitmentUnavailable(candidate *calendariusmodels.FinancialOccurrenceCandidate, reason string) {
	candidate.ExpectedMinor = nil
	candidate.PricingAvailability = calendariusmodels.FinancialPricingUnsupported
	candidate.PricingUnavailableReason = reason
}
