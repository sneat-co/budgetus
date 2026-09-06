package projection4budgetus

import (
	"errors"
	"sort"

	"github.com/sneat-co/sneat-ext-contracts/calendarius/calendariusmodels"
)

// AddFinancialAgreementCharges adds owner-expanded selected-deal effects to an
// existing source projection. Recurrence, price selection and economic
// direction remain owned by Calendarius.
func AddFinancialAgreementCharges(projection *SourceProjection, charges []calendariusmodels.FinancialAgreementChargeFact) error {
	if projection == nil {
		return errors.New("source projection is required")
	}
	totals := make(map[string]*CurrencySourceTotals, len(projection.Totals))
	for i := range projection.Totals {
		initializeIncomeTotals(&projection.Totals[i])
		totals[projection.Totals[i].Currency] = &projection.Totals[i]
	}
	seen := make(map[SourceIdentity]struct{}, len(charges))
	for _, charge := range charges {
		if err := charge.Validate(); err != nil {
			return err
		}
		identity := SourceIdentity{
			OwnerSpaceID: charge.OwnerSpaceID,
			AgreementID:  charge.AgreementID,
			EnrollmentID: charge.EnrollmentID,
			ChargeID:     charge.ChargeID,
			HappeningID:  charge.HappeningID,
			OccurrenceID: charge.OccurrenceID,
			PriceID:      charge.AcceptedPrice.PriceID,
		}
		if _, exists := seen[identity]; exists {
			return errors.New("duplicate financial agreement charge identity")
		}
		seen[identity] = struct{}{}
		effect := SourceEffect{
			EffectID: "calendarius:financial-agreement:" + charge.OwnerSpaceID + ":" + charge.AgreementID + ":" + charge.ChargeID,
			Kind:     "expected", Direction: charge.Direction, Resolution: "expected",
			Source: identity,
			Owner:  SourceOwner{ExtensionID: "calendarius", EntityType: "financialAgreement", EntityID: charge.AgreementID, SpaceID: charge.OwnerSpaceID},
			Title:  charge.Title, Currency: charge.Currency, AmountMinor: charge.AmountMinor,
			PeriodStartDate: charge.EconomicPeriod.StartDate, PeriodEndDate: charge.EconomicPeriod.EndDate,
			TemporalBasis: charge.TemporalBasis, BillingTiming: charge.BillingTiming, DueDate: charge.DueDate,
			InvoiceReconciliationEligible: charge.InvoiceReconciliationEligible,
			Regular:                       charge.Regular,
			AttributionStatus:             "complete", ContactAttributionStatus: "complete", AssetAttributionStatus: "complete",
			ExpectedContactAttributionStatus: "complete", ExpectedAssetAttributionStatus: "complete",
			Diagnostics: append([]string(nil), charge.Diagnostics...),
		}
		effect.ContactShares = financialAttributions(charge.ContactAttributions)
		effect.AssetShares = financialAttributions(charge.AssetAttributions)
		if len(effect.ContactShares) == 0 {
			effect.ContactAttributionStatus, effect.ExpectedContactAttributionStatus = "unattributed", "unattributed"
		}
		if len(effect.AssetShares) == 0 {
			effect.AssetAttributionStatus, effect.ExpectedAssetAttributionStatus = "unattributed", "unattributed"
		}
		total := currencyTotals(totals, charge.Currency)
		if charge.Status != calendariusmodels.FinancialChargeStatusAvailable {
			effect.Resolution = "unavailable"
			total.Status = "incomplete"
			withholdDirectionalTotals(total)
			projection.IncompleteReasons = append(projection.IncompleteReasons, "agreement_charge_unavailable:"+charge.OwnerSpaceID+":"+charge.AgreementID+":"+charge.ChargeID)
		} else if err := addAgreementChargeTotal(total, charge.Direction, *charge.AmountMinor); err != nil {
			return err
		}
		projection.Effects = append(projection.Effects, effect)
	}
	// Build a new slice: map values can point into the old slice, whose backing
	// array must not be overwritten while those values are still being read.
	projection.Totals = make([]CurrencySourceTotals, 0, len(totals))
	for _, total := range totals {
		projection.Totals = append(projection.Totals, *total)
	}
	sort.Slice(projection.Totals, func(i, j int) bool { return projection.Totals[i].Currency < projection.Totals[j].Currency })
	sort.Strings(projection.IncompleteReasons)
	return populateSourceSummaries(projection)
}

func financialAttributions(values []calendariusmodels.FinancialAttribution) []MoneyAllocation {
	result := make([]MoneyAllocation, len(values))
	for i, value := range values {
		result[i] = MoneyAllocation{ID: value.ID, AmountMinor: value.AmountMinor}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

func addAgreementChargeTotal(total *CurrencySourceTotals, direction string, amount int64) error {
	if total.Status != "complete" {
		return nil
	}
	switch direction {
	case calendariusmodels.FinancialChargeDirectionExpense:
		if err := checkedAdd(total.KnownExpectedMinor, amount); err != nil {
			return err
		}
		return checkedAdd(total.EffectiveExpenseMinor, amount)
	case calendariusmodels.FinancialChargeDirectionIncome:
		if err := checkedAdd(total.KnownExpectedIncomeMinor, amount); err != nil {
			return err
		}
		return checkedAdd(total.EffectiveIncomeMinor, amount)
	case calendariusmodels.FinancialChargeDirectionTransfer:
		return nil
	default:
		return errors.New("financial agreement charge direction is invalid")
	}
}

func initializeIncomeTotals(total *CurrencySourceTotals) {
	if total.Status != "complete" {
		return
	}
	if total.KnownExpectedIncomeMinor == nil {
		zero := int64(0)
		total.KnownExpectedIncomeMinor = &zero
	}
	if total.RecordedActualIncomeMinor == nil {
		zero := int64(0)
		total.RecordedActualIncomeMinor = &zero
	}
	if total.EffectiveIncomeMinor == nil {
		zero := int64(0)
		total.EffectiveIncomeMinor = &zero
	}
}

func withholdDirectionalTotals(total *CurrencySourceTotals) {
	total.KnownExpectedMinor = nil
	total.EffectiveExpenseMinor = nil
	total.KnownExpectedIncomeMinor = nil
	total.EffectiveIncomeMinor = nil
}
