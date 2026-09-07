package projection4budgetus

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
	"github.com/sneat-co/sneat-ext-contracts/calendarius/calendariusmodels"
	"github.com/sneat-co/sneat-ext-contracts/splitus/contract4splitus"
)

type SourceIdentity struct {
	OwnerSpaceID string `json:"ownerSpaceID,omitempty"`
	AgreementID  string `json:"agreementID,omitempty"`
	EnrollmentID string `json:"enrollmentID,omitempty"`
	ChargeID     string `json:"chargeID,omitempty"`
	HappeningID  string `json:"happeningID"`
	OccurrenceID string `json:"occurrenceID"`
	PriceID      string `json:"priceID,omitempty"`
}

type SourceOwner struct {
	ExtensionID string `json:"extensionID"`
	EntityType  string `json:"entityType"`
	EntityID    string `json:"entityID"`
	SpaceID     string `json:"spaceID"`
}

type SourceOverride struct {
	OverrideID           string `json:"overrideID"`
	CurrentTargetMinor   *int64 `json:"currentTargetMinor,omitempty"`
	SuggestedTargetMinor *int64 `json:"suggestedTargetMinor,omitempty"`
	Currency             string `json:"currency,omitempty"`
	UnavailableReason    string `json:"unavailableReason,omitempty"`
	Editable             bool   `json:"editable"`
}

type sourceOccurrenceIdentity struct {
	HappeningID  string
	OccurrenceID string
}

type MoneyAllocation struct {
	ID          string `json:"id"`
	AmountMinor int64  `json:"amountMinor"`
}

type SourceEffect struct {
	EffectID                         string                           `json:"effectID"`
	Kind                             string                           `json:"kind"`
	Direction                        string                           `json:"direction,omitempty"`
	Resolution                       string                           `json:"resolution"`
	Source                           SourceIdentity                   `json:"source"`
	Owner                            SourceOwner                      `json:"owner"`
	Override                         *SourceOverride                  `json:"override,omitempty"`
	BillID                           string                           `json:"billID,omitempty"`
	Title                            string                           `json:"title"`
	Currency                         string                           `json:"currency,omitempty"`
	AmountMinor                      *int64                           `json:"amountMinor,omitempty"`
	ExpectedMinor                    *int64                           `json:"expectedMinor,omitempty"`
	TargetExpectedMinor              *int64                           `json:"targetExpectedMinor,omitempty"`
	CapturedExpectedMinor            *int64                           `json:"capturedExpectedMinor,omitempty"`
	VarianceMinor                    *int64                           `json:"varianceMinor,omitempty"`
	CurrentVarianceMinor             *int64                           `json:"currentVarianceMinor,omitempty"`
	PeriodStartDate                  string                           `json:"periodStartDate"`
	PeriodEndDate                    string                           `json:"periodEndDate"`
	BasisDate                        string                           `json:"basisDate,omitempty"`
	TemporalBasis                    string                           `json:"temporalBasis,omitempty"`
	BillingTiming                    string                           `json:"billingTiming,omitempty"`
	DueDate                          string                           `json:"dueDate,omitempty"`
	InvoiceReconciliationEligible    bool                             `json:"invoiceReconciliationEligible,omitempty"`
	Diagnostics                      []string                         `json:"diagnostics,omitempty"`
	Regular                          bool                             `json:"regular,omitempty"`
	ContactShares                    []MoneyAllocation                `json:"contactShares,omitempty"`
	ExpectedContactShares            []MoneyAllocation                `json:"expectedContactShares,omitempty"`
	TargetExpectedContactShares      []MoneyAllocation                `json:"targetExpectedContactShares,omitempty"`
	ContactPayments                  []MoneyAllocation                `json:"contactPayments,omitempty"`
	AssetShares                      []MoneyAllocation                `json:"assetShares,omitempty"`
	ExpectedAssetShares              []MoneyAllocation                `json:"expectedAssetShares,omitempty"`
	TargetExpectedAssetShares        []MoneyAllocation                `json:"targetExpectedAssetShares,omitempty"`
	AttributionStatus                string                           `json:"attributionStatus"`
	ContactAttributionStatus         string                           `json:"contactAttributionStatus,omitempty"`
	AssetAttributionStatus           string                           `json:"assetAttributionStatus,omitempty"`
	ExpectedContactAttributionStatus string                           `json:"expectedContactAttributionStatus,omitempty"`
	ExpectedAssetAttributionStatus   string                           `json:"expectedAssetAttributionStatus,omitempty"`
	SourceAttributionBasis           string                           `json:"sourceAttributionBasis,omitempty"`
	UnknownRoleLinks                 []string                         `json:"unknownRoleLinks,omitempty"`
	Debtus                           *contract4splitus.DebtusStatusV1 `json:"debtus,omitempty"`
	OccurrenceProvenance             *OccurrenceProvenance            `json:"occurrenceProvenance,omitempty"`
}

// AttachOccurrenceProvenance adds owner-issued occurrence evidence to every
// source effect with the exact happening, occurrence and price identity.
func AttachOccurrenceProvenance(projection *SourceProjection, provenance map[SourceIdentity]OccurrenceProvenance) {
	for i := range projection.Effects {
		value, ok := provenance[projection.Effects[i].Source]
		if !ok {
			continue
		}
		copy := value
		copy.StableOccurrenceIDs = append([]string(nil), value.StableOccurrenceIDs...)
		copy.Uncertainties = append([]OccurrenceProvenanceUncertainty(nil), value.Uncertainties...)
		projection.Effects[i].OccurrenceProvenance = &copy
	}
}

type CurrencySourceTotals struct {
	Currency                  string                    `json:"currency"`
	KnownExpectedMinor        *int64                    `json:"knownExpectedMinor,omitempty"`
	RecordedActualMinor       *int64                    `json:"recordedActualMinor,omitempty"`
	EffectiveExpenseMinor     *int64                    `json:"effectiveExpenseMinor,omitempty"`
	KnownExpectedIncomeMinor  *int64                    `json:"knownExpectedIncomeMinor,omitempty"`
	RecordedActualIncomeMinor *int64                    `json:"recordedActualIncomeMinor,omitempty"`
	EffectiveIncomeMinor      *int64                    `json:"effectiveIncomeMinor,omitempty"`
	Status                    string                    `json:"status"`
	RegularMonthlyMinor       *int64                    `json:"regularMonthlyMinor,omitempty"`
	MostExpensiveMonthISO     string                    `json:"mostExpensiveMonthISO,omitempty"`
	Months                    []SourcePeriodTotals      `json:"months"`
	Contacts                  []SourceAttributionTotals `json:"contacts"`
	Assets                    []SourceAttributionTotals `json:"assets"`
}

type SourcePeriodTotals struct {
	MonthISO                  string `json:"monthISO"`
	KnownExpectedMinor        *int64 `json:"knownExpectedMinor,omitempty"`
	RecordedActualMinor       *int64 `json:"recordedActualMinor,omitempty"`
	EffectiveExpenseMinor     *int64 `json:"effectiveExpenseMinor,omitempty"`
	KnownExpectedIncomeMinor  *int64 `json:"knownExpectedIncomeMinor,omitempty"`
	RecordedActualIncomeMinor *int64 `json:"recordedActualIncomeMinor,omitempty"`
	EffectiveIncomeMinor      *int64 `json:"effectiveIncomeMinor,omitempty"`
	Status                    string `json:"status"`
}

type SourceAttributionTotals struct {
	ID                        string               `json:"id"`
	KnownExpectedMinor        *int64               `json:"knownExpectedMinor,omitempty"`
	RecordedActualMinor       *int64               `json:"recordedActualMinor,omitempty"`
	EffectiveExpenseMinor     *int64               `json:"effectiveExpenseMinor,omitempty"`
	KnownExpectedIncomeMinor  *int64               `json:"knownExpectedIncomeMinor,omitempty"`
	RecordedActualIncomeMinor *int64               `json:"recordedActualIncomeMinor,omitempty"`
	EffectiveIncomeMinor      *int64               `json:"effectiveIncomeMinor,omitempty"`
	Status                    string               `json:"status"`
	RegularMonthlyMinor       *int64               `json:"regularMonthlyMinor,omitempty"`
	Months                    []SourcePeriodTotals `json:"months"`
}

type SourceProjection struct {
	Effects           []SourceEffect         `json:"effects"`
	Totals            []CurrencySourceTotals `json:"totals"`
	IncompleteReasons []string               `json:"incompleteReasons,omitempty"`
}

type SourceProjectionPage struct {
	Effects    []SourceEffect         `json:"effects"`
	Totals     []CurrencySourceTotals `json:"totals"`
	NextOffset *int                   `json:"-"`
}

// SetProjectionSpaceOwner adds request-scoped owner identities after the
// facade has verified that every owner record belongs to the same Space.
func SetProjectionSpaceOwner(projection *SourceProjection, spaceID string) {
	for i := range projection.Effects {
		effect := &projection.Effects[i]
		if effect.Kind == "actual" {
			effect.EffectID = "splitus:bill:" + effect.BillID
			effect.Owner = SourceOwner{ExtensionID: "splitus", EntityType: "bill", EntityID: effect.BillID, SpaceID: spaceID}
		} else {
			effect.EffectID = "calendarius:happening:" + effect.Source.HappeningID + ":" + effect.Source.OccurrenceID + ":" + effect.Source.PriceID
			effect.Owner = SourceOwner{ExtensionID: "calendarius", EntityType: "happening", EntityID: effect.Source.HappeningID, SpaceID: spaceID}
		}
	}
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
	page := SourceProjectionPage{Effects: append(make([]SourceEffect, 0, end-offset), projection.Effects[offset:end]...), Totals: append(make([]CurrencySourceTotals, 0, len(projection.Totals)), projection.Totals...)}
	if end < len(projection.Effects) {
		page.NextOffset = &end
	}
	return page, nil
}

func ProjectSourceEffects(candidates []calendariusmodels.FinancialOccurrenceCandidate, bills []contract4splitus.BillV1) (SourceProjection, error) {
	billsBySource := make(map[sourceOccurrenceIdentity][]int)
	candidatesBySource := make(map[SourceIdentity][]int)
	candidatesByOccurrence := make(map[sourceOccurrenceIdentity][]int)
	for i, candidate := range candidates {
		key := SourceIdentity{HappeningID: candidate.HappeningID, OccurrenceID: candidate.OccurrenceID, PriceID: candidate.PriceID}
		candidatesBySource[key] = append(candidatesBySource[key], i)
		base := sourceOccurrenceIdentity{HappeningID: candidate.HappeningID, OccurrenceID: candidate.OccurrenceID}
		candidatesByOccurrence[base] = append(candidatesByOccurrence[base], i)
	}
	for i, bill := range bills {
		if err := bill.Validate(); err != nil {
			return SourceProjection{}, fmt.Errorf("invalid Splitus bill: %w", err)
		}
		if bill.RecurringOccurrence != nil {
			key := sourceOccurrenceIdentity{HappeningID: bill.RecurringOccurrence.HappeningID, OccurrenceID: bill.RecurringOccurrence.OccurrenceID}
			billsBySource[key] = append(billsBySource[key], i)
		}
	}
	totals := map[string]*CurrencySourceTotals{}
	result := SourceProjection{Effects: make([]SourceEffect, 0, len(candidates)+len(bills)), Totals: make([]CurrencySourceTotals, 0)}
	for _, candidate := range candidates {
		if err := validateSourceCandidate(candidate); err != nil {
			return SourceProjection{}, err
		}
		key := SourceIdentity{HappeningID: candidate.HappeningID, OccurrenceID: candidate.OccurrenceID, PriceID: candidate.PriceID}
		base := sourceOccurrenceIdentity{HappeningID: candidate.HappeningID, OccurrenceID: candidate.OccurrenceID}
		candidateUnique := len(candidatesBySource[key]) == 1
		if candidate.ExpectedMinor != nil && candidateUnique {
			t := currencyTotals(totals, candidate.Currency)
			if t.KnownExpectedMinor != nil {
				if err := checkedAdd(t.KnownExpectedMinor, *candidate.ExpectedMinor); err != nil {
					return SourceProjection{}, err
				}
			}
		} else if candidate.ExpectedMinor != nil {
			t := currencyTotals(totals, candidate.Currency)
			t.Status, t.KnownExpectedMinor, t.EffectiveExpenseMinor = "incomplete", nil, nil
		}
		unresolvedSource := candidate.PricingAvailability != calendariusmodels.FinancialPricingAvailable || candidate.CancellationFinancialEffect != ""
		if unresolvedSource && candidate.Currency != "" {
			t := currencyTotals(totals, candidate.Currency)
			t.Status, t.KnownExpectedMinor, t.EffectiveExpenseMinor = "incomplete", nil, nil
		}
		if unresolvedSource {
			result.IncompleteReasons = append(result.IncompleteReasons, "source_effect_unresolved:"+candidate.HappeningID+":"+candidate.OccurrenceID)
		}
		matches := compatibleBills(candidate, bills, billsBySource[base], len(candidatesByOccurrence[base]) == 1)
		resolution := "expected"
		if !candidateUnique || len(billsBySource[base]) > 1 {
			resolution = "duplicate"
		} else if len(matches) == 1 {
			resolution = "reconciled"
		} else if hasLegacySourceBill(bills, billsBySource[base]) {
			resolution = "unreconciled"
		}
		if resolution != "reconciled" {
			effect := expectedSourceEffect(candidate, key, resolution)
			result.Effects = append(result.Effects, effect)
			if effect.AmountMinor != nil {
				t := currencyTotals(totals, effect.Currency)
				if resolution == "duplicate" || resolution == "unreconciled" || unresolvedSource {
					t.Status, t.KnownExpectedMinor, t.EffectiveExpenseMinor = "incomplete", nil, nil
				} else if t.EffectiveExpenseMinor != nil {
					if err := checkedAdd(t.EffectiveExpenseMinor, *effect.AmountMinor); err != nil {
						return SourceProjection{}, err
					}
				}
			}
		}
	}
	for billIndex, bill := range bills {
		key := SourceIdentity{}
		resolution := "not_applicable"
		var candidateIndexes []int
		var matchedCandidate *calendariusmodels.FinancialOccurrenceCandidate
		if bill.RecurringOccurrence != nil {
			base := sourceOccurrenceIdentity{HappeningID: bill.RecurringOccurrence.HappeningID, OccurrenceID: bill.RecurringOccurrence.OccurrenceID}
			key = SourceIdentity{HappeningID: base.HappeningID, OccurrenceID: base.OccurrenceID}
			resolution = "unreconciled"
			candidateIndexes = candidatesByOccurrence[base]
			compatible := make([]int, 0, len(candidateIndexes))
			for _, candidateIndex := range candidateIndexes {
				if len(compatibleBills(candidates[candidateIndex], bills, []int{billIndex}, len(candidateIndexes) == 1)) == 1 {
					compatible = append(compatible, candidateIndex)
				}
			}
			if len(compatible) == 1 && len(billsBySource[base]) == 1 {
				matchedCandidate, resolution = &candidates[compatible[0]], "reconciled"
				key.PriceID = matchedCandidate.PriceID
			}
			if len(billsBySource[base]) > 1 {
				resolution = "duplicate"
			}
		}
		amount, err := decimalMinor(bill.ActualAmount)
		if err != nil {
			return SourceProjection{}, err
		}
		effect := SourceEffect{Kind: "actual", Direction: calendariusmodels.FinancialChargeDirectionExpense, Resolution: resolution, Source: key, BillID: bill.BillID, Currency: string(bill.Currency), AmountMinor: &amount, AttributionStatus: "complete", Debtus: bill.Debtus, BasisDate: bill.CreatedAt}
		if bill.Utility != nil {
			effect.PeriodStartDate = bill.Utility.Period.StartDate
			effect.PeriodEndDate = bill.Utility.Period.EndDate
		}
		if bill.Title != nil {
			effect.Title = *bill.Title
		}
		if bill.RecurringOccurrence != nil && bill.RecurringOccurrence.ExpectedAmount != nil {
			captured, capturedErr := decimalMinor(*bill.RecurringOccurrence.ExpectedAmount)
			if capturedErr != nil {
				return SourceProjection{}, capturedErr
			}
			effect.CapturedExpectedMinor = &captured
			variance := amount - captured
			effect.VarianceMinor = &variance
		}
		effect.ContactShares, err = billAllocations(bill.OwedAllocations)
		if err != nil {
			return SourceProjection{}, err
		}
		effect.ContactPayments, err = billAllocations(bill.PaidAllocations)
		if err != nil {
			return SourceProjection{}, err
		}
		if matchedCandidate != nil {
			effect.ExpectedMinor = matchedCandidate.ExpectedMinor
			effect.Regular = true
			if matchedCandidate.ExpectedMinor != nil {
				variance := amount - *matchedCandidate.ExpectedMinor
				effect.CurrentVarianceMinor = &variance
				attributionCandidate := *matchedCandidate
				if resolved := resolvedSourceEffect(bill, matchedCandidate.PriceID); resolved != nil && resolved.SourceAttributionCaptured {
					attributionCandidate.AssetIDs = append([]string(nil), resolved.AssetIDs...)
					attributionCandidate.ContactLinks = make([]calendariusmodels.FinancialOccurrenceContactLink, len(resolved.ContactLinks))
					for i, link := range resolved.ContactLinks {
						attributionCandidate.ContactLinks[i] = calendariusmodels.FinancialOccurrenceContactLink{ContactID: link.ContactID, Roles: append([]string(nil), link.Roles...)}
					}
					effect.SourceAttributionBasis = "captured_at_acceptance"
				} else {
					effect.SourceAttributionBasis = "current_owner_fallback"
				}
				effect.AssetShares = equalAllocations(attributionCandidate.AssetIDs, amount)
				expectedAttribution := expectedSourceEffect(attributionCandidate, key, "expected")
				effect.ExpectedContactShares = expectedAttribution.ContactShares
				effect.ExpectedAssetShares = expectedAttribution.AssetShares
				effect.ExpectedContactAttributionStatus = expectedAttribution.ContactAttributionStatus
				effect.ExpectedAssetAttributionStatus = expectedAttribution.AssetAttributionStatus
				if effect.SourceAttributionBasis == "current_owner_fallback" {
					effect.ExpectedContactAttributionStatus = "incomplete"
					effect.ExpectedAssetAttributionStatus = "incomplete"
				}
			}
		}
		result.Effects = append(result.Effects, effect)
		t := currencyTotals(totals, effect.Currency)
		if err := checkedAdd(t.RecordedActualMinor, amount); err != nil {
			return SourceProjection{}, err
		}
		if resolution == "duplicate" || resolution == "unreconciled" {
			t.Status, t.KnownExpectedMinor, t.EffectiveExpenseMinor = "incomplete", nil, nil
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
	sort.Strings(result.IncompleteReasons)
	if err := populateSourceSummaries(&result); err != nil {
		return SourceProjection{}, err
	}
	return result, nil
}

func resolvedSourceEffect(bill contract4splitus.BillV1, priceID string) *contract4splitus.ResolvedSourceEffectV1 {
	for i := range bill.ResolvedSourceEffects {
		if bill.ResolvedSourceEffects[i].PriceID == priceID && !hasExactAgreementIdentity(bill.ResolvedSourceEffects[i]) {
			return &bill.ResolvedSourceEffects[i]
		}
	}
	return nil
}

func hasLegacySourceBill(bills []contract4splitus.BillV1, indexes []int) bool {
	for _, index := range indexes {
		if index >= 0 && index < len(bills) && len(bills[index].ResolvedSourceEffects) == 0 {
			return true
		}
	}
	return false
}

func compatibleBills(candidate calendariusmodels.FinancialOccurrenceCandidate, bills []contract4splitus.BillV1, indexes []int, uniqueLegacySource bool) []int {
	if candidate.PricingAvailability != calendariusmodels.FinancialPricingAvailable || candidate.ExpectedMinor == nil || candidate.CancellationFinancialEffect != "" {
		return nil
	}
	result := make([]int, 0, len(indexes))
	for _, i := range indexes {
		if i < 0 || i >= len(bills) {
			continue
		}
		bill := bills[i]
		priceCompatible := uniqueLegacySource && len(bill.ResolvedSourceEffects) == 0
		for _, resolved := range bill.ResolvedSourceEffects {
			if resolved.PriceID == candidate.PriceID && !hasExactAgreementIdentity(resolved) {
				priceCompatible = true
				break
			}
		}
		if priceCompatible && bill.Utility != nil && string(bill.Currency) == candidate.Currency && bill.Utility.Period.StartDate == candidate.PeriodStartDate && bill.Utility.Period.EndDate == candidate.PeriodEndDate {
			result = append(result, i)
		}
	}
	return result
}

func expectedSourceEffect(candidate calendariusmodels.FinancialOccurrenceCandidate, key SourceIdentity, resolution string) SourceEffect {
	effect := SourceEffect{Kind: "expected", Direction: calendariusmodels.FinancialChargeDirectionExpense, Resolution: resolution, Source: key, Title: candidate.Title, Currency: candidate.Currency, AmountMinor: candidate.ExpectedMinor, PeriodStartDate: candidate.PeriodStartDate, PeriodEndDate: candidate.PeriodEndDate, AttributionStatus: "complete", ContactAttributionStatus: "complete", AssetAttributionStatus: "complete", Regular: true}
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
		if len(effect.UnknownRoleLinks) > 0 {
			effect.AttributionStatus, effect.ContactAttributionStatus = "incomplete", "incomplete"
		} else if len(payers) == 0 {
			effect.AttributionStatus, effect.ContactAttributionStatus = "unattributed", "unattributed"
		} else {
			effect.ContactShares = equalAllocations(payers, *candidate.ExpectedMinor)
		}
		effect.AssetShares = equalAllocations(candidate.AssetIDs, *candidate.ExpectedMinor)
		if len(candidate.AssetIDs) == 0 {
			effect.AssetAttributionStatus = "unattributed"
		}
	}
	effect.ExpectedContactAttributionStatus = effect.ContactAttributionStatus
	effect.ExpectedAssetAttributionStatus = effect.AssetAttributionStatus
	return effect
}

func validateSourceCandidate(candidate calendariusmodels.FinancialOccurrenceCandidate) error {
	if candidate.ExpectedMinor != nil && (*candidate.ExpectedMinor < 0 || *candidate.ExpectedMinor > dbo4budgetus.MaxSafeMoneyMinor) {
		return errors.New("source expected money is outside the supported range")
	}
	for name, ids := range map[string][]string{"contact": contactIDs(candidate.ContactLinks), "asset": candidate.AssetIDs} {
		seen := make(map[string]struct{}, len(ids))
		for _, id := range ids {
			if id == "" {
				return fmt.Errorf("source %s ID is required", name)
			}
			if _, exists := seen[id]; exists {
				return fmt.Errorf("duplicate source %s ID", name)
			}
			seen[id] = struct{}{}
		}
	}
	return nil
}

func contactIDs(links []calendariusmodels.FinancialOccurrenceContactLink) []string {
	ids := make([]string, len(links))
	for i, link := range links {
		ids[i] = link.ContactID
	}
	return ids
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
	if major > (dbo4budgetus.MaxSafeMoneyMinor-cents)/100 {
		return 0, errors.New("money overflow")
	}
	return major*100 + cents, nil
}
func checkedAdd(target *int64, value int64) error {
	if value < 0 || value > dbo4budgetus.MaxSafeMoneyMinor || *target > dbo4budgetus.MaxSafeMoneyMinor-value {
		return errors.New("money total overflow")
	}
	*target += value
	return nil
}
func currencyTotals(values map[string]*CurrencySourceTotals, currency string) *CurrencySourceTotals {
	if values[currency] == nil {
		expected, actual, effective, expectedIncome, actualIncome, effectiveIncome := int64(0), int64(0), int64(0), int64(0), int64(0), int64(0)
		values[currency] = &CurrencySourceTotals{Currency: currency, KnownExpectedMinor: &expected, RecordedActualMinor: &actual, EffectiveExpenseMinor: &effective, KnownExpectedIncomeMinor: &expectedIncome, RecordedActualIncomeMinor: &actualIncome, EffectiveIncomeMinor: &effectiveIncome, Status: "complete"}
	}
	return values[currency]
}
