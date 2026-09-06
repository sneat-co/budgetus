package projection4budgetus

import (
	"testing"

	"github.com/sneat-co/sneat-ext-contracts/calendarius/calendariusmodels"
)

func agreementCharge(id, direction string, amount int64) calendariusmodels.FinancialAgreementChargeFact {
	return calendariusmodels.FinancialAgreementChargeFact{
		OwnerSpaceID: "school", ReportingSpaceID: "family", AgreementID: "agreement-" + id,
		EnrollmentID: "enrollment-" + id, HappeningID: "music", AgreementRevision: 1, TermsRevision: 1,
		EnrollmentScope: &calendariusmodels.FinancialEnrollmentScope{Kind: calendariusmodels.FinancialEnrollmentScopeWholeHappening, Subjects: []calendariusmodels.FinancialEnrollmentSubjectRef{}},
		Title:           "Music lessons", Regular: true,
		ChargeID: id, Direction: direction, AmountMinor: &amount, Currency: "EUR",
		EconomicPeriod: calendariusmodels.FinancialChargePeriod{StartDate: "2026-09-01", EndDate: "2026-09-30"},
		TemporalBasis:  calendariusmodels.FinancialChargeBasisContractPeriod,
		BillingTiming:  calendariusmodels.FinancialChargeBillingUnknown, OwnerTimezone: "Europe/Dublin",
		InvoiceReconciliationEligible: true,
		AcceptedPrice:                 calendariusmodels.AcceptedPriceTerms{PriceID: "monthly", PriceRevision: 1, AmountMinor: amount, Currency: "EUR", Quantity: 1, Term: calendariusmodels.FinancialCommitmentTerm{Unit: "month", Length: 1}},
		ContactAttributions:           []calendariusmodels.FinancialAttribution{{ID: "child", AmountMinor: amount}},
		AssetAttributions:             []calendariusmodels.FinancialAttribution{{ID: "studio", AmountMinor: amount}},
		Status:                        calendariusmodels.FinancialChargeStatusAvailable, Diagnostics: []string{},
	}
}

func TestAddFinancialAgreementChargesSeparatesExpenseIncomeAndTransfer(t *testing.T) {
	zeroExpense, zeroActual, zeroEffective := int64(0), int64(0), int64(0)
	projection := SourceProjection{Effects: []SourceEffect{}, Totals: []CurrencySourceTotals{{Currency: "EUR", KnownExpectedMinor: &zeroExpense, RecordedActualMinor: &zeroActual, EffectiveExpenseMinor: &zeroEffective, Status: "complete"}}}
	charges := []calendariusmodels.FinancialAgreementChargeFact{
		agreementCharge("expense", calendariusmodels.FinancialChargeDirectionExpense, 4000),
		agreementCharge("income", calendariusmodels.FinancialChargeDirectionIncome, 3000),
		agreementCharge("transfer", calendariusmodels.FinancialChargeDirectionTransfer, 2000),
	}
	if err := AddFinancialAgreementCharges(&projection, charges); err != nil {
		t.Fatal(err)
	}
	if len(projection.Totals) != 1 || len(projection.Effects) != 3 {
		t.Fatalf("unexpected projection: %+v", projection)
	}
	total := projection.Totals[0]
	if total.KnownExpectedMinor == nil || *total.KnownExpectedMinor != 4000 || total.EffectiveExpenseMinor == nil || *total.EffectiveExpenseMinor != 4000 {
		t.Fatalf("expense total is wrong: %+v", total)
	}
	if total.KnownExpectedIncomeMinor == nil || *total.KnownExpectedIncomeMinor != 3000 || total.EffectiveIncomeMinor == nil || *total.EffectiveIncomeMinor != 3000 {
		t.Fatalf("income total is wrong: %+v", total)
	}
	if len(total.Months) != 1 || *total.Months[0].KnownExpectedMinor != 4000 || *total.Months[0].KnownExpectedIncomeMinor != 3000 {
		t.Fatalf("monthly directions are wrong: %+v", total.Months)
	}
	if len(total.Contacts) != 1 || *total.Contacts[0].KnownExpectedMinor != 4000 || *total.Contacts[0].KnownExpectedIncomeMinor != 3000 {
		t.Fatalf("contact directions are wrong: %+v", total.Contacts)
	}
	if got := TopExpenseEffects(projection, 10); len(got) != 1 || got[0].Direction != calendariusmodels.FinancialChargeDirectionExpense {
		t.Fatalf("income or transfer leaked into top expenses: %+v", got)
	}
}

func TestAddFinancialAgreementChargesPreservesOwnerQualifiedIdentity(t *testing.T) {
	projection := SourceProjection{Effects: []SourceEffect{}, Totals: []CurrencySourceTotals{}}
	charge := agreementCharge("charge-1", calendariusmodels.FinancialChargeDirectionExpense, 1500)
	charge.OccurrenceID = "lesson-2026-09-03"
	if err := AddFinancialAgreementCharges(&projection, []calendariusmodels.FinancialAgreementChargeFact{charge}); err != nil {
		t.Fatal(err)
	}
	effect := projection.Effects[0]
	if effect.Source.OwnerSpaceID != "school" || effect.Source.AgreementID != charge.AgreementID || effect.Source.EnrollmentID != charge.EnrollmentID || effect.Source.ChargeID != charge.ChargeID || effect.Source.OccurrenceID != charge.OccurrenceID {
		t.Fatalf("source identity was lost: %+v", effect.Source)
	}
	if effect.Owner.SpaceID != "school" || effect.Owner.EntityType != "financialAgreement" || effect.Owner.EntityID != charge.AgreementID {
		t.Fatalf("owner identity was rewritten: %+v", effect.Owner)
	}
}

func TestAddFinancialAgreementChargesWithholdsUnavailableAndRejectsDuplicate(t *testing.T) {
	projection := SourceProjection{Effects: []SourceEffect{}, Totals: []CurrencySourceTotals{}}
	unavailable := agreementCharge("unknown", calendariusmodels.FinancialChargeDirectionExpense, 100)
	unavailable.Status, unavailable.AmountMinor, unavailable.Direction = calendariusmodels.FinancialChargeStatusUnavailable, nil, ""
	unavailable.InvoiceReconciliationEligible = false
	unavailable.ContactAttributions, unavailable.AssetAttributions = []calendariusmodels.FinancialAttribution{}, []calendariusmodels.FinancialAttribution{}
	unavailable.Diagnostics = []string{"selected_price_unavailable"}
	if err := AddFinancialAgreementCharges(&projection, []calendariusmodels.FinancialAgreementChargeFact{unavailable}); err != nil {
		t.Fatal(err)
	}
	if projection.Totals[0].Status != "incomplete" || projection.Totals[0].KnownExpectedMinor != nil || projection.Totals[0].KnownExpectedIncomeMinor != nil || projection.Effects[0].Resolution != "unavailable" {
		t.Fatalf("unavailable charge was presented as complete: %+v", projection)
	}
	duplicate := agreementCharge("same", calendariusmodels.FinancialChargeDirectionExpense, 100)
	projection = SourceProjection{Effects: []SourceEffect{}, Totals: []CurrencySourceTotals{}}
	if err := AddFinancialAgreementCharges(&projection, []calendariusmodels.FinancialAgreementChargeFact{duplicate, duplicate}); err == nil {
		t.Fatal("expected duplicate owner charge identity to fail")
	}
}

func TestAddFinancialAgreementChargesAcceptsZeroNormalizedRoundingAndChecksAggregateOverflow(t *testing.T) {
	zero := agreementCharge("rounded-zero", calendariusmodels.FinancialChargeDirectionExpense, 1)
	zero.AmountMinor = minorPointer(0)
	zero.AcceptedPrice.AmountMinor = 1
	zero.AcceptedPrice.Term = calendariusmodels.FinancialCommitmentTerm{Unit: "year", Length: 1}
	zero.TemporalBasis = calendariusmodels.FinancialChargeBasisNormalized
	zero.InvoiceReconciliationEligible = false
	zero.ContactAttributions, zero.AssetAttributions = []calendariusmodels.FinancialAttribution{}, []calendariusmodels.FinancialAttribution{}
	projection := SourceProjection{Effects: []SourceEffect{}, Totals: []CurrencySourceTotals{}}
	if err := AddFinancialAgreementCharges(&projection, []calendariusmodels.FinancialAgreementChargeFact{zero}); err != nil {
		t.Fatal(err)
	}
	if len(projection.Effects) != 1 || projection.Effects[0].AmountMinor == nil || *projection.Effects[0].AmountMinor != 0 || *projection.Totals[0].KnownExpectedMinor != 0 {
		t.Fatalf("zero normalized charge was lost: %+v", projection)
	}

	first := agreementCharge("maximum-1", calendariusmodels.FinancialChargeDirectionExpense, 9_007_199_254_740_991)
	second := agreementCharge("maximum-2", calendariusmodels.FinancialChargeDirectionExpense, 9_007_199_254_740_991)
	projection = SourceProjection{Effects: []SourceEffect{}, Totals: []CurrencySourceTotals{}}
	if err := AddFinancialAgreementCharges(&projection, []calendariusmodels.FinancialAgreementChargeFact{first, second}); err == nil {
		t.Fatal("expected checked aggregate overflow")
	}
}

func TestAddFinancialAgreementChargesRebuildsMultipleCurrencyTotalsWithoutAliasing(t *testing.T) {
	existing := func(currency string, expense int64, status string) CurrencySourceTotals {
		actual, effective := int64(0), expense
		return CurrencySourceTotals{Currency: currency, KnownExpectedMinor: &expense, RecordedActualMinor: &actual, EffectiveExpenseMinor: &effective, Status: status}
	}
	projection := SourceProjection{Effects: []SourceEffect{}, Totals: []CurrencySourceTotals{
		existing("USD", 300, "complete"), existing("EUR", 100, "complete"), existing("GBP", 200, "incomplete"),
	}}
	charges := make([]calendariusmodels.FinancialAgreementChargeFact, 0, 2)
	for _, value := range []struct {
		id, currency string
		amount       int64
	}{{"eur-income", "EUR", 10}, {"usd-income", "USD", 30}} {
		charge := agreementCharge(value.id, calendariusmodels.FinancialChargeDirectionIncome, value.amount)
		charge.Currency, charge.AcceptedPrice.Currency = value.currency, value.currency
		charges = append(charges, charge)
	}
	if err := AddFinancialAgreementCharges(&projection, charges); err != nil {
		t.Fatal(err)
	}
	if len(projection.Totals) != 3 || projection.Totals[0].Currency != "EUR" || projection.Totals[1].Currency != "GBP" || projection.Totals[2].Currency != "USD" {
		t.Fatalf("currencies were overwritten or unsorted: %+v", projection.Totals)
	}
	if *projection.Totals[0].KnownExpectedMinor != 100 || *projection.Totals[0].KnownExpectedIncomeMinor != 10 || *projection.Totals[2].KnownExpectedMinor != 300 || *projection.Totals[2].KnownExpectedIncomeMinor != 30 {
		t.Fatalf("currency amounts were overwritten: %+v", projection.Totals)
	}
	if projection.Totals[1].KnownExpectedIncomeMinor != nil || projection.Totals[1].EffectiveIncomeMinor != nil {
		t.Fatalf("incomplete GBP totals were converted to trusted zeroes: %+v", projection.Totals[1])
	}
}
