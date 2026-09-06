package projection4budgetus

import (
	"errors"
	"fmt"
	"sort"

	"github.com/sneat-co/sneat-ext-contracts/calendarius/calendariusmodels"
	"github.com/sneat-co/sneat-ext-contracts/splitus/contract4splitus"
)

// AddFinancialAgreementCharges adds owner-expanded selected-deal effects to an
// existing source projection. Recurrence, price selection and economic
// direction remain owned by Calendarius.
func AddFinancialAgreementCharges(projection *SourceProjection, charges []calendariusmodels.FinancialAgreementChargeFact, bills []contract4splitus.BillV1) error {
	if projection == nil {
		return errors.New("source projection is required")
	}
	totals := make(map[string]*CurrencySourceTotals, len(projection.Totals))
	for i := range projection.Totals {
		initializeIncomeTotals(&projection.Totals[i])
		totals[projection.Totals[i].Currency] = &projection.Totals[i]
	}
	seen := make(map[SourceIdentity]struct{}, len(charges))
	matchedBills, err := matchAgreementChargeBills(charges, bills)
	if err != nil {
		return err
	}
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
		} else if match, ok := matchedBills[identity]; ok {
			if err := applyAgreementBill(&effect, charge, match.bill, match.resolved); err != nil {
				return err
			}
			if err := addReconciledAgreementTotal(total, charge.Direction, *charge.AmountMinor, *effect.AmountMinor); err != nil {
				return err
			}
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

type matchedAgreementBill struct {
	bill     contract4splitus.BillV1
	resolved contract4splitus.ResolvedSourceEffectV1
}

func matchAgreementChargeBills(charges []calendariusmodels.FinancialAgreementChargeFact, bills []contract4splitus.BillV1) (map[SourceIdentity]matchedAgreementBill, error) {
	chargesByIdentity := make(map[SourceIdentity]calendariusmodels.FinancialAgreementChargeFact, len(charges))
	for _, charge := range charges {
		if charge.Status != calendariusmodels.FinancialChargeStatusAvailable {
			continue
		}
		identity := agreementChargeIdentity(charge)
		chargesByIdentity[identity] = charge
	}
	result := make(map[SourceIdentity]matchedAgreementBill)
	for _, bill := range bills {
		if err := bill.Validate(); err != nil {
			return nil, fmt.Errorf("invalid Splitus bill: %w", err)
		}
		if bill.RecurringOccurrence == nil || len(bill.ResolvedSourceEffects) != 1 {
			continue
		}
		resolved := bill.ResolvedSourceEffects[0]
		if !hasExactAgreementIdentity(resolved) {
			continue
		}
		identity := SourceIdentity{OwnerSpaceID: resolved.OwnerSpaceID, AgreementID: resolved.AgreementID, EnrollmentID: resolved.EnrollmentID, ChargeID: resolved.ChargeID, HappeningID: bill.RecurringOccurrence.HappeningID, OccurrenceID: resolved.OccurrenceID, PriceID: resolved.PriceID}
		charge, exists := chargesByIdentity[identity]
		if !exists || !agreementBillCompatible(charge, bill, resolved) {
			continue
		}
		if _, duplicate := result[identity]; duplicate {
			return nil, fmt.Errorf("duplicate Splitus bills for financial agreement charge %q", identity.ChargeID)
		}
		result[identity] = matchedAgreementBill{bill: bill, resolved: resolved}
	}
	return result, nil
}

// BillsWithoutReconciledAgreementCharges keeps agreement-matched bills out of
// the legacy occurrence matcher. Their actual effect is emitted exactly once by
// AddFinancialAgreementCharges from the immutable owner snapshot.
func BillsWithoutReconciledAgreementCharges(charges []calendariusmodels.FinancialAgreementChargeFact, bills []contract4splitus.BillV1) ([]contract4splitus.BillV1, error) {
	matches, err := matchAgreementChargeBills(charges, bills)
	if err != nil {
		return nil, err
	}
	matchedBillIDs := make(map[string]struct{}, len(matches))
	for _, match := range matches {
		matchedBillIDs[match.bill.BillID] = struct{}{}
	}
	result := make([]contract4splitus.BillV1, 0, len(bills)-len(matchedBillIDs))
	for _, bill := range bills {
		if _, matched := matchedBillIDs[bill.BillID]; !matched {
			result = append(result, bill)
		}
	}
	return result, nil
}

func agreementChargeIdentity(charge calendariusmodels.FinancialAgreementChargeFact) SourceIdentity {
	return SourceIdentity{OwnerSpaceID: charge.OwnerSpaceID, AgreementID: charge.AgreementID, EnrollmentID: charge.EnrollmentID, ChargeID: charge.ChargeID, HappeningID: charge.HappeningID, OccurrenceID: charge.OccurrenceID, PriceID: charge.AcceptedPrice.PriceID}
}

func hasExactAgreementIdentity(resolved contract4splitus.ResolvedSourceEffectV1) bool {
	return resolved.OwnerSpaceID != "" && resolved.AgreementID != "" && resolved.EnrollmentID != "" && resolved.ChargeID != "" && resolved.Direction != "" && resolved.TemporalBasis != "" && resolved.EconomicPeriod != nil
}

func agreementBillCompatible(charge calendariusmodels.FinancialAgreementChargeFact, bill contract4splitus.BillV1, resolved contract4splitus.ResolvedSourceEffectV1) bool {
	if bill.RecurringOccurrence == nil || !resolved.InvoiceReconciliationEligible || !charge.InvoiceReconciliationEligible || string(bill.SpaceID) != charge.ReportingSpaceID || string(bill.Currency) != charge.Currency {
		return false
	}
	return charge.AmountMinor != nil && resolved.Direction == charge.Direction && resolved.TemporalBasis == charge.TemporalBasis &&
		resolved.EconomicPeriod.StartDate == charge.EconomicPeriod.StartDate && resolved.EconomicPeriod.EndDate == charge.EconomicPeriod.EndDate
}

func applyAgreementBill(effect *SourceEffect, charge calendariusmodels.FinancialAgreementChargeFact, bill contract4splitus.BillV1, resolved contract4splitus.ResolvedSourceEffectV1) error {
	actual, err := decimalMinor(bill.ActualAmount)
	if err != nil {
		return err
	}
	expected, err := decimalMinor(resolved.ExpectedAmount)
	if err != nil {
		return err
	}
	effect.Kind, effect.Resolution, effect.BillID = "actual", "reconciled", bill.BillID
	effect.AmountMinor, effect.ExpectedMinor, effect.CapturedExpectedMinor = &actual, charge.AmountMinor, &expected
	variance, currentVariance := actual-expected, actual-*charge.AmountMinor
	effect.VarianceMinor, effect.CurrentVarianceMinor = &variance, &currentVariance
	effect.BasisDate, effect.Debtus = bill.CreatedAt, bill.Debtus
	effect.ContactShares, err = billAllocations(bill.OwedAllocations)
	if err != nil {
		return err
	}
	effect.ContactPayments, err = billAllocations(bill.PaidAllocations)
	if err != nil {
		return err
	}
	effect.ExpectedContactShares, err = sourceAttributions(resolved.ContactAttributions)
	if err != nil {
		return err
	}
	effect.ExpectedAssetShares, err = sourceAttributions(resolved.AssetAttributions)
	if err != nil {
		return err
	}
	effect.AssetShares = reallocateSourceShares(effect.ExpectedAssetShares, actual)
	if len(effect.ExpectedContactShares) == 0 {
		effect.ExpectedContactAttributionStatus = "unattributed"
	}
	if len(effect.ExpectedAssetShares) == 0 {
		effect.ExpectedAssetAttributionStatus, effect.AssetAttributionStatus = "unattributed", "unattributed"
	}
	effect.SourceAttributionBasis = "captured_at_acceptance"
	return nil
}

func sourceAttributions(values []contract4splitus.SourceAttributionV1) ([]MoneyAllocation, error) {
	result := make([]MoneyAllocation, len(values))
	for i, value := range values {
		amount, err := decimalMinor(value.Amount)
		if err != nil {
			return nil, err
		}
		result[i] = MoneyAllocation{ID: value.ID, AmountMinor: amount}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}

func addReconciledAgreementTotal(total *CurrencySourceTotals, direction string, expected, actual int64) error {
	if total.Status != "complete" {
		return nil
	}
	switch direction {
	case calendariusmodels.FinancialChargeDirectionExpense:
		if err := checkedAdd(total.KnownExpectedMinor, expected); err != nil {
			return err
		}
		if err := checkedAdd(total.RecordedActualMinor, actual); err != nil {
			return err
		}
		return checkedAdd(total.EffectiveExpenseMinor, actual)
	case calendariusmodels.FinancialChargeDirectionIncome:
		if err := checkedAdd(total.KnownExpectedIncomeMinor, expected); err != nil {
			return err
		}
		if err := checkedAdd(total.RecordedActualIncomeMinor, actual); err != nil {
			return err
		}
		return checkedAdd(total.EffectiveIncomeMinor, actual)
	case calendariusmodels.FinancialChargeDirectionTransfer:
		return nil
	default:
		return errors.New("financial agreement charge direction is invalid")
	}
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
