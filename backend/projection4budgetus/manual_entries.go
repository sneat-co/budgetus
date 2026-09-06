package projection4budgetus

import (
	"fmt"
	"sort"
	"time"

	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
)

const MaxManualForecastMonths = 120

type ManualEntryWindow struct {
	FromMonth string
	Months    int
}

type ManualStateTotals struct {
	IncomeMinor         int64 `json:"incomeMinor"`
	ExpenseMinor        int64 `json:"expenseMinor"`
	LikelyPositionMinor int64 `json:"likelyPositionMinor"`
}

type ManualStateOutlook struct {
	Planned  ManualStateTotals `json:"planned"`
	Expected ManualStateTotals `json:"expected"`
	Actual   ManualStateTotals `json:"actual"`
}

type ManualMonthOutlook struct {
	MonthISO string `json:"monthISO"`
	ManualStateOutlook
}

type ManualAttributionOutlook struct {
	ID string `json:"id"`
	ManualStateOutlook
	Months []ManualMonthOutlook `json:"months,omitempty"`
}

type ManualCurrencyOutlook struct {
	Currency string `json:"currency"`
	ManualStateOutlook
	Months   []ManualMonthOutlook       `json:"months,omitempty"`
	Contacts []ManualAttributionOutlook `json:"contacts,omitempty"`
	Assets   []ManualAttributionOutlook `json:"assets,omitempty"`
}

// ProjectManualEntries projects only user-authored Budgetus entry facts.
// Expected, planned and actual evidence remain separate; no state is reconciled
// or summed with another here.
func ProjectManualEntries(entries []dbo4budgetus.EntrySnapshot, window ManualEntryWindow) ([]ManualCurrencyOutlook, error) {
	windowStart, err := parseManualMonth(window.FromMonth)
	if err != nil {
		return nil, fmt.Errorf("invalid manual entry window: %w", err)
	}
	if window.Months < 1 || window.Months > MaxManualForecastMonths {
		return nil, fmt.Errorf("manual entry window months must be from 1 through %d", MaxManualForecastMonths)
	}
	if lastMonth := windowStart.AddDate(0, window.Months-1, 0); lastMonth.Year() > 9999 {
		return nil, fmt.Errorf("manual entry window must end by 9999-12")
	}

	type currencyAccumulator struct {
		manualBreakdownAccumulator
		contacts map[string]*manualBreakdownAccumulator
		assets   map[string]*manualBreakdownAccumulator
	}
	byCurrency := make(map[string]*currencyAccumulator)
	for i, entry := range entries {
		// Archived entries have no financial effect. Ignore their legacy payload
		// before validation, matching the client behavior being replaced.
		if entry.Archived {
			continue
		}
		if err := entry.Validate(); err != nil {
			return nil, fmt.Errorf("manual entry %d is invalid: %w", i, err)
		}
		occurrences, err := manualEntryOccurrences(entry, windowStart, window.Months)
		if err != nil {
			return nil, fmt.Errorf("manual entry %d occurrence count: %w", i, err)
		}
		if len(occurrences) == 0 {
			continue
		}
		acc := byCurrency[entry.Currency]
		if acc == nil {
			acc = &currencyAccumulator{manualBreakdownAccumulator: manualBreakdownAccumulator{months: make(map[string]*ManualStateOutlook)}, contacts: make(map[string]*manualBreakdownAccumulator), assets: make(map[string]*manualBreakdownAccumulator)}
			byCurrency[entry.Currency] = acc
		}
		for _, occurrence := range occurrences {
			monthISO := occurrence.Format("2006-01")
			if err := addManualBreakdownAmount(&acc.manualBreakdownAccumulator, monthISO, entry.State, entry.Direction, entry.AmountMinor); err != nil {
				return nil, fmt.Errorf("manual entry %d currency total: %w", i, err)
			}
			if err := addManualAllocations(acc.contacts, entry.Allocations.Contacts, entry, monthISO); err != nil {
				return nil, fmt.Errorf("manual entry %d contact attribution: %w", i, err)
			}
			if err := addManualAllocations(acc.assets, entry.Allocations.Assets, entry, monthISO); err != nil {
				return nil, fmt.Errorf("manual entry %d asset attribution: %w", i, err)
			}
		}
	}

	currencies := make([]string, 0, len(byCurrency))
	for currency := range byCurrency {
		currencies = append(currencies, currency)
	}
	sort.Strings(currencies)
	result := make([]ManualCurrencyOutlook, 0, len(currencies))
	for _, currency := range currencies {
		acc := byCurrency[currency]
		result = append(result, ManualCurrencyOutlook{
			Currency:           currency,
			ManualStateOutlook: acc.states,
			Months:             sortedManualMonths(acc.months),
			Contacts:           sortedManualAttributions(acc.contacts),
			Assets:             sortedManualAttributions(acc.assets),
		})
	}
	return result, nil
}

func manualEntryOccurrences(entry dbo4budgetus.EntrySnapshot, windowStart time.Time, months int) ([]time.Time, error) {
	start, err := time.Parse("2006-01-02", entry.StartDate)
	if err != nil {
		return nil, err
	}
	var end time.Time
	if entry.EndDate != "" {
		end, err = time.Parse("2006-01-02", entry.EndDate)
		if err != nil {
			return nil, err
		}
	}
	result := make([]time.Time, 0, months)
	for offset := 0; offset < months; offset++ {
		month := windowStart.AddDate(0, offset, 0)
		if month.Before(time.Date(start.Year(), start.Month(), 1, 0, 0, 0, 0, time.UTC)) {
			continue
		}
		if entry.Frequency == "once" && (month.Year() != start.Year() || month.Month() != start.Month()) {
			continue
		}
		day := start.Day()
		lastDay := month.AddDate(0, 1, -1).Day()
		if day > lastDay {
			day = lastDay
		}
		occurrence := time.Date(month.Year(), month.Month(), day, 0, 0, 0, 0, time.UTC)
		if occurrence.Before(start) || (!end.IsZero() && occurrence.After(end)) {
			continue
		}
		result = append(result, occurrence)
	}
	return result, nil
}

func parseManualMonth(value string) (time.Time, error) {
	if len(value) != 7 {
		return time.Time{}, fmt.Errorf("from month must be YYYY-MM")
	}
	month, err := time.Parse("2006-01", value)
	if err != nil || month.Year() < 1900 || month.Year() > 9999 || month.Format("2006-01") != value {
		return time.Time{}, fmt.Errorf("from month must be a real month from 1900-01 through 9999-12")
	}
	return month, nil
}

type manualBreakdownAccumulator struct {
	states ManualStateOutlook
	months map[string]*ManualStateOutlook
}

func addManualAllocations(target map[string]*manualBreakdownAccumulator, allocations []dbo4budgetus.Allocation, entry dbo4budgetus.EntrySnapshot, monthISO string) error {
	for _, allocation := range allocations {
		breakdown := target[allocation.ID]
		if breakdown == nil {
			breakdown = &manualBreakdownAccumulator{months: make(map[string]*ManualStateOutlook)}
			target[allocation.ID] = breakdown
		}
		if err := addManualBreakdownAmount(breakdown, monthISO, entry.State, entry.Direction, allocation.AmountMinor); err != nil {
			return err
		}
	}
	return nil
}

func addManualBreakdownAmount(outlook *manualBreakdownAccumulator, monthISO, state, direction string, amount int64) error {
	if err := addManualAmount(&outlook.states, state, direction, amount); err != nil {
		return err
	}
	month := outlook.months[monthISO]
	if month == nil {
		month = new(ManualStateOutlook)
		outlook.months[monthISO] = month
	}
	return addManualAmount(month, state, direction, amount)
}

func addManualAmount(outlook *ManualStateOutlook, state, direction string, amount int64) error {
	var totals *ManualStateTotals
	switch state {
	case "planned":
		totals = &outlook.Planned
	case "expected":
		totals = &outlook.Expected
	case "actual":
		totals = &outlook.Actual
	default:
		return fmt.Errorf("unsupported state %q", state)
	}
	var err error
	if direction == "income" {
		totals.IncomeMinor, err = checkedManualSum(totals.IncomeMinor, amount)
	} else if direction == "expense" {
		totals.ExpenseMinor, err = checkedManualSum(totals.ExpenseMinor, amount)
	} else {
		return fmt.Errorf("unsupported direction %q", direction)
	}
	if err != nil {
		return err
	}
	totals.LikelyPositionMinor = totals.IncomeMinor - totals.ExpenseMinor
	return nil
}

func checkedManualProduct(amount, count int64) (int64, error) {
	if amount <= 0 || count <= 0 || amount > dbo4budgetus.MaxSafeMoneyMinor/count {
		return 0, fmt.Errorf("forecast total exceeds the safe minor-unit range")
	}
	return amount * count, nil
}

func checkedManualSum(left, right int64) (int64, error) {
	if left < 0 || right < 0 || left > dbo4budgetus.MaxSafeMoneyMinor-right {
		return 0, fmt.Errorf("forecast total exceeds the safe minor-unit range")
	}
	return left + right, nil
}

func sortedManualAttributions(values map[string]*manualBreakdownAccumulator) []ManualAttributionOutlook {
	ids := make([]string, 0, len(values))
	for id := range values {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	result := make([]ManualAttributionOutlook, 0, len(ids))
	for _, id := range ids {
		result = append(result, ManualAttributionOutlook{ID: id, ManualStateOutlook: values[id].states, Months: sortedManualMonths(values[id].months)})
	}
	return result
}

func sortedManualMonths(values map[string]*ManualStateOutlook) []ManualMonthOutlook {
	months := make([]string, 0, len(values))
	for month := range values {
		months = append(months, month)
	}
	sort.Strings(months)
	result := make([]ManualMonthOutlook, 0, len(months))
	for _, month := range months {
		result = append(result, ManualMonthOutlook{MonthISO: month, ManualStateOutlook: *values[month]})
	}
	return result
}
