package projection4budgetus

import (
	"fmt"
	"math/big"
	"sort"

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
		effect.Override = &SourceOverride{OverrideID: overrideID, Editable: true, Currency: effect.Currency}
		if effect.Kind == "expected" && effect.AmountMinor != nil || effect.Kind == "actual" && effect.Resolution == "reconciled" && effect.ExpectedMinor != nil {
			groups[groupKey{overrideID: overrideID, monthISO: effectMonthISO(*effect)}] = append(groups[groupKey{overrideID: overrideID, monthISO: effectMonthISO(*effect)}], i)
		}
		if current, ok := overrides[overrideID]; ok {
			target := current.TargetAmountMinor
			effect.Override.CurrentTargetMinor = &target
			if current.Currency != effect.Currency {
				projection.IncompleteReasons = append(projection.IncompleteReasons, "happening_override_currency_mismatch")
			}
		}
	}
	for key, indexes := range groups {
		var ownerTotal int64
		for _, index := range indexes {
			effect := &projection.Effects[index]
			ownerAmount := effect.AmountMinor
			if effect.Kind == "actual" {
				ownerAmount = effect.ExpectedMinor
			}
			if ownerAmount == nil || checkedAdd(&ownerTotal, *ownerAmount) != nil {
				return fmt.Errorf("owner monthly baseline is outside the supported range")
			}
		}
		for _, index := range indexes {
			suggested := ownerTotal
			projection.Effects[index].Override.SuggestedTargetMinor = &suggested
		}
		current, hasOverride := overrides[key.overrideID]
		if !hasOverride || current.Currency != projection.Effects[indexes[0]].Currency {
			continue
		}
		base, remainder := current.TargetAmountMinor/int64(len(indexes)), current.TargetAmountMinor%int64(len(indexes))
		var remainingOwner, remainingTarget int64
		for position, index := range indexes {
			effect := &projection.Effects[index]
			var ownerAmount int64
			if effect.Kind == "expected" {
				ownerAmount = *effect.AmountMinor
			} else {
				ownerAmount = *effect.ExpectedMinor
			}
			amount := base
			if int64(position) < remainder {
				amount++
			}
			effect.TargetExpectedMinor = &amount
			if effect.Kind == "expected" {
				effect.ExpectedMinor = &ownerAmount
				effect.ExpectedContactShares = append([]MoneyAllocation(nil), effect.ContactShares...)
				effect.ExpectedAssetShares = append([]MoneyAllocation(nil), effect.AssetShares...)
				effect.AmountMinor = &amount
				effect.ContactShares = reallocateSourceShares(effect.ContactShares, amount)
				effect.AssetShares = reallocateSourceShares(effect.AssetShares, amount)
				if err := checkedAdd(&remainingOwner, ownerAmount); err != nil {
					return err
				}
				if err := checkedAdd(&remainingTarget, amount); err != nil {
					return err
				}
			} else {
				effect.TargetExpectedContactShares = reallocateSourceShares(effect.ExpectedContactShares, amount)
				effect.TargetExpectedAssetShares = reallocateSourceShares(effect.ExpectedAssetShares, amount)
			}
		}
		knownDelta := current.TargetAmountMinor - ownerTotal
		effectiveDelta := remainingTarget - remainingOwner
		currency := projection.Effects[indexes[0]].Currency
		if total := totals[currency]; total != nil {
			if total.KnownExpectedMinor != nil {
				if err := checkedAdjust(total.KnownExpectedMinor, knownDelta); err != nil {
					return err
				}
			}
			if total.EffectiveExpenseMinor != nil {
				if err := checkedAdjust(total.EffectiveExpenseMinor, effectiveDelta); err != nil {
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
	type part struct {
		id        string
		amount    int64
		remainder *big.Int
	}
	ordered := append([]MoneyAllocation(nil), existing...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].ID < ordered[j].ID })
	totalWeight := new(big.Int)
	for _, allocation := range ordered {
		totalWeight.Add(totalWeight, big.NewInt(allocation.AmountMinor))
	}
	if totalWeight.Sign() <= 0 {
		return equalAllocations(allocationIDs(ordered), total)
	}
	parts := make([]part, len(ordered))
	var allocated int64
	for i, allocation := range ordered {
		q, r := new(big.Int), new(big.Int)
		q.QuoRem(new(big.Int).Mul(big.NewInt(total), big.NewInt(allocation.AmountMinor)), totalWeight, r)
		parts[i] = part{id: allocation.ID, amount: q.Int64(), remainder: r}
		allocated += parts[i].amount
	}
	byRemainder := append([]part(nil), parts...)
	sort.SliceStable(byRemainder, func(i, j int) bool {
		if c := byRemainder[i].remainder.Cmp(byRemainder[j].remainder); c != 0 {
			return c > 0
		}
		return byRemainder[i].id < byRemainder[j].id
	})
	add := map[string]int64{}
	for i := int64(0); i < total-allocated; i++ {
		add[byRemainder[i].id]++
	}
	result := make([]MoneyAllocation, len(parts))
	for i, item := range parts {
		result[i] = MoneyAllocation{ID: item.id, AmountMinor: item.amount + add[item.id]}
	}
	return result
}

func allocationIDs(values []MoneyAllocation) []string {
	result := make([]string, len(values))
	for i := range values {
		result[i] = values[i].ID
	}
	return result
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
func AddAssetRenewals(projection *SourceProjection, spaceID string, renewals []FinancialRenewalItem, overrides map[string]dbo4budgetus.BudgetOverrideDbo) error {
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
			Override: &SourceOverride{OverrideID: overrideID, Editable: renewal.TemporalBasis != "recorded_overdue"}, TemporalBasis: renewal.TemporalBasis,
		}
		if effect.Title == "" {
			effect.Title = renewal.Kind
		}
		if renewal.TemporalBasis == "recorded_overdue" {
			effect.Override.UnavailableReason = "recorded_overdue_is_not_payment_evidence"
			projection.Effects = append(projection.Effects, effect)
			continue
		}
		var amount int64
		if renewal.Amount != nil {
			amount, effect.Currency = int64(renewal.Amount.Value), string(renewal.Amount.Currency)
			effect.Override.Currency = effect.Currency
			suggested := amount
			effect.Override.SuggestedTargetMinor = &suggested
			ownerAmount := amount
			effect.ExpectedMinor = &ownerAmount
		}
		if current, ok := overrides[overrideID]; ok && renewal.TemporalBasis != "recorded_overdue" {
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
