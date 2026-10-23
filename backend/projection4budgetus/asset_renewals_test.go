package projection4budgetus

import (
	"testing"

	"github.com/crediterra/money"
	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
	"github.com/strongo/decimal"
)

func TestAddAssetRenewalsUsesOwnerCostAndBudgetusOverride(t *testing.T) {
	projection := SourceProjection{Totals: []CurrencySourceTotals{}, Effects: []SourceEffect{}}
	renewals := []FinancialRenewalItem{
		{AssetID: "domain", AssetName: "Domain", Kind: "contract", DueOn: "2026-10-10", Amount: &money.Amount{Currency: "EUR", Value: decimal.Decimal64p2(1200)}},
		{AssetID: "car", AssetName: "Car insurance", Kind: "insurance", DueOn: "2026-10-20"},
	}
	overrides := map[string]dbo4budgetus.BudgetOverrideDbo{
		"asset-renewal:car:insurance:2026-10-20": {TargetAmountMinor: 50000, Currency: "EUR"},
	}
	if err := AddAssetRenewals(&projection, "space1", renewals, overrides); err != nil {
		t.Fatal(err)
	}
	if len(projection.Effects) != 2 || projection.Effects[0].Owner.ExtensionID != "assetus" || projection.Effects[1].Override == nil || projection.Effects[1].Override.CurrentTargetMinor == nil {
		t.Fatalf("renewal effects = %+v", projection.Effects)
	}
	if len(projection.Totals) != 1 || projection.Totals[0].KnownExpectedMinor == nil || *projection.Totals[0].KnownExpectedMinor != 51200 || projection.Totals[0].EffectiveExpenseMinor == nil || *projection.Totals[0].EffectiveExpenseMinor != 51200 {
		t.Fatalf("renewal totals = %+v", projection.Totals)
	}
	if len(projection.Totals[0].Assets) != 2 || len(projection.Totals[0].Months) != 1 {
		t.Fatalf("renewal summaries = %+v", projection.Totals[0])
	}
}

func TestAddAssetRenewalsKeepsUnknownCostVisibleAndRejectsCurrencyConflict(t *testing.T) {
	projection := SourceProjection{Totals: []CurrencySourceTotals{}, Effects: []SourceEffect{}}
	renewal := FinancialRenewalItem{AssetID: "car", Kind: "insurance", DueOn: "2026-10-20"}
	if err := AddAssetRenewals(&projection, "space1", []FinancialRenewalItem{renewal}, nil); err != nil {
		t.Fatal(err)
	}
	if len(projection.Effects) != 1 || projection.Effects[0].AmountMinor != nil || projection.Effects[0].Resolution != "excluded" {
		t.Fatalf("unknown renewal = %+v", projection.Effects)
	}

	ownerAmount := money.Amount{Currency: "EUR", Value: decimal.Decimal64p2(1200)}
	projection = SourceProjection{Totals: []CurrencySourceTotals{}, Effects: []SourceEffect{}}
	overrides := map[string]dbo4budgetus.BudgetOverrideDbo{"asset-renewal:car:insurance:2026-10-20": {TargetAmountMinor: 1000, Currency: "GBP"}}
	renewal.Amount = &ownerAmount
	if err := AddAssetRenewals(&projection, "space1", []FinancialRenewalItem{renewal}, overrides); err != nil {
		t.Fatal(err)
	}
	if len(projection.IncompleteReasons) != 1 || projection.Effects[0].AmountMinor != nil {
		t.Fatalf("currency conflict = %+v/%+v", projection.IncompleteReasons, projection.Effects)
	}
}

func TestApplyHappeningOverridesRetainsOwnerBaselineAndUsesTarget(t *testing.T) {
	ownerAmount := int64(12000)
	projection := SourceProjection{
		Totals:  []CurrencySourceTotals{{Currency: "EUR", KnownExpectedMinor: minorPointer(12000), EffectiveExpenseMinor: minorPointer(12000), Status: "complete"}},
		Effects: []SourceEffect{{Kind: "expected", Resolution: "expected", Source: SourceIdentity{HappeningID: "music", PriceID: "fee"}, Currency: "EUR", AmountMinor: &ownerAmount, PeriodStartDate: "2026-10-01", PeriodEndDate: "2026-10-31", AttributionStatus: "unattributed"}},
	}
	overrides := map[string]dbo4budgetus.BudgetOverrideDbo{"happening:music:fee": {TargetAmountMinor: 10000, Currency: "EUR"}}
	if err := ApplyHappeningOverrides(&projection, overrides); err != nil {
		t.Fatal(err)
	}
	effect := projection.Effects[0]
	if effect.ExpectedMinor == nil || *effect.ExpectedMinor != 12000 || effect.AmountMinor == nil || *effect.AmountMinor != 10000 || effect.Override == nil || effect.Override.CurrentTargetMinor == nil {
		t.Fatalf("overridden effect = %+v", effect)
	}
	if projection.Totals[0].KnownExpectedMinor == nil || *projection.Totals[0].KnownExpectedMinor != 10000 || projection.Totals[0].EffectiveExpenseMinor == nil || *projection.Totals[0].EffectiveExpenseMinor != 10000 {
		t.Fatalf("overridden totals = %+v", projection.Totals)
	}
}

func TestApplyHappeningOverrideIsOneMonthlyTargetAcrossOccurrences(t *testing.T) {
	first, second := int64(1500), int64(1500)
	projection := SourceProjection{
		Totals: []CurrencySourceTotals{{Currency: "EUR", KnownExpectedMinor: minorPointer(3000), EffectiveExpenseMinor: minorPointer(3000), Status: "complete"}},
		Effects: []SourceEffect{
			{Kind: "expected", Resolution: "expected", Source: SourceIdentity{HappeningID: "lesson", PriceID: "per-lesson"}, Currency: "EUR", AmountMinor: &first, PeriodStartDate: "2026-09-03", PeriodEndDate: "2026-09-03", Regular: true, ContactShares: []MoneyAllocation{{ID: "child", AmountMinor: 1500}}},
			{Kind: "expected", Resolution: "expected", Source: SourceIdentity{HappeningID: "lesson", PriceID: "per-lesson"}, Currency: "EUR", AmountMinor: &second, PeriodStartDate: "2026-09-10", PeriodEndDate: "2026-09-10", Regular: true, ContactShares: []MoneyAllocation{{ID: "child", AmountMinor: 1500}}},
		},
	}
	overrides := map[string]dbo4budgetus.BudgetOverrideDbo{"happening:lesson:per-lesson": {TargetAmountMinor: 4001, Currency: "EUR"}}
	if err := ApplyHappeningOverrides(&projection, overrides); err != nil {
		t.Fatal(err)
	}
	if *projection.Effects[0].AmountMinor != 2001 || *projection.Effects[1].AmountMinor != 2000 {
		t.Fatalf("monthly target was applied per occurrence: %+v", projection.Effects)
	}
	if *projection.Effects[0].ExpectedMinor != 1500 || *projection.Effects[1].ExpectedMinor != 1500 || projection.Effects[0].ContactShares[0].AmountMinor != 2001 {
		t.Fatalf("baseline or reallocated shares lost: %+v", projection.Effects)
	}
	if *projection.Totals[0].KnownExpectedMinor != 4001 || *projection.Totals[0].EffectiveExpenseMinor != 4001 {
		t.Fatalf("monthly target totals = %+v", projection.Totals)
	}
	if err := ApplyRegularMonthlySummary(&projection, "2026-09", 1); err != nil || projection.Totals[0].RegularMonthlyMinor == nil || *projection.Totals[0].RegularMonthlyMinor != 4001 {
		t.Fatalf("regular baseline did not use overridden target: %+v, %v", projection.Totals, err)
	}
}

func TestHappeningWithoutOverrideStillExposesEditableTargetMetadata(t *testing.T) {
	amount := int64(1200)
	projection := SourceProjection{Effects: []SourceEffect{{Kind: "expected", Resolution: "expected", Source: SourceIdentity{HappeningID: "lesson", PriceID: "monthly"}, Currency: "EUR", AmountMinor: &amount}}}
	if err := ApplyHappeningOverrides(&projection, nil); err != nil {
		t.Fatal(err)
	}
	if projection.Effects[0].Override == nil || projection.Effects[0].Override.OverrideID != "happening:lesson:monthly" || !projection.Effects[0].Override.Editable || projection.Effects[0].Override.CurrentTargetMinor != nil {
		t.Fatalf("missing first-use target metadata: %+v", projection.Effects[0])
	}
}

func TestAssetRenewalRetainsOwnerBaselineAndRejectsUnsupportedCurrency(t *testing.T) {
	owner := money.Amount{Currency: "EUR", Value: decimal.Decimal64p2(1200)}
	override := map[string]dbo4budgetus.BudgetOverrideDbo{"asset-renewal:domain:contract:2026-10-10": {TargetAmountMinor: 1500, Currency: "EUR"}}
	projection := SourceProjection{}
	if err := AddAssetRenewals(&projection, "space1", []FinancialRenewalItem{{AssetID: "domain", Kind: "contract", DueOn: "2026-10-10", Amount: &owner}}, override); err != nil {
		t.Fatal(err)
	}
	if projection.Effects[0].ExpectedMinor == nil || *projection.Effects[0].ExpectedMinor != 1200 || *projection.Effects[0].AmountMinor != 1500 {
		t.Fatalf("owner baseline lost by override: %+v", projection.Effects[0])
	}
	unsupported := money.Amount{Currency: "CAD", Value: decimal.Decimal64p2(1200)}
	projection = SourceProjection{}
	if err := AddAssetRenewals(&projection, "space1", []FinancialRenewalItem{{AssetID: "domain", Kind: "contract", DueOn: "2026-10-10", Amount: &unsupported}}, nil); err != nil {
		t.Fatal(err)
	}
	if len(projection.Effects) != 1 || projection.Effects[0].AmountMinor != nil || len(projection.Totals) != 0 || len(projection.IncompleteReasons) != 1 {
		t.Fatalf("unsupported currency became a trusted cost: %+v", projection)
	}
}

func TestHappeningOverridePreservesAllocationWeights(t *testing.T) {
	amount := int64(100)
	projection := SourceProjection{Totals: []CurrencySourceTotals{{Currency: "EUR", KnownExpectedMinor: minorPointer(100), EffectiveExpenseMinor: minorPointer(100), Status: "complete"}}, Effects: []SourceEffect{{Kind: "expected", Resolution: "expected", Source: SourceIdentity{HappeningID: "h", PriceID: "p"}, Currency: "EUR", AmountMinor: &amount, PeriodStartDate: "2026-09-01", ContactShares: []MoneyAllocation{{ID: "a", AmountMinor: 70}, {ID: "b", AmountMinor: 30}}}}}
	if err := ApplyHappeningOverrides(&projection, map[string]dbo4budgetus.BudgetOverrideDbo{"happening:h:p": {TargetAmountMinor: 121, Currency: "EUR"}}); err != nil {
		t.Fatal(err)
	}
	if got := projection.Effects[0].ContactShares; len(got) != 2 || got[0].AmountMinor != 85 || got[1].AmountMinor != 36 {
		t.Fatalf("weighted allocation changed semantics: %+v", got)
	}
}

func TestMonthlyOverrideAllocatesAcrossReconciledCapacityBeforeReplacement(t *testing.T) {
	projection := SourceProjection{Totals: []CurrencySourceTotals{{Currency: "EUR", KnownExpectedMinor: minorPointer(6000), RecordedActualMinor: minorPointer(1500), EffectiveExpenseMinor: minorPointer(6000), Status: "complete"}}}
	for day := 1; day <= 3; day++ {
		amount := int64(1500)
		projection.Effects = append(projection.Effects, SourceEffect{Kind: "expected", Resolution: "expected", Source: SourceIdentity{HappeningID: "lesson", PriceID: "per-lesson"}, Currency: "EUR", AmountMinor: &amount, PeriodStartDate: "2026-09-0" + string(rune('0'+day)), ContactShares: []MoneyAllocation{{ID: "child", AmountMinor: 1500}}, AssetShares: []MoneyAllocation{{ID: "studio", AmountMinor: 1500}}})
	}
	actual, ownerExpected := int64(1500), int64(1500)
	projection.Effects = append(projection.Effects, SourceEffect{Kind: "actual", Resolution: "reconciled", Source: SourceIdentity{HappeningID: "lesson", PriceID: "per-lesson"}, Currency: "EUR", AmountMinor: &actual, ExpectedMinor: &ownerExpected, PeriodStartDate: "2026-09-04", ContactShares: []MoneyAllocation{{ID: "child", AmountMinor: 1500}}, AssetShares: []MoneyAllocation{{ID: "studio", AmountMinor: 1500}}, ExpectedContactShares: []MoneyAllocation{{ID: "child", AmountMinor: 1500}}, ExpectedAssetShares: []MoneyAllocation{{ID: "studio", AmountMinor: 1500}}})
	if err := ApplyHappeningOverrides(&projection, map[string]dbo4budgetus.BudgetOverrideDbo{"happening:lesson:per-lesson": {TargetAmountMinor: 4000, Currency: "EUR"}}); err != nil {
		t.Fatal(err)
	}
	if projection.Totals[0].KnownExpectedMinor == nil || *projection.Totals[0].KnownExpectedMinor != 4000 || projection.Totals[0].EffectiveExpenseMinor == nil || *projection.Totals[0].EffectiveExpenseMinor != 4500 {
		t.Fatalf("reconciled monthly target totals = %+v", projection.Totals)
	}
	if projection.Effects[3].TargetExpectedMinor == nil || *projection.Effects[3].TargetExpectedMinor != 1000 || *projection.Effects[3].ExpectedMinor != 1500 {
		t.Fatalf("matched share/baseline = %+v", projection.Effects[3])
	}
	for _, totals := range [][]SourceAttributionTotals{projection.Totals[0].Contacts, projection.Totals[0].Assets} {
		if len(totals) != 1 || totals[0].KnownExpectedMinor == nil || *totals[0].KnownExpectedMinor != 4000 || totals[0].RecordedActualMinor == nil || *totals[0].RecordedActualMinor != 1500 || totals[0].EffectiveExpenseMinor == nil || *totals[0].EffectiveExpenseMinor != 4500 || len(totals[0].Months) != 1 || *totals[0].Months[0].KnownExpectedMinor != 4000 {
			t.Fatalf("target-adjusted attribution summary = %+v", totals)
		}
	}
}

func TestOverdueRenewalOverrideCannotBecomeCurrentSpending(t *testing.T) {
	projection := SourceProjection{}
	overrides := map[string]dbo4budgetus.BudgetOverrideDbo{"asset-renewal:car:insurance:2026-08-01": {TargetAmountMinor: 50000, Currency: "EUR"}}
	owner := money.Amount{Currency: "EUR", Value: decimal.Decimal64p2(90000)}
	item := FinancialRenewalItem{AssetID: "car", Kind: "insurance", DueOn: "2026-08-01", TemporalBasis: "recorded_overdue", Amount: &owner}
	if err := AddAssetRenewals(&projection, "space1", []FinancialRenewalItem{item}, overrides); err != nil {
		t.Fatal(err)
	}
	if len(projection.Effects) != 1 || projection.Effects[0].AmountMinor != nil || projection.Effects[0].Override.Editable || projection.Effects[0].TemporalBasis != "recorded_overdue" || len(projection.Totals) != 0 {
		t.Fatalf("overdue reminder became spending: %+v", projection)
	}
}

func minorPointer(value int64) *int64 { return &value }

func TestAssetRenewalsAdditionalBranches(t *testing.T) {
	// 1. reallocateSourceShares with totalWeight <= 0 (covers allocationIDs and line 127)
	zeroWeights := []MoneyAllocation{{ID: "b", AmountMinor: 0}, {ID: "a", AmountMinor: 0}}
	reallocated := reallocateSourceShares(zeroWeights, 10)
	if len(reallocated) != 2 || reallocated[0].AmountMinor+reallocated[1].AmountMinor != 10 {
		t.Fatalf("expected equal allocation of zero weights, got: %+v", reallocated)
	}

	// 2. reallocateSourceShares tie break by ID (line 142)
	tieWeights := []MoneyAllocation{{ID: "b", AmountMinor: 1}, {ID: "a", AmountMinor: 1}}
	tied := reallocateSourceShares(tieWeights, 1)
	if len(tied) != 2 || tied[0].ID != "a" || tied[0].AmountMinor != 1 {
		t.Fatalf("expected tie break to favor a, got: %+v", tied)
	}

	// 3. checkedAdjust negative overflow (line 168)
	total := -dbo4budgetus.MaxSafeMoneyMinor
	if err := checkedAdjust(&total, -1); err == nil {
		t.Fatal("expected error on negative money overflow")
	}

	// 4. ApplyHappeningOverrides with empty HappeningID (line 23)
	proj := SourceProjection{Effects: []SourceEffect{{Source: SourceIdentity{HappeningID: ""}}}}
	if err := ApplyHappeningOverrides(&proj, nil); err != nil {
		t.Fatal(err)
	}

	// 5. ApplyHappeningOverrides with currency mismatch (line 34)
	amount := int64(100)
	projMismatch := SourceProjection{
		Effects: []SourceEffect{{Kind: "expected", Source: SourceIdentity{HappeningID: "h", PriceID: "p"}, Currency: "EUR", AmountMinor: &amount, PeriodStartDate: "2026-10-01"}},
	}
	overridesMismatch := map[string]dbo4budgetus.BudgetOverrideDbo{"happening:h:p": {TargetAmountMinor: 200, Currency: "USD"}}
	if err := ApplyHappeningOverrides(&projMismatch, overridesMismatch); err != nil {
		t.Fatal(err)
	}
	if len(projMismatch.IncompleteReasons) != 1 || projMismatch.IncompleteReasons[0] != "happening_override_currency_mismatch" {
		t.Fatalf("expected mismatch reason: %+v", projMismatch.IncompleteReasons)
	}

	// 6. AddAssetRenewals with amount outside safe range (line 228)
	projOver := SourceProjection{}
	badAmount := money.Amount{Currency: "EUR", Value: decimal.Decimal64p2(dbo4budgetus.MaxSafeMoneyMinor + 1)}
	if err := AddAssetRenewals(&projOver, "s", []FinancialRenewalItem{{AssetID: "a", DueOn: "2026-10-01", Amount: &badAmount}}, nil); err == nil {
		t.Fatal("expected error for excessive asset amount")
	}

	// 7. AddAssetRenewals with multiple currencies to cover sort.Slice (line 252) and empty AssetName (line 191)
	projMulti := SourceProjection{}
	usd := money.Amount{Currency: "USD", Value: decimal.Decimal64p2(100)}
	eur := money.Amount{Currency: "EUR", Value: decimal.Decimal64p2(200)}
	renewals := []FinancialRenewalItem{
		{AssetID: "u", Kind: "license", DueOn: "2026-10-01", Amount: &usd},
		{AssetID: "e", Kind: "warranty", DueOn: "2026-10-01", Amount: &eur},
	}
	if err := AddAssetRenewals(&projMulti, "s", renewals, nil); err != nil {
		t.Fatal(err)
	}
	if len(projMulti.Totals) != 2 || projMulti.Totals[0].Currency != "EUR" || projMulti.Totals[1].Currency != "USD" {
		t.Fatalf("expected sorted currencies EUR, USD: %+v", projMulti.Totals)
	}
	if projMulti.Effects[0].Title != "license" {
		t.Fatalf("expected Kind as fallback title: %q", projMulti.Effects[0].Title)
	}

	// 8. AddAssetRenewals with checkedAdd overflow (line 242 and 247)
	projAddOver := SourceProjection{}
	maxAmt := money.Amount{Currency: "EUR", Value: decimal.Decimal64p2(dbo4budgetus.MaxSafeMoneyMinor)}
	oneAmt := money.Amount{Currency: "EUR", Value: decimal.Decimal64p2(1)}
	if err := AddAssetRenewals(&projAddOver, "s", []FinancialRenewalItem{
		{AssetID: "a1", DueOn: "2026-10-01", Amount: &maxAmt},
		{AssetID: "a2", DueOn: "2026-10-01", Amount: &oneAmt},
	}, nil); err == nil {
		t.Fatal("expected checkedAdd overflow error")
	}

	// 9. AddAssetRenewals with pre-existing totals (line 179) and EffectiveExpenseMinor overflow with nil KnownExpectedMinor (line 247)
	zeroExp := int64(dbo4budgetus.MaxSafeMoneyMinor)
	projPre := SourceProjection{
		Totals: []CurrencySourceTotals{{Currency: "EUR", KnownExpectedMinor: nil, EffectiveExpenseMinor: &zeroExp, Status: "complete"}},
	}
	if err := AddAssetRenewals(&projPre, "s", []FinancialRenewalItem{
		{AssetID: "a", DueOn: "2026-10-01", Amount: &oneAmt},
	}, nil); err == nil {
		t.Fatal("expected EffectiveExpenseMinor overflow error")
	}

	// 10. ApplyHappeningOverrides owner baseline overflow (line 47)
	maxInt := dbo4budgetus.MaxSafeMoneyMinor
	projBaselineOver := SourceProjection{
		Effects: []SourceEffect{
			{Kind: "expected", Source: SourceIdentity{HappeningID: "h", PriceID: "p"}, Currency: "EUR", AmountMinor: &maxInt, PeriodStartDate: "2026-10-01"},
			{Kind: "expected", Source: SourceIdentity{HappeningID: "h", PriceID: "p"}, Currency: "EUR", AmountMinor: &maxInt, PeriodStartDate: "2026-10-02"},
		},
	}
	if err := ApplyHappeningOverrides(&projBaselineOver, nil); err == nil {
		t.Fatal("expected owner baseline overflow error")
	}

	// 11. ApplyHappeningOverrides checkedAdjust knownDelta overflow (line 97)
	projKnownOver := SourceProjection{
		Totals: []CurrencySourceTotals{{Currency: "EUR", KnownExpectedMinor: &maxInt, EffectiveExpenseMinor: minorPointer(100), Status: "complete"}},
		Effects: []SourceEffect{
			{Kind: "expected", Source: SourceIdentity{HappeningID: "h", PriceID: "p"}, Currency: "EUR", AmountMinor: minorPointer(100), PeriodStartDate: "2026-10-01"},
		},
	}
	overKnown := map[string]dbo4budgetus.BudgetOverrideDbo{"happening:h:p": {TargetAmountMinor: maxInt, Currency: "EUR"}}
	if err := ApplyHappeningOverrides(&projKnownOver, overKnown); err == nil {
		t.Fatal("expected knownDelta overflow error")
	}

	// 12. ApplyHappeningOverrides checkedAdjust effectiveDelta overflow with nil KnownExpectedMinor (line 102)
	projEffOver := SourceProjection{
		Totals: []CurrencySourceTotals{{Currency: "EUR", KnownExpectedMinor: nil, EffectiveExpenseMinor: &maxInt, Status: "complete"}},
		Effects: []SourceEffect{
			{Kind: "expected", Source: SourceIdentity{HappeningID: "h", PriceID: "p"}, Currency: "EUR", AmountMinor: minorPointer(100), PeriodStartDate: "2026-10-01"},
		},
	}
	overEff := map[string]dbo4budgetus.BudgetOverrideDbo{"happening:h:p": {TargetAmountMinor: maxInt, Currency: "EUR"}}
	if err := ApplyHappeningOverrides(&projEffOver, overEff); err == nil {
		t.Fatal("expected effectiveDelta overflow error")
	}

	// 13. ApplyHappeningOverrides remainingTarget overflow
	projTargetOver := SourceProjection{
		Effects: []SourceEffect{
			{Kind: "expected", Source: SourceIdentity{HappeningID: "h", PriceID: "p"}, Currency: "EUR", AmountMinor: minorPointer(100), PeriodStartDate: "2026-10-01"},
		},
	}
	overTargetOver := map[string]dbo4budgetus.BudgetOverrideDbo{"happening:h:p": {TargetAmountMinor: dbo4budgetus.MaxSafeMoneyMinor + 1, Currency: "EUR"}}
	if err := ApplyHappeningOverrides(&projTargetOver, overTargetOver); err == nil {
		t.Fatal("expected remainingTarget overflow error")
	}
}
