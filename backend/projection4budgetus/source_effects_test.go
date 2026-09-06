package projection4budgetus

import (
	"testing"

	"github.com/sneat-co/sneat-ext-contracts/calendarius/calendariusmodels"
	"github.com/sneat-co/sneat-ext-contracts/splitus/contract4splitus"
)

func TestProjectSourceEffectsReconcilesExactIdentityAndPreservesSpaceEconomics(t *testing.T) {
	expected := int64(12000)
	candidate := calendariusmodels.FinancialOccurrenceCandidate{
		HappeningID: "electricity", OccurrenceID: "owner-month", Title: "Electricity",
		PeriodStartDate: "2026-09-01", PeriodEndDate: "2026-09-30", Currency: "EUR", ExpectedMinor: &expected,
		ContactLinks: []calendariusmodels.FinancialOccurrenceContactLink{{ContactID: "child", Roles: []string{"participant"}}, {ContactID: "teacher", Roles: []string{"teacher"}}}, AssetIDs: []string{"home"},
	}
	bill := validSourceBill("bill-1", "owner-month", "117.00")

	got, err := ProjectSourceEffects([]calendariusmodels.FinancialOccurrenceCandidate{candidate}, []contract4splitus.BillV1{bill})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Effects) != 1 || got.Effects[0].Kind != "actual" || got.Effects[0].Resolution != "reconciled" || *got.Effects[0].AmountMinor != 11700 {
		t.Fatalf("effects = %+v", got.Effects)
	}
	if got.Totals[0].KnownExpectedMinor != 0 || got.Totals[0].RecordedActualMinor != 11700 || got.Totals[0].EffectiveExpenseMinor == nil || *got.Totals[0].EffectiveExpenseMinor != 11700 || got.Totals[0].Status != "complete" {
		t.Fatalf("totals = %+v", got.Totals)
	}
	if got.Effects[0].ContactPayments[0].AmountMinor != 11700 || got.Effects[0].ContactShares[0].AmountMinor != 4680 || got.Effects[0].ContactShares[1].AmountMinor != 7020 {
		t.Fatalf("paid/owed allocations = %+v/%+v", got.Effects[0].ContactPayments, got.Effects[0].ContactShares)
	}
}

func TestProjectSourceEffectsKeepsExpectedWhenActualIdentityIsDuplicate(t *testing.T) {
	expected := int64(12001)
	candidate := calendariusmodels.FinancialOccurrenceCandidate{HappeningID: "electricity", OccurrenceID: "opaque", Title: "Lesson", PeriodStartDate: "2026-09-01", PeriodEndDate: "2026-09-01", Currency: "EUR", ExpectedMinor: &expected, ContactLinks: []calendariusmodels.FinancialOccurrenceContactLink{{ContactID: "b"}, {ContactID: "a"}, {ContactID: "coach", Roles: []string{"coach"}}}}
	bill1, bill2 := validSourceBill("bill-1", "opaque", "100.00"), validSourceBill("bill-2", "opaque", "101.00")
	got, err := ProjectSourceEffects([]calendariusmodels.FinancialOccurrenceCandidate{candidate}, []contract4splitus.BillV1{bill1, bill2})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Effects) != 3 || got.Effects[0].Resolution != "duplicate" || got.Totals[0].KnownExpectedMinor != 12001 || got.Totals[0].RecordedActualMinor != 20100 {
		t.Fatalf("projection=%+v", got)
	}
	if got.Totals[0].Status != "incomplete" || got.Totals[0].EffectiveExpenseMinor != nil {
		t.Fatalf("duplicate effective total = %+v", got.Totals[0])
	}
	if got.Effects[0].ContactShares[0].ID != "a" || got.Effects[0].ContactShares[0].AmountMinor != 6001 || len(got.Effects[0].UnknownRoleLinks) != 1 {
		t.Fatalf("attribution=%+v", got.Effects[0])
	}
}

func TestSourceProjectionTotalsDoNotDependOnDetailPageSize(t *testing.T) {
	expected := int64(100)
	candidates := []calendariusmodels.FinancialOccurrenceCandidate{{HappeningID: "h1", OccurrenceID: "o1", Title: "One", PeriodStartDate: "2026-09-01", PeriodEndDate: "2026-09-01", Currency: "EUR", ExpectedMinor: &expected}, {HappeningID: "h2", OccurrenceID: "o2", Title: "Two", PeriodStartDate: "2026-09-02", PeriodEndDate: "2026-09-02", Currency: "EUR", ExpectedMinor: &expected}}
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
	if one.Totals[0] != fifty.Totals[0] || len(one.Effects) != 1 || len(fifty.Effects) != 2 || one.NextOffset == nil || fifty.NextOffset != nil {
		t.Fatalf("page1=%+v page50=%+v", one, fifty)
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
