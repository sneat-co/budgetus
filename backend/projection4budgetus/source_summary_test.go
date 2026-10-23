package projection4budgetus

import (
	"testing"

	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
)

func TestSourceSummaryEffectMonthISO(t *testing.T) {
	// 1. PeriodStartDate >= 7 with valid format
	e1 := SourceEffect{PeriodStartDate: "2026-09-15"}
	if got := effectMonthISO(e1); got != "2026-09" {
		t.Fatalf("expected 2026-09, got %q", got)
	}

	// 2. RFC3339 BasisDate
	e2 := SourceEffect{BasisDate: "2026-10-15T12:00:00Z"}
	if got := effectMonthISO(e2); got != "2026-10" {
		t.Fatalf("expected 2026-10, got %q", got)
	}

	// 3. Short BasisDate (len >= 7) with valid format
	e3 := SourceEffect{BasisDate: "2026-11-20"}
	if got := effectMonthISO(e3); got != "2026-11" {
		t.Fatalf("expected 2026-11, got %q", got)
	}

	// 4. Invalid dates
	e4 := SourceEffect{PeriodStartDate: "invalid", BasisDate: "bad"}
	if got := effectMonthISO(e4); got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}
}

func TestSourceSummarySortedSourceMonths(t *testing.T) {
	m1 := &SourcePeriodTotals{MonthISO: "2026-10"}
	m2 := &SourcePeriodTotals{MonthISO: "2026-09"}
	months := map[string]*SourcePeriodTotals{"2026-10": m1, "2026-09": m2}
	sorted := sortedSourceMonths(months, "complete")
	if len(sorted) != 2 || sorted[0].MonthISO != "2026-09" || sorted[1].MonthISO != "2026-10" {
		t.Fatalf("unexpected sorted months: %+v", sorted)
	}
}

func TestSourceSummaryAddEffectAmountsOverflows(t *testing.T) {
	maxVal := dbo4budgetus.MaxSafeMoneyMinor
	z1, z2, z3, z4, z5, z6 := maxVal, maxVal, maxVal, maxVal, maxVal, maxVal
	period := &SourcePeriodTotals{
		KnownExpectedMinor: &z1, RecordedActualMinor: &z2, EffectiveExpenseMinor: &z3,
		KnownExpectedIncomeMinor: &z4, RecordedActualIncomeMinor: &z5, EffectiveIncomeMinor: &z6,
	}
	one := int64(1)

	// Expected income overflow (line 138)
	if err := addEffectAmounts(period, SourceEffect{Kind: "expected", Direction: "income", AmountMinor: &one}); err == nil {
		t.Fatal("expected error on expected income overflow")
	}

	// Expected expense overflow (line 142)
	if err := addEffectAmounts(period, SourceEffect{Kind: "expected", Direction: "expense", AmountMinor: &one}); err == nil {
		t.Fatal("expected error on expected expense overflow")
	}

	// Actual income overflow (line 147)
	if err := addEffectAmounts(period, SourceEffect{Kind: "actual", Direction: "income", AmountMinor: &one}); err == nil {
		t.Fatal("expected error on actual income overflow")
	}

	// Actual expense overflow (line 151)
	if err := addEffectAmounts(period, SourceEffect{Kind: "actual", Direction: "expense", AmountMinor: &one}); err == nil {
		t.Fatal("expected error on actual expense overflow")
	}

	// Effective income overflow (line 157)
	zeroInc := int64(0)
	period.RecordedActualIncomeMinor = &zeroInc
	if err := addEffectAmounts(period, SourceEffect{Kind: "actual", Resolution: "reconciled", Direction: "income", AmountMinor: &one}); err == nil {
		t.Fatal("expected error on effective income overflow")
	}

	// Effective expense overflow (line 161)
	zeroExp := int64(0)
	period.RecordedActualMinor = &zeroExp
	if err := addEffectAmounts(period, SourceEffect{Kind: "actual", Resolution: "reconciled", Direction: "expense", AmountMinor: &one}); err == nil {
		t.Fatal("expected error on effective expense overflow")
	}
}

func TestSourceSummaryAddAttributionAmountsOverflows(t *testing.T) {
	maxVal := dbo4budgetus.MaxSafeMoneyMinor
	makeAcc := func() map[string]*sourceAttributionAccumulator {
		z1, z2, z3, z4, z5, z6 := maxVal, maxVal, maxVal, maxVal, maxVal, maxVal
		return map[string]*sourceAttributionAccumulator{
			"c1": {
				total: SourceAttributionTotals{
					ID: "c1", Status: "complete",
					KnownExpectedMinor: &z1, RecordedActualMinor: &z2, EffectiveExpenseMinor: &z3,
					KnownExpectedIncomeMinor: &z4, RecordedActualIncomeMinor: &z5, EffectiveIncomeMinor: &z6,
				},
				months: make(map[string]*SourcePeriodTotals),
			},
		}
	}
	alloc := []MoneyAllocation{{ID: "c1", AmountMinor: 1}}

	// Expected transfers continue (line 183)
	acc := makeAcc()
	if err := addAttributionAmounts(acc, alloc, nil, SourceEffect{Direction: "transfer"}, "2026-09"); err != nil {
		t.Fatal(err)
	}

	// Actual transfers continue (line 218)
	acc = makeAcc()
	if err := addAttributionAmounts(acc, nil, alloc, SourceEffect{Direction: "transfer"}, "2026-09"); err != nil {
		t.Fatal(err)
	}

	// Expected income total overflow (line 187)
	acc = makeAcc()
	if err := addAttributionAmounts(acc, alloc, nil, SourceEffect{Kind: "expected", Direction: "income"}, "2026-09"); err == nil {
		t.Fatal("expected overflow on acc.total.KnownExpectedIncomeMinor")
	}

	// Expected income month overflow (line 190)
	acc = makeAcc()
	zero := int64(0)
	acc["c1"].total.KnownExpectedIncomeMinor = &zero
	m := sourceMonth(acc["c1"].months, "2026-09")
	*m.KnownExpectedIncomeMinor = maxVal
	if err := addAttributionAmounts(acc, alloc, nil, SourceEffect{Kind: "expected", Direction: "income"}, "2026-09"); err == nil {
		t.Fatal("expected overflow on month.KnownExpectedIncomeMinor")
	}

	// Expected income effective total overflow (line 194)
	acc = makeAcc()
	acc["c1"].total.KnownExpectedIncomeMinor = &zero
	if err := addAttributionAmounts(acc, alloc, nil, SourceEffect{Kind: "expected", Resolution: "expected", Direction: "income"}, "2026-09"); err == nil {
		t.Fatal("expected overflow on acc.total.EffectiveIncomeMinor")
	}

	// Expected income effective month overflow (line 197)
	acc = makeAcc()
	acc["c1"].total.KnownExpectedIncomeMinor = &zero
	acc["c1"].total.EffectiveIncomeMinor = &zero
	m = sourceMonth(acc["c1"].months, "2026-09")
	*m.EffectiveIncomeMinor = maxVal
	if err := addAttributionAmounts(acc, alloc, nil, SourceEffect{Kind: "expected", Resolution: "expected", Direction: "income"}, "2026-09"); err == nil {
		t.Fatal("expected overflow on month.EffectiveIncomeMinor")
	}

	// Expected expense total overflow (line 203)
	acc = makeAcc()
	if err := addAttributionAmounts(acc, alloc, nil, SourceEffect{Kind: "expected", Direction: "expense"}, "2026-09"); err == nil {
		t.Fatal("expected overflow on acc.total.KnownExpectedMinor")
	}

	// Expected expense month overflow (line 206)
	acc = makeAcc()
	acc["c1"].total.KnownExpectedMinor = &zero
	m = sourceMonth(acc["c1"].months, "2026-09")
	*m.KnownExpectedMinor = maxVal
	if err := addAttributionAmounts(acc, alloc, nil, SourceEffect{Kind: "expected", Direction: "expense"}, "2026-09"); err == nil {
		t.Fatal("expected overflow on month.KnownExpectedMinor")
	}

	// Expected expense effective total overflow (line 210)
	acc = makeAcc()
	acc["c1"].total.KnownExpectedMinor = &zero
	if err := addAttributionAmounts(acc, alloc, nil, SourceEffect{Kind: "expected", Resolution: "expected", Direction: "expense"}, "2026-09"); err == nil {
		t.Fatal("expected overflow on acc.total.EffectiveExpenseMinor")
	}

	// Expected expense effective month overflow (line 213)
	acc = makeAcc()
	acc["c1"].total.KnownExpectedMinor = &zero
	acc["c1"].total.EffectiveExpenseMinor = &zero
	m = sourceMonth(acc["c1"].months, "2026-09")
	*m.EffectiveExpenseMinor = maxVal
	if err := addAttributionAmounts(acc, alloc, nil, SourceEffect{Kind: "expected", Resolution: "expected", Direction: "expense"}, "2026-09"); err == nil {
		t.Fatal("expected overflow on month.EffectiveExpenseMinor")
	}

	// Actual income total overflow (line 222)
	acc = makeAcc()
	if err := addAttributionAmounts(acc, nil, alloc, SourceEffect{Kind: "actual", Direction: "income"}, "2026-09"); err == nil {
		t.Fatal("expected overflow on acc.total.RecordedActualIncomeMinor")
	}

	// Actual income month overflow (line 225)
	acc = makeAcc()
	acc["c1"].total.RecordedActualIncomeMinor = &zero
	m = sourceMonth(acc["c1"].months, "2026-09")
	*m.RecordedActualIncomeMinor = maxVal
	if err := addAttributionAmounts(acc, nil, alloc, SourceEffect{Kind: "actual", Direction: "income"}, "2026-09"); err == nil {
		t.Fatal("expected overflow on month.RecordedActualIncomeMinor")
	}

	// Actual income effective total overflow (line 229)
	acc = makeAcc()
	acc["c1"].total.RecordedActualIncomeMinor = &zero
	if err := addAttributionAmounts(acc, nil, alloc, SourceEffect{Kind: "actual", Resolution: "reconciled", Direction: "income"}, "2026-09"); err == nil {
		t.Fatal("expected overflow on acc.total.EffectiveIncomeMinor")
	}

	// Actual income effective month overflow (line 232)
	acc = makeAcc()
	acc["c1"].total.RecordedActualIncomeMinor = &zero
	acc["c1"].total.EffectiveIncomeMinor = &zero
	m = sourceMonth(acc["c1"].months, "2026-09")
	*m.EffectiveIncomeMinor = maxVal
	if err := addAttributionAmounts(acc, nil, alloc, SourceEffect{Kind: "actual", Resolution: "reconciled", Direction: "income"}, "2026-09"); err == nil {
		t.Fatal("expected overflow on month.EffectiveIncomeMinor")
	}

	// Actual expense total overflow (line 238)
	acc = makeAcc()
	if err := addAttributionAmounts(acc, nil, alloc, SourceEffect{Kind: "actual", Direction: "expense"}, "2026-09"); err == nil {
		t.Fatal("expected overflow on acc.total.RecordedActualMinor")
	}

	// Actual expense month overflow (line 241)
	acc = makeAcc()
	acc["c1"].total.RecordedActualMinor = &zero
	m = sourceMonth(acc["c1"].months, "2026-09")
	*m.RecordedActualMinor = maxVal
	if err := addAttributionAmounts(acc, nil, alloc, SourceEffect{Kind: "actual", Direction: "expense"}, "2026-09"); err == nil {
		t.Fatal("expected overflow on month.RecordedActualMinor")
	}

	// Actual expense effective total overflow (line 245)
	acc = makeAcc()
	acc["c1"].total.RecordedActualMinor = &zero
	if err := addAttributionAmounts(acc, nil, alloc, SourceEffect{Kind: "actual", Resolution: "reconciled", Direction: "expense"}, "2026-09"); err == nil {
		t.Fatal("expected overflow on acc.total.EffectiveExpenseMinor")
	}

	// Actual expense effective month overflow (line 248)
	acc = makeAcc()
	acc["c1"].total.RecordedActualMinor = &zero
	acc["c1"].total.EffectiveExpenseMinor = &zero
	m = sourceMonth(acc["c1"].months, "2026-09")
	*m.EffectiveExpenseMinor = maxVal
	if err := addAttributionAmounts(acc, nil, alloc, SourceEffect{Kind: "actual", Resolution: "reconciled", Direction: "expense"}, "2026-09"); err == nil {
		t.Fatal("expected overflow on month.EffectiveExpenseMinor")
	}

	// Actual income successful attribution (line 235 continue)
	acc = makeAcc()
	acc["c1"].total.RecordedActualIncomeMinor = &zero
	acc["c1"].total.EffectiveIncomeMinor = &zero
	if err := addAttributionAmounts(acc, nil, alloc, SourceEffect{Kind: "actual", Resolution: "reconciled", Direction: "income"}, "2026-09"); err != nil {
		t.Fatal(err)
	}
}

func TestSourceSummaryPopulateSourceSummariesErrors(t *testing.T) {
	maxVal := dbo4budgetus.MaxSafeMoneyMinor
	one := int64(1)

	// Line 44: addEffectAmounts error
	proj1 := SourceProjection{
		Totals: []CurrencySourceTotals{{Currency: "EUR"}},
		Effects: []SourceEffect{
			{Currency: "EUR", Kind: "expected", Direction: "expense", AmountMinor: &maxVal, PeriodStartDate: "2026-09-01"},
			{Currency: "EUR", Kind: "expected", Direction: "expense", AmountMinor: &one, PeriodStartDate: "2026-09-01"},
		},
	}
	if err := populateSourceSummaries(&proj1); err == nil {
		t.Fatal("expected error from addEffectAmounts in populateSourceSummaries")
	}

	// Line 61: addAttributionAmounts contacts expected error
	proj2 := SourceProjection{
		Totals: []CurrencySourceTotals{{Currency: "EUR"}},
		Effects: []SourceEffect{
			{Currency: "EUR", Kind: "expected", Direction: "expense", AmountMinor: &one, ContactShares: []MoneyAllocation{{ID: "c1", AmountMinor: maxVal}}},
			{Currency: "EUR", Kind: "expected", Direction: "expense", AmountMinor: &one, ContactShares: []MoneyAllocation{{ID: "c1", AmountMinor: one}}},
		},
	}
	if err := populateSourceSummaries(&proj2); err == nil {
		t.Fatal("expected error from addAttributionAmounts expected contacts")
	}

	// Line 65: addAttributionAmounts contacts actual error
	proj3 := SourceProjection{
		Totals: []CurrencySourceTotals{{Currency: "EUR"}},
		Effects: []SourceEffect{
			{Currency: "EUR", Kind: "actual", Direction: "expense", AmountMinor: &one, ContactShares: []MoneyAllocation{{ID: "c1", AmountMinor: maxVal}}},
			{Currency: "EUR", Kind: "actual", Direction: "expense", AmountMinor: &one, ContactShares: []MoneyAllocation{{ID: "c1", AmountMinor: one}}},
		},
	}
	if err := populateSourceSummaries(&proj3); err == nil {
		t.Fatal("expected error from addAttributionAmounts actual contacts")
	}

	// Line 76: addAttributionAmounts assets expected error
	proj4 := SourceProjection{
		Totals: []CurrencySourceTotals{{Currency: "EUR"}},
		Effects: []SourceEffect{
			{Currency: "EUR", Kind: "expected", Direction: "expense", AmountMinor: &one, AssetShares: []MoneyAllocation{{ID: "a1", AmountMinor: maxVal}}},
			{Currency: "EUR", Kind: "expected", Direction: "expense", AmountMinor: &one, AssetShares: []MoneyAllocation{{ID: "a1", AmountMinor: one}}},
		},
	}
	if err := populateSourceSummaries(&proj4); err == nil {
		t.Fatal("expected error from addAttributionAmounts expected assets")
	}

	// Line 80: addAttributionAmounts assets actual error
	proj5 := SourceProjection{
		Totals: []CurrencySourceTotals{{Currency: "EUR"}},
		Effects: []SourceEffect{
			{Currency: "EUR", Kind: "actual", Direction: "expense", AmountMinor: &one, AssetShares: []MoneyAllocation{{ID: "a1", AmountMinor: maxVal}}},
			{Currency: "EUR", Kind: "actual", Direction: "expense", AmountMinor: &one, AssetShares: []MoneyAllocation{{ID: "a1", AmountMinor: one}}},
		},
	}
	if err := populateSourceSummaries(&proj5); err == nil {
		t.Fatal("expected error from addAttributionAmounts actual assets")
	}
}

func TestSourceSummaryApplyRegularMonthlySummary(t *testing.T) {
	// Invalid parameters
	proj := SourceProjection{}
	if err := ApplyRegularMonthlySummary(&proj, "bad-date", 3); err == nil {
		t.Fatal("expected error on bad date")
	}
	if err := ApplyRegularMonthlySummary(&proj, "2026-09", 0); err == nil {
		t.Fatal("expected error on months < 1")
	}
	if err := ApplyRegularMonthlySummary(&proj, "2026-09", 13); err == nil {
		t.Fatal("expected error on months > 12")
	}

	// Effects to skip: income, transfer, non-regular, nil amount, empty monthISO
	amt := int64(100)
	skipEffects := []SourceEffect{
		{Direction: "income", Regular: true, AmountMinor: &amt},
		{Direction: "transfer", Regular: true, AmountMinor: &amt},
		{Direction: "expense", Regular: false, AmountMinor: &amt},
		{Direction: "expense", Regular: true, AmountMinor: nil},
		{Direction: "expense", Regular: true, AmountMinor: &amt, Kind: "expected", Resolution: "duplicate"},
		{Direction: "expense", Regular: true, AmountMinor: &amt, Kind: "expected", Resolution: "expected", PeriodStartDate: "bad"},
	}
	projSkip := SourceProjection{Effects: skipEffects}
	if err := ApplyRegularMonthlySummary(&projSkip, "2026-09", 3); err != nil {
		t.Fatal(err)
	}

	// CheckedAdd overflow on monthly sum (line 310)
	maxVal := dbo4budgetus.MaxSafeMoneyMinor
	one := int64(1)
	projOver := SourceProjection{
		Effects: []SourceEffect{
			{Currency: "EUR", Direction: "expense", Regular: true, Kind: "expected", Resolution: "expected", AmountMinor: &maxVal, PeriodStartDate: "2026-09-01"},
			{Currency: "EUR", Direction: "expense", Regular: true, Kind: "expected", Resolution: "expected", AmountMinor: &one, PeriodStartDate: "2026-09-01"},
		},
	}
	if err := ApplyRegularMonthlySummary(&projOver, "2026-09", 1); err == nil {
		t.Fatal("expected overflow error on monthly sum")
	}

	// addRegularAllocations overflow (contacts line 318, assets line 321)
	projAllocOverContacts := SourceProjection{
		Effects: []SourceEffect{
			{Currency: "EUR", Direction: "expense", Regular: true, Kind: "expected", Resolution: "expected", AmountMinor: &one, PeriodStartDate: "2026-09-01", ContactShares: []MoneyAllocation{{ID: "c1", AmountMinor: maxVal}}},
			{Currency: "EUR", Direction: "expense", Regular: true, Kind: "expected", Resolution: "expected", AmountMinor: &one, PeriodStartDate: "2026-09-01", ContactShares: []MoneyAllocation{{ID: "c1", AmountMinor: one}}},
		},
	}
	if err := ApplyRegularMonthlySummary(&projAllocOverContacts, "2026-09", 1); err == nil {
		t.Fatal("expected overflow error on contact allocations")
	}

	projAllocOverAssets := SourceProjection{
		Effects: []SourceEffect{
			{Currency: "EUR", Direction: "expense", Regular: true, Kind: "expected", Resolution: "expected", AmountMinor: &one, PeriodStartDate: "2026-09-01", AssetShares: []MoneyAllocation{{ID: "a1", AmountMinor: maxVal}}},
			{Currency: "EUR", Direction: "expense", Regular: true, Kind: "expected", Resolution: "expected", AmountMinor: &one, PeriodStartDate: "2026-09-01", AssetShares: []MoneyAllocation{{ID: "a1", AmountMinor: one}}},
		},
	}
	if err := ApplyRegularMonthlySummary(&projAllocOverAssets, "2026-09", 1); err == nil {
		t.Fatal("expected overflow error on asset allocations")
	}

	// Inconsistent baseline across months (line 335, line 376), incomplete total (line 327), incomplete attribution (line 368)
	projInconsistent := SourceProjection{
		Totals: []CurrencySourceTotals{
			{Currency: "EUR", Status: "complete", Contacts: []SourceAttributionTotals{{ID: "c1", Status: "complete"}, {ID: "c_inc", Status: "incomplete"}}, Assets: []SourceAttributionTotals{{ID: "a1", Status: "complete"}}},
			{Currency: "USD", Status: "incomplete", Contacts: []SourceAttributionTotals{{ID: "c2", Status: "incomplete"}}},
		},
		Effects: []SourceEffect{
			{Currency: "EUR", Direction: "expense", Regular: true, Kind: "expected", Resolution: "expected", AmountMinor: &one, PeriodStartDate: "2026-09-01", ContactShares: []MoneyAllocation{{ID: "c1", AmountMinor: 1}}, AssetShares: []MoneyAllocation{{ID: "a1", AmountMinor: 1}}},
			{Currency: "EUR", Direction: "expense", Regular: true, Kind: "expected", Resolution: "expected", AmountMinor: &amt, PeriodStartDate: "2026-10-01", ContactShares: []MoneyAllocation{{ID: "c1", AmountMinor: 100}}, AssetShares: []MoneyAllocation{{ID: "a1", AmountMinor: 100}}},
		},
	}
	if err := ApplyRegularMonthlySummary(&projInconsistent, "2026-09", 2); err != nil {
		t.Fatal(err)
	}
	if projInconsistent.Totals[0].RegularMonthlyMinor != nil {
		t.Fatalf("expected nil regular monthly for inconsistent values, got %v", *projInconsistent.Totals[0].RegularMonthlyMinor)
	}
}

func TestSourceSummaryActualBillEffectsAndTopExpenseEffects(t *testing.T) {
	b1 := SourceEffect{Kind: "actual", BillID: "b1", BasisDate: "2026-09-01"}
	b2 := SourceEffect{Kind: "actual", BillID: "b2", BasisDate: "2026-09-02"}
	b3 := SourceEffect{Kind: "actual", BillID: "b0", BasisDate: "2026-09-02"}
	exp := SourceEffect{Kind: "expected"}

	proj := SourceProjection{Effects: []SourceEffect{b1, exp, b2, b3}}
	actuals := ActualBillEffects(proj)
	if len(actuals) != 3 {
		t.Fatalf("expected 3 actual bill effects, got %d", len(actuals))
	}
	// b2 and b3 have 2026-09-02 (newer than 2026-09-01), sorted by BillID ascending: b0 then b2, then b1
	if actuals[0].BillID != "b0" || actuals[1].BillID != "b2" || actuals[2].BillID != "b1" {
		t.Fatalf("unexpected actual bill effects sorting: %+v", actuals)
	}

	// TopExpenseEffects with equal amounts sorted by Title (line 421)
	m100 := int64(100)
	t1 := SourceEffect{Currency: "EUR", AmountMinor: &m100, Title: "Zebra", Kind: "expected", Resolution: "expected", Direction: "expense"}
	t2 := SourceEffect{Currency: "EUR", AmountMinor: &m100, Title: "Apple", Kind: "expected", Resolution: "expected", Direction: "expense"}
	top := TopExpenseEffects(SourceProjection{Effects: []SourceEffect{t1, t2}}, 10)
	if len(top) != 2 || top[0].Title != "Apple" || top[1].Title != "Zebra" {
		t.Fatalf("unexpected top expense effects sorting: %+v", top)
	}
}

func TestSourceSummaryWithholdSourceTotals(t *testing.T) {
	hundred := int64(100)
	proj := SourceProjection{
		Totals: []CurrencySourceTotals{
			{
				Currency:                 "EUR",
				Status:                   "complete",
				KnownExpectedMinor:       &hundred,
				EffectiveExpenseMinor:    &hundred,
				KnownExpectedIncomeMinor: &hundred,
				EffectiveIncomeMinor:     &hundred,
				RegularMonthlyMinor:      &hundred,
				MostExpensiveMonthISO:    "2026-09",
				Months: []SourcePeriodTotals{
					{
						Status:                   "complete",
						MonthISO:                 "2026-09",
						KnownExpectedMinor:       &hundred,
						EffectiveExpenseMinor:    &hundred,
						KnownExpectedIncomeMinor: &hundred,
						EffectiveIncomeMinor:     &hundred,
					},
				},
				Contacts: []SourceAttributionTotals{
					{
						ID:                       "c1",
						Status:                   "complete",
						KnownExpectedMinor:       &hundred,
						EffectiveExpenseMinor:    &hundred,
						KnownExpectedIncomeMinor: &hundred,
						EffectiveIncomeMinor:     &hundred,
						Months: []SourcePeriodTotals{
							{
								Status:                   "complete",
								MonthISO:                 "2026-09",
								KnownExpectedMinor:       &hundred,
								EffectiveExpenseMinor:    &hundred,
								KnownExpectedIncomeMinor: &hundred,
								EffectiveIncomeMinor:     &hundred,
							},
						},
					},
				},
				Assets: []SourceAttributionTotals{
					{
						ID:                       "a1",
						Status:                   "complete",
						KnownExpectedMinor:       &hundred,
						EffectiveExpenseMinor:    &hundred,
						KnownExpectedIncomeMinor: &hundred,
						EffectiveIncomeMinor:     &hundred,
						Months: []SourcePeriodTotals{
							{
								Status:                   "complete",
								MonthISO:                 "2026-09",
								KnownExpectedMinor:       &hundred,
								EffectiveExpenseMinor:    &hundred,
								KnownExpectedIncomeMinor: &hundred,
								EffectiveIncomeMinor:     &hundred,
							},
						},
					},
				},
			},
		},
	}

	WithholdSourceTotals(&proj)

	tot := proj.Totals[0]
	if tot.Status != "incomplete" || tot.KnownExpectedMinor != nil || tot.EffectiveExpenseMinor != nil || tot.RegularMonthlyMinor != nil || tot.MostExpensiveMonthISO != "" {
		t.Fatalf("total was not withheld: %+v", tot)
	}
	if tot.Months[0].Status != "incomplete" || tot.Months[0].KnownExpectedMinor != nil {
		t.Fatalf("month was not withheld: %+v", tot.Months[0])
	}
	if tot.Contacts[0].Status != "incomplete" || tot.Contacts[0].KnownExpectedMinor != nil || tot.Contacts[0].Months[0].Status != "incomplete" {
		t.Fatalf("contacts was not withheld: %+v", tot.Contacts[0])
	}
	if tot.Assets[0].Status != "incomplete" || tot.Assets[0].KnownExpectedMinor != nil || tot.Assets[0].Months[0].Status != "incomplete" {
		t.Fatalf("assets was not withheld: %+v", tot.Assets[0])
	}
}
