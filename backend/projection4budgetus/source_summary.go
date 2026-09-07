package projection4budgetus

import (
	"errors"
	"sort"
	"time"
)

type sourceSummaryAccumulator struct {
	months   map[string]*SourcePeriodTotals
	contacts map[string]*sourceAttributionAccumulator
	assets   map[string]*sourceAttributionAccumulator
}

type sourceAttributionAccumulator struct {
	total  SourceAttributionTotals
	months map[string]*SourcePeriodTotals
}

func populateSourceSummaries(projection *SourceProjection) error {
	byCurrency := make(map[string]*sourceSummaryAccumulator, len(projection.Totals))
	for i := range projection.Totals {
		total := &projection.Totals[i]
		if total.RecordedActualMinor == nil {
			zero := int64(0)
			total.RecordedActualMinor = &zero
		}
		total.Months = make([]SourcePeriodTotals, 0)
		total.Contacts = make([]SourceAttributionTotals, 0)
		total.Assets = make([]SourceAttributionTotals, 0)
		byCurrency[total.Currency] = &sourceSummaryAccumulator{months: make(map[string]*SourcePeriodTotals), contacts: make(map[string]*sourceAttributionAccumulator), assets: make(map[string]*sourceAttributionAccumulator)}
	}
	contactAttributionIncomplete := make(map[string]bool)
	assetAttributionIncomplete := make(map[string]bool)
	for _, effect := range projection.Effects {
		acc := byCurrency[effect.Currency]
		if acc == nil {
			continue
		}
		monthISO := effectMonthISO(effect)
		if monthISO != "" {
			month := sourceMonth(acc.months, monthISO)
			if err := addEffectAmounts(month, effect); err != nil {
				return err
			}
		}
		if effect.ContactAttributionStatus == "incomplete" || effect.ExpectedContactAttributionStatus == "incomplete" {
			contactAttributionIncomplete[effect.Currency] = true
		}
		if effect.AssetAttributionStatus == "incomplete" || effect.ExpectedAssetAttributionStatus == "incomplete" {
			assetAttributionIncomplete[effect.Currency] = true
		}
		expectedContacts := effect.ExpectedContactShares
		if len(effect.TargetExpectedContactShares) > 0 {
			expectedContacts = effect.TargetExpectedContactShares
		}
		if effect.Kind == "expected" {
			expectedContacts = effect.ContactShares
		}
		if err := addAttributionAmounts(acc.contacts, expectedContacts, nil, effect, monthISO); err != nil {
			return err
		}
		if effect.Kind == "actual" {
			if err := addAttributionAmounts(acc.contacts, nil, effect.ContactShares, effect, monthISO); err != nil {
				return err
			}
		}
		expectedAssets := effect.ExpectedAssetShares
		if len(effect.TargetExpectedAssetShares) > 0 {
			expectedAssets = effect.TargetExpectedAssetShares
		}
		if effect.Kind == "expected" {
			expectedAssets = effect.AssetShares
		}
		if err := addAttributionAmounts(acc.assets, expectedAssets, nil, effect, monthISO); err != nil {
			return err
		}
		if effect.Kind == "actual" {
			if err := addAttributionAmounts(acc.assets, nil, effect.AssetShares, effect, monthISO); err != nil {
				return err
			}
		}
	}
	for i := range projection.Totals {
		total := &projection.Totals[i]
		acc := byCurrency[total.Currency]
		total.Months = sortedSourceMonths(acc.months, total.Status)
		total.Contacts = sortedSourceAttributions(acc.contacts, total.Status, contactAttributionIncomplete[total.Currency])
		total.Assets = sortedSourceAttributions(acc.assets, total.Status, assetAttributionIncomplete[total.Currency])
		var largest int64 = -1
		for _, month := range total.Months {
			if month.EffectiveExpenseMinor != nil && *month.EffectiveExpenseMinor > largest {
				largest = *month.EffectiveExpenseMinor
				total.MostExpensiveMonthISO = month.MonthISO
			}
		}
	}
	return nil
}

func effectMonthISO(effect SourceEffect) string {
	if len(effect.PeriodStartDate) >= 7 {
		if _, err := time.Parse("2006-01", effect.PeriodStartDate[:7]); err == nil {
			return effect.PeriodStartDate[:7]
		}
	}
	if timestamp, err := time.Parse(time.RFC3339, effect.BasisDate); err == nil {
		return timestamp.UTC().Format("2006-01")
	}
	if len(effect.BasisDate) >= 7 {
		if _, err := time.Parse("2006-01", effect.BasisDate[:7]); err == nil {
			return effect.BasisDate[:7]
		}
	}
	return ""
}

func sourceMonth(target map[string]*SourcePeriodTotals, monthISO string) *SourcePeriodTotals {
	month := target[monthISO]
	if month == nil {
		zeroExpected, zeroActual, zeroEffective, zeroExpectedIncome, zeroActualIncome, zeroEffectiveIncome := int64(0), int64(0), int64(0), int64(0), int64(0), int64(0)
		month = &SourcePeriodTotals{MonthISO: monthISO, KnownExpectedMinor: &zeroExpected, RecordedActualMinor: &zeroActual, EffectiveExpenseMinor: &zeroEffective, KnownExpectedIncomeMinor: &zeroExpectedIncome, RecordedActualIncomeMinor: &zeroActualIncome, EffectiveIncomeMinor: &zeroEffectiveIncome, Status: "complete"}
		target[monthISO] = month
	}
	return month
}

func addEffectAmounts(target *SourcePeriodTotals, effect SourceEffect) error {
	expected := effect.ExpectedMinor
	if effect.TargetExpectedMinor != nil {
		expected = effect.TargetExpectedMinor
	}
	if effect.Kind == "expected" {
		expected = effect.AmountMinor
	}
	if expected != nil && effect.Direction == "income" {
		if err := checkedAdd(target.KnownExpectedIncomeMinor, *expected); err != nil {
			return err
		}
	} else if expected != nil && effect.Direction != "transfer" {
		if err := checkedAdd(target.KnownExpectedMinor, *expected); err != nil {
			return err
		}
	}
	if effect.Kind == "actual" && effect.AmountMinor != nil && effect.Direction == "income" {
		if err := checkedAdd(target.RecordedActualIncomeMinor, *effect.AmountMinor); err != nil {
			return err
		}
	} else if effect.Kind == "actual" && effect.AmountMinor != nil && effect.Direction != "transfer" {
		if err := checkedAdd(target.RecordedActualMinor, *effect.AmountMinor); err != nil {
			return err
		}
	}
	if effect.AmountMinor != nil && (effect.Kind == "expected" && effect.Resolution == "expected" || effect.Kind == "actual" && (effect.Resolution == "reconciled" || effect.Resolution == "not_applicable")) {
		if effect.Direction == "income" {
			if err := checkedAdd(target.EffectiveIncomeMinor, *effect.AmountMinor); err != nil {
				return err
			}
		} else if effect.Direction != "transfer" {
			if err := checkedAdd(target.EffectiveExpenseMinor, *effect.AmountMinor); err != nil {
				return err
			}
		}
	}
	return nil
}

func addAttributionAmounts(target map[string]*sourceAttributionAccumulator, expected, actual []MoneyAllocation, effect SourceEffect, monthISO string) error {
	for _, values := range []struct {
		allocations []MoneyAllocation
		expected    bool
	}{{expected, true}, {actual, false}} {
		for _, allocation := range values.allocations {
			acc := target[allocation.ID]
			if acc == nil {
				zeroExpected, zeroActual, zeroEffective, zeroExpectedIncome, zeroActualIncome, zeroEffectiveIncome := int64(0), int64(0), int64(0), int64(0), int64(0), int64(0)
				acc = &sourceAttributionAccumulator{total: SourceAttributionTotals{ID: allocation.ID, KnownExpectedMinor: &zeroExpected, RecordedActualMinor: &zeroActual, EffectiveExpenseMinor: &zeroEffective, KnownExpectedIncomeMinor: &zeroExpectedIncome, RecordedActualIncomeMinor: &zeroActualIncome, EffectiveIncomeMinor: &zeroEffectiveIncome, Status: "complete"}, months: make(map[string]*SourcePeriodTotals)}
				target[allocation.ID] = acc
			}
			month := sourceMonth(acc.months, monthISO)
			if values.expected {
				if effect.Direction == "transfer" {
					continue
				}
				if effect.Direction == "income" {
					if err := checkedAdd(acc.total.KnownExpectedIncomeMinor, allocation.AmountMinor); err != nil {
						return err
					}
					if err := checkedAdd(month.KnownExpectedIncomeMinor, allocation.AmountMinor); err != nil {
						return err
					}
					if effect.Kind == "expected" && effect.Resolution == "expected" {
						if err := checkedAdd(acc.total.EffectiveIncomeMinor, allocation.AmountMinor); err != nil {
							return err
						}
						if err := checkedAdd(month.EffectiveIncomeMinor, allocation.AmountMinor); err != nil {
							return err
						}
					}
					continue
				}
				if err := checkedAdd(acc.total.KnownExpectedMinor, allocation.AmountMinor); err != nil {
					return err
				}
				if err := checkedAdd(month.KnownExpectedMinor, allocation.AmountMinor); err != nil {
					return err
				}
				if effect.Kind == "expected" && effect.Resolution == "expected" {
					if err := checkedAdd(acc.total.EffectiveExpenseMinor, allocation.AmountMinor); err != nil {
						return err
					}
					if err := checkedAdd(month.EffectiveExpenseMinor, allocation.AmountMinor); err != nil {
						return err
					}
				}
			} else {
				if effect.Direction == "transfer" {
					continue
				}
				if effect.Direction == "income" {
					if err := checkedAdd(acc.total.RecordedActualIncomeMinor, allocation.AmountMinor); err != nil {
						return err
					}
					if err := checkedAdd(month.RecordedActualIncomeMinor, allocation.AmountMinor); err != nil {
						return err
					}
					if effect.Resolution == "reconciled" || effect.Resolution == "not_applicable" {
						if err := checkedAdd(acc.total.EffectiveIncomeMinor, allocation.AmountMinor); err != nil {
							return err
						}
						if err := checkedAdd(month.EffectiveIncomeMinor, allocation.AmountMinor); err != nil {
							return err
						}
					}
					continue
				}
				if err := checkedAdd(acc.total.RecordedActualMinor, allocation.AmountMinor); err != nil {
					return err
				}
				if err := checkedAdd(month.RecordedActualMinor, allocation.AmountMinor); err != nil {
					return err
				}
				if effect.Resolution == "reconciled" || effect.Resolution == "not_applicable" {
					if err := checkedAdd(acc.total.EffectiveExpenseMinor, allocation.AmountMinor); err != nil {
						return err
					}
					if err := checkedAdd(month.EffectiveExpenseMinor, allocation.AmountMinor); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

func sortedSourceMonths(values map[string]*SourcePeriodTotals, status string) []SourcePeriodTotals {
	result := make([]SourcePeriodTotals, 0, len(values))
	for _, value := range values {
		copy := *value
		if status != "complete" {
			copy.Status, copy.KnownExpectedMinor, copy.EffectiveExpenseMinor, copy.KnownExpectedIncomeMinor, copy.EffectiveIncomeMinor = "incomplete", nil, nil, nil, nil
		}
		result = append(result, copy)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].MonthISO < result[j].MonthISO })
	return result
}

func sortedSourceAttributions(values map[string]*sourceAttributionAccumulator, currencyStatus string, attributionIncomplete bool) []SourceAttributionTotals {
	result := make([]SourceAttributionTotals, 0, len(values))
	for _, value := range values {
		copy := value.total
		status := currencyStatus
		if attributionIncomplete {
			status = "incomplete"
		}
		copy.Status = status
		copy.Months = sortedSourceMonths(value.months, status)
		if status != "complete" {
			copy.KnownExpectedMinor, copy.EffectiveExpenseMinor, copy.KnownExpectedIncomeMinor, copy.EffectiveIncomeMinor = nil, nil, nil, nil
		}
		result = append(result, copy)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

func ApplyRegularMonthlySummary(projection *SourceProjection, fromMonthISO string, months int) error {
	start, err := time.Parse("2006-01", fromMonthISO)
	if err != nil || months < 1 || months > 12 {
		return errors.New("invalid regular summary window")
	}
	byCurrencyMonth := make(map[string]map[string]int64)
	contactMonths := make(map[string]map[string]map[string]int64)
	assetMonths := make(map[string]map[string]map[string]int64)
	for _, effect := range projection.Effects {
		if effect.Direction == "income" || effect.Direction == "transfer" || !effect.Regular || effect.AmountMinor == nil || (effect.Kind != "expected" || effect.Resolution != "expected") && (effect.Kind != "actual" || effect.Resolution != "reconciled") {
			continue
		}
		monthISO := effectMonthISO(effect)
		if monthISO == "" {
			continue
		}
		if byCurrencyMonth[effect.Currency] == nil {
			byCurrencyMonth[effect.Currency] = make(map[string]int64)
		}
		value := byCurrencyMonth[effect.Currency][monthISO]
		if err := checkedAdd(&value, *effect.AmountMinor); err != nil {
			return err
		}
		byCurrencyMonth[effect.Currency][monthISO] = value
		contacts, assets := effect.ContactShares, effect.AssetShares
		if effect.Kind == "actual" {
			contacts, assets = effect.ContactShares, effect.AssetShares
		}
		if err := addRegularAllocations(contactMonths, effect.Currency, monthISO, contacts); err != nil {
			return err
		}
		if err := addRegularAllocations(assetMonths, effect.Currency, monthISO, assets); err != nil {
			return err
		}
	}
	for i := range projection.Totals {
		total := &projection.Totals[i]
		if total.Status != "complete" {
			continue
		}
		var baseline int64
		consistent := true
		for offset := 0; offset < months; offset++ {
			value := byCurrencyMonth[total.Currency][start.AddDate(0, offset, 0).Format("2006-01")]
			if offset == 0 {
				baseline = value
			} else if value != baseline {
				consistent = false
			}
		}
		if consistent {
			total.RegularMonthlyMinor = &baseline
		}
		setRegularAttributionTotals(total.Contacts, contactMonths[total.Currency], start, months)
		setRegularAttributionTotals(total.Assets, assetMonths[total.Currency], start, months)
	}
	return nil
}

func addRegularAllocations(target map[string]map[string]map[string]int64, currency, monthISO string, allocations []MoneyAllocation) error {
	if target[currency] == nil {
		target[currency] = make(map[string]map[string]int64)
	}
	for _, allocation := range allocations {
		if target[currency][allocation.ID] == nil {
			target[currency][allocation.ID] = make(map[string]int64)
		}
		value := target[currency][allocation.ID][monthISO]
		if err := checkedAdd(&value, allocation.AmountMinor); err != nil {
			return err
		}
		target[currency][allocation.ID][monthISO] = value
	}
	return nil
}

func setRegularAttributionTotals(totals []SourceAttributionTotals, values map[string]map[string]int64, start time.Time, months int) {
	for i := range totals {
		if totals[i].Status != "complete" {
			continue
		}
		var baseline int64
		consistent := true
		for offset := 0; offset < months; offset++ {
			value := values[totals[i].ID][start.AddDate(0, offset, 0).Format("2006-01")]
			if offset == 0 {
				baseline = value
			} else if value != baseline {
				consistent = false
			}
		}
		if consistent {
			totals[i].RegularMonthlyMinor = &baseline
		}
	}
}

func ActualBillEffects(projection SourceProjection) []SourceEffect {
	result := make([]SourceEffect, 0)
	for _, effect := range projection.Effects {
		if effect.Kind == "actual" {
			result = append(result, effect)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].BasisDate != result[j].BasisDate {
			return result[i].BasisDate > result[j].BasisDate
		}
		return result[i].BillID < result[j].BillID
	})
	return result
}

func TopExpenseEffects(projection SourceProjection, limit int) []SourceEffect {
	byCurrency := make(map[string][]SourceEffect)
	for _, effect := range projection.Effects {
		if effect.Direction != "income" && effect.Direction != "transfer" && effect.AmountMinor != nil && (effect.Kind == "expected" && effect.Resolution == "expected" || effect.Kind == "actual" && (effect.Resolution == "reconciled" || effect.Resolution == "not_applicable")) {
			byCurrency[effect.Currency] = append(byCurrency[effect.Currency], effect)
		}
	}
	currencies := make([]string, 0, len(byCurrency))
	for currency := range byCurrency {
		currencies = append(currencies, currency)
	}
	sort.Strings(currencies)
	result := make([]SourceEffect, 0, len(projection.Effects))
	for _, currency := range currencies {
		items := byCurrency[currency]
		sort.Slice(items, func(i, j int) bool {
			if *items[i].AmountMinor != *items[j].AmountMinor {
				return *items[i].AmountMinor > *items[j].AmountMinor
			}
			return items[i].Title < items[j].Title
		})
		if limit >= 0 && len(items) > limit {
			items = items[:limit]
		}
		result = append(result, items...)
	}
	return result
}

func WithholdSourceTotals(projection *SourceProjection) {
	for i := range projection.Totals {
		total := &projection.Totals[i]
		total.Status, total.KnownExpectedMinor, total.EffectiveExpenseMinor, total.KnownExpectedIncomeMinor, total.EffectiveIncomeMinor, total.RegularMonthlyMinor, total.MostExpensiveMonthISO = "incomplete", nil, nil, nil, nil, nil, ""
		for monthIndex := range total.Months {
			total.Months[monthIndex].Status, total.Months[monthIndex].KnownExpectedMinor, total.Months[monthIndex].EffectiveExpenseMinor, total.Months[monthIndex].KnownExpectedIncomeMinor, total.Months[monthIndex].EffectiveIncomeMinor = "incomplete", nil, nil, nil, nil
		}
		for _, values := range [][]SourceAttributionTotals{total.Contacts, total.Assets} {
			for attributionIndex := range values {
				values[attributionIndex].Status, values[attributionIndex].KnownExpectedMinor, values[attributionIndex].EffectiveExpenseMinor, values[attributionIndex].KnownExpectedIncomeMinor, values[attributionIndex].EffectiveIncomeMinor = "incomplete", nil, nil, nil, nil
				for monthIndex := range values[attributionIndex].Months {
					values[attributionIndex].Months[monthIndex].Status, values[attributionIndex].Months[monthIndex].KnownExpectedMinor, values[attributionIndex].Months[monthIndex].EffectiveExpenseMinor, values[attributionIndex].Months[monthIndex].KnownExpectedIncomeMinor, values[attributionIndex].Months[monthIndex].EffectiveIncomeMinor = "incomplete", nil, nil, nil, nil
				}
			}
		}
	}
}
