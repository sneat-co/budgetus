package projection4budgetus

import (
	"reflect"
	"testing"

	"github.com/sneat-co/sneat-ext-contracts/calendarius/calendariusmodels"
	"github.com/sneat-co/sneat-ext-contracts/splitus/contract4splitus"
)

func TestProjectSourceEffectsReconcilesExactIdentityAndPreservesSpaceEconomics(t *testing.T) {
	expected := int64(12000)
	candidate := calendariusmodels.FinancialOccurrenceCandidate{
		HappeningID: "electricity", OccurrenceID: "owner-month", PriceID: "usage", Title: "Electricity",
		PeriodStartDate: "2026-09-01", PeriodEndDate: "2026-09-30", Currency: "EUR", ExpectedMinor: &expected,
		PricingAvailability: calendariusmodels.FinancialPricingAvailable,
		ContactLinks:        []calendariusmodels.FinancialOccurrenceContactLink{{ContactID: "child", Roles: []string{"participant"}}, {ContactID: "teacher", Roles: []string{"teacher"}}}, AssetIDs: []string{"home"},
	}
	bill := validSourceBill("bill-1", "owner-month", "117.00")
	bill.ResolvedSourceEffects = []contract4splitus.ResolvedSourceEffectV1{{
		PriceID: "usage", PriceRevision: 1, ExpectedAmount: "120.00",
		SourceAttributionCaptured: true,
		AssetIDs:                  []string{"historic-home"},
		ContactLinks:              []contract4splitus.SourceContactLinkV1{{ContactID: "historic-child", Roles: []string{"participant"}}},
	}}

	got, err := ProjectSourceEffects([]calendariusmodels.FinancialOccurrenceCandidate{candidate}, []contract4splitus.BillV1{bill})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Effects) != 1 || got.Effects[0].Kind != "actual" || got.Effects[0].Resolution != "reconciled" || *got.Effects[0].AmountMinor != 11700 {
		t.Fatalf("effects = %+v", got.Effects)
	}
	if got.Totals[0].KnownExpectedMinor == nil || *got.Totals[0].KnownExpectedMinor != 12000 || got.Totals[0].RecordedActualMinor == nil || *got.Totals[0].RecordedActualMinor != 11700 || got.Totals[0].EffectiveExpenseMinor == nil || *got.Totals[0].EffectiveExpenseMinor != 11700 || got.Totals[0].Status != "complete" {
		t.Fatalf("totals = %+v", got.Totals)
	}
	if got.Effects[0].ExpectedMinor == nil || *got.Effects[0].ExpectedMinor != 12000 || got.Effects[0].CapturedExpectedMinor == nil || *got.Effects[0].CapturedExpectedMinor != 12000 || got.Effects[0].VarianceMinor == nil || *got.Effects[0].VarianceMinor != -300 || got.Effects[0].CurrentVarianceMinor == nil || *got.Effects[0].CurrentVarianceMinor != -300 || len(got.Effects[0].AssetShares) != 1 || got.Effects[0].AssetShares[0].ID != "historic-home" || got.Effects[0].AssetShares[0].AmountMinor != 11700 || got.Effects[0].SourceAttributionBasis != "captured_at_acceptance" {
		t.Fatalf("reconciled baseline/variance/asset attribution = %+v", got.Effects[0])
	}
	if got.Effects[0].ContactPayments[0].AmountMinor != 11700 || got.Effects[0].ContactShares[0].AmountMinor != 4680 || got.Effects[0].ContactShares[1].AmountMinor != 7020 {
		t.Fatalf("paid/owed allocations = %+v/%+v", got.Effects[0].ContactPayments, got.Effects[0].ContactShares)
	}
	if len(got.Totals[0].Months) != 1 || got.Totals[0].Months[0].RecordedActualMinor == nil || *got.Totals[0].Months[0].RecordedActualMinor != 11700 || got.Totals[0].Months[0].EffectiveExpenseMinor == nil || *got.Totals[0].Months[0].EffectiveExpenseMinor != 11700 || got.Totals[0].MostExpensiveMonthISO != "2026-09" {
		t.Fatalf("monthly summary = %+v", got.Totals[0])
	}
	if len(got.Totals[0].Contacts) != 3 || len(got.Totals[0].Assets) != 1 || got.Totals[0].Assets[0].ID != "historic-home" || got.Totals[0].Assets[0].KnownExpectedMinor == nil || *got.Totals[0].Assets[0].KnownExpectedMinor != 12000 || got.Totals[0].Assets[0].RecordedActualMinor == nil || *got.Totals[0].Assets[0].RecordedActualMinor != 11700 {
		t.Fatalf("attribution summary = %+v", got.Totals[0])
	}
	if err := ApplyRegularMonthlySummary(&got, "2026-09", 1); err != nil || got.Totals[0].RegularMonthlyMinor == nil || *got.Totals[0].RegularMonthlyMinor != 11700 {
		t.Fatalf("regular summary = %+v, %v", got.Totals[0], err)
	}
	if got.Totals[0].Contacts[0].RegularMonthlyMinor == nil || got.Totals[0].Assets[0].RegularMonthlyMinor == nil {
		t.Fatalf("regular attribution summaries = %+v", got.Totals[0])
	}
	if actual := ActualBillEffects(got); len(actual) != 1 || actual[0].BillID != "bill-1" {
		t.Fatalf("actual bills = %+v", actual)
	}
	if top := TopExpenseEffects(got, 1); len(top) != 1 || top[0].BillID != "bill-1" {
		t.Fatalf("top expenses = %+v", top)
	}
}

func TestAttachOccurrenceProvenanceUsesExactSourceIdentity(t *testing.T) {
	projection := SourceProjection{Effects: []SourceEffect{
		{Source: SourceIdentity{HappeningID: "h1", OccurrenceID: "o1", PriceID: "p1"}},
		{Source: SourceIdentity{HappeningID: "h1", OccurrenceID: "o1", PriceID: "p2"}},
		{BillID: "unlinked"},
	}}
	want := OccurrenceProvenance{ScheduledCount: 4, CanceledCount: 1, PriceQuantity: 2, EstimateBasis: "owner_issued_occurrences", Status: OccurrenceProvenanceIncomplete, StableOccurrenceIDs: []string{"o1"}, Uncertainties: []OccurrenceProvenanceUncertainty{}}
	AttachOccurrenceProvenance(&projection, map[SourceIdentity]OccurrenceProvenance{
		{HappeningID: "h1", OccurrenceID: "o1", PriceID: "p1"}: want,
	})
	if projection.Effects[0].OccurrenceProvenance == nil || projection.Effects[0].OccurrenceProvenance.PriceQuantity != 2 {
		t.Fatalf("matched provenance=%+v", projection.Effects[0].OccurrenceProvenance)
	}
	if projection.Effects[1].OccurrenceProvenance != nil || projection.Effects[2].OccurrenceProvenance != nil {
		t.Fatalf("unexpected provenance=%+v", projection.Effects)
	}
	projection.Effects[0].OccurrenceProvenance.StableOccurrenceIDs[0] = "changed"
	if want.StableOccurrenceIDs[0] != "o1" {
		t.Fatal("attachment mutated source provenance")
	}
}

func TestProjectSourceEffectsDistinguishesCapturedEmptyFromLegacyAttribution(t *testing.T) {
	expected := int64(12000)
	candidate := calendariusmodels.FinancialOccurrenceCandidate{HappeningID: "electricity", OccurrenceID: "owner-month", PriceID: "usage", Title: "Electricity", PeriodStartDate: "2026-09-01", PeriodEndDate: "2026-09-30", Currency: "EUR", ExpectedMinor: &expected, PricingAvailability: calendariusmodels.FinancialPricingAvailable, AssetIDs: []string{"current-home"}, ContactLinks: []calendariusmodels.FinancialOccurrenceContactLink{{ContactID: "current-child", Roles: []string{"participant"}}}}
	for _, tc := range []struct {
		name       string
		captured   bool
		wantStatus string
	}{
		{name: "captured empty", captured: true, wantStatus: "unattributed"},
		{name: "legacy unknown", captured: false, wantStatus: "incomplete"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bill := validSourceBill("bill-1", "owner-month", "117.00")
			bill.ResolvedSourceEffects = []contract4splitus.ResolvedSourceEffectV1{{PriceID: "usage", PriceRevision: 1, ExpectedAmount: "120.00", SourceAttributionCaptured: tc.captured}}
			got, err := ProjectSourceEffects([]calendariusmodels.FinancialOccurrenceCandidate{candidate}, []contract4splitus.BillV1{bill})
			if err != nil {
				t.Fatal(err)
			}
			effect := got.Effects[0]
			if effect.ExpectedAssetAttributionStatus != tc.wantStatus || effect.ExpectedContactAttributionStatus != tc.wantStatus {
				t.Fatalf("attribution statuses = %+v", effect)
			}
			if !tc.captured {
				hasRecorded := false
				for _, contact := range got.Totals[0].Contacts {
					hasRecorded = hasRecorded || contact.RecordedActualMinor != nil && *contact.RecordedActualMinor > 0
					if contact.Status != "incomplete" {
						t.Fatalf("legacy contact marked complete: %+v", contact)
					}
				}
				if got.Totals[0].Assets[0].Status != "incomplete" || !hasRecorded {
					t.Fatalf("legacy attribution summary = %+v", got.Totals[0])
				}
			}
		})
	}
}

func TestProjectSourceEffectsChangedCurrentPriceKeepsCapturedBaseline(t *testing.T) {
	currentExpected := int64(13700)
	candidate := calendariusmodels.FinancialOccurrenceCandidate{HappeningID: "electricity", OccurrenceID: "owner-month", Title: "Electricity", PeriodStartDate: "2026-09-01", PeriodEndDate: "2026-09-30", Currency: "EUR", ExpectedMinor: &currentExpected, PricingAvailability: calendariusmodels.FinancialPricingAvailable}
	bill := validSourceBill("bill-1", "owner-month", "117.00")
	got, err := ProjectSourceEffects([]calendariusmodels.FinancialOccurrenceCandidate{candidate}, []contract4splitus.BillV1{bill})
	if err != nil {
		t.Fatal(err)
	}
	effect := got.Effects[0]
	if effect.Resolution != "reconciled" || effect.CapturedExpectedMinor == nil || *effect.CapturedExpectedMinor != 12000 || effect.ExpectedMinor == nil || *effect.ExpectedMinor != 13700 || effect.VarianceMinor == nil || *effect.VarianceMinor != -300 || effect.CurrentVarianceMinor == nil || *effect.CurrentVarianceMinor != -2000 {
		t.Fatalf("changed source baseline = %+v", effect)
	}
}

func TestSourceSummaryCountsUnreconciledExpectedAndUsesUTCForRecordedBills(t *testing.T) {
	expectedAmount := int64(12000)
	candidate := calendariusmodels.FinancialOccurrenceCandidate{Title: "Expected", Currency: "EUR", ExpectedMinor: &expectedAmount, PeriodStartDate: "2026-09-01", PeriodEndDate: "2026-09-30"}
	expected := expectedSourceEffect(candidate, SourceIdentity{HappeningID: "source", OccurrenceID: "occurrence", PriceID: "price"}, "expected")
	actualAmount := int64(10000)
	actual := SourceEffect{Kind: "actual", Resolution: "not_applicable", Currency: "EUR", AmountMinor: &actualAmount, BasisDate: "2026-10-01T00:30:00+02:00"}
	projection := SourceProjection{Totals: []CurrencySourceTotals{{Currency: "EUR", Status: "complete"}}, Effects: []SourceEffect{expected, actual}}
	if err := populateSourceSummaries(&projection); err != nil {
		t.Fatal(err)
	}
	if len(projection.Totals[0].Months) != 1 || projection.Totals[0].Months[0].MonthISO != "2026-09" || projection.Totals[0].Months[0].KnownExpectedMinor == nil || *projection.Totals[0].Months[0].KnownExpectedMinor != 12000 {
		t.Fatalf("monthly source summary = %+v", projection.Totals[0].Months)
	}
}

func TestTopExpenseEffectsRanksOnlyWithinCurrency(t *testing.T) {
	minor := func(value int64) *int64 { return &value }
	projection := SourceProjection{Effects: []SourceEffect{
		{Kind: "expected", Resolution: "expected", Currency: "EUR", Title: "EUR smaller", AmountMinor: minor(100)},
		{Kind: "expected", Resolution: "expected", Currency: "EUR", Title: "EUR larger", AmountMinor: minor(200)},
		{Kind: "expected", Resolution: "expected", Currency: "GBP", Title: "GBP", AmountMinor: minor(10000)},
	}}
	got := TopExpenseEffects(projection, 1)
	if len(got) != 2 || got[0].Currency != "EUR" || got[0].Title != "EUR larger" || got[1].Currency != "GBP" {
		t.Fatalf("top expenses = %+v", got)
	}
}

func TestProjectSourceEffectsResolvedPriceDoesNotSuppressLaterAddedPrice(t *testing.T) {
	first, second := int64(12000), int64(5000)
	candidates := []calendariusmodels.FinancialOccurrenceCandidate{
		{HappeningID: "electricity", OccurrenceID: "owner-month", PriceID: "usage", Title: "Usage", PeriodStartDate: "2026-09-01", PeriodEndDate: "2026-09-30", Currency: "EUR", ExpectedMinor: &first, PricingAvailability: calendariusmodels.FinancialPricingAvailable},
		{HappeningID: "electricity", OccurrenceID: "owner-month", PriceID: "standing", Title: "Standing charge", PeriodStartDate: "2026-09-01", PeriodEndDate: "2026-09-30", Currency: "EUR", ExpectedMinor: &second, PricingAvailability: calendariusmodels.FinancialPricingAvailable},
	}
	bill := validSourceBill("bill-1", "owner-month", "100.00")
	bill.ResolvedSourceEffects = []contract4splitus.ResolvedSourceEffectV1{{PriceID: "usage", PriceRevision: 1, ExpectedAmount: "120.00"}}
	got, err := ProjectSourceEffects(candidates, []contract4splitus.BillV1{bill})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Effects) != 2 || got.Effects[0].Kind != "expected" || got.Effects[0].Source.PriceID != "standing" || got.Effects[0].Resolution != "expected" || got.Effects[1].Kind != "actual" || got.Effects[1].Source.PriceID != "usage" || got.Effects[1].Resolution != "reconciled" {
		t.Fatalf("effects = %+v", got.Effects)
	}
	if got.Totals[0].KnownExpectedMinor == nil || *got.Totals[0].KnownExpectedMinor != 17000 || got.Totals[0].EffectiveExpenseMinor == nil || *got.Totals[0].EffectiveExpenseMinor != 15000 {
		t.Fatalf("totals = %+v", got.Totals)
	}
}

func TestProjectSourceEffectsDoesNotReconcileAgreementSnapshotThroughLegacyPriceMatch(t *testing.T) {
	expected := int64(12000)
	candidate := calendariusmodels.FinancialOccurrenceCandidate{HappeningID: "electricity", OccurrenceID: "owner-month", PriceID: "monthly", Title: "Electricity", PeriodStartDate: "2026-09-01", PeriodEndDate: "2026-09-30", Currency: "EUR", ExpectedMinor: &expected, PricingAvailability: calendariusmodels.FinancialPricingAvailable}
	bill := validSourceBill("bill-1", candidate.OccurrenceID, "117.00")
	bill.ResolvedSourceEffects = []contract4splitus.ResolvedSourceEffectV1{{
		PriceID: candidate.PriceID, PriceRevision: 1, ExpectedAmount: "120.00", SourceAttributionCaptured: true,
		OwnerSpaceID: "school", AgreementID: "agreement", EnrollmentID: "enrollment", ChargeID: "charge", OccurrenceID: candidate.OccurrenceID,
		Direction: "expense", TemporalBasis: "contract_period_cost", EconomicPeriod: &contract4splitus.BillingPeriodV1{StartDate: candidate.PeriodStartDate, EndDate: candidate.PeriodEndDate}, InvoiceReconciliationEligible: true,
	}}
	got, err := ProjectSourceEffects([]calendariusmodels.FinancialOccurrenceCandidate{candidate}, []contract4splitus.BillV1{bill})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Effects) != 2 || got.Effects[0].Kind != "expected" || got.Effects[1].Kind != "actual" || got.Effects[1].Resolution != "unreconciled" || got.Totals[0].Status != "incomplete" {
		t.Fatalf("agreement snapshot leaked through legacy matching: %+v", got)
	}
}

func TestProjectSourceEffectsDoesNotReconcileIncompatibleOrUnknownSource(t *testing.T) {
	expected := int64(12000)
	base := calendariusmodels.FinancialOccurrenceCandidate{HappeningID: "electricity", OccurrenceID: "owner-month", Title: "Electricity", PeriodStartDate: "2026-09-01", PeriodEndDate: "2026-09-30", Currency: "EUR", ExpectedMinor: &expected, PricingAvailability: calendariusmodels.FinancialPricingAvailable}
	for _, mutate := range []func(*calendariusmodels.FinancialOccurrenceCandidate){
		func(candidate *calendariusmodels.FinancialOccurrenceCandidate) { candidate.Currency = "GBP" },
		func(candidate *calendariusmodels.FinancialOccurrenceCandidate) {
			candidate.PeriodEndDate = "2026-10-01"
		},
		func(candidate *calendariusmodels.FinancialOccurrenceCandidate) {
			candidate.CancellationFinancialEffect = "unknown"
		},
	} {
		candidate := base
		mutate(&candidate)
		got, err := ProjectSourceEffects([]calendariusmodels.FinancialOccurrenceCandidate{candidate}, []contract4splitus.BillV1{validSourceBill("bill-1", "owner-month", "117.00")})
		if err != nil {
			t.Fatal(err)
		}
		for _, total := range got.Totals {
			if total.Status != "incomplete" || total.EffectiveExpenseMinor != nil || total.KnownExpectedMinor != nil {
				t.Fatalf("unresolved source total trusted: %+v", got)
			}
		}
		if got.Effects[len(got.Effects)-1].Resolution != "unreconciled" {
			t.Fatalf("incompatible source reconciled: %+v", got)
		}
	}
}

func TestProjectSourceEffectsCanceledKnownAmountWithoutBillIsIncomplete(t *testing.T) {
	expected := int64(12000)
	candidate := calendariusmodels.FinancialOccurrenceCandidate{
		HappeningID: "lesson", OccurrenceID: "slot@2026-09-01", Title: "Lesson",
		PeriodStartDate: "2026-09-01", PeriodEndDate: "2026-09-01", Currency: "EUR",
		ExpectedMinor: &expected, PricingAvailability: calendariusmodels.FinancialPricingAvailable,
		CancellationFinancialEffect: "unknown",
	}
	got, err := ProjectSourceEffects([]calendariusmodels.FinancialOccurrenceCandidate{candidate}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Effects) != 1 || got.Totals[0].Status != "incomplete" || got.Totals[0].KnownExpectedMinor != nil || got.Totals[0].EffectiveExpenseMinor != nil || len(got.IncompleteReasons) != 1 {
		t.Fatalf("canceled source presented as complete: %+v", got)
	}
	if len(got.Totals[0].Months) != 1 || got.Totals[0].Months[0].Status != "incomplete" || got.Totals[0].Months[0].KnownExpectedMinor != nil || got.Totals[0].Months[0].EffectiveExpenseMinor != nil {
		t.Fatalf("incomplete monthly summary trusted: %+v", got.Totals[0].Months)
	}
}

func TestProjectSourceEffectsRejectsUnsafeOrDuplicateSourceAttribution(t *testing.T) {
	unsafe := int64(9007199254740992)
	for _, candidate := range []calendariusmodels.FinancialOccurrenceCandidate{
		{HappeningID: "h", OccurrenceID: "o", Currency: "EUR", ExpectedMinor: &unsafe},
		{HappeningID: "h", OccurrenceID: "o", Currency: "EUR", ContactLinks: []calendariusmodels.FinancialOccurrenceContactLink{{ContactID: "same"}, {ContactID: "same"}}},
		{HappeningID: "h", OccurrenceID: "o", Currency: "EUR", AssetIDs: []string{"same", "same"}},
	} {
		if _, err := ProjectSourceEffects([]calendariusmodels.FinancialOccurrenceCandidate{candidate}, nil); err == nil {
			t.Fatalf("invalid candidate accepted: %+v", candidate)
		}
	}
}

func TestProjectSourceEffectsRejectsUnsafeSummedMoney(t *testing.T) {
	maximum := int64(9007199254740991)
	one := int64(1)
	candidates := []calendariusmodels.FinancialOccurrenceCandidate{
		{HappeningID: "h1", OccurrenceID: "o1", Currency: "EUR", ExpectedMinor: &maximum, PricingAvailability: calendariusmodels.FinancialPricingAvailable},
		{HappeningID: "h2", OccurrenceID: "o2", Currency: "EUR", ExpectedMinor: &one, PricingAvailability: calendariusmodels.FinancialPricingAvailable},
	}
	if _, err := ProjectSourceEffects(candidates, nil); err == nil {
		t.Fatal("unsafe source sum accepted")
	}
}

func TestSourceProjectionEmptyCollectionsEncodeAsArrays(t *testing.T) {
	got, err := ProjectSourceEffects(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	page, err := PageSourceProjection(got, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got.Effects == nil || got.Totals == nil || page.Effects == nil || page.Totals == nil {
		t.Fatalf("empty collections must be non-nil: projection=%+v page=%+v", got, page)
	}
}

func TestProjectSourceEffectsKeepsExpectedWhenActualIdentityIsDuplicate(t *testing.T) {
	expected := int64(12001)
	candidate := calendariusmodels.FinancialOccurrenceCandidate{HappeningID: "electricity", OccurrenceID: "opaque", Title: "Lesson", PeriodStartDate: "2026-09-01", PeriodEndDate: "2026-09-01", Currency: "EUR", ExpectedMinor: &expected, PricingAvailability: calendariusmodels.FinancialPricingAvailable, ContactLinks: []calendariusmodels.FinancialOccurrenceContactLink{{ContactID: "b"}, {ContactID: "a"}, {ContactID: "coach", Roles: []string{"coach"}}}}
	bill1, bill2 := validSourceBill("bill-1", "opaque", "100.00"), validSourceBill("bill-2", "opaque", "101.00")
	got, err := ProjectSourceEffects([]calendariusmodels.FinancialOccurrenceCandidate{candidate}, []contract4splitus.BillV1{bill1, bill2})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Effects) != 3 || got.Effects[0].Resolution != "duplicate" || got.Totals[0].KnownExpectedMinor != nil || got.Totals[0].RecordedActualMinor == nil || *got.Totals[0].RecordedActualMinor != 20100 {
		t.Fatalf("projection=%+v", got)
	}
	if got.Totals[0].Status != "incomplete" || got.Totals[0].EffectiveExpenseMinor != nil {
		t.Fatalf("duplicate effective total = %+v", got.Totals[0])
	}
	if len(got.Effects[0].ContactShares) != 0 || got.Effects[0].AttributionStatus != "incomplete" || len(got.Effects[0].UnknownRoleLinks) != 1 {
		t.Fatalf("attribution=%+v", got.Effects[0])
	}
}

func TestProjectSourceEffectsLeavesKnownCostUnattributedWithoutParticipants(t *testing.T) {
	expected := int64(2500)
	candidate := calendariusmodels.FinancialOccurrenceCandidate{HappeningID: "lesson", OccurrenceID: "o", Currency: "EUR", ExpectedMinor: &expected, PricingAvailability: calendariusmodels.FinancialPricingAvailable, ContactLinks: []calendariusmodels.FinancialOccurrenceContactLink{{ContactID: "teacher", Roles: []string{"teacher"}}}}
	got, err := ProjectSourceEffects([]calendariusmodels.FinancialOccurrenceCandidate{candidate}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Effects[0].AttributionStatus != "unattributed" || len(got.Effects[0].ContactShares) != 0 || got.Totals[0].EffectiveExpenseMinor == nil || *got.Totals[0].EffectiveExpenseMinor != expected {
		t.Fatalf("unattributed known cost = %+v", got)
	}
}

func TestProjectSourceEffectsCountsUnlinkedSharedBillOnceAsSpaceExpense(t *testing.T) {
	bill := validSourceBill("restaurant", "unused", "100.00")
	bill.BillKind = contract4splitus.BillKindGeneral
	bill.Utility = nil
	bill.RecurringOccurrence = nil
	title := "Restaurant"
	bill.Title = &title
	got, err := ProjectSourceEffects(nil, []contract4splitus.BillV1{bill})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Effects) != 1 || got.Effects[0].Resolution != "not_applicable" || got.Effects[0].PeriodStartDate != "" || got.Effects[0].PeriodEndDate != "" {
		t.Fatalf("unlinked actual effect = %+v", got.Effects)
	}
	if got.Totals[0].RecordedActualMinor == nil || *got.Totals[0].RecordedActualMinor != 10000 || got.Totals[0].EffectiveExpenseMinor == nil || *got.Totals[0].EffectiveExpenseMinor != 10000 || got.Totals[0].KnownExpectedMinor == nil || *got.Totals[0].KnownExpectedMinor != 0 || got.Totals[0].Status != "complete" {
		t.Fatalf("unlinked actual totals = %+v", got.Totals)
	}
	if len(got.Effects[0].ContactPayments) != 1 || got.Effects[0].ContactPayments[0].AmountMinor != 10000 || len(got.Effects[0].ContactShares) != 2 {
		t.Fatalf("shared bill allocations = %+v", got.Effects[0])
	}
}

func TestProjectSourceEffectsKeepsDuplicateCandidateDetailsButWithholdsBaseline(t *testing.T) {
	expected := int64(12000)
	candidate := calendariusmodels.FinancialOccurrenceCandidate{
		HappeningID: "electricity", OccurrenceID: "owner-month", Title: "Electricity",
		PeriodStartDate: "2026-09-01", PeriodEndDate: "2026-09-30", Currency: "EUR",
		ExpectedMinor: &expected, PricingAvailability: calendariusmodels.FinancialPricingAvailable,
	}
	got, err := ProjectSourceEffects(
		[]calendariusmodels.FinancialOccurrenceCandidate{candidate, candidate},
		[]contract4splitus.BillV1{validSourceBill("bill-1", "owner-month", "117.00")},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Effects) != 3 || got.Effects[0].Kind != "expected" || got.Effects[1].Kind != "expected" || got.Effects[0].Resolution != "duplicate" || got.Effects[1].Resolution != "duplicate" {
		t.Fatalf("duplicate candidate detail lost: %+v", got.Effects)
	}
	if got.Totals[0].KnownExpectedMinor != nil || got.Totals[0].EffectiveExpenseMinor != nil || got.Totals[0].Status != "incomplete" || got.Totals[0].RecordedActualMinor == nil || *got.Totals[0].RecordedActualMinor != 11700 {
		t.Fatalf("duplicate candidate totals trusted: %+v", got.Totals)
	}
}

func TestSourceProjectionTotalsDoNotDependOnDetailPageSize(t *testing.T) {
	expected := int64(100)
	candidates := []calendariusmodels.FinancialOccurrenceCandidate{{HappeningID: "h1", OccurrenceID: "o1", Title: "One", PeriodStartDate: "2026-09-01", PeriodEndDate: "2026-09-01", Currency: "EUR", ExpectedMinor: &expected, PricingAvailability: calendariusmodels.FinancialPricingAvailable}, {HappeningID: "h2", OccurrenceID: "o2", Title: "Two", PeriodStartDate: "2026-09-02", PeriodEndDate: "2026-09-02", Currency: "EUR", ExpectedMinor: &expected, PricingAvailability: calendariusmodels.FinancialPricingAvailable}}
	projection, err := ProjectSourceEffects(candidates, nil)
	if err != nil {
		t.Fatal(err)
	}
	one, err := PageSourceProjection(projection, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	fifty, err := PageSourceProjection(projection, 50, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(one.Totals[0], fifty.Totals[0]) || len(one.Effects) != 1 || len(fifty.Effects) != 2 || one.NextOffset == nil || fifty.NextOffset != nil {
		t.Fatalf("page1=%+v page50=%+v", one, fifty)
	}
}

func TestDebtusRepaymentMetadataDoesNotCreateIncomeOrChangeExpense(t *testing.T) {
	project := func(outstanding, repaid contract4splitus.ExactDecimalString) CurrencySourceTotals {
		expected, actual, effective := int64(0), int64(10000), int64(10000)
		expectedIncome, actualIncome, effectiveIncome := int64(0), int64(0), int64(0)
		amount := int64(10000)
		projection := SourceProjection{
			Effects: []SourceEffect{{
				EffectID: "splitus:bill:bill-1", Kind: "actual", Direction: calendariusmodels.FinancialChargeDirectionExpense,
				Resolution: "not_applicable", Currency: "EUR", AmountMinor: &amount, BasisDate: "2026-09-30T12:00:00Z",
				Debtus: &contract4splitus.DebtusStatusV1{Obligations: []contract4splitus.DebtusObligationV1{{OutstandingAmount: outstanding, RepaidAmount: repaid}}},
			}},
			Totals: []CurrencySourceTotals{{Currency: "EUR", KnownExpectedMinor: &expected, RecordedActualMinor: &actual, EffectiveExpenseMinor: &effective, KnownExpectedIncomeMinor: &expectedIncome, RecordedActualIncomeMinor: &actualIncome, EffectiveIncomeMinor: &effectiveIncome, Status: "complete"}},
		}
		if err := populateSourceSummaries(&projection); err != nil {
			t.Fatal(err)
		}
		return projection.Totals[0]
	}

	unsettled := project("40.00", "0.00")
	settled := project("0.00", "40.00")
	if !reflect.DeepEqual(unsettled, settled) {
		t.Fatalf("repayment metadata changed Budgetus totals: unsettled=%+v settled=%+v", unsettled, settled)
	}
	if settled.RecordedActualIncomeMinor == nil || *settled.RecordedActualIncomeMinor != 0 || settled.EffectiveIncomeMinor == nil || *settled.EffectiveIncomeMinor != 0 {
		t.Fatalf("debt settlement was counted as income: %+v", settled)
	}
}

func validSourceBill(id, occurrenceID string, actual contract4splitus.ExactDecimalString) contract4splitus.BillV1 {
	title := "Electricity"
	expected := contract4splitus.ExactDecimalString("120.00")
	owed := []contract4splitus.BillAllocationV1{{AllocationID: "owed-owner", ContactID: "owner", Amount: "50.00"}, {AllocationID: "owed-guest", ContactID: "guest", Amount: "50.00"}}
	if actual == "117.00" {
		owed = []contract4splitus.BillAllocationV1{{AllocationID: "owed-owner", ContactID: "owner", Amount: "70.20"}, {AllocationID: "owed-guest", ContactID: "guest", Amount: "46.80"}}
	} else if actual == "101.00" {
		owed = []contract4splitus.BillAllocationV1{{AllocationID: "owed-owner", ContactID: "owner", Amount: "51.00"}, {AllocationID: "owed-guest", ContactID: "guest", Amount: "50.00"}}
	}
	return contract4splitus.BillV1{
		CreateBillV1Request: contract4splitus.CreateBillV1Request{ContractVersion: 1, SpaceID: "space_1", BillID: id, RecorderUserID: "user-1", Title: &title, BillKind: contract4splitus.BillKindUtility, Currency: contract4splitus.CurrencyEUR, ActualAmount: actual, PaidAllocations: []contract4splitus.BillAllocationV1{{AllocationID: "paid-owner", ContactID: "owner", Amount: actual}}, OwedAllocations: owed, Utility: &contract4splitus.UtilityDetailsV1{UtilityKind: contract4splitus.UtilityKindElectricity, Period: contract4splitus.BillingPeriodV1{StartDate: "2026-09-01", EndDate: "2026-09-30"}}, RecurringOccurrence: &contract4splitus.RecurringOccurrenceV1{HappeningID: "electricity", OccurrenceID: occurrenceID, ExpectedAmount: &expected, ExpectedComparison: contract4splitus.ExpectedActualDecreased}},
		Revision:            "1", Posting: contract4splitus.BillPostingV1{Status: contract4splitus.PostingStatusPending, OperationKey: "operation-1", InputDigest: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"}, CreatedAt: "2026-09-30T12:00:00Z", UpdatedAt: "2026-09-30T12:00:00Z",
	}
}
