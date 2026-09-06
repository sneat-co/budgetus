package projection4budgetus

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/sneat-co/sneat-ext-contracts/calendarius/calendariusmodels"
	"github.com/sneat-co/sneat-ext-contracts/splitus/contract4splitus"
)

type SourceIdentity struct {
	HappeningID  string `json:"happeningID"`
	OccurrenceID string `json:"occurrenceID"`
}

type MoneyAllocation struct {
	ID          string `json:"id"`
	AmountMinor int64  `json:"amountMinor"`
}

type SourceEffect struct {
	Kind             string                           `json:"kind"`
	Resolution       string                           `json:"resolution"`
	Source           SourceIdentity                   `json:"source"`
	BillID           string                           `json:"billID,omitempty"`
	Title            string                           `json:"title"`
	Currency         string                           `json:"currency,omitempty"`
	AmountMinor      *int64                           `json:"amountMinor,omitempty"`
	PeriodStartDate  string                           `json:"periodStartDate"`
	PeriodEndDate    string                           `json:"periodEndDate"`
	ContactShares    []MoneyAllocation                `json:"contactShares,omitempty"`
	ContactPayments  []MoneyAllocation                `json:"contactPayments,omitempty"`
	AssetShares      []MoneyAllocation                `json:"assetShares,omitempty"`
	UnknownRoleLinks []string                         `json:"unknownRoleLinks,omitempty"`
	Debtus           *contract4splitus.DebtusStatusV1 `json:"debtus,omitempty"`
}

type CurrencySourceTotals struct {
	Currency              string `json:"currency"`
	KnownExpectedMinor    int64  `json:"knownExpectedMinor"`
	RecordedActualMinor   int64  `json:"recordedActualMinor"`
	EffectiveExpenseMinor *int64 `json:"effectiveExpenseMinor,omitempty"`
	Status                string `json:"status"`
}

type SourceProjection struct {
	Effects []SourceEffect         `json:"effects"`
	Totals  []CurrencySourceTotals `json:"totals"`
}

type SourceProjectionPage struct {
	Effects    []SourceEffect         `json:"effects"`
	Totals     []CurrencySourceTotals `json:"totals"`
	NextOffset *int                   `json:"-"`
}

// PageSourceProjection slices presentation detail only. Totals always remain
// those calculated over the complete owner-derived projection.
func PageSourceProjection(projection SourceProjection, pageSize, offset int) (SourceProjectionPage, error) {
	if pageSize < 1 || pageSize > 100 || offset < 0 || offset > len(projection.Effects) {
		return SourceProjectionPage{}, errors.New("invalid source projection page")
	}
	end := offset + pageSize
	if end > len(projection.Effects) {
		end = len(projection.Effects)
	}
	page := SourceProjectionPage{Effects: append([]SourceEffect(nil), projection.Effects[offset:end]...), Totals: append([]CurrencySourceTotals(nil), projection.Totals...)}
	if end < len(projection.Effects) {
		page.NextOffset = &end
	}
	return page, nil
}

func ProjectSourceEffects(candidates []calendariusmodels.FinancialOccurrenceCandidate, bills []contract4splitus.BillV1) (SourceProjection, error) {
	billsBySource := make(map[SourceIdentity][]int)
	for i, bill := range bills {
		if err := bill.Validate(); err != nil {
			return SourceProjection{}, fmt.Errorf("invalid Splitus bill: %w", err)
		}
		if bill.RecurringOccurrence != nil {
			key := SourceIdentity{HappeningID: bill.RecurringOccurrence.HappeningID, OccurrenceID: bill.RecurringOccurrence.OccurrenceID}
			billsBySource[key] = append(billsBySource[key], i)
		}
	}
	totals := map[string]*CurrencySourceTotals{}
	result := SourceProjection{Effects: make([]SourceEffect, 0, len(candidates)+len(bills))}
	for _, candidate := range candidates {
		key := SourceIdentity{HappeningID: candidate.HappeningID, OccurrenceID: candidate.OccurrenceID}
		matches := billsBySource[key]
		resolution := "expected"
		if len(matches) == 1 {
			resolution = "reconciled"
		} else if len(matches) > 1 {
			resolution = "duplicate"
		}
		if len(matches) != 1 {
			effect := expectedSourceEffect(candidate, key, resolution)
			result.Effects = append(result.Effects, effect)
			if effect.AmountMinor != nil {
				t := currencyTotals(totals, effect.Currency)
				if err := checkedAdd(&t.KnownExpectedMinor, *effect.AmountMinor); err != nil {
					return SourceProjection{}, err
				}
				if resolution == "duplicate" {
					t.Status, t.EffectiveExpenseMinor = "incomplete", nil
				} else if t.EffectiveExpenseMinor != nil {
					if err := checkedAdd(t.EffectiveExpenseMinor, *effect.AmountMinor); err != nil {
						return SourceProjection{}, err
					}
				}
			}
		}
	}
	for _, bill := range bills {
		if bill.RecurringOccurrence == nil || bill.Utility == nil {
			continue
		}
		key := SourceIdentity{HappeningID: bill.RecurringOccurrence.HappeningID, OccurrenceID: bill.RecurringOccurrence.OccurrenceID}
		resolution := "unreconciled"
		if len(billsBySource[key]) > 1 {
			resolution = "duplicate"
		} else if hasCandidate(candidates, key) {
			resolution = "reconciled"
		}
		amount, err := decimalMinor(bill.ActualAmount)
		if err != nil {
			return SourceProjection{}, err
		}
		effect := SourceEffect{Kind: "actual", Resolution: resolution, Source: key, BillID: bill.BillID, Currency: string(bill.Currency), AmountMinor: &amount, PeriodStartDate: bill.Utility.Period.StartDate, PeriodEndDate: bill.Utility.Period.EndDate, Debtus: bill.Debtus}
		if bill.Title != nil {
			effect.Title = *bill.Title
		}
		effect.ContactShares, err = billAllocations(bill.OwedAllocations)
		if err != nil {
			return SourceProjection{}, err
		}
		effect.ContactPayments, err = billAllocations(bill.PaidAllocations)
		if err != nil {
			return SourceProjection{}, err
		}
		result.Effects = append(result.Effects, effect)
		t := currencyTotals(totals, effect.Currency)
		if err := checkedAdd(&t.RecordedActualMinor, amount); err != nil {
			return SourceProjection{}, err
		}
		if resolution == "duplicate" {
			t.Status, t.EffectiveExpenseMinor = "incomplete", nil
		} else if t.EffectiveExpenseMinor != nil {
			if err := checkedAdd(t.EffectiveExpenseMinor, amount); err != nil {
				return SourceProjection{}, err
			}
		}
	}
	for _, total := range totals {
		result.Totals = append(result.Totals, *total)
	}
	sort.Slice(result.Totals, func(i, j int) bool { return result.Totals[i].Currency < result.Totals[j].Currency })
	return result, nil
}

func expectedSourceEffect(candidate calendariusmodels.FinancialOccurrenceCandidate, key SourceIdentity, resolution string) SourceEffect {
	effect := SourceEffect{Kind: "expected", Resolution: resolution, Source: key, Title: candidate.Title, Currency: candidate.Currency, AmountMinor: candidate.ExpectedMinor, PeriodStartDate: candidate.PeriodStartDate, PeriodEndDate: candidate.PeriodEndDate}
	payers := make([]string, 0)
	for _, link := range candidate.ContactLinks {
		payer, unknown := sourcePayer(link.Roles)
		if payer {
			payers = append(payers, link.ContactID)
		}
		if unknown {
			effect.UnknownRoleLinks = append(effect.UnknownRoleLinks, link.ContactID)
		}
	}
	sort.Strings(payers)
	sort.Strings(effect.UnknownRoleLinks)
	if candidate.ExpectedMinor != nil {
		effect.ContactShares = equalAllocations(payers, *candidate.ExpectedMinor)
		effect.AssetShares = equalAllocations(candidate.AssetIDs, *candidate.ExpectedMinor)
	}
	return effect
}

func sourcePayer(roles []string) (payer, unknown bool) {
	if len(roles) == 0 {
		return true, false
	}
	for _, role := range roles {
		if role == "participant" {
			return true, false
		}
	}
	for _, role := range roles {
		if role != "teacher" && role != "organizer" && role != "assistant" {
			unknown = true
		}
	}
	return false, unknown
}

func equalAllocations(ids []string, total int64) []MoneyAllocation {
	ids = append([]string(nil), ids...)
	sort.Strings(ids)
	if len(ids) == 0 {
		return nil
	}
	base, remainder := total/int64(len(ids)), total%int64(len(ids))
	result := make([]MoneyAllocation, len(ids))
	for i, id := range ids {
		amount := base
		if int64(i) < remainder {
			amount++
		}
		result[i] = MoneyAllocation{ID: id, AmountMinor: amount}
	}
	return result
}

func billAllocations(values []contract4splitus.BillAllocationV1) ([]MoneyAllocation, error) {
	result := make([]MoneyAllocation, len(values))
	for i, value := range values {
		amount, err := decimalMinor(value.Amount)
		if err != nil {
			return nil, err
		}
		result[i] = MoneyAllocation{ID: value.ContactID, AmountMinor: amount}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}

func decimalMinor(value contract4splitus.ExactDecimalString) (int64, error) {
	parts := strings.Split(string(value), ".")
	if len(parts) != 2 || len(parts[1]) != 2 {
		return 0, errors.New("money must have exactly two decimal places")
	}
	major, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || major < 0 {
		return 0, errors.New("invalid money")
	}
	cents, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return 0, errors.New("invalid money")
	}
	if major > (int64(^uint64(0)>>1)-cents)/100 {
		return 0, errors.New("money overflow")
	}
	return major*100 + cents, nil
}
func checkedAdd(target *int64, value int64) error {
	if value < 0 || *target > int64(^uint64(0)>>1)-value {
		return errors.New("money total overflow")
	}
	*target += value
	return nil
}
func currencyTotals(values map[string]*CurrencySourceTotals, currency string) *CurrencySourceTotals {
	if values[currency] == nil {
		zero := int64(0)
		values[currency] = &CurrencySourceTotals{Currency: currency, EffectiveExpenseMinor: &zero, Status: "complete"}
	}
	return values[currency]
}
func hasCandidate(values []calendariusmodels.FinancialOccurrenceCandidate, key SourceIdentity) bool {
	for _, v := range values {
		if v.HappeningID == key.HappeningID && v.OccurrenceID == key.OccurrenceID {
			return true
		}
	}
	return false
}
