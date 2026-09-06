package facade4budgetus

import (
	"context"
	"errors"
	"testing"
	"time"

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
)

type outlookOccurrenceSource struct {
	items []calendariusmodels.FinancialOccurrenceCandidate
	err   error
	calls []calendariusmodels.FinancialOccurrenceQuery
}

func (s *outlookOccurrenceSource) ListFinancialOccurrences(_ context.Context, _ string, query calendariusmodels.FinancialOccurrenceQuery) ([]calendariusmodels.FinancialOccurrenceCandidate, error) {
	s.calls = append(s.calls, query)
	return append([]calendariusmodels.FinancialOccurrenceCandidate(nil), s.items...), s.err
}

type outlookBillSource struct {
	pages [][]contract4splitus.BillV1
	err   error
	calls []contract4splitus.ListBillsV1Request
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
	service := OutlookService{FinancialOccurrences: occurrences, Bills: bills}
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
	if len(one.Details.Items) != 1 || one.Details.NextCursor == "" || len(fifty.Details.Items) != 2 || fifty.Details.NextCursor != "" {
		t.Fatalf("pages: one=%+v fifty=%+v", one.Details, fifty.Details)
	}
	if len(one.SourceOutlook.ByCurrency) != 1 || len(fifty.SourceOutlook.ByCurrency) != 1 || !sameOutlookTotal(one.SourceOutlook.ByCurrency[0], fifty.SourceOutlook.ByCurrency[0]) {
		t.Fatalf("summary changed with page size: one=%+v fifty=%+v", one.SourceOutlook, fifty.SourceOutlook)
	}
	if len(one.ManualOutlook) != 1 || one.ManualOutlook[0].Expected.IncomeMinor != 600000 || len(one.ManualOutlook[0].Months) != 2 {
		t.Fatalf("manual summary = %+v", one.ManualOutlook)
	}
	total := one.SourceOutlook.ByCurrency[0]
	if total.RecordedActualMinor != 10000 || total.EffectiveExpenseMinor == nil || *total.EffectiveExpenseMinor != 22000 || total.KnownExpectedMinor == nil || *total.KnownExpectedMinor != 24000 {
		t.Fatalf("source totals = %+v", total)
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
	if a.Currency != b.Currency || a.RecordedActualMinor != b.RecordedActualMinor || a.Status != b.Status || (a.KnownExpectedMinor == nil) != (b.KnownExpectedMinor == nil) || (a.EffectiveExpenseMinor == nil) != (b.EffectiveExpenseMinor == nil) {
		return false
	}
	return (a.KnownExpectedMinor == nil || *a.KnownExpectedMinor == *b.KnownExpectedMinor) && (a.EffectiveExpenseMinor == nil || *a.EffectiveExpenseMinor == *b.EffectiveExpenseMinor)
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

func TestOutlookServiceRejectsInvalidScopeAndProviderConfiguration(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	valid := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	if _, err := (OutlookService{}).Get(userCtx(ctx, testUserID), dto4budgetus.OutlookRequest{}); !errors.Is(err, ErrInvalidOutlookRequest) {
		t.Fatalf("invalid request error = %v", err)
	}
	if _, err := (OutlookService{}).Get(userCtx(ctx, testUserID), valid); err == nil {
		t.Fatal("missing providers accepted")
	}
	occurrences := &outlookOccurrenceSource{}
	bills := &outlookBillSource{}
	service := OutlookService{FinancialOccurrences: occurrences, Bills: bills}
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
	service := OutlookService{FinancialOccurrences: &outlookOccurrenceSource{}, Bills: &outlookBillSource{}}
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
	service := OutlookService{FinancialOccurrences: occurrences, Bills: &outlookBillSource{}}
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
		{FinancialOccurrences: &outlookOccurrenceSource{err: errors.New("calendar outage")}, Bills: &outlookBillSource{}},
		{FinancialOccurrences: &outlookOccurrenceSource{}, Bills: &outlookBillSource{err: errors.New("split outage")}},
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
		FinancialOccurrences: &outlookOccurrenceSource{items: []calendariusmodels.FinancialOccurrenceCandidate{{HappeningID: "lesson", OccurrenceID: "o", Currency: "EUR", ExpectedMinor: &expected, PricingAvailability: calendariusmodels.FinancialPricingAvailable, CancellationFinancialEffect: "unknown"}}},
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

func TestOutlookServiceWithholdsCappedSourcesAndManualEntries(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	seedOutlookEntry(t, ctx, db, "one", dbo4budgetus.EntrySnapshot{Title: "One", Direction: "expense", State: "expected", AmountMinor: 1, Currency: "EUR", Frequency: "once", StartDate: "2026-09-01"})
	seedOutlookEntry(t, ctx, db, "two", dbo4budgetus.EntrySnapshot{Title: "Two", Direction: "expense", State: "expected", AmountMinor: 1, Currency: "EUR", Frequency: "once", StartDate: "2026-09-01"})
	oldLimit := outlookOwnerRecordLimit
	outlookOwnerRecordLimit = 1
	t.Cleanup(func() { outlookOwnerRecordLimit = oldLimit })
	expected := int64(1)
	service := OutlookService{
		FinancialOccurrences: &outlookOccurrenceSource{items: []calendariusmodels.FinancialOccurrenceCandidate{{HappeningID: "h1", OccurrenceID: "o1", Currency: "EUR", ExpectedMinor: &expected}, {HappeningID: "h2", OccurrenceID: "o2", Currency: "EUR", ExpectedMinor: &expected}}},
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

	service.FinancialOccurrences = &outlookOccurrenceSource{}
	service.Bills = &outlookBillSource{pages: [][]contract4splitus.BillV1{{outlookTestBill("bill-1", "o1", "100.00")}, {outlookTestBill("bill-2", "o2", "100.00")}}}
	got, err = service.Get(userCtx(ctx, testUserID), request)
	if err != nil || got.SourceOutlook.SourceStatuses[2].Reason != "record_limit" || len(got.SourceOutlook.ByCurrency) != 0 {
		t.Fatalf("capped bills = %+v, %v", got, err)
	}
}

func TestOutlookServiceClassifiesStorageAndPersistedDataFailures(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testUserID)
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	service := OutlookService{FinancialOccurrences: &outlookOccurrenceSource{}, Bills: &outlookBillSource{}}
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
	service := OutlookService{FinancialOccurrences: &outlookOccurrenceSource{items: []calendariusmodels.FinancialOccurrenceCandidate{{HappeningID: "h", OccurrenceID: "o", ContactLinks: []calendariusmodels.FinancialOccurrenceContactLink{{ContactID: "same"}, {ContactID: "same"}}}}}, Bills: &outlookBillSource{}}
	if _, err := service.Get(userCtx(ctx, testUserID), request); err == nil {
		t.Fatal("invalid owner projection accepted")
	}
	service.FinancialOccurrences = &outlookOccurrenceSource{}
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
	service := OutlookService{FinancialOccurrences: &outlookOccurrenceSource{}, Bills: &outlookBillSource{}}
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
	end := time.Date(2026, 9, 30, 0, 0, 0, 0, time.UTC)
	utility := outlookTestBill("utility", "o", "100.00")
	if included, err := billInOutlookWindow(utility, start, end); err != nil || !included {
		t.Fatalf("utility included=%v err=%v", included, err)
	}
	utility.Utility.Period.StartDate = "bad"
	if _, err := billInOutlookWindow(utility, start, end); err == nil {
		t.Fatal("invalid utility start date accepted")
	}
	utility.Utility.Period.StartDate = "2026-09-01"
	utility.Utility.Period.EndDate = "bad"
	if _, err := billInOutlookWindow(utility, start, end); err == nil {
		t.Fatal("invalid utility end date accepted")
	}
	general := outlookTestBill("general", "unused", "100.00")
	general.BillKind, general.Utility, general.RecurringOccurrence = contract4splitus.BillKindGeneral, nil, nil
	if included, err := billInOutlookWindow(general, start, end); err != nil || !included {
		t.Fatalf("general included=%v err=%v", included, err)
	}
	general.CreatedAt = "2026-10-02T00:00:00Z"
	if included, err := billInOutlookWindow(general, start, end); err != nil || included {
		t.Fatalf("outside general included=%v err=%v", included, err)
	}
	general.CreatedAt = "bad"
	if _, err := billInOutlookWindow(general, start, end); err == nil {
		t.Fatal("invalid general recordedAt accepted")
	}
}

func TestOutlookServiceWithholdsBillsWithInvalidWindowBasis(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testUserID)
	bill := outlookTestBill("general", "unused", "100.00")
	bill.BillKind, bill.Utility, bill.RecurringOccurrence, bill.CreatedAt = contract4splitus.BillKindGeneral, nil, nil, "bad"
	service := OutlookService{FinancialOccurrences: &outlookOccurrenceSource{}, Bills: &outlookBillSource{pages: [][]contract4splitus.BillV1{{bill}}}}
	request := dto4budgetus.OutlookRequest{SpaceID: testSpaceID, FromMonthISO: "2026-09", Months: 1, PageSize: 10}
	got, err := service.Get(userCtx(ctx, testUserID), request)
	if err != nil || got.SourceOutlook.SourceStatuses[2].Reason != "invalid_owner_record" || len(got.SourceOutlook.ByCurrency) != 0 {
		t.Fatalf("invalid owner bill = %+v, %v", got, err)
	}
}
