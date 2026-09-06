package projection4budgetus

import (
	"fmt"
	"sort"

	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
)

// ApplyHappeningOverrides applies Budgetus-owned series targets to projected
// Calendarius expectations while retaining the owner baseline on each effect.
func ApplyHappeningOverrides(projection *SourceProjection, overrides map[string]dbo4budgetus.BudgetOverrideDbo) error {
	totals := make(map[string]*CurrencySourceTotals, len(projection.Totals))
	for i := range projection.Totals {
		totals[projection.Totals[i].Currency] = &projection.Totals[i]
	}
	type groupKey struct{ overrideID, monthISO string }
	groups := make(map[groupKey][]int)
	for i := range projection.Effects {
		effect := &projection.Effects[i]
		if effect.Source.HappeningID == "" || effect.Source.PriceID == "" {
			continue
		}
		overrideID := dbo4budgetus.NewHappeningSeriesOverrideID(effect.Source.HappeningID, effect.Source.PriceID)
		effect.Override = &SourceOverride{OverrideID: overrideID, Editable: true}
		current, ok := overrides[overrideID]
		if !ok {
			continue
		}
		target := current.TargetAmountMinor
		effect.Override.CurrentTargetMinor = &target
		if current.Currency != effect.Currency {
			projection.IncompleteReasons = append(projection.IncompleteReasons, "happening_override_currency_mismatch")
			continue
		}
		if effect.Kind != "expected" || effect.AmountMinor == nil {
			continue
		}
		groups[groupKey{overrideID: overrideID, monthISO: effectMonthISO(*effect)}] = append(groups[groupKey{overrideID: overrideID, monthISO: effectMonthISO(*effect)}], i)
	}
	for key, indexes := range groups {
		current := overrides[key.overrideID]
		base, remainder := current.TargetAmountMinor/int64(len(indexes)), current.TargetAmountMinor%int64(len(indexes))
		var ownerTotal int64
		for position, index := range indexes {
			effect := &projection.Effects[index]
			ownerAmount := *effect.AmountMinor
			if err := checkedAdd(&ownerTotal, ownerAmount); err != nil {
				return err
			}
			effect.ExpectedMinor = &ownerAmount
			amount := base
			if int64(position) < remainder {
				amount++
			}
			effect.AmountMinor = &amount
			effect.ContactShares = reallocateSourceShares(effect.ContactShares, amount)
			effect.AssetShares = reallocateSourceShares(effect.AssetShares, amount)
		}
		delta := current.TargetAmountMinor - ownerTotal
		currency := projection.Effects[indexes[0]].Currency
		if total := totals[currency]; total != nil {
			if total.KnownExpectedMinor != nil {
				if err := checkedAdjust(total.KnownExpectedMinor, delta); err != nil {
					return err
				}
			}
			if total.EffectiveExpenseMinor != nil {
				if err := checkedAdjust(total.EffectiveExpenseMinor, delta); err != nil {
					return err
				}
			}
		}
	}
	sort.Strings(projection.IncompleteReasons)
	return populateSourceSummaries(projection)
}

func reallocateSourceShares(existing []MoneyAllocation, total int64) []MoneyAllocation {
	if len(existing) == 0 {
		return existing
	}
	ids := make([]string, len(existing))
	for i := range existing {
		ids[i] = existing[i].ID
	}
	return equalAllocations(ids, total)
}

func checkedAdjust(total *int64, delta int64) error {
	if delta >= 0 {
		return checkedAdd(total, delta)
	}
	if *total < -delta {
		return fmt.Errorf("money total underflow")
	}
	*total += delta
	return nil
}

// AddAssetRenewals adds Assetus-owned dated renewal facts. A Budgetus override
// is an explicit planning assumption; the source renewal itself is never copied.
func AddAssetRenewals(projection *SourceProjection, spaceID string, renewals []dto4assetus.RenewalItem, overrides map[string]dbo4budgetus.BudgetOverrideDbo) error {
	totals := make(map[string]int, len(projection.Totals))
	for i := range projection.Totals {
		totals[projection.Totals[i].Currency] = i
	}
	for _, renewal := range renewals {
		overrideID := fmt.Sprintf("asset-renewal:%s:%s:%s", renewal.AssetID, renewal.Kind, renewal.DueOn)
		effect := SourceEffect{
			EffectID: "assetus:" + overrideID, Kind: "expected", Resolution: "excluded",
			Title: renewal.AssetName, PeriodStartDate: renewal.DueOn, PeriodEndDate: renewal.DueOn,
			Owner:             SourceOwner{ExtensionID: "assetus", EntityType: "asset", EntityID: renewal.AssetID, SpaceID: spaceID},
			AttributionStatus: "complete", AssetShares: []MoneyAllocation{},
			Override: &SourceOverride{OverrideID: overrideID, Editable: true},
		}
		if effect.Title == "" {
			effect.Title = renewal.Kind
		}
		var amount int64
		if renewal.Amount != nil {
			amount, effect.Currency = int64(renewal.Amount.Value), string(renewal.Amount.Currency)
			ownerAmount := amount
			effect.ExpectedMinor = &ownerAmount
		}
		if current, ok := overrides[overrideID]; ok {
			target := current.TargetAmountMinor
			effect.Override.CurrentTargetMinor = &target
			if effect.Currency != "" && effect.Currency != current.Currency {
				projection.IncompleteReasons = append(projection.IncompleteReasons, "asset_override_currency_mismatch")
				projection.Effects = append(projection.Effects, effect)
				continue
			}
			amount, effect.Currency = target, current.Currency
		}
		if effect.Currency == "" {
			projection.Effects = append(projection.Effects, effect)
			continue
		}
		if !supportedSourceCurrency(effect.Currency) {
			projection.IncompleteReasons = append(projection.IncompleteReasons, "unsupported_asset_currency")
			effect.AmountMinor = nil
			projection.Effects = append(projection.Effects, effect)
			continue
		}
		if amount < 0 || amount > dbo4budgetus.MaxSafeMoneyMinor {
			return fmt.Errorf("asset renewal amount is outside the supported range")
		}
		effect.AmountMinor, effect.Resolution = &amount, "expected"
		effect.AssetShares = []MoneyAllocation{{ID: renewal.AssetID, AmountMinor: amount}}
		totalIndex, found := totals[effect.Currency]
		if !found {
			zeroExpected, zeroActual, zeroEffective := int64(0), int64(0), int64(0)
			projection.Totals = append(projection.Totals, CurrencySourceTotals{Currency: effect.Currency, KnownExpectedMinor: &zeroExpected, RecordedActualMinor: &zeroActual, EffectiveExpenseMinor: &zeroEffective, Status: "complete"})
			totalIndex = len(projection.Totals) - 1
			totals[effect.Currency] = totalIndex
		}
		total := &projection.Totals[totalIndex]
		if total.KnownExpectedMinor != nil {
			if err := checkedAdd(total.KnownExpectedMinor, amount); err != nil {
				return err
			}
		}
		if total.EffectiveExpenseMinor != nil {
			if err := checkedAdd(total.EffectiveExpenseMinor, amount); err != nil {
				return err
			}
		}
		projection.Effects = append(projection.Effects, effect)
	}
	sort.Slice(projection.Totals, func(i, j int) bool { return projection.Totals[i].Currency < projection.Totals[j].Currency })
	sort.Strings(projection.IncompleteReasons)
	return populateSourceSummaries(projection)
}

func supportedSourceCurrency(currency string) bool {
	return currency == "EUR" || currency == "GBP" || currency == "USD"
}
