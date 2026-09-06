package projection4budgetus

import (
	"testing"

	"github.com/crediterra/money"
	"github.com/sneat-co/assetus/backend/dto4assetus"
	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
	"github.com/strongo/decimal"
)

func TestAddAssetRenewalsUsesOwnerCostAndBudgetusOverride(t *testing.T) {
	projection := SourceProjection{Totals: []CurrencySourceTotals{}, Effects: []SourceEffect{}}
	renewals := []dto4assetus.RenewalItem{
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
	renewal := dto4assetus.RenewalItem{AssetID: "car", Kind: "insurance", DueOn: "2026-10-20"}
	if err := AddAssetRenewals(&projection, "space1", []dto4assetus.RenewalItem{renewal}, nil); err != nil {
		t.Fatal(err)
	}
	if len(projection.Effects) != 1 || projection.Effects[0].AmountMinor != nil || projection.Effects[0].Resolution != "excluded" {
		t.Fatalf("unknown renewal = %+v", projection.Effects)
	}

	ownerAmount := money.Amount{Currency: "EUR", Value: decimal.Decimal64p2(1200)}
	projection = SourceProjection{Totals: []CurrencySourceTotals{}, Effects: []SourceEffect{}}
	overrides := map[string]dbo4budgetus.BudgetOverrideDbo{"asset-renewal:car:insurance:2026-10-20": {TargetAmountMinor: 1000, Currency: "GBP"}}
	renewal.Amount = &ownerAmount
	if err := AddAssetRenewals(&projection, "space1", []dto4assetus.RenewalItem{renewal}, overrides); err != nil {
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

func minorPointer(value int64) *int64 { return &value }
