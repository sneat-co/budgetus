package projection4budgetus

import (
	"fmt"
	"sort"

	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
)

type CombinedExpectedCurrencyOutlook struct {
	Currency         string `json:"currency"`
	IncomeMinor      *int64 `json:"incomeMinor,omitempty"`
	CommitmentsMinor *int64 `json:"commitmentsMinor,omitempty"`
	PositionMinor    *int64 `json:"positionMinor,omitempty"`
	Status           string `json:"status"`
	MatchingStatus   string `json:"matchingStatus"`
}

// CombineExpectedOutlook combines expected facts only. It never mixes planned,
// actual, or effective stages and does not claim that manual and owner facts
// have been reconciled.
func CombineExpectedOutlook(manual []ManualCurrencyOutlook, source []CurrencySourceTotals, manualComplete, sourceComplete bool) ([]CombinedExpectedCurrencyOutlook, error) {
	type values struct {
		manualIncome, manualExpense int64
		sourceIncome, sourceExpense int64
		sourceUsable                bool
	}
	byCurrency := make(map[string]*values, len(manual)+len(source))
	for _, item := range manual {
		value := byCurrency[item.Currency]
		if value == nil {
			value = &values{}
			byCurrency[item.Currency] = value
		}
		value.manualIncome, value.manualExpense = item.Expected.IncomeMinor, item.Expected.ExpenseMinor
	}
	for _, item := range source {
		value := byCurrency[item.Currency]
		if value == nil {
			value = &values{}
			byCurrency[item.Currency] = value
		}
		value.sourceUsable = item.Status == "complete" && item.KnownExpectedIncomeMinor != nil && item.KnownExpectedMinor != nil
		if value.sourceUsable {
			value.sourceIncome, value.sourceExpense = *item.KnownExpectedIncomeMinor, *item.KnownExpectedMinor
		}
	}
	currencies := make([]string, 0, len(byCurrency))
	for currency := range byCurrency {
		currencies = append(currencies, currency)
	}
	sort.Strings(currencies)
	result := make([]CombinedExpectedCurrencyOutlook, 0, len(currencies))
	for _, currency := range currencies {
		value := byCurrency[currency]
		item := CombinedExpectedCurrencyOutlook{Currency: currency, Status: "incomplete", MatchingStatus: "not_needed"}
		if !manualComplete || !sourceComplete || !value.sourceUsable && hasSourceCurrency(source, currency) {
			result = append(result, item)
			continue
		}
		income, err := safeExpectedSum(value.manualIncome, value.sourceIncome)
		if err != nil {
			return nil, fmt.Errorf("%s expected income: %w", currency, err)
		}
		expense, err := safeExpectedSum(value.manualExpense, value.sourceExpense)
		if err != nil {
			return nil, fmt.Errorf("%s expected commitments: %w", currency, err)
		}
		position := income - expense
		item.IncomeMinor, item.CommitmentsMinor, item.PositionMinor, item.Status = &income, &expense, &position, "complete"
		if value.manualIncome > 0 && value.sourceIncome > 0 || value.manualExpense > 0 && value.sourceExpense > 0 {
			item.MatchingStatus = "not_available"
		}
		result = append(result, item)
	}
	return result, nil
}

func hasSourceCurrency(source []CurrencySourceTotals, currency string) bool {
	for _, item := range source {
		if item.Currency == currency {
			return true
		}
	}
	return false
}

func safeExpectedSum(left, right int64) (int64, error) {
	if left < 0 || right < 0 || left > dbo4budgetus.MaxSafeMoneyMinor-right {
		return 0, fmt.Errorf("total exceeds the safe minor-unit range")
	}
	return left + right, nil
}
