package facade4budgetus

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/crediterra/money"
	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/budgetus/backend/dal4budgetus"
	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
	"github.com/sneat-co/budgetus/backend/dto4budgetus"
	"github.com/sneat-co/budgetus/backend/projection4budgetus"
	"github.com/sneat-co/sneat-core-modules/userus/dbo4userus"
	"github.com/sneat-co/sneat-ext-contracts/calendarius/calendariusmodels"
	"github.com/sneat-co/sneat-ext-contracts/splitus/contract4splitus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/strongo/decimal"
)

type outlookOccurrenceSource struct {
	items []calendariusmodels.FinancialOccurrenceCandidate
	err   error
	calls []calendariusmodels.FinancialCommitmentQuery
}

func (s *outlookOccurrenceSource) ListFinancialCommitments(_ context.Context, _ string, query calendariusmodels.FinancialCommitmentQuery) (calendariusmodels.FinancialCommitmentPage, error) {
	s.calls = append(s.calls, query)
	page := calendariusmodels.FinancialCommitmentPage{Facts: make([]calendariusmodels.FinancialCommitmentFact, 0, len(s.items))}
	for _, item := range s.items {
		if item.Title == "" {
			item.Title = item.HappeningID
		}
		if item.PeriodStartDate == "" {
			item.PeriodStartDate = query.FromMonthISO + "-01"
		}
		if item.PeriodEndDate == "" {
			month, _ := time.Parse("2006-01", query.FromMonthISO)
			item.PeriodEndDate = month.AddDate(0, 1, -1).Format("2006-01-02")
		}
		amount := int64(1)
		if item.ExpectedMinor != nil {
			amount = *item.ExpectedMinor
		}
		priceID := item.PriceID
		if priceID == "" {
			priceID = "price-" + item.HappeningID
		}
		fact := calendariusmodels.FinancialCommitmentFact{SpaceID: query.SpaceID, HappeningID: item.HappeningID, Title: item.Title, PriceRevision: int(item.PriceRevision), AssetIDs: item.AssetIDs, Prices: []calendariusmodels.FinancialCommitmentPriceFact{{PriceID: priceID, AmountMinor: amount, Currency: item.Currency, ExpenseQuantity: 1, Term: calendariusmodels.FinancialCommitmentTerm{Unit: "month", Length: 1}, Periods: []calendariusmodels.FinancialCommitmentPeriodFact{{OccurrenceID: item.OccurrenceID, PeriodStartDate: item.PeriodStartDate, PeriodEndDate: item.PeriodEndDate}}}}, Occurrences: []calendariusmodels.FinancialCommitmentOccurrenceFact{}}
		if item.CancellationFinancialEffect != "" {
			fact.Prices[0].Term.Unit, fact.Prices[0].Periods = "single", []calendariusmodels.FinancialCommitmentPeriodFact{}
			fact.Occurrences = []calendariusmodels.FinancialCommitmentOccurrenceFact{{OccurrenceID: item.OccurrenceID, ScheduledDate: item.PeriodStartDate, EffectiveDate: item.PeriodStartDate, CancellationFinancialEffect: string(item.CancellationFinancialEffect)}}
		}
		for _, link := range item.ContactLinks {
			fact.ContactLinks = append(fact.ContactLinks, calendariusmodels.FinancialCommitmentContactLink{ContactID: link.ContactID, Roles: link.Roles})
			if len(fact.Occurrences) > 0 {
				fact.Occurrences[0].ContactLinks = append(fact.Occurrences[0].ContactLinks, calendariusmodels.FinancialCommitmentContactLink{ContactID: link.ContactID, Roles: link.Roles})
			}
		}
		if item.PricingAvailability != calendariusmodels.FinancialPricingAvailable {
			fact.Diagnostics = []string{"unsupported_test_source"}
		}
		page.Facts = append(page.Facts, fact)
	}
	return page, s.err
}

type outlookBillSource struct {
	pages [][]contract4splitus.BillV1
	err   error
	calls []contract4splitus.ListBillsV1Request
}

type outlookRenewalSource struct {
	response            projection4budgetus.FinancialRenewalPage
	err                 error
	preserveNil         bool
	preserveConsistency bool
}

type outlookAgreementChargeSource struct {
	page  calendariusmodels.FinancialAgreementChargePage
	pages []calendariusmodels.FinancialAgreementChargePage
	err   error
	calls []calendariusmodels.FinancialAgreementChargeQuery
}

func (s *outlookAgreementChargeSource) ListFinancialAgreementCharges(_ context.Context, _ string, query calendariusmodels.FinancialAgreementChargeQuery) (calendariusmodels.FinancialAgreementChargePage, error) {
	s.calls = append(s.calls, query)
	if len(s.pages) > 0 {
		index := len(s.calls) - 1
		if index >= len(s.pages) {
			return calendariusmodels.FinancialAgreementChargePage{}, errors.New("unexpected page")
		}
		page := s.pages[index]
		if (page.SnapshotDigest != "" || page.IncompleteReason != "") && page.Coverages == nil {
			page.Coverages = []calendariusmodels.FinancialAgreementCoverageFact{}
		}
		return page, s.err
	}
	page := s.page
	if (page.SnapshotDigest != "" || page.IncompleteReason != "") && page.Coverages == nil {
		page.Coverages = []calendariusmodels.FinancialAgreementCoverageFact{}
	}
	return page, s.err
}

func facadeAgreementCharge(direction string, amount int64) calendariusmodels.FinancialAgreementChargeFact {
	return calendariusmodels.FinancialAgreementChargeFact{
		OwnerSpaceID: string(testSpaceID), ReportingSpaceID: string(testSpaceID), AgreementID: "music-agreement", EnrollmentID: "child-enrollment", HappeningID: "music",
		EnrollmentScope: &calendariusmodels.FinancialEnrollmentScope{Kind: calendariusmodels.FinancialEnrollmentScopeWholeHappening, Subjects: []calendariusmodels.FinancialEnrollmentSubjectRef{}},
		Title:           "Music lessons", Regular: true,
		AgreementRevision: 1, TermsRevision: 1, ChargeID: "month-2026-09", Direction: direction, AmountMinor: &amount, Currency: "EUR",
		EconomicPeriod: calendariusmodels.FinancialChargePeriod{StartDate: "2026-09-01", EndDate: "2026-09-30"}, TemporalBasis: calendariusmodels.FinancialChargeBasisContractPeriod,
		BillingTiming: calendariusmodels.FinancialChargeBillingUnknown, OwnerTimezone: "Europe/Dublin", InvoiceReconciliationEligible: true,
		AcceptedPrice:       calendariusmodels.AcceptedPriceTerms{PriceID: "monthly", PriceRevision: 1, AmountMinor: amount, Currency: "EUR", Quantity: 1, Term: calendariusmodels.FinancialCommitmentTerm{Unit: "month", Length: 1}},
		ContactAttributions: []calendariusmodels.FinancialAttribution{}, AssetAttributions: []calendariusmodels.FinancialAttribution{}, Status: calendariusmodels.FinancialChargeStatusAvailable, Diagnostics: []string{},
	}
}

func facadeAgreementCoverage(charge calendariusmodels.FinancialAgreementChargeFact) calendariusmodels.FinancialAgreementCoverageFact {
	return calendariusmodels.FinancialAgreementCoverageFact{OwnerSpaceID: charge.OwnerSpaceID, ReportingSpaceID: charge.ReportingSpaceID, AgreementID: charge.AgreementID, EnrollmentID: charge.EnrollmentID, EnrollmentScope: charge.EnrollmentScope, HappeningID: charge.HappeningID, State: calendariusmodels.FinancialAgreementStateRecordedExternal, EffectiveFromISO: "2026-09-01", Verified: true}
}

func TestOutlookServiceKeepsLegacyAmbiguityWithoutExactEnrollmentCoverage(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	ambiguous := calendariusmodels.FinancialCommitmentFact{SpaceID: string(testSpaceID), HappeningID: "music", Title: "Music", ContactLinks: []calendariusmodels.FinancialCommitmentContactLink{{ContactID: "child-a"}, {ContactID: "child-b"}}, Prices: []calendariusmodels.FinancialCommitmentPriceFact{
		{PriceID: "lesson", AmountMinor: 1500, Currency: "EUR", ExpenseQuantity: 1, Term: calendariusmodels.FinancialCommitmentTerm{Unit: "single", Length: 1}, Periods: []calendariusmodels.FinancialCommitmentPeriodFact{}},
		{PriceID: "monthly", AmountMinor: 4000, Currency: "EUR", ExpenseQuantity: 1, Term: calendariusmodels.FinancialCommitmentTerm{Unit: "month", Length: 1}, Periods: []calendariusmodels.FinancialCommitmentPeriodFact{{OccurrenceID: "legacy-month", PeriodStartDate: "2026-09-01", PeriodEndDate: "2026-09-30"}}},
	}, Occurrences: []calendariusmodels.FinancialCommitmentOccurrenceFact{}}
	charge := facadeAgreementCharge(calendariusmodels.FinancialChargeDirectionIncome, 4000)
	charge.EnrollmentScope = &calendariusmodels.FinancialEnrollmentScope{Kind: calendariusmodels.FinancialEnrollmentScopeSubjects, Subjects: []calendariusmodels.FinancialEnrollmentSubjectRef{{ExtensionID: calendariusmodels.FinancialEnrollmentSubjectContactus, EntityID: "child-a"}}}
	chargeSource := &outlookAgreementChargeSource{page: calendariusmodels.FinancialAgreementChargePage{Charges: []calendariusmodels.FinancialAgreementChargeFact{charge}, Coverages: []calendariusmodels.FinancialAgreementCoverageFact{facadeAgreementCoverage(charge)}, SnapshotConsistent: true, SnapshotDigest: "scope-a"}}
	service := OutlookService{FinancialCommitments: &pagedCommitmentSource{pages: []calendariusmodels.FinancialCommitmentPage{{Facts: []calendariusmodels.FinancialCommitmentFact{ambiguous}}}}, FinancialAgreementCharges: chargeSource, Bills: &outlookBillSource{}, FinancialRenewals: outlookRenewalSource{}}
	got, err := service.Get(userCtx(ctx, testUserID), dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(chargeSource.calls) != 1 || chargeSource.calls[0].ReportingSpaceID != string(testSpaceID) {
		t.Fatalf("charge query = %+v", chargeSource.calls)
	}
	if len(got.Details.Items) != 1 || got.Details.Items[0].Direction != calendariusmodels.FinancialChargeDirectionIncome || got.Details.Items[0].Source.AgreementID != "music-agreement" {
		t.Fatalf("selected agreement detail = %+v", got.Details.Items)
	}
	if len(got.SourceOutlook.ByCurrency) != 1 || got.SourceOutlook.ByCurrency[0].Status != "incomplete" || got.SourceOutlook.ByCurrency[0].KnownExpectedIncomeMinor != nil {
		t.Fatalf("unproven enrollment coverage was presented as complete: %+v", got.SourceOutlook.ByCurrency)
	}
	foundAmbiguity := false
	for _, status := range got.SourceOutlook.SourceStatuses {
		if status.Source == "calendarius" && status.Reason == "pricing_option_not_selected" {
			foundAmbiguity = true
		}
	}
	if !foundAmbiguity {
		t.Fatalf("legacy ambiguity disappeared without enrollment scope proof: %+v", got.SourceOutlook.SourceStatuses)
	}
}

func TestOutlookServiceUsesWholeHappeningAgreementWithoutLegacyAlternativeDoubleCount(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	ambiguous := calendariusmodels.FinancialCommitmentFact{SpaceID: string(testSpaceID), HappeningID: "music", Title: "Music", Prices: []calendariusmodels.FinancialCommitmentPriceFact{
		{PriceID: "lesson", AmountMinor: 1500, Currency: "EUR", ExpenseQuantity: 1, Term: calendariusmodels.FinancialCommitmentTerm{Unit: "single", Length: 1}, Periods: []calendariusmodels.FinancialCommitmentPeriodFact{}},
		{PriceID: "monthly", AmountMinor: 4000, Currency: "EUR", ExpenseQuantity: 1, Term: calendariusmodels.FinancialCommitmentTerm{Unit: "month", Length: 1}, Periods: []calendariusmodels.FinancialCommitmentPeriodFact{{OccurrenceID: "legacy-month", PeriodStartDate: "2026-09-01", PeriodEndDate: "2026-09-30"}}},
	}, Occurrences: []calendariusmodels.FinancialCommitmentOccurrenceFact{}}
	charge := facadeAgreementCharge(calendariusmodels.FinancialChargeDirectionExpense, 4000)
	chargeSource := &outlookAgreementChargeSource{page: calendariusmodels.FinancialAgreementChargePage{Charges: []calendariusmodels.FinancialAgreementChargeFact{charge}, Coverages: []calendariusmodels.FinancialAgreementCoverageFact{facadeAgreementCoverage(charge)}, SnapshotConsistent: true, SnapshotDigest: "whole"}}
	service := OutlookService{FinancialCommitments: &pagedCommitmentSource{pages: []calendariusmodels.FinancialCommitmentPage{{Facts: []calendariusmodels.FinancialCommitmentFact{ambiguous}}}}, FinancialAgreementCharges: chargeSource, Bills: &outlookBillSource{}, FinancialRenewals: outlookRenewalSource{}}
	got, err := service.Get(userCtx(ctx, testUserID), dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Details.Items) != 1 || got.Details.Items[0].Source.AgreementID != charge.AgreementID || len(got.SourceOutlook.ByCurrency) != 1 || got.SourceOutlook.ByCurrency[0].KnownExpectedMinor == nil || *got.SourceOutlook.ByCurrency[0].KnownExpectedMinor != 4000 || got.SourceOutlook.ByCurrency[0].Status != "complete" {
		t.Fatalf("selected whole-happening agreement was duplicated or withheld: %+v", got)
	}
	for _, status := range got.SourceOutlook.SourceStatuses {
		if status.Source == "calendarius" && status.Reason == "pricing_option_not_selected" {
			t.Fatalf("covered legacy catalog ambiguity remained: %+v", got.SourceOutlook.SourceStatuses)
		}
	}
}

func TestOutlookServiceDoesNotResurrectCatalogPriceOutsideAgreementEffectiveInterval(t *testing.T) {
	for _, tc := range []struct {
		name, from, to string
	}{
		{name: "agreement ended before window", from: "2026-01-01", to: "2026-08-31"},
		{name: "agreement begins after window", from: "2026-10-01"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, _ := newTestDBWithSpace(t, testUserID)
			legacy := calendariusmodels.FinancialCommitmentFact{SpaceID: string(testSpaceID), HappeningID: "music", Title: "Music", Prices: []calendariusmodels.FinancialCommitmentPriceFact{{PriceID: "monthly", AmountMinor: 4000, Currency: "EUR", ExpenseQuantity: 1, Term: calendariusmodels.FinancialCommitmentTerm{Unit: "month", Length: 1}, Periods: []calendariusmodels.FinancialCommitmentPeriodFact{{OccurrenceID: "legacy-month", PeriodStartDate: "2026-09-01", PeriodEndDate: "2026-09-30"}}}}, Occurrences: []calendariusmodels.FinancialCommitmentOccurrenceFact{}}
			charge := facadeAgreementCharge(calendariusmodels.FinancialChargeDirectionExpense, 4000)
			coverage := facadeAgreementCoverage(charge)
			coverage.EffectiveFromISO, coverage.EffectiveToISO = tc.from, tc.to
			source := &outlookAgreementChargeSource{page: calendariusmodels.FinancialAgreementChargePage{Charges: []calendariusmodels.FinancialAgreementChargeFact{}, Coverages: []calendariusmodels.FinancialAgreementCoverageFact{coverage}, SnapshotConsistent: true, SnapshotDigest: "coverage-only"}}
			service := OutlookService{FinancialCommitments: &pagedCommitmentSource{pages: []calendariusmodels.FinancialCommitmentPage{{Facts: []calendariusmodels.FinancialCommitmentFact{legacy}}}}, FinancialAgreementCharges: source, Bills: &outlookBillSource{}, FinancialRenewals: outlookRenewalSource{}}
			got, err := service.Get(userCtx(ctx, testUserID), dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10})
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Details.Items) != 0 || len(got.SourceOutlook.ByCurrency) != 0 {
				t.Fatalf("catalog price was resurrected outside selected-deal interval: %+v", got.SourceOutlook)
			}
		})
	}
}

func TestOutlookServiceReconcilesSplitusBillByImmutableAgreementChargeIdentity(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	currentExpected := int64(13000)
	charge := facadeAgreementCharge(calendariusmodels.FinancialChargeDirectionExpense, currentExpected)
	charge.OccurrenceID = "month:2026-09"
	charge.AcceptedPrice.PriceRevision = 2
	bill := outlookTestBill("bill-1", charge.OccurrenceID, "100.00")
	bill.RecurringOccurrence.HappeningID = charge.HappeningID
	bill.ResolvedSourceEffects = []contract4splitus.ResolvedSourceEffectV1{{
		PriceID: charge.AcceptedPrice.PriceID, PriceRevision: 1, ExpectedAmount: "120.00", SourceAttributionCaptured: true,
		OwnerSpaceID: charge.OwnerSpaceID, AgreementID: charge.AgreementID, EnrollmentID: charge.EnrollmentID, ChargeID: charge.ChargeID, OccurrenceID: charge.OccurrenceID,
		Direction: charge.Direction, TemporalBasis: charge.TemporalBasis, EconomicPeriod: &contract4splitus.BillingPeriodV1{StartDate: charge.EconomicPeriod.StartDate, EndDate: charge.EconomicPeriod.EndDate}, InvoiceReconciliationEligible: true,
	}}
	chargeSource := &outlookAgreementChargeSource{page: calendariusmodels.FinancialAgreementChargePage{Charges: []calendariusmodels.FinancialAgreementChargeFact{charge}, Coverages: []calendariusmodels.FinancialAgreementCoverageFact{facadeAgreementCoverage(charge)}, SnapshotConsistent: true, SnapshotDigest: "agreement-snapshot"}}
	service := OutlookService{FinancialCommitments: &outlookOccurrenceSource{}, FinancialAgreementCharges: chargeSource, Bills: &outlookBillSource{pages: [][]contract4splitus.BillV1{{bill}}}, FinancialRenewals: outlookRenewalSource{}}
	got, err := service.Get(userCtx(ctx, testUserID), dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Details.Items) != 1 || len(got.SourceOutlook.ActualBills) != 1 {
		t.Fatalf("bill and expected charge were not collapsed to one effect: %+v", got.SourceOutlook)
	}
	effect := got.Details.Items[0]
	if effect.Kind != "actual" || effect.Resolution != "reconciled" || effect.Source.ChargeID != charge.ChargeID || effect.CapturedExpectedMinor == nil || *effect.CapturedExpectedMinor != 12000 || effect.ExpectedMinor == nil || *effect.ExpectedMinor != currentExpected || effect.VarianceMinor == nil || *effect.VarianceMinor != -2000 || effect.CurrentVarianceMinor == nil || *effect.CurrentVarianceMinor != -3000 {
		t.Fatalf("reconciled agreement effect=%+v", effect)
	}
	if len(got.SourceOutlook.ByCurrency) != 1 || got.SourceOutlook.ByCurrency[0].KnownExpectedMinor == nil || *got.SourceOutlook.ByCurrency[0].KnownExpectedMinor != currentExpected || got.SourceOutlook.ByCurrency[0].RecordedActualMinor == nil || *got.SourceOutlook.ByCurrency[0].RecordedActualMinor != 10000 || got.SourceOutlook.ByCurrency[0].EffectiveExpenseMinor == nil || *got.SourceOutlook.ByCurrency[0].EffectiveExpenseMinor != 10000 {
		t.Fatalf("agreement bill totals=%+v", got.SourceOutlook.ByCurrency)
	}
}

func TestOutlookServiceWithholdsIncompleteAgreementChargeSource(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	chargeSource := &outlookAgreementChargeSource{page: calendariusmodels.FinancialAgreementChargePage{Charges: []calendariusmodels.FinancialAgreementChargeFact{}, SnapshotConsistent: false, IncompleteReason: "query_limit"}}
	amount := int64(12000)
	service := OutlookService{FinancialCommitments: &outlookOccurrenceSource{items: []calendariusmodels.FinancialOccurrenceCandidate{{HappeningID: "mortgage", OccurrenceID: "month", Title: "Mortgage", Currency: "EUR", ExpectedMinor: &amount, PricingAvailability: calendariusmodels.FinancialPricingAvailable}}}, FinancialAgreementCharges: chargeSource, Bills: &outlookBillSource{}, FinancialRenewals: outlookRenewalSource{}}
	got, err := service.Get(userCtx(ctx, testUserID), dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Details.Items) != 1 || got.Details.Items[0].Title != "Mortgage" || len(got.SourceOutlook.ByCurrency) != 1 || got.SourceOutlook.ByCurrency[0].Status != "incomplete" || got.SourceOutlook.ByCurrency[0].KnownExpectedMinor != nil {
		t.Fatalf("independent detail was lost or partial totals leaked: %+v", got)
	}
	found := false
	for _, status := range got.SourceOutlook.SourceStatuses {
		if status.Source == "calendarius_agreements" && status.Status == "incomplete" && status.Reason == "query_limit" {
			found = true
		}
	}
	if !found {
		t.Fatalf("agreement source incompleteness not disclosed: %+v", got.SourceOutlook.SourceStatuses)
	}
}

func TestLoadAgreementChargesRejectsProviderAndOwnerFailures(t *testing.T) {
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	if _, _, complete, reason := (OutlookService{}).loadAgreementCharges(context.Background(), testUserID, request); complete || reason != "provider_unavailable" {
		t.Fatalf("nil provider = %v, %q", complete, reason)
	}
	for name, source := range map[string]*outlookAgreementChargeSource{
		"provider error": {err: errors.New("outage")},
		"invalid page":   {page: calendariusmodels.FinancialAgreementChargePage{}},
	} {
		if _, _, complete, reason := (OutlookService{FinancialAgreementCharges: source}).loadAgreementCharges(context.Background(), testUserID, request); complete || reason != "owner_query_failed" {
			t.Fatalf("%s = %v, %q", name, complete, reason)
		}
	}
	foreign := facadeAgreementCharge(calendariusmodels.FinancialChargeDirectionExpense, 100)
	foreign.ReportingSpaceID = "another-space"
	duplicate := facadeAgreementCharge(calendariusmodels.FinancialChargeDirectionExpense, 100)
	for name, charges := range map[string][]calendariusmodels.FinancialAgreementChargeFact{
		"foreign reporting Space": {foreign},
		"duplicate identity":      {duplicate, duplicate},
	} {
		source := &outlookAgreementChargeSource{page: calendariusmodels.FinancialAgreementChargePage{Charges: charges, SnapshotConsistent: true, SnapshotDigest: "owner-snapshot"}}
		if _, _, complete, reason := (OutlookService{FinancialAgreementCharges: source}).loadAgreementCharges(context.Background(), testUserID, request); complete || reason != "invalid_owner_record" {
			t.Fatalf("%s = %v, %q", name, complete, reason)
		}
	}
}

func TestLoadAgreementChargesReadsAllDigestBoundPages(t *testing.T) {
	first := facadeAgreementCharge(calendariusmodels.FinancialChargeDirectionExpense, 100)
	first.ChargeID = "first"
	second := facadeAgreementCharge(calendariusmodels.FinancialChargeDirectionExpense, 200)
	second.ChargeID = "second"
	source := &outlookAgreementChargeSource{pages: []calendariusmodels.FinancialAgreementChargePage{
		{Charges: []calendariusmodels.FinancialAgreementChargeFact{first}, HasMore: true, NextCursor: "next", SnapshotConsistent: true, SnapshotDigest: "digest"},
		{Charges: []calendariusmodels.FinancialAgreementChargeFact{second}, SnapshotConsistent: true, SnapshotDigest: "digest"},
	}}
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	charges, _, complete, reason := (OutlookService{FinancialAgreementCharges: source}).loadAgreementCharges(context.Background(), testUserID, request)
	if !complete || reason != "" || len(charges) != 2 || len(source.calls) != 2 || source.calls[0].Cursor != "" || source.calls[1].Cursor != "next" {
		t.Fatalf("digest-bound pages = charges %+v complete=%v reason=%q calls=%+v", charges, complete, reason, source.calls)
	}
	source.pages[1].SnapshotDigest = "changed"
	source.calls = nil
	charges, _, complete, reason = (OutlookService{FinancialAgreementCharges: source}).loadAgreementCharges(context.Background(), testUserID, request)
	if complete || reason != "owner_snapshot_changed" || len(charges) != 1 {
		t.Fatalf("changed snapshot = charges %+v complete=%v reason=%q", charges, complete, reason)
	}
}

func TestLegacyFactsOutsideAgreementCoverageRequiresExactEnrollmentScope(t *testing.T) {
	fact := calendariusmodels.FinancialCommitmentFact{SpaceID: "family", HappeningID: "music", AssetIDs: []string{}, ContactLinks: []calendariusmodels.FinancialCommitmentContactLink{{ContactID: "child-a"}, {ContactID: "child-b"}}}
	charge := facadeAgreementCharge(calendariusmodels.FinancialChargeDirectionExpense, 4000)
	charge.OwnerSpaceID, charge.HappeningID = "family", "music"
	charge.EnrollmentScope = &calendariusmodels.FinancialEnrollmentScope{Kind: calendariusmodels.FinancialEnrollmentScopeSubjects, Subjects: []calendariusmodels.FinancialEnrollmentSubjectRef{{ExtensionID: calendariusmodels.FinancialEnrollmentSubjectContactus, EntityID: "child-a"}}}
	coverage := facadeAgreementCoverage(charge)
	remaining, diagnostics := legacyFactsOutsideAgreementCoverage([]calendariusmodels.FinancialCommitmentFact{fact}, []calendariusmodels.FinancialAgreementCoverageFact{coverage})
	if len(remaining) != 1 || len(diagnostics) != 1 || diagnostics[0] != "agreement_scope_overlap_unresolved:music" {
		t.Fatalf("partial subject coverage suppressed legacy fact: remaining=%+v diagnostics=%+v", remaining, diagnostics)
	}
	charge.EnrollmentScope.Subjects = append(charge.EnrollmentScope.Subjects, calendariusmodels.FinancialEnrollmentSubjectRef{ExtensionID: calendariusmodels.FinancialEnrollmentSubjectContactus, EntityID: "child-b"})
	coverage = facadeAgreementCoverage(charge)
	remaining, diagnostics = legacyFactsOutsideAgreementCoverage([]calendariusmodels.FinancialCommitmentFact{fact}, []calendariusmodels.FinancialAgreementCoverageFact{coverage})
	if len(remaining) != 0 || len(diagnostics) != 0 {
		t.Fatalf("complete subject coverage retained legacy fact: remaining=%+v diagnostics=%+v", remaining, diagnostics)
	}
	charge.EnrollmentScope = &calendariusmodels.FinancialEnrollmentScope{Kind: calendariusmodels.FinancialEnrollmentScopeWholeHappening, Subjects: []calendariusmodels.FinancialEnrollmentSubjectRef{}}
	coverage = facadeAgreementCoverage(charge)
	remaining, diagnostics = legacyFactsOutsideAgreementCoverage([]calendariusmodels.FinancialCommitmentFact{fact}, []calendariusmodels.FinancialAgreementCoverageFact{coverage})
	if len(remaining) != 0 || len(diagnostics) != 0 {
		t.Fatalf("whole-happening coverage retained legacy fact: remaining=%+v diagnostics=%+v", remaining, diagnostics)
	}
}

func TestOutlookServiceRejectsUnsafeAgreementChargeAggregate(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	first := facadeAgreementCharge(calendariusmodels.FinancialChargeDirectionExpense, 9_007_199_254_740_991)
	second := facadeAgreementCharge(calendariusmodels.FinancialChargeDirectionExpense, 9_007_199_254_740_991)
	second.AgreementID, second.EnrollmentID, second.ChargeID = "another-agreement", "another-enrollment", "another-charge"
	source := &outlookAgreementChargeSource{page: calendariusmodels.FinancialAgreementChargePage{Charges: []calendariusmodels.FinancialAgreementChargeFact{first, second}, SnapshotConsistent: true, SnapshotDigest: "owner-snapshot"}}
	service := OutlookService{FinancialCommitments: &outlookOccurrenceSource{}, FinancialAgreementCharges: source, Bills: &outlookBillSource{}, FinancialRenewals: outlookRenewalSource{}}
	_, err := service.Get(userCtx(ctx, testUserID), dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10})
	if err == nil {
		t.Fatal("expected checked agreement charge aggregate failure")
	}
}

func (s outlookRenewalSource) ListFinancialRenewals(_ facade.ContextWithUser, _ projection4budgetus.FinancialRenewalQuery) (projection4budgetus.FinancialRenewalPage, error) {
	if !s.preserveNil && s.response.Renewals == nil {
		s.response.Renewals = []projection4budgetus.FinancialRenewalItem{}
	}
	if !s.preserveNil && s.response.OverdueRenewals == nil {
		s.response.OverdueRenewals = []projection4budgetus.FinancialRenewalItem{}
	}
	if s.err == nil && s.response.IncompleteReason == "" && !s.preserveConsistency {
		s.response.SnapshotConsistent = true
	}
	return s.response, s.err
}

type repeatingOutlookBillSource struct {
	page []contract4splitus.BillV1
	next string
}

func (s repeatingOutlookBillSource) ListBillDetails(_ context.Context, _ string, _ contract4splitus.ListBillsV1Request) ([]contract4splitus.BillV1, *string, error) {
	next := s.next
	if next == "" && s.page != nil {
		next = "same"
	}
	return s.page, &next, nil
}

type pagedCommitmentSource struct {
	pages []calendariusmodels.FinancialCommitmentPage
	calls int
}

func (s *pagedCommitmentSource) ListFinancialCommitments(context.Context, string, calendariusmodels.FinancialCommitmentQuery) (calendariusmodels.FinancialCommitmentPage, error) {
	index := s.calls
	s.calls++
	if index >= len(s.pages) {
		return calendariusmodels.FinancialCommitmentPage{Facts: []calendariusmodels.FinancialCommitmentFact{}}, nil
	}
	return s.pages[index], nil
}

func (s *outlookBillSource) ListBillDetails(_ context.Context, _ string, request contract4splitus.ListBillsV1Request) ([]contract4splitus.BillV1, *string, error) {
	s.calls = append(s.calls, request)
	if s.err != nil {
		return nil, nil, s.err
	}
	index := 0
	if request.Cursor != nil {
		index = 1
	}
	if index >= len(s.pages) {
		return []contract4splitus.BillV1{}, nil, nil
	}
	var next *string
	if index+1 < len(s.pages) {
		value := "next"
		next = &value
	}
	return s.pages[index], next, nil
}

func TestOutlookServiceComputesCompleteSummaryBeforePaging(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	seedOutlookEntry(t, ctx, db, "salary", dbo4budgetus.EntrySnapshot{Title: "Salary", Direction: "income", State: "expected", AmountMinor: 300000, Currency: "EUR", Frequency: "monthly", StartDate: "2026-01-01"})
	expected := int64(12000)
	occurrences := &outlookOccurrenceSource{items: []calendariusmodels.FinancialOccurrenceCandidate{
		{HappeningID: "h1", OccurrenceID: "o1", Title: "One", PeriodStartDate: "2026-09-01", PeriodEndDate: "2026-09-30", Currency: "EUR", ExpectedMinor: &expected, PricingAvailability: calendariusmodels.FinancialPricingAvailable},
		{HappeningID: "h2", OccurrenceID: "o2", Title: "Two", PeriodStartDate: "2026-10-01", PeriodEndDate: "2026-10-31", Currency: "EUR", ExpectedMinor: &expected, PricingAvailability: calendariusmodels.FinancialPricingAvailable},
	}}
	bills := &outlookBillSource{pages: [][]contract4splitus.BillV1{{outlookTestBill("bill-1", "o1", "100.00")}, {}}}
	incomeCharge := facadeAgreementCharge(calendariusmodels.FinancialChargeDirectionIncome, 30000)
	incomeCharge.HappeningID, incomeCharge.AgreementID, incomeCharge.EnrollmentID, incomeCharge.ChargeID = "teaching", "agreement-income", "enrollment-income", "charge-income"
	chargeSource := &outlookAgreementChargeSource{page: calendariusmodels.FinancialAgreementChargePage{Charges: []calendariusmodels.FinancialAgreementChargeFact{incomeCharge}, Coverages: []calendariusmodels.FinancialAgreementCoverageFact{facadeAgreementCoverage(incomeCharge)}, SnapshotConsistent: true, SnapshotDigest: "income-snapshot"}}
	service := OutlookService{FinancialCommitments: occurrences, FinancialAgreementCharges: chargeSource, Bills: bills, FinancialRenewals: outlookRenewalSource{}}
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 2, PageSize: 1}
	one, err := service.Get(userCtx(ctx, testUserID), request)
	if err != nil {
		t.Fatal(err)
	}
	request.PageSize = 50
	fifty, err := service.Get(userCtx(ctx, testUserID), request)
	if err != nil {
		t.Fatal(err)
	}
	if len(one.Details.Items) != 1 || one.Details.NextCursor == "" || len(fifty.Details.Items) != 3 || fifty.Details.NextCursor != "" {
		t.Fatalf("pages: one=%+v fifty=%+v", one.Details, fifty.Details)
	}
	if len(one.SourceOutlook.ByCurrency) != 1 || len(fifty.SourceOutlook.ByCurrency) != 1 || !sameOutlookTotal(one.SourceOutlook.ByCurrency[0], fifty.SourceOutlook.ByCurrency[0]) {
		t.Fatalf("summary changed with page size: one=%+v fifty=%+v", one.SourceOutlook, fifty.SourceOutlook)
	}
	if len(one.SourceOutlook.ActualBills) != 1 || len(one.SourceOutlook.TopExpenses) != 2 || len(one.SourceOutlook.ByCurrency[0].Months) != 2 {
		t.Fatalf("server summaries = %+v", one.SourceOutlook)
	}
	if len(one.ManualOutlook) != 1 || one.ManualOutlook[0].Expected.IncomeMinor != 600000 || len(one.ManualOutlook[0].Months) != 2 {
		t.Fatalf("manual summary = %+v", one.ManualOutlook)
	}
	if len(one.CombinedExpected) != 1 || !reflect.DeepEqual(one.CombinedExpected, fifty.CombinedExpected) || one.CombinedExpected[0].IncomeMinor == nil || *one.CombinedExpected[0].IncomeMinor != 630000 || one.CombinedExpected[0].CommitmentsMinor == nil || *one.CombinedExpected[0].CommitmentsMinor != 24000 || one.CombinedExpected[0].PositionMinor == nil || *one.CombinedExpected[0].PositionMinor != 606000 {
		t.Fatalf("combined expected summary changed with detail paging: one=%+v fifty=%+v", one.CombinedExpected, fifty.CombinedExpected)
	}
	total := one.SourceOutlook.ByCurrency[0]
	if total.RecordedActualMinor == nil || *total.RecordedActualMinor != 10000 || total.EffectiveExpenseMinor == nil || *total.EffectiveExpenseMinor != 22000 || total.KnownExpectedMinor == nil || *total.KnownExpectedMinor != 24000 {
		t.Fatalf("source totals = %+v", total)
	}
	if total.KnownExpectedIncomeMinor == nil || *total.KnownExpectedIncomeMinor != 30000 || total.RecordedActualIncomeMinor == nil || *total.RecordedActualIncomeMinor != 0 || total.EffectiveIncomeMinor == nil || *total.EffectiveIncomeMinor != 30000 {
		t.Fatalf("source income totals = %+v", total)
	}
	request.PageSize, request.Cursor = 1, one.Details.NextCursor
	next, err := service.Get(userCtx(ctx, testUserID), request)
	if err != nil || len(next.Details.Items) != 1 || next.Details.Items[0].Source == one.Details.Items[0].Source || !sameOutlookTotal(next.SourceOutlook.ByCurrency[0], total) {
		t.Fatalf("next page = %+v, %v", next, err)
	}
	changed := int64(13000)
	occurrences.items[1].ExpectedMinor = &changed
	request.Cursor = one.Details.NextCursor
	if _, err := service.Get(userCtx(ctx, testUserID), request); !errors.Is(err, ErrInvalidOutlookRequest) {
		t.Fatalf("changed-source cursor error = %v", err)
	}
	if len(occurrences.calls) != 4 || len(bills.calls) != 8 {
		t.Fatalf("owner calls calendar=%d bills=%d", len(occurrences.calls), len(bills.calls))
	}
}

func TestOutlookWithholdsTotalsWhenLegacyPriceChoiceIsAmbiguous(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	periods := []calendariusmodels.FinancialCommitmentPeriodFact{{OccurrenceID: "month:2026-09", PeriodStartDate: "2026-09-01", PeriodEndDate: "2026-09-30"}}
	monthly := calendariusmodels.FinancialCommitmentPriceFact{PriceID: "monthly", AmountMinor: 4000, Currency: "EUR", ExpenseQuantity: 1, Term: calendariusmodels.FinancialCommitmentTerm{Unit: "month", Length: 1}, Periods: periods}
	ambiguous := calendariusmodels.FinancialCommitmentFact{SpaceID: string(testSpaceID), HappeningID: "lesson", Title: "Music", Prices: []calendariusmodels.FinancialCommitmentPriceFact{monthly, {PriceID: "per-lesson", AmountMinor: 1500, Currency: "EUR", ExpenseQuantity: 1, Term: calendariusmodels.FinancialCommitmentTerm{Unit: "single", Length: 1}, Periods: []calendariusmodels.FinancialCommitmentPeriodFact{}}}, Occurrences: []calendariusmodels.FinancialCommitmentOccurrenceFact{{OccurrenceID: "slot@2026-09-02", ScheduledDate: "2026-09-02", EffectiveDate: "2026-09-02"}}}
	known := calendariusmodels.FinancialCommitmentFact{SpaceID: string(testSpaceID), HappeningID: "mortgage", Title: "Mortgage", Prices: []calendariusmodels.FinancialCommitmentPriceFact{monthly}, Occurrences: []calendariusmodels.FinancialCommitmentOccurrenceFact{}}
	service := OutlookService{FinancialCommitments: &pagedCommitmentSource{pages: []calendariusmodels.FinancialCommitmentPage{{Facts: []calendariusmodels.FinancialCommitmentFact{ambiguous, known}}}}, Bills: &outlookBillSource{}, FinancialRenewals: outlookRenewalSource{}}
	got, err := service.Get(userCtx(ctx, testUserID), dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Details.Items) != 1 || got.Details.Items[0].Source.HappeningID != "mortgage" {
		t.Fatalf("ambiguous alternatives leaked into details: %+v", got.Details)
	}
	if len(got.SourceOutlook.ByCurrency) != 1 {
		t.Fatalf("source summaries = %+v", got.SourceOutlook)
	}
	total := got.SourceOutlook.ByCurrency[0]
	if total.Status != "incomplete" || total.KnownExpectedMinor != nil || total.EffectiveExpenseMinor != nil || len(got.SourceOutlook.TopExpenses) != 0 {
		t.Fatalf("partial source facts claimed complete totals: %+v", got.SourceOutlook)
	}
	if got.SourceOutlook.SourceStatuses[1].Reason != "pricing_option_not_selected" {
		t.Fatalf("missing actionable source reason: %+v", got.SourceOutlook.SourceStatuses)
	}
}

func TestOutlookServiceFirstUseWorksWithOnlySalaryAndRent(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	seedOutlookEntry(t, ctx, db, "salary", dbo4budgetus.EntrySnapshot{Title: "Salary", Direction: "income", State: "expected", AmountMinor: 300000, Currency: "EUR", Frequency: "monthly", StartDate: "2026-01-01"})
	seedOutlookEntry(t, ctx, db, "rent", dbo4budgetus.EntrySnapshot{Title: "Rent", Direction: "expense", State: "expected", AmountMinor: 120000, Currency: "EUR", Frequency: "monthly", StartDate: "2026-01-01"})
	service := OutlookService{FinancialCommitments: &outlookOccurrenceSource{}, Bills: &outlookBillSource{}, FinancialRenewals: outlookRenewalSource{}}
	got, err := service.Get(userCtx(ctx, testUserID), dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 2, PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.ManualOutlook) != 1 || got.ManualOutlook[0].Expected.IncomeMinor != 600000 || got.ManualOutlook[0].Expected.ExpenseMinor != 240000 || got.ManualOutlook[0].Expected.LikelyPositionMinor != 360000 {
		t.Fatalf("first-use manual outlook = %+v", got.ManualOutlook)
	}
	if len(got.SourceOutlook.ByCurrency) != 0 || len(got.Details.Items) != 0 {
		t.Fatalf("empty owner sources = %+v/%+v", got.SourceOutlook, got.Details)
	}
	for _, status := range got.SourceOutlook.SourceStatuses {
		if status.Status != "complete" {
			t.Fatalf("empty configured source marked incomplete: %+v", status)
		}
		if status.SourceID != status.Source || status.State != "complete" || status.Reasons == nil || status.QueryWindow.FromMonthISO != "2026-09" || status.QueryWindow.Months != 2 {
			t.Fatalf("typed source status = %+v", status)
		}
	}
}

func TestOutlookServiceIncludesAssetRenewalAndBudgetusOverride(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	now := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	overrideID := "asset-renewal:domain:contract:2026-10-10"
	override := &dbo4budgetus.BudgetOverrideDbo{TargetAmountMinor: 1500, Currency: "EUR", UpdatedAt: now, UpdatedBy: testUserID}
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Insert(ctx, record.NewRecordWithData(dal4budgetus.NewOverrideKey(testSpaceID, overrideID), override))
	}); err != nil {
		t.Fatal(err)
	}
	renewal := projection4budgetus.FinancialRenewalItem{AssetID: "domain", AssetName: "Family domain", Kind: "contract", DueOn: "2026-10-10", Amount: &money.Amount{Currency: "EUR", Value: decimal.Decimal64p2(1200)}}
	service := OutlookService{FinancialCommitments: &outlookOccurrenceSource{}, Bills: &outlookBillSource{}, FinancialRenewals: outlookRenewalSource{response: projection4budgetus.FinancialRenewalPage{Renewals: []projection4budgetus.FinancialRenewalItem{renewal}, OverdueRenewals: []projection4budgetus.FinancialRenewalItem{}, SnapshotConsistent: true}}}
	got, err := service.Get(userCtx(ctx, testUserID), dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 2, PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.SourceOutlook.ByCurrency) != 1 || got.SourceOutlook.ByCurrency[0].KnownExpectedMinor == nil || *got.SourceOutlook.ByCurrency[0].KnownExpectedMinor != 1500 {
		t.Fatalf("asset renewal summary = %+v", got.SourceOutlook)
	}
	if len(got.Details.Items) != 1 || got.Details.Items[0].Owner.ExtensionID != "assetus" || got.Details.Items[0].Override == nil || got.Details.Items[0].Override.CurrentTargetMinor == nil || *got.Details.Items[0].Override.CurrentTargetMinor != 1500 {
		t.Fatalf("asset renewal detail = %+v", got.Details)
	}
}

func TestLoadFinancialRenewalsDisclosesProviderFailuresAndSnapshotLimits(t *testing.T) {
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	ctx := facade.NewContextWithUserID(context.Background(), testUserID)
	for name, service := range map[string]OutlookService{
		"missing":                   {},
		"outage":                    {FinancialRenewals: outlookRenewalSource{err: errors.New("outage")}},
		"nil arrays":                {FinancialRenewals: outlookRenewalSource{response: projection4budgetus.FinancialRenewalPage{SnapshotConsistent: true}, preserveNil: true}},
		"mutable page":              {FinancialRenewals: outlookRenewalSource{response: projection4budgetus.FinancialRenewalPage{Renewals: []projection4budgetus.FinancialRenewalItem{}, OverdueRenewals: []projection4budgetus.FinancialRenewalItem{}, IncompleteReason: "asset_collection_mutable_between_pages"}}},
		"more without cursor":       {FinancialRenewals: outlookRenewalSource{response: projection4budgetus.FinancialRenewalPage{Renewals: []projection4budgetus.FinancialRenewalItem{}, OverdueRenewals: []projection4budgetus.FinancialRenewalItem{}, HasMore: true, IncompleteReason: "asset_collection_mutable_between_pages"}}},
		"incomplete without reason": {FinancialRenewals: outlookRenewalSource{response: projection4budgetus.FinancialRenewalPage{Renewals: []projection4budgetus.FinancialRenewalItem{}, OverdueRenewals: []projection4budgetus.FinancialRenewalItem{}}, preserveConsistency: true}},
		"consistent with reason":    {FinancialRenewals: outlookRenewalSource{response: projection4budgetus.FinancialRenewalPage{Renewals: []projection4budgetus.FinancialRenewalItem{}, OverdueRenewals: []projection4budgetus.FinancialRenewalItem{}, SnapshotConsistent: true, IncompleteReason: "unexpected"}}},
	} {
		t.Run(name, func(t *testing.T) {
			_, complete, reason := service.loadFinancialRenewals(ctx, request)
			if complete || reason == "" {
				t.Fatalf("complete=%v reason=%q", complete, reason)
			}
		})
	}
}

func TestLoadFinancialRenewalsKeepsOverdueReminderVisible(t *testing.T) {
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	overdue := projection4budgetus.FinancialRenewalItem{AssetID: "car", Kind: "insurance", DueOn: "2026-08-01", TemporalBasis: "recorded_overdue"}
	service := OutlookService{FinancialRenewals: outlookRenewalSource{response: projection4budgetus.FinancialRenewalPage{Renewals: []projection4budgetus.FinancialRenewalItem{}, OverdueRenewals: []projection4budgetus.FinancialRenewalItem{overdue}, SnapshotConsistent: true}}}
	items, complete, reason := service.loadFinancialRenewals(facade.NewContextWithUserID(context.Background(), testUserID), request)
	if !complete || reason != "" || len(items) != 1 || items[0].TemporalBasis != "recorded_overdue" {
		t.Fatalf("overdue renewal discarded: items=%+v complete=%v reason=%q", items, complete, reason)
	}
}

func TestLoadOutlookOverridesEnforcesAuthorityAndStorageIntegrity(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	if _, _, err := loadOutlookOverrides(userCtx(ctx, otherUserID), testSpaceID); !errors.Is(err, facade.ErrUnauthorized) {
		t.Fatalf("missing actor error = %v", err)
	}
	outage := errors.New("storage outage")
	failingCtx := facade.WithSneatDB(ctx, failingWriteDB{DB: db, failGet: func(r record.Record) error {
		if r.Key().Collection() == "users" {
			return outage
		}
		return nil
	}})
	if _, _, err := loadOutlookOverrides(userCtx(failingCtx, testUserID), testSpaceID); !errors.Is(err, outage) {
		t.Fatalf("actor storage error = %v", err)
	}
	oldExecute := executeOutlookQuery
	t.Cleanup(func() { executeOutlookQuery = oldExecute })
	executeOutlookQuery = func(context.Context, dal.Query, dal.QueryExecutor, ...dal.ReaderOption) ([]record.Record, error) {
		return nil, outage
	}
	if _, _, err := loadOutlookOverrides(userCtx(ctx, testUserID), testSpaceID); !errors.Is(err, outage) {
		t.Fatalf("query storage error = %v", err)
	}
	executeOutlookQuery = oldExecute

	invalid := &dbo4budgetus.BudgetOverrideDbo{TargetAmountMinor: -1, Currency: "EUR", UpdatedAt: time.Now(), UpdatedBy: testUserID}
	executeOutlookQuery = func(context.Context, dal.Query, dal.QueryExecutor, ...dal.ReaderOption) ([]record.Record, error) {
		return []record.Record{record.NewRecordWithData(dal4budgetus.NewOverrideKey(testSpaceID, "invalid"), invalid)}, nil
	}
	if _, _, err := loadOutlookOverrides(userCtx(ctx, testUserID), testSpaceID); err == nil {
		t.Fatal("invalid persisted override accepted")
	}
	parent := dal4budgetus.NewOverrideKey(testSpaceID, "invalid").Parent()
	executeOutlookQuery = func(context.Context, dal.Query, dal.QueryExecutor, ...dal.ReaderOption) ([]record.Record, error) {
		return []record.Record{record.NewRecordWithData(record.NewKeyWithParentAndID(parent, "overrides", 1), &dbo4budgetus.BudgetOverrideDbo{TargetAmountMinor: 1, Currency: "EUR", UpdatedAt: time.Now(), UpdatedBy: testUserID})}, nil
	}
	if _, _, err := loadOutlookOverrides(userCtx(ctx, testUserID), testSpaceID); err == nil {
		t.Fatal("non-string override ID accepted")
	}
	executeOutlookQuery = oldExecute
	valid := &dbo4budgetus.BudgetOverrideDbo{TargetAmountMinor: 1, Currency: "EUR", UpdatedAt: time.Now(), UpdatedBy: testUserID}
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Insert(ctx, record.NewRecordWithData(dal4budgetus.NewOverrideKey(testSpaceID, "valid"), valid))
	}); err != nil {
		t.Fatal(err)
	}
	oldLimit := outlookOwnerRecordLimit
	outlookOwnerRecordLimit = 0
	t.Cleanup(func() { outlookOwnerRecordLimit = oldLimit })
	if _, complete, err := loadOutlookOverrides(userCtx(ctx, testUserID), testSpaceID); err != nil || complete {
		t.Fatalf("bounded override query complete=%v err=%v", complete, err)
	}
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		actor := dbo4userus.NewUserEntry(testUserID)
		if err := tx.Get(ctx, actor.Record); err != nil {
			return err
		}
		actor.Data.Spaces, actor.Data.SpaceIDs = nil, nil
		return tx.Set(ctx, actor.Record)
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := loadOutlookOverrides(userCtx(ctx, testUserID), testSpaceID); !errors.Is(err, facade.ErrUnauthorized) {
		t.Fatalf("actor without Space error = %v", err)
	}
}

func TestOutlookServiceSurfacesProjectionStageFailures(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	service := OutlookService{FinancialCommitments: &outlookOccurrenceSource{}, Bills: &outlookBillSource{}, FinancialRenewals: outlookRenewalSource{}}
	boom := errors.New("projection failed")
	oldApply, oldAdd, oldPage := applyHappeningOverrides, addAssetRenewals, pageSourceProjection
	t.Cleanup(func() { applyHappeningOverrides, addAssetRenewals, pageSourceProjection = oldApply, oldAdd, oldPage })
	applyHappeningOverrides = func(*projection4budgetus.SourceProjection, map[string]dbo4budgetus.BudgetOverrideDbo) error {
		return boom
	}
	if _, err := service.Get(userCtx(ctx, testUserID), request); !errors.Is(err, boom) {
		t.Fatalf("happening projection error = %v", err)
	}
	applyHappeningOverrides = oldApply
	addAssetRenewals = func(*projection4budgetus.SourceProjection, string, []projection4budgetus.FinancialRenewalItem, map[string]dbo4budgetus.BudgetOverrideDbo) error {
		return boom
	}
	if _, err := service.Get(userCtx(ctx, testUserID), request); !errors.Is(err, boom) {
		t.Fatalf("asset projection error = %v", err)
	}
	addAssetRenewals = oldAdd
	pageSourceProjection = func(projection4budgetus.SourceProjection, int, int) (projection4budgetus.SourceProjectionPage, error) {
		return projection4budgetus.SourceProjectionPage{}, boom
	}
	if _, err := service.Get(userCtx(ctx, testUserID), request); !errors.Is(err, ErrInvalidOutlookRequest) {
		t.Fatalf("page projection error = %v", err)
	}
}

func TestOutlookServiceSurfacesOverrideReadFailureAndLimit(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	service := OutlookService{FinancialCommitments: &outlookOccurrenceSource{}, Bills: &outlookBillSource{}, FinancialRenewals: outlookRenewalSource{}}
	old := loadOutlookOverridesForService
	t.Cleanup(func() { loadOutlookOverridesForService = old })
	boom := errors.New("override read failed")
	loadOutlookOverridesForService = func(facade.ContextWithUser, coretypes.SpaceID) (map[string]dbo4budgetus.BudgetOverrideDbo, bool, error) {
		return nil, false, boom
	}
	if _, err := service.Get(userCtx(ctx, testUserID), request); !errors.Is(err, boom) {
		t.Fatalf("override read error = %v", err)
	}
	loadOutlookOverridesForService = func(facade.ContextWithUser, coretypes.SpaceID) (map[string]dbo4budgetus.BudgetOverrideDbo, bool, error) {
		return map[string]dbo4budgetus.BudgetOverrideDbo{}, false, nil
	}
	got, err := service.Get(userCtx(ctx, testUserID), request)
	if err != nil || got.SourceOutlook.SourceStatuses[3].Reason != "override_record_limit" {
		t.Fatalf("override limit = %+v, %v", got.SourceOutlook.SourceStatuses, err)
	}
}

func seedOutlookEntry(t *testing.T, ctx context.Context, db dal.DB, id string, snapshot dbo4budgetus.EntrySnapshot) {
	t.Helper()
	now := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	entry := &dbo4budgetus.EntryDbo{EntrySnapshot: snapshot, Revision: 1, CreatedBy: testUserID, CreatedAt: now, UpdatedBy: testUserID, UpdatedAt: now}
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Insert(ctx, dal4budgetus.NewEntryRecord(testSpaceID, id, entry))
	}); err != nil {
		t.Fatal(err)
	}
}

func sameOutlookTotal(a, b projection4budgetus.CurrencySourceTotals) bool {
	return reflect.DeepEqual(a, b)
}

func outlookTestBill(id, occurrenceID string, amount contract4splitus.ExactDecimalString) contract4splitus.BillV1 {
	title := "Electricity"
	expected := contract4splitus.ExactDecimalString("120.00")
	return contract4splitus.BillV1{
		CreateBillV1Request: contract4splitus.CreateBillV1Request{
			ContractVersion: contract4splitus.BillContractVersion, SpaceID: string(testSpaceID), BillID: id,
			RecorderUserID: testUserID, Title: &title, BillKind: contract4splitus.BillKindUtility,
			Currency: contract4splitus.CurrencyEUR, ActualAmount: amount,
			PaidAllocations:     []contract4splitus.BillAllocationV1{{AllocationID: "paid", ContactID: "owner", Amount: amount}},
			OwedAllocations:     []contract4splitus.BillAllocationV1{{AllocationID: "owed-owner", ContactID: "owner", Amount: "60.00"}, {AllocationID: "owed-guest", ContactID: "guest", Amount: "40.00"}},
			Utility:             &contract4splitus.UtilityDetailsV1{UtilityKind: contract4splitus.UtilityKindElectricity, Period: contract4splitus.BillingPeriodV1{StartDate: "2026-09-01", EndDate: "2026-09-30"}},
			RecurringOccurrence: &contract4splitus.RecurringOccurrenceV1{HappeningID: "h1", OccurrenceID: occurrenceID, ExpectedAmount: &expected, ExpectedComparison: contract4splitus.ExpectedActualDecreased},
		},
		Revision: "1", Posting: contract4splitus.BillPostingV1{Status: contract4splitus.PostingStatusPending, OperationKey: "operation", InputDigest: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"}, CreatedAt: "2026-09-30T12:00:00Z", UpdatedAt: "2026-09-30T12:00:00Z",
	}
}

func TestOutlookServiceRejectsInvalidScopeAndDisclosesProviderConfiguration(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	valid := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	if _, err := (OutlookService{}).Get(userCtx(ctx, testUserID), dto4budgetus.OutlookRequest{}); !errors.Is(err, ErrInvalidOutlookRequest) {
		t.Fatalf("invalid request error = %v", err)
	}
	missing, err := (OutlookService{}).Get(userCtx(ctx, testUserID), valid)
	if err != nil || len(missing.SourceOutlook.SourceStatuses) != 4 || missing.SourceOutlook.SourceStatuses[1].Reason != "provider_unavailable" {
		t.Fatalf("missing provider disclosure = %+v, %v", missing.SourceOutlook.SourceStatuses, err)
	}
	occurrences := &outlookOccurrenceSource{}
	bills := &outlookBillSource{}
	service := OutlookService{FinancialCommitments: occurrences, Bills: bills}
	if _, err := service.Get(facade.NewContextWithUserID(ctx, otherUserID), valid); !errors.Is(err, facade.ErrUnauthorized) {
		t.Fatalf("nonmember error = %v", err)
	}
	if len(occurrences.calls) != 0 || len(bills.calls) != 0 {
		t.Fatalf("owner facts read before membership denial: calendar=%d bills=%d", len(occurrences.calls), len(bills.calls))
	}
}

func TestOutlookServiceFirstUseIsUsefulWithoutOwnerRecords(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	seedOutlookEntry(t, ctx, db, "salary", dbo4budgetus.EntrySnapshot{Title: "Salary", Direction: "income", State: "expected", AmountMinor: 300000, Currency: "EUR", Frequency: "monthly", StartDate: "2026-01-01"})
	seedOutlookEntry(t, ctx, db, "mortgage", dbo4budgetus.EntrySnapshot{Title: "Mortgage", Direction: "expense", State: "expected", AmountMinor: 120000, Currency: "EUR", Frequency: "monthly", StartDate: "2026-01-01"})
	service := OutlookService{FinancialCommitments: &outlookOccurrenceSource{}, Bills: &outlookBillSource{}}
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	got, err := service.Get(userCtx(ctx, testUserID), request)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.ManualOutlook) != 1 || got.ManualOutlook[0].Expected.IncomeMinor != 300000 || got.ManualOutlook[0].Expected.ExpenseMinor != 120000 || got.ManualOutlook[0].Expected.LikelyPositionMinor != 180000 {
		t.Fatalf("first-use manual summary = %+v", got.ManualOutlook)
	}
	if len(got.SourceOutlook.ByCurrency) != 0 || len(got.Details.Items) != 0 || got.SourceOutlook.SourceStatuses[1].Status != "complete" || got.SourceOutlook.SourceStatuses[2].Status != "complete" {
		t.Fatalf("empty owner sources = %+v", got.SourceOutlook)
	}
}

func TestOutlookCursorReplayRechecksMembership(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	expected := int64(100)
	occurrences := &outlookOccurrenceSource{items: []calendariusmodels.FinancialOccurrenceCandidate{{HappeningID: "h1", OccurrenceID: "o1", Currency: "EUR", ExpectedMinor: &expected, PricingAvailability: calendariusmodels.FinancialPricingAvailable}, {HappeningID: "h2", OccurrenceID: "o2", Currency: "EUR", ExpectedMinor: &expected, PricingAvailability: calendariusmodels.FinancialPricingAvailable}}}
	service := OutlookService{FinancialCommitments: occurrences, Bills: &outlookBillSource{}}
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 1}
	first, err := service.Get(userCtx(ctx, testUserID), request)
	if err != nil || first.Details.NextCursor == "" {
		t.Fatalf("first page = %+v, %v", first, err)
	}
	actor := dbo4userus.NewUserEntry(testUserID)
	if err := db.Get(ctx, actor.Record); err != nil {
		t.Fatal(err)
	}
	actor.Data.Spaces, actor.Data.SpaceIDs = nil, nil
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error { return tx.Set(ctx, actor.Record) }); err != nil {
		t.Fatal(err)
	}
	request.Cursor = first.Details.NextCursor
	if _, err := service.Get(userCtx(ctx, testUserID), request); !errors.Is(err, facade.ErrUnauthorized) {
		t.Fatalf("cursor after revocation error = %v", err)
	}
	if len(occurrences.calls) != 1 {
		t.Fatalf("owner source read after revocation: %d calls", len(occurrences.calls))
	}
}

func TestOutlookServiceWithholdsOwnerTotalsOnOwnerFailure(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	for _, service := range []OutlookService{
		{FinancialCommitments: &outlookOccurrenceSource{err: errors.New("calendar outage")}, Bills: &outlookBillSource{}},
		{FinancialCommitments: &outlookOccurrenceSource{}, Bills: &outlookBillSource{err: errors.New("split outage")}},
	} {
		got, err := service.Get(userCtx(ctx, testUserID), request)
		if err != nil {
			t.Fatal(err)
		}
		if len(got.SourceOutlook.ByCurrency) != 0 || len(got.Details.Items) != 0 || got.SourceOutlook.SourceStatuses[1].Status == "complete" && got.SourceOutlook.SourceStatuses[2].Status == "complete" {
			t.Fatalf("failed owner exposed totals: %+v", got)
		}
	}
}

func TestOutlookServiceReportsIncompleteReconciliation(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	expected := int64(1000)
	service := OutlookService{
		FinancialCommitments: &outlookOccurrenceSource{items: []calendariusmodels.FinancialOccurrenceCandidate{{HappeningID: "lesson", OccurrenceID: "o", Currency: "EUR", ExpectedMinor: &expected, PricingAvailability: calendariusmodels.FinancialPricingAvailable, CancellationFinancialEffect: "unknown"}}},
		Bills:                &outlookBillSource{},
	}
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	got, err := service.Get(userCtx(ctx, testUserID), request)
	if err != nil {
		t.Fatal(err)
	}
	status := got.SourceOutlook.SourceStatuses[len(got.SourceOutlook.SourceStatuses)-1]
	if status.Source != "reconciliation" || status.Status != "incomplete" || status.Reason != "unresolved_source_effect" || got.SourceOutlook.ByCurrency[0].EffectiveExpenseMinor != nil {
		t.Fatalf("reconciliation status = %+v totals=%+v", status, got.SourceOutlook.ByCurrency)
	}
}

func TestOutlookServicePreservesReadableOwnerDiagnostics(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	service := OutlookService{FinancialCommitments: &outlookOccurrenceSource{items: []calendariusmodels.FinancialOccurrenceCandidate{{HappeningID: "source", OccurrenceID: "month", Currency: "EUR", PricingAvailability: calendariusmodels.FinancialPricingUnsupported}}}, Bills: &outlookBillSource{}}
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	got, err := service.Get(userCtx(ctx, testUserID), request)
	if err != nil || got.SourceOutlook.SourceStatuses[1].Reason != "owner_facts_incomplete" || len(got.Details.Items) != 1 || got.SourceOutlook.ByCurrency[0].Status != "incomplete" {
		t.Fatalf("readable diagnostic = %+v, %v", got, err)
	}
}

func TestOutlookServicePropagatesSummaryFailure(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	previous := applyRegularMonthlySummary
	applyRegularMonthlySummary = func(*projection4budgetus.SourceProjection, string, int) error { return errors.New("summary failed") }
	t.Cleanup(func() { applyRegularMonthlySummary = previous })
	service := OutlookService{FinancialCommitments: &outlookOccurrenceSource{}, Bills: &outlookBillSource{}}
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	if _, err := service.Get(userCtx(ctx, testUserID), request); err == nil {
		t.Fatal("summary failure ignored")
	}
}

func TestOutlookServiceWithholdsCappedSourcesAndManualEntries(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	seedOutlookEntry(t, ctx, db, "one", dbo4budgetus.EntrySnapshot{Title: "One", Direction: "expense", State: "expected", AmountMinor: 1, Currency: "EUR", Frequency: "once", StartDate: "2026-09-01"})
	seedOutlookEntry(t, ctx, db, "two", dbo4budgetus.EntrySnapshot{Title: "Two", Direction: "expense", State: "expected", AmountMinor: 1, Currency: "EUR", Frequency: "once", StartDate: "2026-09-01"})
	oldLimit := outlookOwnerRecordLimit
	outlookOwnerRecordLimit = 1
	t.Cleanup(func() { outlookOwnerRecordLimit = oldLimit })
	expected := int64(1)
	service := OutlookService{
		FinancialCommitments: &outlookOccurrenceSource{items: []calendariusmodels.FinancialOccurrenceCandidate{{HappeningID: "h1", OccurrenceID: "o1", Currency: "EUR", ExpectedMinor: &expected}, {HappeningID: "h2", OccurrenceID: "o2", Currency: "EUR", ExpectedMinor: &expected}}},
		Bills:                &outlookBillSource{},
	}
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	got, err := service.Get(userCtx(ctx, testUserID), request)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.ManualOutlook) != 0 || len(got.SourceOutlook.ByCurrency) != 0 || got.SourceOutlook.SourceStatuses[0].Reason != "record_limit" || got.SourceOutlook.SourceStatuses[1].Reason != "record_limit" {
		t.Fatalf("capped sources = %+v", got)
	}

	service.FinancialCommitments = &outlookOccurrenceSource{}
	service.Bills = &outlookBillSource{pages: [][]contract4splitus.BillV1{{outlookTestBill("bill-1", "o1", "100.00")}, {outlookTestBill("bill-2", "o2", "100.00")}}}
	got, err = service.Get(userCtx(ctx, testUserID), request)
	if err != nil || got.SourceOutlook.SourceStatuses[2].Reason != "record_limit" || len(got.SourceOutlook.ByCurrency) != 0 {
		t.Fatalf("capped bills = %+v, %v", got, err)
	}
}

func TestOutlookServiceClassifiesStorageAndPersistedDataFailures(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	service := OutlookService{FinancialCommitments: &outlookOccurrenceSource{}, Bills: &outlookBillSource{}}
	outage := errors.New("storage outage")
	failingCtx := facade.WithSneatDB(ctx, failingWriteDB{DB: db, failGet: func(r record.Record) error {
		if r.Key().Collection() == "users" {
			return outage
		}
		return nil
	}})
	if _, err := service.Get(userCtx(failingCtx, testUserID), request); !errors.Is(err, outage) {
		t.Fatalf("actor storage error = %v", err)
	}

	actor := dbo4userus.NewUserEntry(testUserID)
	if err := db.Get(ctx, actor.Record); err != nil {
		t.Fatal(err)
	}
	delete(actor.Data.Spaces, string(testSpaceID))
	actor.Data.SpaceIDs = nil
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error { return tx.Set(ctx, actor.Record) }); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Get(userCtx(ctx, testUserID), request); !errors.Is(err, facade.ErrUnauthorized) {
		t.Fatalf("missing actor Space brief error = %v", err)
	}
}

func TestOutlookServiceRejectsInvalidProjectionAndCursor(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	service := OutlookService{FinancialCommitments: &outlookOccurrenceSource{items: []calendariusmodels.FinancialOccurrenceCandidate{{HappeningID: "h", OccurrenceID: "o", ContactLinks: []calendariusmodels.FinancialOccurrenceContactLink{{ContactID: "same"}, {ContactID: "same"}}}}}, Bills: &outlookBillSource{}}
	if got, err := service.Get(userCtx(ctx, testUserID), request); err != nil || got.SourceOutlook.SourceStatuses[1].Status != "incomplete" {
		t.Fatalf("invalid owner projection = %+v, %v", got, err)
	}
	service.FinancialCommitments = &outlookOccurrenceSource{}
	request.Cursor = "not-base64!"
	if _, err := service.Get(userCtx(ctx, testUserID), request); !errors.Is(err, ErrInvalidOutlookRequest) {
		t.Fatalf("invalid cursor error = %v", err)
	}
	emptyProjection := projection4budgetus.SourceProjection{Effects: []projection4budgetus.SourceEffect{}, Totals: []projection4budgetus.CurrencySourceTotals{}}
	request.Cursor = encodeOutlookCursor(request, 1, outlookContentDigest([]projection4budgetus.ManualCurrencyOutlook{}, emptyProjection))
	if _, err := service.Get(userCtx(ctx, testUserID), request); !errors.Is(err, ErrInvalidOutlookRequest) {
		t.Fatalf("past-end cursor error = %v", err)
	}
}

func TestOutlookServiceRejectsUnsafeManualAggregate(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	for _, id := range []string{"one", "two"} {
		seedOutlookEntry(t, ctx, db, id, dbo4budgetus.EntrySnapshot{Title: id, Direction: "expense", State: "expected", AmountMinor: dbo4budgetus.MaxSafeMoneyMinor, Currency: "EUR", Frequency: "once", StartDate: "2026-09-01"})
	}
	service := OutlookService{FinancialCommitments: &outlookOccurrenceSource{}, Bills: &outlookBillSource{}}
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	if _, err := service.Get(userCtx(ctx, testUserID), request); err == nil {
		t.Fatal("unsafe manual aggregate accepted")
	}
}

func TestLoadOutlookEntriesPropagatesQueryAndInvalidRecordErrors(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	outage := errors.New("query outage")
	oldExecute := executeOutlookQuery
	executeOutlookQuery = func(context.Context, dal.Query, dal.QueryExecutor, ...dal.ReaderOption) ([]record.Record, error) {
		return nil, outage
	}
	if _, _, err := loadOutlookEntries(userCtx(ctx, testUserID), testSpaceID); !errors.Is(err, outage) {
		t.Fatalf("query error = %v", err)
	}
	executeOutlookQuery = oldExecute
	t.Cleanup(func() { executeOutlookQuery = oldExecute })
	executeOutlookQuery = func(context.Context, dal.Query, dal.QueryExecutor, ...dal.ReaderOption) ([]record.Record, error) {
		return []record.Record{dal4budgetus.NewEntryRecord(testSpaceID, "invalid", new(dbo4budgetus.EntryDbo))}, nil
	}
	if _, _, err := loadOutlookEntries(userCtx(ctx, testUserID), testSpaceID); err == nil {
		t.Fatal("invalid persisted entry accepted")
	}
}

func TestOutlookCursorIsScopeBound(t *testing.T) {
	request := dto4budgetus.OutlookRequest{SpaceID: coretypes.SpaceID("space1"), FromMonthISO: "2026-09", Months: 2, PageSize: 1}
	cursor := encodeOutlookCursor(request, 1, "digest")
	request.Cursor = cursor
	if offset, err := decodeOutlookCursor(request, "digest"); err != nil || offset != 1 {
		t.Fatalf("cursor offset=%d err=%v", offset, err)
	}
	request.Months = 3
	if _, err := decodeOutlookCursor(request, "digest"); err == nil {
		t.Fatal("cross-window cursor accepted")
	}
	request.Cursor = "not-base64!"
	if _, err := decodeOutlookCursor(request, "digest"); err == nil {
		t.Fatal("malformed cursor accepted")
	}
}

func TestBillInOutlookWindowUsesServicePeriodOrRecordedAt(t *testing.T) {
	start := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	exclusiveEnd := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	utility := outlookTestBill("utility", "o", "100.00")
	if included, err := billInOutlookWindow(utility, start, exclusiveEnd); err != nil || !included {
		t.Fatalf("utility included=%v err=%v", included, err)
	}
	utility.Utility.Period.StartDate = "2026-09-15"
	utility.Utility.Period.EndDate = "2026-10-14"
	if _, err := billInOutlookWindow(utility, start, exclusiveEnd); !errors.Is(err, errAmbiguousBillPeriod) {
		t.Fatalf("multi-month utility error = %v", err)
	}
	utility.Utility.Period.StartDate, utility.Utility.Period.EndDate = "2026-01-01", "2026-02-28"
	if included, err := billInOutlookWindow(utility, start, exclusiveEnd); err != nil || included {
		t.Fatalf("disjoint multi-month utility included=%v err=%v", included, err)
	}
	utility.Utility.Period.StartDate = "bad"
	if _, err := billInOutlookWindow(utility, start, exclusiveEnd); err == nil {
		t.Fatal("invalid utility start date accepted")
	}
	utility.Utility.Period.StartDate = "2026-09-01"
	utility.Utility.Period.EndDate = "bad"
	if _, err := billInOutlookWindow(utility, start, exclusiveEnd); err == nil {
		t.Fatal("invalid utility end date accepted")
	}
	general := outlookTestBill("general", "unused", "100.00")
	general.BillKind, general.Utility, general.RecurringOccurrence = contract4splitus.BillKindGeneral, nil, nil
	if included, err := billInOutlookWindow(general, start, exclusiveEnd); err != nil || !included {
		t.Fatalf("general included=%v err=%v", included, err)
	}
	general.CreatedAt = "2026-10-01T00:00:00Z"
	if included, err := billInOutlookWindow(general, start, exclusiveEnd); err != nil || included {
		t.Fatalf("exclusive boundary included=%v err=%v", included, err)
	}
	general.CreatedAt = "2026-10-02T00:00:00Z"
	if included, err := billInOutlookWindow(general, start, exclusiveEnd); err != nil || included {
		t.Fatalf("outside general included=%v err=%v", included, err)
	}
	general.CreatedAt = "bad"
	if _, err := billInOutlookWindow(general, start, exclusiveEnd); err == nil {
		t.Fatal("invalid general recordedAt accepted")
	}
}

func TestOutlookServiceWithholdsBillsWithInvalidWindowBasis(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	bill := outlookTestBill("general", "unused", "100.00")
	bill.BillKind, bill.Utility, bill.RecurringOccurrence, bill.CreatedAt = contract4splitus.BillKindGeneral, nil, nil, "bad"
	service := OutlookService{FinancialCommitments: &outlookOccurrenceSource{}, Bills: &outlookBillSource{pages: [][]contract4splitus.BillV1{{bill}}}}
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	got, err := service.Get(userCtx(ctx, testUserID), request)
	if err != nil || got.SourceOutlook.SourceStatuses[2].Reason != "invalid_owner_record" || len(got.SourceOutlook.ByCurrency) != 0 {
		t.Fatalf("invalid owner bill = %+v, %v", got, err)
	}
}

func TestOutlookServiceWithholdsAmbiguousMultiMonthBill(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	bill := outlookTestBill("utility", "occurrence", "100.00")
	bill.Utility.Period.StartDate, bill.Utility.Period.EndDate = "2026-09-15", "2026-10-14"
	service := OutlookService{FinancialCommitments: &outlookOccurrenceSource{}, Bills: &outlookBillSource{pages: [][]contract4splitus.BillV1{{bill}}}}
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 2, PageSize: 10}
	got, err := service.Get(userCtx(ctx, testUserID), request)
	if err != nil || got.SourceOutlook.SourceStatuses[2].Reason != "ambiguous_period_allocation" || len(got.SourceOutlook.ByCurrency) != 0 {
		t.Fatalf("ambiguous utility bill = %+v, %v", got, err)
	}
	request.Cursor = "continuation"
	if _, err := service.Get(userCtx(ctx, testUserID), request); !errors.Is(err, ErrInvalidOutlookRequest) {
		t.Fatalf("incomplete continuation error = %v", err)
	}
}

func TestLoadBillsBoundsScannedRowsAndRejectsCursorLoops(t *testing.T) {
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	oldLimit := outlookOwnerRecordLimit
	outlookOwnerRecordLimit = 1
	t.Cleanup(func() { outlookOwnerRecordLimit = oldLimit })
	outside := outlookTestBill("outside", "unused", "100.00")
	outside.BillKind, outside.Utility, outside.RecurringOccurrence = contract4splitus.BillKindGeneral, nil, nil
	outside.CreatedAt = "2025-01-01T00:00:00Z"
	service := OutlookService{Bills: &outlookBillSource{pages: [][]contract4splitus.BillV1{{outside}, {outside}}}}
	if got, complete, reason := service.loadBills(context.Background(), testUserID, request); complete || reason != "record_limit" || got != nil {
		t.Fatalf("scanned-row budget got=%v complete=%v reason=%q", got, complete, reason)
	}
	outlookOwnerRecordLimit = 10
	service.Bills = repeatingOutlookBillSource{page: []contract4splitus.BillV1{outside}}
	if got, complete, reason := service.loadBills(context.Background(), testUserID, request); complete || reason != "invalid_owner_cursor" || got != nil {
		t.Fatalf("cursor loop got=%v complete=%v reason=%q", got, complete, reason)
	}
	service.Bills = repeatingOutlookBillSource{}
	if got, complete, reason := service.loadBills(context.Background(), testUserID, request); complete || reason != "invalid_owner_cursor" || got != nil {
		t.Fatalf("empty cursor got=%v complete=%v reason=%q", got, complete, reason)
	}
}

func TestLoadCommitmentsRejectsIncompleteInvalidAndLoopingPages(t *testing.T) {
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	service := OutlookService{}
	validFact := calendariusmodels.FinancialCommitmentFact{SpaceID: string(testSpaceID), HappeningID: "h1", Title: "Cost", Prices: []calendariusmodels.FinancialCommitmentPriceFact{}, Occurrences: []calendariusmodels.FinancialCommitmentOccurrenceFact{}}
	otherFact := validFact
	otherFact.SpaceID = "other"
	for _, tc := range []struct {
		page   calendariusmodels.FinancialCommitmentPage
		reason string
	}{
		{page: calendariusmodels.FinancialCommitmentPage{Facts: nil}, reason: "owner_query_failed"},
		{page: calendariusmodels.FinancialCommitmentPage{Facts: []calendariusmodels.FinancialCommitmentFact{}, IncompleteReason: "query_limit"}, reason: "query_limit"},
		{page: calendariusmodels.FinancialCommitmentPage{Facts: []calendariusmodels.FinancialCommitmentFact{otherFact}}, reason: "invalid_owner_record"},
	} {
		service.FinancialCommitments = &pagedCommitmentSource{pages: []calendariusmodels.FinancialCommitmentPage{tc.page}}
		if got, _, complete, reason := service.loadCommitments(context.Background(), testUserID, request, nil); complete || reason != tc.reason || got != nil {
			t.Fatalf("page=%+v got=%v complete=%v reason=%q", tc.page, got, complete, reason)
		}
	}
	loop := calendariusmodels.FinancialCommitmentPage{Facts: []calendariusmodels.FinancialCommitmentFact{validFact}, HasMore: true, NextCursor: "same"}
	service.FinancialCommitments = &pagedCommitmentSource{pages: []calendariusmodels.FinancialCommitmentPage{loop, loop}}
	if _, _, complete, reason := service.loadCommitments(context.Background(), testUserID, request, nil); complete || reason != "invalid_owner_cursor" {
		t.Fatalf("cursor loop complete=%v reason=%q", complete, reason)
	}
	diagnostic := validFact
	diagnostic.Diagnostics = []string{"unknown"}
	service.FinancialCommitments = &pagedCommitmentSource{pages: []calendariusmodels.FinancialCommitmentPage{{Facts: []calendariusmodels.FinancialCommitmentFact{diagnostic}}}}
	if got, _, complete, reason := service.loadCommitments(context.Background(), testUserID, request, nil); !complete || reason != "owner_facts_incomplete" || got == nil {
		t.Fatalf("diagnostic complete=%v reason=%q", complete, reason)
	}
	overflowFact := validFact
	overflowFact.Prices = []calendariusmodels.FinancialCommitmentPriceFact{{PriceID: "weekly", AmountMinor: calendariusmodels.MaxJavaScriptSafeInteger, Currency: "EUR", ExpenseQuantity: 1, Term: calendariusmodels.FinancialCommitmentTerm{Unit: "week", Length: 1}, Periods: []calendariusmodels.FinancialCommitmentPeriodFact{{OccurrenceID: "weekly@month", PeriodStartDate: "2026-09-01", PeriodEndDate: "2026-09-30"}}}}
	service.FinancialCommitments = &pagedCommitmentSource{pages: []calendariusmodels.FinancialCommitmentPage{{Facts: []calendariusmodels.FinancialCommitmentFact{overflowFact}}}}
	if _, _, complete, reason := service.loadCommitments(context.Background(), testUserID, request, nil); complete || reason != "invalid_owner_record" {
		t.Fatalf("unsafe projection complete=%v reason=%q", complete, reason)
	}
}

func TestLoadCommitmentsBoundsOwnerFacts(t *testing.T) {
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	oldLimit := outlookOwnerRecordLimit
	outlookOwnerRecordLimit = 0
	t.Cleanup(func() { outlookOwnerRecordLimit = oldLimit })
	fact := calendariusmodels.FinancialCommitmentFact{SpaceID: string(testSpaceID), HappeningID: "h1", Title: "Cost", Prices: []calendariusmodels.FinancialCommitmentPriceFact{}, Occurrences: []calendariusmodels.FinancialCommitmentOccurrenceFact{}}
	service := OutlookService{FinancialCommitments: &pagedCommitmentSource{pages: []calendariusmodels.FinancialCommitmentPage{{Facts: []calendariusmodels.FinancialCommitmentFact{fact}}}}}
	if _, _, complete, reason := service.loadCommitments(context.Background(), testUserID, request, nil); complete || reason != "record_limit" {
		t.Fatalf("complete=%v reason=%q", complete, reason)
	}
}

func TestOutlookServiceRejectsUnsafeOwnerAggregate(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	const maximum = contract4splitus.ExactDecimalString("90071992547409.91")
	makeGeneral := func(id string) contract4splitus.BillV1 {
		bill := outlookTestBill(id, "unused", maximum)
		bill.BillKind, bill.Utility, bill.RecurringOccurrence = contract4splitus.BillKindGeneral, nil, nil
		bill.PaidAllocations = []contract4splitus.BillAllocationV1{{AllocationID: "paid", ContactID: "owner", Amount: maximum}}
		bill.OwedAllocations = []contract4splitus.BillAllocationV1{{AllocationID: "owed", ContactID: "owner", Amount: maximum}}
		return bill
	}
	service := OutlookService{FinancialCommitments: &outlookOccurrenceSource{}, Bills: &outlookBillSource{pages: [][]contract4splitus.BillV1{{makeGeneral("one"), makeGeneral("two")}}}}
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	if _, err := service.Get(userCtx(ctx, testUserID), request); err == nil {
		t.Fatal("unsafe aggregate accepted")
	}
}

func TestOutlookServiceRejectsCrossSpaceBillFromOwnerPort(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	bill := outlookTestBill("foreign", "occurrence", "100.00")
	bill.SpaceID = "other"
	service := OutlookService{FinancialCommitments: &outlookOccurrenceSource{}, Bills: &outlookBillSource{pages: [][]contract4splitus.BillV1{{bill}}}}
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	got, err := service.Get(userCtx(ctx, testUserID), request)
	if err != nil || got.SourceOutlook.SourceStatuses[2].Reason != "invalid_owner_record" || len(got.SourceOutlook.ByCurrency) != 0 {
		t.Fatalf("cross-Space owner bill = %+v, %v", got, err)
	}
}

// TestOutlookServiceRejectsCursorReplayWithIncompleteAgreementCharges exercises
// the guard that refuses a page-2+ replay once the agreement-charge source
// itself turned incomplete between pages: an attacker or a stale client
// paging through a request whose owner authority source went incomplete must
// not silently receive a page computed against a smaller, unproven charge
// set. Calendar and bill sources both stay complete here so the earlier
// "!calendarComplete || !billsComplete" branch does not short-circuit first.
func TestOutlookServiceRejectsCursorReplayWithIncompleteAgreementCharges(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	chargeSource := &outlookAgreementChargeSource{page: calendariusmodels.FinancialAgreementChargePage{SnapshotConsistent: false, IncompleteReason: "query_limit"}}
	service := OutlookService{FinancialCommitments: &outlookOccurrenceSource{}, FinancialAgreementCharges: chargeSource, Bills: &outlookBillSource{}, FinancialRenewals: outlookRenewalSource{}}
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10, Cursor: "replay-cursor"}
	if _, err := service.Get(userCtx(ctx, testUserID), request); !errors.Is(err, ErrInvalidOutlookRequest) {
		t.Fatalf("cursor replay against incomplete agreement charges error = %v", err)
	}
}

// TestOutlookServiceSurfacesSourceEffectProjectionFailure forces the
// projectSourceEffects seam to fail so the wrapping "project owner financial
// effects" error path in Get runs for real, the same way a defective
// projection library would surface to a caller instead of silently
// swallowing the underlying commitments/bills mismatch.
func TestOutlookServiceSurfacesSourceEffectProjectionFailure(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	old := projectSourceEffects
	t.Cleanup(func() { projectSourceEffects = old })
	boom := errors.New("source effect projection failed")
	projectSourceEffects = func([]calendariusmodels.FinancialOccurrenceCandidate, []contract4splitus.BillV1) (projection4budgetus.SourceProjection, error) {
		return projection4budgetus.SourceProjection{}, boom
	}
	service := OutlookService{FinancialCommitments: &outlookOccurrenceSource{}, Bills: &outlookBillSource{}, FinancialRenewals: outlookRenewalSource{}}
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	if _, err := service.Get(userCtx(ctx, testUserID), request); !errors.Is(err, boom) {
		t.Fatalf("project source effects error = %v", err)
	}
}

// TestOutlookServiceSurfacesCombineExpectedOutlookFailure forces the
// combineExpectedOutlook seam to fail after a fully complete owner pipeline,
// so Get's final "combine expected outlook" wrapping error path runs for
// real rather than only being reachable through an aggregate-overflow input
// that a different test already exercises for a different combinator.
func TestOutlookServiceSurfacesCombineExpectedOutlookFailure(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	old := combineExpectedOutlook
	t.Cleanup(func() { combineExpectedOutlook = old })
	boom := errors.New("combine expected outlook failed")
	combineExpectedOutlook = func([]projection4budgetus.ManualCurrencyOutlook, []projection4budgetus.CurrencySourceTotals, bool, bool) ([]projection4budgetus.CombinedExpectedCurrencyOutlook, error) {
		return nil, boom
	}
	service := OutlookService{FinancialCommitments: &outlookOccurrenceSource{}, Bills: &outlookBillSource{}, FinancialRenewals: outlookRenewalSource{}}
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	if _, err := service.Get(userCtx(ctx, testUserID), request); !errors.Is(err, boom) {
		t.Fatalf("combine expected outlook error = %v", err)
	}
}

// TestLegacyFactsOutsideAgreementCoverageSkipsScopelessCoverageRows verifies
// an owner-issued coverage row that carries no EnrollmentScope (a
// not-yet-decided or malformed row) is simply ignored rather than treated as
// authority to suppress the legacy catalog fact for that happening. Suppressing
// on a nil scope would invent coverage the owner never actually issued.
func TestLegacyFactsOutsideAgreementCoverageSkipsScopelessCoverageRows(t *testing.T) {
	fact := calendariusmodels.FinancialCommitmentFact{SpaceID: "family", HappeningID: "music"}
	scopeless := calendariusmodels.FinancialAgreementCoverageFact{OwnerSpaceID: "family", HappeningID: "music", EnrollmentScope: nil}
	remaining, diagnostics := legacyFactsOutsideAgreementCoverage([]calendariusmodels.FinancialCommitmentFact{fact}, []calendariusmodels.FinancialAgreementCoverageFact{scopeless})
	if len(remaining) != 1 || len(diagnostics) != 0 {
		t.Fatalf("scopeless coverage row wrongly suppressed legacy fact: remaining=%+v diagnostics=%+v", remaining, diagnostics)
	}
}

// TestLegacyFactSubjectsCollectsAssetAndOccurrenceContactSubjects verifies
// legacyFactSubjects gathers subjects from every source a legacy fact can
// carry them on: fact-level AssetIDs, fact-level ContactLinks, and the
// per-occurrence ContactLinks nested under Occurrences. The occurrence-level
// contacts matter because an owner can attribute a participant to one
// specific occurrence without naming them on the fact as a whole.
func TestLegacyFactSubjectsCollectsAssetAndOccurrenceContactSubjects(t *testing.T) {
	fact := calendariusmodels.FinancialCommitmentFact{
		AssetIDs:     []string{"asset-1"},
		ContactLinks: []calendariusmodels.FinancialCommitmentContactLink{{ContactID: "fact-contact"}},
		Occurrences: []calendariusmodels.FinancialCommitmentOccurrenceFact{
			{OccurrenceID: "o1", ContactLinks: []calendariusmodels.FinancialCommitmentContactLink{{ContactID: "occurrence-contact"}}},
		},
	}
	subjects := legacyFactSubjects(fact)
	want := map[string]struct{}{
		calendariusmodels.FinancialEnrollmentSubjectAssetus + "\x00" + "asset-1":              {},
		calendariusmodels.FinancialEnrollmentSubjectContactus + "\x00" + "fact-contact":       {},
		calendariusmodels.FinancialEnrollmentSubjectContactus + "\x00" + "occurrence-contact": {},
	}
	if !reflect.DeepEqual(subjects, want) {
		t.Fatalf("legacyFactSubjects = %+v, want %+v", subjects, want)
	}
}

// TestLoadAgreementChargesRejectsSnapshotAndLimitViolations exercises the
// remaining owner-integrity guards inside loadAgreementCharges directly,
// bypassing Get: a later page whose Coverages diverge from the first page
// under an unchanged snapshot digest, a charge page that would blow the
// bounded-record budget, a coverage row misattributed to a foreign reporting
// Space, and a repeated pagination cursor. Each is a distinct owner-authority
// failure a provider could genuinely produce, so each gets its own reason.
func TestLoadAgreementChargesRejectsSnapshotAndLimitViolations(t *testing.T) {
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}

	t.Run("coverage changes under the same snapshot digest", func(t *testing.T) {
		chargeA := facadeAgreementCharge(calendariusmodels.FinancialChargeDirectionExpense, 100)
		chargeA.ChargeID = "digest-a"
		chargeB := facadeAgreementCharge(calendariusmodels.FinancialChargeDirectionExpense, 100)
		chargeB.ChargeID = "digest-b"
		covA := facadeAgreementCoverage(chargeA)
		covB := facadeAgreementCoverage(chargeA)
		covB.EffectiveFromISO = "2026-10-01"
		source := &outlookAgreementChargeSource{pages: []calendariusmodels.FinancialAgreementChargePage{
			{Charges: []calendariusmodels.FinancialAgreementChargeFact{chargeA}, Coverages: []calendariusmodels.FinancialAgreementCoverageFact{covA}, SnapshotConsistent: true, SnapshotDigest: "same-digest", HasMore: true, NextCursor: "page-2"},
			{Charges: []calendariusmodels.FinancialAgreementChargeFact{chargeB}, Coverages: []calendariusmodels.FinancialAgreementCoverageFact{covB}, SnapshotConsistent: true, SnapshotDigest: "same-digest"},
		}}
		if _, _, complete, reason := (OutlookService{FinancialAgreementCharges: source}).loadAgreementCharges(context.Background(), testUserID, request); complete || reason != "invalid_owner_record" {
			t.Fatalf("diverging coverage under stable digest = complete=%v reason=%q", complete, reason)
		}
	})

	t.Run("charge budget exceeded across pages", func(t *testing.T) {
		oldLimit := outlookOwnerRecordLimit
		outlookOwnerRecordLimit = 1
		t.Cleanup(func() { outlookOwnerRecordLimit = oldLimit })
		chargeA := facadeAgreementCharge(calendariusmodels.FinancialChargeDirectionExpense, 100)
		chargeA.ChargeID = "budget-a"
		chargeB := facadeAgreementCharge(calendariusmodels.FinancialChargeDirectionExpense, 100)
		chargeB.ChargeID = "budget-b"
		source := &outlookAgreementChargeSource{pages: []calendariusmodels.FinancialAgreementChargePage{
			{Charges: []calendariusmodels.FinancialAgreementChargeFact{chargeA}, SnapshotConsistent: true, SnapshotDigest: "budget", HasMore: true, NextCursor: "page-2"},
			{Charges: []calendariusmodels.FinancialAgreementChargeFact{chargeB}, SnapshotConsistent: true, SnapshotDigest: "budget"},
		}}
		if _, _, complete, reason := (OutlookService{FinancialAgreementCharges: source}).loadAgreementCharges(context.Background(), testUserID, request); complete || reason != "record_limit" {
			t.Fatalf("charge budget overflow = complete=%v reason=%q", complete, reason)
		}
	})

	t.Run("coverage attributed to a foreign reporting Space", func(t *testing.T) {
		charge := facadeAgreementCharge(calendariusmodels.FinancialChargeDirectionExpense, 100)
		foreignCoverage := facadeAgreementCoverage(charge)
		foreignCoverage.ReportingSpaceID = "another-space"
		source := &outlookAgreementChargeSource{page: calendariusmodels.FinancialAgreementChargePage{Charges: []calendariusmodels.FinancialAgreementChargeFact{charge}, Coverages: []calendariusmodels.FinancialAgreementCoverageFact{foreignCoverage}, SnapshotConsistent: true, SnapshotDigest: "foreign-coverage"}}
		if _, _, complete, reason := (OutlookService{FinancialAgreementCharges: source}).loadAgreementCharges(context.Background(), testUserID, request); complete || reason != "invalid_owner_record" {
			t.Fatalf("foreign coverage reporting Space = complete=%v reason=%q", complete, reason)
		}
	})

	t.Run("repeated pagination cursor", func(t *testing.T) {
		chargeA := facadeAgreementCharge(calendariusmodels.FinancialChargeDirectionExpense, 100)
		chargeA.ChargeID = "loop-a"
		chargeB := facadeAgreementCharge(calendariusmodels.FinancialChargeDirectionExpense, 100)
		chargeB.ChargeID = "loop-b"
		source := &outlookAgreementChargeSource{pages: []calendariusmodels.FinancialAgreementChargePage{
			{Charges: []calendariusmodels.FinancialAgreementChargeFact{chargeA}, SnapshotConsistent: true, SnapshotDigest: "loop", HasMore: true, NextCursor: "repeat"},
			{Charges: []calendariusmodels.FinancialAgreementChargeFact{chargeB}, SnapshotConsistent: true, SnapshotDigest: "loop", HasMore: true, NextCursor: "repeat"},
		}}
		if _, _, complete, reason := (OutlookService{FinancialAgreementCharges: source}).loadAgreementCharges(context.Background(), testUserID, request); complete || reason != "invalid_owner_cursor" {
			t.Fatalf("repeated cursor = complete=%v reason=%q", complete, reason)
		}
	})
}
