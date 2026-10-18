package projection4budgetus

import (
	"testing"

	"github.com/sneat-co/sneat-ext-contracts/calendarius/calendariusmodels"
	"github.com/sneat-co/sneat-ext-contracts/splitus/contract4splitus"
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
	if err := AddFinancialAgreementCharges(&projection, charges, nil); err != nil {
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
	if err := AddFinancialAgreementCharges(&projection, []calendariusmodels.FinancialAgreementChargeFact{charge}, nil); err != nil {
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

func TestAddFinancialAgreementChargesReconcilesExactImmutableSplitusIdentity(t *testing.T) {
	charge := agreementCharge("charge-1", calendariusmodels.FinancialChargeDirectionExpense, 12000)
	charge.ReportingSpaceID = "space_1"
	charge.OccurrenceID = "owner-month"
	bill := validSourceBill("bill-1", charge.OccurrenceID, "117.00")
	bill.RecurringOccurrence.HappeningID = charge.HappeningID
	bill.ResolvedSourceEffects = []contract4splitus.ResolvedSourceEffectV1{{
		PriceID: charge.AcceptedPrice.PriceID, PriceRevision: charge.AcceptedPrice.PriceRevision, ExpectedAmount: "120.00", SourceAttributionCaptured: true,
		OwnerSpaceID: charge.OwnerSpaceID, AgreementID: charge.AgreementID, EnrollmentID: charge.EnrollmentID, ChargeID: charge.ChargeID, OccurrenceID: charge.OccurrenceID,
		Direction: charge.Direction, TemporalBasis: charge.TemporalBasis, EconomicPeriod: &contract4splitus.BillingPeriodV1{StartDate: charge.EconomicPeriod.StartDate, EndDate: charge.EconomicPeriod.EndDate}, InvoiceReconciliationEligible: true,
		ContactAttributions: []contract4splitus.SourceAttributionV1{{ID: "child", Amount: "120.00"}},
		AssetAttributions:   []contract4splitus.SourceAttributionV1{{ID: "studio", Amount: "120.00"}},
	}}
	// The owner later corrected the same stable charge from 120 to 130. The
	// accepted bill keeps its immutable 120 baseline while the current owner
	// projection remains independently visible.
	currentExpected := int64(13000)
	charge.AmountMinor, charge.AcceptedPrice.AmountMinor, charge.AcceptedPrice.PriceRevision = &currentExpected, currentExpected, 2
	charge.ContactAttributions[0].AmountMinor, charge.AssetAttributions[0].AmountMinor = currentExpected, currentExpected

	legacyBills, err := BillsWithoutReconciledAgreementCharges([]calendariusmodels.FinancialAgreementChargeFact{charge}, []contract4splitus.BillV1{bill})
	if err != nil || len(legacyBills) != 0 {
		t.Fatalf("exact bill remained in legacy matching: bills=%+v err=%v", legacyBills, err)
	}
	projection := SourceProjection{Effects: []SourceEffect{}, Totals: []CurrencySourceTotals{}}
	if err = AddFinancialAgreementCharges(&projection, []calendariusmodels.FinancialAgreementChargeFact{charge}, []contract4splitus.BillV1{bill}); err != nil {
		t.Fatal(err)
	}
	if len(projection.Effects) != 1 {
		t.Fatalf("expected one economic effect, got %+v", projection.Effects)
	}
	effect := projection.Effects[0]
	if effect.Kind != "actual" || effect.Resolution != "reconciled" || effect.BillID != bill.BillID || effect.AmountMinor == nil || *effect.AmountMinor != 11700 || effect.ExpectedMinor == nil || *effect.ExpectedMinor != 13000 || effect.CapturedExpectedMinor == nil || *effect.CapturedExpectedMinor != 12000 || effect.VarianceMinor == nil || *effect.VarianceMinor != -300 || effect.CurrentVarianceMinor == nil || *effect.CurrentVarianceMinor != -1300 {
		t.Fatalf("reconciled effect=%+v", effect)
	}
	if effect.Source.OwnerSpaceID != charge.OwnerSpaceID || effect.Source.AgreementID != charge.AgreementID || effect.Source.EnrollmentID != charge.EnrollmentID || effect.Source.ChargeID != charge.ChargeID {
		t.Fatalf("immutable identity was lost: %+v", effect.Source)
	}
	if len(effect.ExpectedContactShares) != 1 || effect.ExpectedContactShares[0].AmountMinor != 12000 || len(effect.AssetShares) != 1 || effect.AssetShares[0].AmountMinor != 11700 || effect.SourceAttributionBasis != "captured_at_acceptance" {
		t.Fatalf("captured attribution=%+v", effect)
	}
	if len(projection.Totals) != 1 || projection.Totals[0].KnownExpectedMinor == nil || *projection.Totals[0].KnownExpectedMinor != 13000 || projection.Totals[0].RecordedActualMinor == nil || *projection.Totals[0].RecordedActualMinor != 11700 || projection.Totals[0].EffectiveExpenseMinor == nil || *projection.Totals[0].EffectiveExpenseMinor != 11700 {
		t.Fatalf("reconciled totals=%+v", projection.Totals)
	}
}

func TestAgreementChargeBillMatchingRejectsPartialMismatchAndDuplicate(t *testing.T) {
	charge := agreementCharge("charge-1", calendariusmodels.FinancialChargeDirectionExpense, 12000)
	charge.ReportingSpaceID, charge.OccurrenceID = "space_1", "owner-month"
	bill := validSourceBill("bill-1", charge.OccurrenceID, "117.00")
	bill.RecurringOccurrence.HappeningID = charge.HappeningID
	bill.ResolvedSourceEffects = []contract4splitus.ResolvedSourceEffectV1{{
		PriceID: "monthly", PriceRevision: 1, ExpectedAmount: "120.00", SourceAttributionCaptured: true,
		OwnerSpaceID: charge.OwnerSpaceID, AgreementID: charge.AgreementID, EnrollmentID: charge.EnrollmentID, ChargeID: charge.ChargeID, OccurrenceID: charge.OccurrenceID,
		Direction: "expense", TemporalBasis: charge.TemporalBasis, EconomicPeriod: &contract4splitus.BillingPeriodV1{StartDate: "2026-09-01", EndDate: "2026-09-30"}, InvoiceReconciliationEligible: true,
	}}
	mismatched := bill
	mismatched.ResolvedSourceEffects = append([]contract4splitus.ResolvedSourceEffectV1(nil), bill.ResolvedSourceEffects...)
	mismatched.ResolvedSourceEffects[0].AgreementID = "different-agreement"
	remaining, err := BillsWithoutReconciledAgreementCharges([]calendariusmodels.FinancialAgreementChargeFact{charge}, []contract4splitus.BillV1{mismatched})
	if err != nil || len(remaining) != 1 {
		t.Fatalf("mismatched bill was incorrectly reconciled: bills=%+v err=%v", remaining, err)
	}
	duplicate := bill
	duplicate.BillID = "bill-2"
	if _, err = BillsWithoutReconciledAgreementCharges([]calendariusmodels.FinancialAgreementChargeFact{charge}, []contract4splitus.BillV1{bill, duplicate}); err == nil {
		t.Fatal("expected duplicate exact bills to be rejected")
	}
}

func TestAddFinancialAgreementChargesWithholdsUnavailableAndRejectsDuplicate(t *testing.T) {
	projection := SourceProjection{Effects: []SourceEffect{}, Totals: []CurrencySourceTotals{}}
	unavailable := agreementCharge("unknown", calendariusmodels.FinancialChargeDirectionExpense, 100)
	unavailable.Status, unavailable.AmountMinor, unavailable.Direction = calendariusmodels.FinancialChargeStatusUnavailable, nil, ""
	unavailable.InvoiceReconciliationEligible = false
	unavailable.ContactAttributions, unavailable.AssetAttributions = []calendariusmodels.FinancialAttribution{}, []calendariusmodels.FinancialAttribution{}
	unavailable.Diagnostics = []string{"selected_price_unavailable"}
	if err := AddFinancialAgreementCharges(&projection, []calendariusmodels.FinancialAgreementChargeFact{unavailable}, nil); err != nil {
		t.Fatal(err)
	}
	if projection.Totals[0].Status != "incomplete" || projection.Totals[0].KnownExpectedMinor != nil || projection.Totals[0].KnownExpectedIncomeMinor != nil || projection.Effects[0].Resolution != "unavailable" {
		t.Fatalf("unavailable charge was presented as complete: %+v", projection)
	}
	duplicate := agreementCharge("same", calendariusmodels.FinancialChargeDirectionExpense, 100)
	projection = SourceProjection{Effects: []SourceEffect{}, Totals: []CurrencySourceTotals{}}
	if err := AddFinancialAgreementCharges(&projection, []calendariusmodels.FinancialAgreementChargeFact{duplicate, duplicate}, nil); err == nil {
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
	if err := AddFinancialAgreementCharges(&projection, []calendariusmodels.FinancialAgreementChargeFact{zero}, nil); err != nil {
		t.Fatal(err)
	}
	if len(projection.Effects) != 1 || projection.Effects[0].AmountMinor == nil || *projection.Effects[0].AmountMinor != 0 || *projection.Totals[0].KnownExpectedMinor != 0 {
		t.Fatalf("zero normalized charge was lost: %+v", projection)
	}

	first := agreementCharge("maximum-1", calendariusmodels.FinancialChargeDirectionExpense, 9_007_199_254_740_991)
	second := agreementCharge("maximum-2", calendariusmodels.FinancialChargeDirectionExpense, 9_007_199_254_740_991)
	projection = SourceProjection{Effects: []SourceEffect{}, Totals: []CurrencySourceTotals{}}
	if err := AddFinancialAgreementCharges(&projection, []calendariusmodels.FinancialAgreementChargeFact{first, second}, nil); err == nil {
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
	if err := AddFinancialAgreementCharges(&projection, charges, nil); err != nil {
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

func TestAgreementChargesAdditionalBranches(t *testing.T) {
	// 1. nil projection
	if err := AddFinancialAgreementCharges(nil, nil, nil); err == nil {
		t.Fatal("expected error on nil projection")
	}

	// 2. matchAgreementChargeBills error on invalid bill
	proj := SourceProjection{}
	invalidBill := contract4splitus.BillV1{}
	if err := AddFinancialAgreementCharges(&proj, nil, []contract4splitus.BillV1{invalidBill}); err == nil {
		t.Fatal("expected error on invalid bill in matchAgreementChargeBills")
	}

	// 3. invalid charge
	badCharge := agreementCharge("bad", calendariusmodels.FinancialChargeDirectionExpense, 100)
	badCharge.OwnerSpaceID = ""
	if err := AddFinancialAgreementCharges(&proj, []calendariusmodels.FinancialAgreementChargeFact{badCharge}, nil); err == nil {
		t.Fatal("expected error on invalid charge")
	}

	// 4. matchAgreementChargeBills branches (bill with no RecurringOccurrence, len(ResolvedSourceEffects)!=1, !hasExactAgreementIdentity, incompatible)
	charge := agreementCharge("c1", calendariusmodels.FinancialChargeDirectionExpense, 1000)
	charge.ReportingSpaceID, charge.OccurrenceID = "space_1", "occ-1"

	// Bill with nil RecurringOccurrence
	billNoRec := validSourceBill("b_no_rec", "occ-1", "117.00")
	billNoRec.RecurringOccurrence = nil

	// Bill with 2 ResolvedSourceEffects
	billTwoResolved := validSourceBill("b_two_res", "occ-1", "117.00")
	billTwoResolved.ResolvedSourceEffects = []contract4splitus.ResolvedSourceEffectV1{
		{PriceID: "p1", PriceRevision: 1, ExpectedAmount: "60.00"},
		{PriceID: "p2", PriceRevision: 1, ExpectedAmount: "60.00"},
	}

	// Bill with ResolvedSourceEffect missing exact agreement identity
	billInexact := validSourceBill("b_inexact", "occ-1", "117.00")
	billInexact.ResolvedSourceEffects = []contract4splitus.ResolvedSourceEffectV1{
		{PriceID: "p1", PriceRevision: 1, ExpectedAmount: "120.00", OwnerSpaceID: ""},
	}

	// Bill with incompatible space ID
	billIncomp := validSourceBill("b_incomp", "occ-1", "117.00")
	billIncomp.ResolvedSourceEffects = []contract4splitus.ResolvedSourceEffectV1{{
		PriceID: charge.AcceptedPrice.PriceID, PriceRevision: 1, ExpectedAmount: "120.00",
		OwnerSpaceID: charge.OwnerSpaceID, AgreementID: charge.AgreementID, EnrollmentID: charge.EnrollmentID, ChargeID: charge.ChargeID, OccurrenceID: charge.OccurrenceID,
		Direction: charge.Direction, TemporalBasis: charge.TemporalBasis, EconomicPeriod: &contract4splitus.BillingPeriodV1{StartDate: charge.EconomicPeriod.StartDate, EndDate: charge.EconomicPeriod.EndDate},
		InvoiceReconciliationEligible: true,
	}}
	chargeIncomp := charge
	chargeIncomp.ReportingSpaceID = "different_space"

	matches, err := matchAgreementChargeBills([]calendariusmodels.FinancialAgreementChargeFact{chargeIncomp}, []contract4splitus.BillV1{
		billNoRec, billTwoResolved, billInexact, billIncomp,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 0 {
		t.Fatalf("expected 0 matches, got %d", len(matches))
	}
	if agreementBillCompatible(chargeIncomp, billIncomp, billIncomp.ResolvedSourceEffects[0]) {
		t.Fatal("expected agreementBillCompatible false")
	}

	// 5. applyAgreementBill with empty contact/asset attributions
	effect := SourceEffect{}
	validBill := validSourceBill("b_valid", "occ-1", "10.00")
	resolved := contract4splitus.ResolvedSourceEffectV1{
		ExpectedAmount:      "10.00",
		ContactAttributions: []contract4splitus.SourceAttributionV1{},
		AssetAttributions:   []contract4splitus.SourceAttributionV1{},
	}
	if err := applyAgreementBill(&effect, charge, validBill, resolved); err != nil {
		t.Fatal(err)
	}
	if effect.ExpectedContactAttributionStatus != "unattributed" || effect.ExpectedAssetAttributionStatus != "unattributed" || effect.AssetAttributionStatus != "unattributed" {
		t.Fatalf("expected unattributed statuses, got %+v", effect)
	}

	// 6. applyAgreementBill errors:
	// 6a. bill.ActualAmount overflow
	overflowAmt := contract4splitus.ExactDecimalString("90071992547409.92")
	part1 := contract4splitus.ExactDecimalString("90071992547409.91")
	part2 := contract4splitus.ExactDecimalString("0.01")
	badActualBill := contract4splitus.BillV1{
		CreateBillV1Request: contract4splitus.CreateBillV1Request{
			ContractVersion: 1, SpaceID: "space_1", BillID: "b_overflow", RecorderUserID: "u1",
			BillKind: contract4splitus.BillKindGeneral, Currency: contract4splitus.CurrencyEUR,
			ActualAmount:    overflowAmt,
			PaidAllocations: []contract4splitus.BillAllocationV1{{AllocationID: "p1", ContactID: "c1", Amount: overflowAmt}},
			OwedAllocations: []contract4splitus.BillAllocationV1{
				{AllocationID: "o1", ContactID: "c1", Amount: part1},
				{AllocationID: "o2", ContactID: "c2", Amount: part2},
			},
		},
		Revision: "1", Posting: contract4splitus.BillPostingV1{Status: contract4splitus.PostingStatusPending, OperationKey: "k1", InputDigest: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"},
		CreatedAt: "2026-09-30T12:00:00Z", UpdatedAt: "2026-09-30T12:00:00Z",
	}
	if err := applyAgreementBill(&effect, charge, badActualBill, resolved); err == nil {
		t.Fatal("expected error on bad actual amount in applyAgreementBill")
	}

	// 6b. resolved.ExpectedAmount overflow
	badRes := resolved
	badRes.ExpectedAmount = overflowAmt
	if err := applyAgreementBill(&effect, charge, validBill, badRes); err == nil {
		t.Fatal("expected error on bad resolved expected amount in applyAgreementBill")
	}

	// 6c. sourceAttributions error
	badContactRes := resolved
	badContactRes.ContactAttributions = []contract4splitus.SourceAttributionV1{{ID: "c", Amount: "bad"}}
	if err := applyAgreementBill(&effect, charge, validBill, badContactRes); err == nil {
		t.Fatal("expected error on bad contact attribution in applyAgreementBill")
	}

	badAssetRes := resolved
	badAssetRes.AssetAttributions = []contract4splitus.SourceAttributionV1{{ID: "a", Amount: "bad"}}
	if err := applyAgreementBill(&effect, charge, validBill, badAssetRes); err == nil {
		t.Fatal("expected error on bad asset attribution in applyAgreementBill")
	}

	// 7. sourceAttributions sorting and conversion
	srcAttrs, err := sourceAttributions([]contract4splitus.SourceAttributionV1{
		{ID: "z", Amount: "2.00"},
		{ID: "a", Amount: "1.00"},
	})
	if err != nil || len(srcAttrs) != 2 || srcAttrs[0].ID != "a" || srcAttrs[1].ID != "z" {
		t.Fatalf("unexpected sourceAttributions: %v, err=%v", srcAttrs, err)
	}

	// 8. financialAttributions sorting
	finAttrs := financialAttributions([]calendariusmodels.FinancialAttribution{
		{ID: "z", AmountMinor: 200},
		{ID: "a", AmountMinor: 100},
	})
	if len(finAttrs) != 2 || finAttrs[0].ID != "a" || finAttrs[1].ID != "z" {
		t.Fatalf("unexpected financialAttributions: %v", finAttrs)
	}

	// 9. addReconciledAgreementTotal
	zero1, zero2, zero3, zero4, zero5, zero6 := int64(0), int64(0), int64(0), int64(0), int64(0), int64(0)
	totComplete := &CurrencySourceTotals{
		Status:             "complete",
		KnownExpectedMinor: &zero1, RecordedActualMinor: &zero2, EffectiveExpenseMinor: &zero3,
		KnownExpectedIncomeMinor: &zero4, RecordedActualIncomeMinor: &zero5, EffectiveIncomeMinor: &zero6,
	}
	totIncomplete := &CurrencySourceTotals{Status: "incomplete"}
	if err := addReconciledAgreementTotal(totIncomplete, calendariusmodels.FinancialChargeDirectionExpense, 10, 10); err != nil {
		t.Fatal(err)
	}
	// Transfer direction
	if err := addReconciledAgreementTotal(totComplete, calendariusmodels.FinancialChargeDirectionTransfer, 10, 10); err != nil {
		t.Fatal(err)
	}
	// Invalid direction
	if err := addReconciledAgreementTotal(totComplete, "invalid", 10, 10); err == nil {
		t.Fatal("expected error on invalid direction")
	}
	// Income direction
	if err := addReconciledAgreementTotal(totComplete, calendariusmodels.FinancialChargeDirectionIncome, 10, 20); err != nil {
		t.Fatal(err)
	}
	// Overflows for addReconciledAgreementTotal
	maxVal := int64(9007199254740991)
	totOverflow := &CurrencySourceTotals{
		Status:             "complete",
		KnownExpectedMinor: &maxVal, RecordedActualMinor: &maxVal, EffectiveExpenseMinor: &maxVal,
		KnownExpectedIncomeMinor: &maxVal, RecordedActualIncomeMinor: &maxVal, EffectiveIncomeMinor: &maxVal,
	}
	if err := addReconciledAgreementTotal(totOverflow, calendariusmodels.FinancialChargeDirectionExpense, 1, 0); err == nil {
		t.Fatal("expected overflow error on expense expected")
	}
	zeroExp := int64(0)
	totOverflow.KnownExpectedMinor = &zeroExp
	if err := addReconciledAgreementTotal(totOverflow, calendariusmodels.FinancialChargeDirectionExpense, 0, 1); err == nil {
		t.Fatal("expected overflow error on expense actual")
	}
	if err := addReconciledAgreementTotal(totOverflow, calendariusmodels.FinancialChargeDirectionIncome, 1, 0); err == nil {
		t.Fatal("expected overflow error on income expected")
	}
	zeroInc := int64(0)
	totOverflow.KnownExpectedIncomeMinor = &zeroInc
	if err := addReconciledAgreementTotal(totOverflow, calendariusmodels.FinancialChargeDirectionIncome, 0, 1); err == nil {
		t.Fatal("expected overflow error on income actual")
	}

	// 10. addAgreementChargeTotal
	if err := addAgreementChargeTotal(totIncomplete, calendariusmodels.FinancialChargeDirectionExpense, 10); err != nil {
		t.Fatal(err)
	}
	if err := addAgreementChargeTotal(totComplete, "invalid", 10); err == nil {
		t.Fatal("expected error on invalid direction in addAgreementChargeTotal")
	}
	totOverflow.KnownExpectedIncomeMinor = &maxVal
	if err := addAgreementChargeTotal(totOverflow, calendariusmodels.FinancialChargeDirectionIncome, 1); err == nil {
		t.Fatal("expected overflow in addAgreementChargeTotal income")
	}

	// 11. AddFinancialAgreementCharges error propagation from matchAgreementChargeBills (applyAgreementBill failure during run)
	proj2 := SourceProjection{Totals: []CurrencySourceTotals{}}
	chargeRec := agreementCharge("rec_overflow", calendariusmodels.FinancialChargeDirectionExpense, 100)
	chargeRec.ReportingSpaceID, chargeRec.OccurrenceID = "space_1", "occ-1"
	badBillRec := validSourceBill("b_rec_overflow", "occ-1", "117.00")
	badBillRec.RecurringOccurrence.HappeningID = chargeRec.HappeningID
	badBillRec.RecurringOccurrence.ExpectedAmount = &overflowAmt
	badBillRec.RecurringOccurrence.ExpectedComparison = contract4splitus.ExpectedActualDecreased
	badBillRec.ResolvedSourceEffects = []contract4splitus.ResolvedSourceEffectV1{{
		PriceID: chargeRec.AcceptedPrice.PriceID, PriceRevision: 1, ExpectedAmount: overflowAmt,
		OwnerSpaceID: chargeRec.OwnerSpaceID, AgreementID: chargeRec.AgreementID, EnrollmentID: chargeRec.EnrollmentID, ChargeID: chargeRec.ChargeID, OccurrenceID: chargeRec.OccurrenceID,
		Direction: chargeRec.Direction, TemporalBasis: chargeRec.TemporalBasis, EconomicPeriod: &contract4splitus.BillingPeriodV1{StartDate: chargeRec.EconomicPeriod.StartDate, EndDate: chargeRec.EconomicPeriod.EndDate},
		InvoiceReconciliationEligible: true,
	}}
	if err := AddFinancialAgreementCharges(&proj2, []calendariusmodels.FinancialAgreementChargeFact{chargeRec}, []contract4splitus.BillV1{badBillRec}); err == nil {
		t.Fatal("expected error from applyAgreementBill in AddFinancialAgreementCharges")
	}

	// 12. AddFinancialAgreementCharges overflow in addReconciledAgreementTotal
	proj3 := SourceProjection{Totals: []CurrencySourceTotals{}}
	chargeOverRec := agreementCharge("rec_tot_overflow", calendariusmodels.FinancialChargeDirectionExpense, maxVal)
	chargeOverRec.ReportingSpaceID, chargeOverRec.OccurrenceID = "space_1", "occ-1"
	billRecOver := validSourceBill("b_rec_tot_over", "occ-1", "117.00")
	billRecOver.RecurringOccurrence.HappeningID = chargeOverRec.HappeningID
	billRecOver.ResolvedSourceEffects = []contract4splitus.ResolvedSourceEffectV1{{
		PriceID: chargeOverRec.AcceptedPrice.PriceID, PriceRevision: 1, ExpectedAmount: "120.00",
		OwnerSpaceID: chargeOverRec.OwnerSpaceID, AgreementID: chargeOverRec.AgreementID, EnrollmentID: chargeOverRec.EnrollmentID, ChargeID: chargeOverRec.ChargeID, OccurrenceID: chargeOverRec.OccurrenceID,
		Direction: chargeOverRec.Direction, TemporalBasis: chargeOverRec.TemporalBasis, EconomicPeriod: &contract4splitus.BillingPeriodV1{StartDate: chargeOverRec.EconomicPeriod.StartDate, EndDate: chargeOverRec.EconomicPeriod.EndDate},
		InvoiceReconciliationEligible: true,
	}}
	// First add one charge of maxVal
	if err := AddFinancialAgreementCharges(&proj3, []calendariusmodels.FinancialAgreementChargeFact{chargeOverRec}, nil); err != nil {
		t.Fatal(err)
	}
	// Next add reconciled charge that overflows
	chargeOverRec2 := chargeOverRec
	chargeOverRec2.ChargeID, chargeOverRec2.AgreementID = "c2", "a2"
	billRecOver2 := billRecOver
	billRecOver2.BillID = "b2"
	billRecOver2.ResolvedSourceEffects[0].ChargeID, billRecOver2.ResolvedSourceEffects[0].AgreementID = "c2", "a2"
	if err := AddFinancialAgreementCharges(&proj3, []calendariusmodels.FinancialAgreementChargeFact{chargeOverRec2}, []contract4splitus.BillV1{billRecOver2}); err == nil {
		t.Fatal("expected overflow error in AddFinancialAgreementCharges reconciled total")
	}
}
