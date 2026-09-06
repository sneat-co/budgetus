import {
  IBudgetLineItem,
  IBudgetWindow,
  normalizeMemberID,
  SHARED_BUDGET_MEMBER_ID,
} from '@sneat/extension-budgetus-contract';
import {
  applyOverrides,
  computeBudgetRollup,
  defaultBudgetWindow,
  isExpensePrice,
  projectAssetRenewalLineItem,
  projectBudgetLineItems,
  projectHappeningLines,
  projectHappeningPriceLines,
  windowMonthsISO,
} from './budget-projection';
import {
  IHappeningPriceSourceItem,
  IHappeningSourceItem,
  PriceTermUnit,
  RepeatPeriod,
} from './budgetus-source-types';

// Every amount below is in MINOR UNITS. €12.00 is 1200.

const JAN: IBudgetWindow = { fromMonthISO: '2026-01', months: 1 };
const YEAR: IBudgetWindow = { fromMonthISO: '2026-01', months: 12 };

function price(
  unit: PriceTermUnit,
  amountMinor: number,
  overrides: Partial<IHappeningPriceSourceItem> = {},
): IHappeningPriceSourceItem {
  return {
    priceID: `${unit}1`,
    term: { unit, length: 1 },
    amountMinor,
    currency: 'EUR',
    expenseQuantity: 1,
    ...overrides,
  };
}

function happening(
  overrides: Partial<IHappeningSourceItem> = {},
): IHappeningSourceItem {
  return {
    happeningID: 'hap1',
    title: 'Chess club',
    repeats: 'weekly',
    occurrenceDatesISO: ['2026-01-06'],
    ...overrides,
  };
}

/** `count` dates starting at `startISO`, every `n` days — a real cadence. */
function everyNDays(startISO: string, n: number, count: number): string[] {
  const [y, m, d] = startISO.split('-').map(Number);
  const cursor = new Date(y, m - 1, d);
  const dates: string[] = [];
  for (let i = 0; i < count; i++) {
    dates.push(
      `${cursor.getFullYear()}-${String(cursor.getMonth() + 1).padStart(2, '0')}-${String(
        cursor.getDate(),
      ).padStart(2, '0')}`,
    );
    cursor.setDate(cursor.getDate() + n);
  }
  return dates;
}

/** Every date in `monthISO` falling on `weekday` (0=Sun). */
function weekdaysInMonth(monthISO: string, weekday: number): string[] {
  const [year, month] = monthISO.split('-').map(Number);
  const dates: string[] = [];
  const d = new Date(year, month - 1, 1);
  while (d.getMonth() === month - 1) {
    if (d.getDay() === weekday) {
      dates.push(`${monthISO}-${String(d.getDate()).padStart(2, '0')}`);
    }
    d.setDate(d.getDate() + 1);
  }
  return dates;
}

describe('windowMonthsISO', () => {
  it('lists every month of the window, ascending, across a year boundary', () => {
    expect(windowMonthsISO({ fromMonthISO: '2026-11', months: 4 })).toEqual([
      '2026-11',
      '2026-12',
      '2027-01',
      '2027-02',
    ]);
  });

  it('rejects a zero-length window instead of changing the requested period', () => {
    expect(() =>
      windowMonthsISO({ fromMonthISO: '2026-05', months: 0 }),
    ).toThrow(RangeError);
  });
});

describe('defaultBudgetWindow', () => {
  it('is 12 months starting at the current month', () => {
    const w = defaultBudgetWindow(new Date(2026, 8, 15));
    expect(w).toEqual({ fromMonthISO: '2026-09', months: 12 });
  });
});

describe('isExpensePrice', () => {
  it('flags prices with expenseQuantity >= 1 and ignores the rest', () => {
    expect(isExpensePrice(price('month', 100, { expenseQuantity: 1 }))).toBe(
      true,
    );
    expect(isExpensePrice(price('month', 100, { expenseQuantity: 2 }))).toBe(
      true,
    );
    expect(isExpensePrice(price('month', 100, { expenseQuantity: 0 }))).toBe(
      false,
    );
  });
});

// ── THE cost model table ────────────────────────────────────────────────────

describe('cost model: term x cadence', () => {
  // Occurrence dates are DERIVED FROM THE CADENCE, one row at a time. Feeding
  // the same twelve monthly dates to every row is what previously hid a 12x
  // under-count: a yearly commitment really does occur once, and a term price
  // must still bill every month it is in force.
  function occurrencesFor(cadence: RepeatPeriod): string[] {
    switch (cadence) {
      case 'once':
        return ['2026-01-15'];
      case 'weekly':
        return everyNDays('2026-01-06', 7, 52);
      case 'fortnightly':
        return everyNDays('2026-01-06', 14, 26);
      case 'monthly':
        return windowMonthsISO(YEAR).map((m) => `${m}-15`);
      case 'quarterly':
        return ['2026-01-15', '2026-04-15', '2026-07-15', '2026-10-15'];
      case 'yearly':
        return ['2026-10-12'];
      default:
        return windowMonthsISO(YEAR).map((m) => `${m}-15`);
    }
  }

  const cases: {
    term: PriceTermUnit;
    cadence: RepeatPeriod;
    amountMinor: number;
    expectedMonthly: number;
    expectedYearTotal: number;
    why: string;
  }[] = [
    {
      term: 'month',
      cadence: 'weekly',
      amountMinor: 6000,
      expectedMonthly: 6000,
      expectedYearTotal: 72000,
      why: 'a monthly price on a weekly slot is charged once a month, NOT x4.33',
    },
    {
      term: 'month',
      cadence: 'fortnightly',
      amountMinor: 6000,
      expectedMonthly: 6000,
      expectedYearTotal: 72000,
      why: 'cadence is IGNORED for a monthly term',
    },
    {
      term: 'month',
      cadence: 'monthly',
      amountMinor: 6000,
      expectedMonthly: 6000,
      expectedYearTotal: 72000,
      why: 'monthly term, monthly cadence',
    },
    {
      term: 'week',
      cadence: 'weekly',
      amountMinor: 1000,
      expectedMonthly: 4333,
      expectedYearTotal: 52000,
      why: 'a weekly price is 52/12 weeks per month, and 52 weeks a year',
    },
    {
      term: 'week',
      cadence: 'fortnightly',
      amountMinor: 1000,
      expectedMonthly: 4333,
      expectedYearTotal: 52000,
      why: 'cadence is IGNORED for a weekly term',
    },
    {
      term: 'week',
      cadence: 'monthly',
      amountMinor: 1000,
      expectedMonthly: 4333,
      expectedYearTotal: 52000,
      why: 'cadence is IGNORED for a weekly term',
    },
    {
      term: 'quarter',
      cadence: 'quarterly',
      amountMinor: 30000,
      expectedMonthly: 10000,
      expectedYearTotal: 120000,
      why: 'a quarterly price is divided by 3 and billed all twelve months',
    },
    {
      term: 'quarter',
      cadence: 'weekly',
      amountMinor: 30000,
      expectedMonthly: 10000,
      expectedYearTotal: 120000,
      why: 'cadence is IGNORED for a quarterly term',
    },
    {
      term: 'year',
      cadence: 'yearly',
      amountMinor: 120000,
      expectedMonthly: 10000,
      expectedYearTotal: 120000,
      why: 'an annual membership occurs once but is billed every month',
    },
    {
      term: 'year',
      cadence: 'weekly',
      amountMinor: 120000,
      expectedMonthly: 10000,
      expectedYearTotal: 120000,
      why: 'cadence is IGNORED for a yearly term',
    },
  ];

  for (const c of cases) {
    it(`term=${c.term} on a ${c.cadence} slot -> ${c.expectedMonthly}/month, ${c.expectedYearTotal}/year (${c.why})`, () => {
      const lines = projectHappeningPriceLines(
        happening({
          repeats: c.cadence,
          occurrenceDatesISO: occurrencesFor(c.cadence),
        }),
        price(c.term, c.amountMinor),
        YEAR,
      );
      // A standing commitment bills every month of the window, whatever its
      // cadence.
      expect(lines).toHaveLength(12);
      for (const line of lines) {
        expect(line.monthlyAmount?.value).toBeGreaterThanOrEqual(
          Math.floor(c.expectedYearTotal / 12),
        );
        expect(line.monthlyAmount?.value).toBeLessThanOrEqual(
          Math.ceil(c.expectedYearTotal / 12),
        );
      }
      const [rollup] = computeBudgetRollup(lines, YEAR).byCurrency;
      expect(rollup.windowTotal.value).toBe(c.expectedYearTotal);
      expect(rollup.regularMonthlyTotal.value).toBe(c.expectedMonthly);
    });
  }

  it('bills a one-off happening with a term price only in its own month', () => {
    const lines = projectHappeningPriceLines(
      happening({ repeats: 'once', occurrenceDatesISO: ['2026-03-15'] }),
      price('month', 6000),
      YEAR,
    );
    expect(lines).toHaveLength(1);
    expect(lines[0].occurrenceMonthISO).toBe('2026-03');
  });

  it('bills a monthly commitment charged on the 31st in all twelve months', () => {
    // Only seven months have a 31st. Billing only months-with-occurrences would
    // charge 7/12 of the real cost.
    const on31 = [
      '2026-01-31',
      '2026-03-31',
      '2026-05-31',
      '2026-07-31',
      '2026-08-31',
      '2026-10-31',
      '2026-12-31',
    ];
    const lines = projectHappeningPriceLines(
      happening({ repeats: 'monthly', occurrenceDatesISO: on31 }),
      price('month', 6000),
      YEAR,
    );
    expect(lines).toHaveLength(12);
    const [rollup] = computeBudgetRollup(lines, YEAR).byCurrency;
    expect(rollup.windowTotal.value).toBe(72000);
  });

  it('divides by term.length: EUR 300.00 per 3 months is EUR 100.00/month', () => {
    const [line] = projectHappeningPriceLines(
      happening({ occurrenceDatesISO: ['2026-01-06'] }),
      price('month', 30000, { term: { unit: 'month', length: 3 } }),
      JAN,
    );
    expect(line.monthlyAmount?.value).toBe(10000);
  });

  it('treats expenseQuantity > 1 as a multiplier', () => {
    const [line] = projectHappeningPriceLines(
      happening({ occurrenceDatesISO: ['2026-01-06'] }),
      price('month', 6000, { expenseQuantity: 2 }),
      JAN,
    );
    expect(line.monthlyAmount?.value).toBe(12000);
  });

  it('does not bill a term commitment whose active range starts after the window', () => {
    expect(
      projectHappeningPriceLines(
        happening({
          occurrenceDatesISO: ['2030-01-06'],
          activeFromISO: '2030-01-01',
        }),
        price('month', 6000),
        JAN,
      ),
    ).toEqual([]);
  });
});

describe('cost model: term=single counts real occurrences', () => {
  // January 2026 has 4 Tuesdays; September 2026 has 5.
  const jan = weekdaysInMonth('2026-01', 2);
  const sep = weekdaysInMonth('2026-09', 2);

  it('the fixture really does have a 4-week and a 5-week month', () => {
    expect(jan).toHaveLength(4);
    expect(sep).toHaveLength(5);
  });

  it('charges per session, so a 5-session month costs more than a 4-session one', () => {
    const lines = projectHappeningPriceLines(
      happening({ occurrenceDatesISO: [...jan, ...sep] }),
      price('single', 1200),
      { fromMonthISO: '2026-01', months: 12 },
    );
    const byMonth = new Map(
      lines.map((l) => [l.occurrenceMonthISO, l.monthlyAmount?.value]),
    );
    expect(byMonth.get('2026-01')).toBe(4 * 1200);
    expect(byMonth.get('2026-09')).toBe(5 * 1200);
  });

  it('ignores occurrences outside the window', () => {
    const lines = projectHappeningPriceLines(
      happening({ occurrenceDatesISO: [...jan, ...sep] }),
      price('single', 1200),
      JAN,
    );
    expect(lines).toHaveLength(1);
    expect(lines[0].occurrenceMonthISO).toBe('2026-01');
  });

  it('produces no lines at all when nothing occurs in the window', () => {
    expect(
      projectHappeningPriceLines(
        happening({
          occurrenceDatesISO: ['2030-01-06'],
          activeFromISO: '2030-01-01',
        }),
        price('single', 1200),
        JAN,
      ),
    ).toEqual([]);
  });
});

describe('cost model: unsupported terms', () => {
  for (const unit of ['day', 'hour', 'minute', 'second'] as PriceTermUnit[]) {
    it(`shows a ${unit} price but never sums it`, () => {
      const [line] = projectHappeningPriceLines(
        happening(),
        price(unit, 900),
        JAN,
      );
      expect(line.excludedFromTotals).toBe('unsupported-term');
      expect(line.monthlyAmount).toBeUndefined();
      // The real number stays visible, with its real term.
      expect(line.amount.value).toBe(900);
      expect(line.termLabel).toBe(`per ${unit}`);
    });
  }

  it('labels a multi-unit term in the plural', () => {
    const [line] = projectHappeningPriceLines(
      happening(),
      price('hour', 900, { term: { unit: 'hour', length: 2 } }),
      JAN,
    );
    expect(line.termLabel).toBe('per 2 hours');
  });
});

describe('rounding', () => {
  it('rounds half-up to whole minor units', () => {
    // 1000 * 52/12 = 4333.33 -> 4333
    const [line] = projectHappeningPriceLines(
      happening(),
      price('week', 1000),
      JAN,
    );
    expect(line.monthlyAmount?.value).toBe(4333);
  });

  it('distributes remainders without losing the exact window total', () => {
    // EUR 1000.00/year leaves four cents to distribute among twelve months.
    const lines = projectHappeningPriceLines(
      happening({
        occurrenceDatesISO: windowMonthsISO(YEAR).map((m) => `${m}-15`),
      }),
      price('year', 100000),
      YEAR,
    );
    const values = lines.map((l) => l.monthlyAmount?.value ?? 0);
    expect(values.slice(0, 4)).toEqual(new Array(4).fill(8334));
    expect(values.slice(4)).toEqual(new Array(8).fill(8333));
    expect(values.reduce((a, b) => a + b, 0)).toBe(100000);
  });
});

// ── Line identity ───────────────────────────────────────────────────────────

describe('line identity', () => {
  it('keys a line by happening, price and month', () => {
    const [line] = projectHappeningPriceLines(
      happening(),
      price('single', 1200),
      JAN,
    );
    expect(line.id).toBe('happening:hap1:single1:2026-01');
    expect(line.happeningID).toBe('hap1');
    expect(line.priceID).toBe('single1');
    expect(line.occurrenceMonthISO).toBe('2026-01');
  });

  it('gives a happening with two flagged prices two distinct lines', () => {
    const lines = projectHappeningLines(
      happening({
        prices: [price('single', 1200), price('month', 6000)],
      }),
      JAN,
    );
    expect(lines.map((l) => l.id)).toEqual([
      'happening:hap1:single1:2026-01',
      'happening:hap1:month1:2026-01',
    ]);
  });

  it('ignores prices that are not flagged as an expense', () => {
    const lines = projectHappeningLines(
      happening({
        prices: [
          price('single', 1200, { expenseQuantity: 0 }),
          price('month', 6000),
        ],
      }),
      JAN,
    );
    expect(lines.map((l) => l.priceID)).toEqual(['month1']);
  });

  it('produces nothing for a happening with no prices', () => {
    expect(projectHappeningLines(happening(), JAN)).toEqual([]);
  });
});

// ── Members ─────────────────────────────────────────────────────────────────

describe('normalizeMemberID', () => {
  it('strips the @spaceID suffix of a long id', () => {
    expect(normalizeMemberID('contact1@space1')).toBe('contact1');
  });

  it('leaves a short id alone', () => {
    expect(normalizeMemberID('contact1')).toBe('contact1');
  });

  it('does not strip a leading @', () => {
    expect(normalizeMemberID('@weird')).toBe('@weird');
  });

  it('puts the long and short forms of one contact in ONE bucket', () => {
    const lines = projectHappeningPriceLines(
      happening({ memberIDs: ['contact1@space1', 'contact1'] }),
      price('month', 6000),
      JAN,
    );
    expect(lines[0].memberIDs).toEqual(['contact1']);
  });
});

describe('per-member rollup', () => {
  it('splits a shared cost equally, and the parts sum back to the total', () => {
    const lines = projectHappeningLines(
      happening({
        memberIDs: ['alex', 'sam'],
        occurrenceDatesISO: ['2026-01-06'],
        prices: [price('month', 6001)],
      }),
      JAN,
    );
    const rollup = computeBudgetRollup(lines, JAN);
    const [eur] = rollup.byCurrency;
    const byMember = new Map(
      eur.byMember.map((m) => [m.memberID, m.windowTotal.value]),
    );
    // 6001 does not divide by 2; the odd unit goes to the first member by id.
    expect(byMember.get('alex')).toBe(3001);
    expect(byMember.get('sam')).toBe(3000);
    expect(eur.byMember.reduce((sum, m) => sum + m.windowTotal.value, 0)).toBe(
      eur.windowTotal.value,
    );
  });

  it('buckets a cost with no participants as shared', () => {
    const lines = projectHappeningLines(
      happening({ prices: [price('month', 6000)] }),
      JAN,
    );
    const [eur] = computeBudgetRollup(lines, JAN).byCurrency;
    expect(eur.byMember).toHaveLength(1);
    expect(eur.byMember[0].memberID).toBe(SHARED_BUDGET_MEMBER_ID);
    expect(eur.byMember[0].windowTotal.value).toBe(6000);
  });

  it('orders members by spend, biggest first', () => {
    const lines = [
      ...projectHappeningLines(
        happening({
          happeningID: 'cheap',
          memberIDs: ['sam'],
          prices: [price('month', 1000)],
        }),
        JAN,
      ),
      ...projectHappeningLines(
        happening({
          happeningID: 'dear',
          memberIDs: ['alex'],
          prices: [price('month', 9000)],
        }),
        JAN,
      ),
    ];
    const [eur] = computeBudgetRollup(lines, JAN).byCurrency;
    expect(eur.byMember.map((m) => m.memberID)).toEqual(['alex', 'sam']);
  });
});

// ── Currency segregation ────────────────────────────────────────────────────

describe('currency segregation', () => {
  it('never sums across currencies', () => {
    const lines = [
      ...projectHappeningLines(
        happening({
          happeningID: 'eur-hap',
          prices: [price('month', 6000)],
        }),
        JAN,
      ),
      ...projectHappeningLines(
        happening({
          happeningID: 'usd-hap',
          prices: [price('month', 5000, { currency: 'USD' })],
        }),
        JAN,
      ),
    ];
    const rollup = computeBudgetRollup(lines, JAN);
    expect(rollup.byCurrency.map((c) => c.currency)).toEqual(['EUR', 'USD']);
    const [eur, usd] = rollup.byCurrency;
    expect(eur.windowTotal).toEqual({ currency: 'EUR', value: 6000 });
    expect(usd.windowTotal).toEqual({ currency: 'USD', value: 5000 });
  });

  it('keeps per-member totals per currency too', () => {
    const lines = [
      ...projectHappeningLines(
        happening({
          happeningID: 'eur-hap',
          memberIDs: ['alex'],
          prices: [price('month', 6000)],
        }),
        JAN,
      ),
      ...projectHappeningLines(
        happening({
          happeningID: 'usd-hap',
          memberIDs: ['alex'],
          prices: [price('month', 5000, { currency: 'USD' })],
        }),
        JAN,
      ),
    ];
    const rollup = computeBudgetRollup(lines, JAN);
    for (const c of rollup.byCurrency) {
      expect(c.byMember).toHaveLength(1);
      expect(c.byMember[0].windowTotal.currency).toBe(c.currency);
    }
    expect(rollup.byCurrency[0].byMember[0].windowTotal.value).toBe(6000);
    expect(rollup.byCurrency[1].byMember[0].windowTotal.value).toBe(5000);
  });
});

// ── Regular monthly headline ────────────────────────────────────────────────

describe('regular monthly expenses headline', () => {
  it('counts a recurring commitment once, at its monthly figure', () => {
    const lines = projectHappeningLines(
      happening({
        occurrenceDatesISO: windowMonthsISO(YEAR).map((m) => `${m}-15`),
        prices: [price('month', 6000)],
      }),
      YEAR,
    );
    const [eur] = computeBudgetRollup(lines, YEAR).byCurrency;
    expect(eur.regularMonthlyTotal.value).toBe(6000);
    // ...while the window total is the whole year of it.
    expect(eur.windowTotal.value).toBe(72000);
  });

  it('excludes one-off happenings from the regular headline', () => {
    const lines = projectHappeningLines(
      happening({
        repeats: 'once',
        occurrenceDatesISO: ['2026-01-06'],
        prices: [price('single', 15000)],
      }),
      JAN,
    );
    const [eur] = computeBudgetRollup(lines, JAN).byCurrency;
    expect(eur.regularMonthlyTotal.value).toBe(0);
    expect(eur.windowTotal.value).toBe(15000);
  });

  it('uses the average month for a per-session price, not whichever month is first', () => {
    // 4 Tuesdays in Jan, 5 in Sep: the headline should sit between them.
    const lines = projectHappeningPriceLines(
      happening({
        occurrenceDatesISO: [
          ...weekdaysInMonth('2026-01', 2),
          ...weekdaysInMonth('2026-09', 2),
        ],
      }),
      price('single', 1000),
      YEAR,
    );
    const [eur] = computeBudgetRollup(lines, YEAR).byCurrency;
    // (4000 + 5000) / 2 = 4500
    expect(eur.regularMonthlyTotal.value).toBe(4500);
  });
});

// ── Asset renewals ──────────────────────────────────────────────────────────

describe('asset renewals', () => {
  it('keys a renewal by asset, kind and due date', () => {
    const item = projectAssetRenewalLineItem({
      assetID: 'car-1',
      assetName: 'Car',
      kind: 'insurance',
      dueOn: '2026-03-01',
      amount: { currency: 'EUR', value: 62000 },
    });
    expect(item.id).toBe('asset-renewal:car-1:insurance:2026-03-01');
    expect(item.title).toBe('Car — insurance renewal');
    expect(item.monthlyAmount?.value).toBe(62000);
  });

  it('excludes an amountless renewal from totals instead of summing a zero', () => {
    const item = projectAssetRenewalLineItem({
      assetID: 'car-1',
      assetName: 'Car',
      kind: 'service',
      dueOn: '2026-03-01',
    });
    expect(item.excludedFromTotals).toBe('no-amount');
    expect(item.monthlyAmount).toBeUndefined();

    const rollup = computeBudgetRollup([item], {
      fromMonthISO: '2026-03',
      months: 1,
    });
    expect(rollup.byCurrency).toEqual([]);
    expect(rollup.excludedItems).toHaveLength(1);
  });

  it('drops renewals falling outside the window', () => {
    const items = projectBudgetLineItems(
      [
        {
          assetID: 'car-1',
          assetName: 'Car',
          kind: 'tax',
          dueOn: '2030-03-01',
          amount: { currency: 'EUR', value: 100 },
        },
      ],
      [],
      JAN,
    );
    expect(items).toEqual([]);
  });
});

describe('projectBudgetLineItems', () => {
  it('sorts by date and returns renewals and happenings together', () => {
    const items = projectBudgetLineItems(
      [
        {
          assetID: 'car-1',
          assetName: 'Car',
          kind: 'insurance',
          dueOn: '2026-01-20',
          amount: { currency: 'EUR', value: 62000 },
        },
      ],
      [happening({ prices: [price('single', 1200)] })],
      JAN,
    );
    expect(items.map((i) => i.dateISO)).toEqual(['2026-01-06', '2026-01-20']);
  });
});

// ── Overrides ───────────────────────────────────────────────────────────────

describe('applyOverrides', () => {
  const renewal = projectAssetRenewalLineItem({
    assetID: 'car-1',
    assetName: 'Car',
    kind: 'insurance',
    dueOn: '2026-03-01',
    amount: { currency: 'EUR', value: 62000 },
  });

  it('passes items through untouched when there is no override', () => {
    expect(applyOverrides([renewal], {})).toEqual([renewal]);
  });

  it('applies a target amount and makes it the summed value', () => {
    const [item] = applyOverrides([renewal], {
      [renewal.id]: { targetAmount: { currency: 'EUR', value: 70000 } },
    });
    expect(item.targetAmount?.value).toBe(70000);
    expect(item.monthlyAmount?.value).toBe(70000);
  });

  it('applies the surprise flag on its own without touching amounts', () => {
    const [item] = applyOverrides([renewal], {
      [renewal.id]: { isSurprise: true },
    });
    expect(item.isSurprise).toBe(true);
    expect(item.monthlyAmount?.value).toBe(62000);
  });

  it('makes an amountless renewal countable once a target is set', () => {
    const amountless = projectAssetRenewalLineItem({
      assetID: 'car-1',
      assetName: 'Car',
      kind: 'service',
      dueOn: '2026-03-01',
    });
    const [item] = applyOverrides([amountless], {
      [amountless.id]: { targetAmount: { currency: 'EUR', value: 25000 } },
    });
    expect(item.excludedFromTotals).toBeUndefined();
    expect(item.monthlyAmount?.value).toBe(25000);
  });

  it('leaves an unsupported-term line excluded even when a target is set', () => {
    const [line] = projectHappeningPriceLines(
      happening(),
      price('hour', 900),
      JAN,
    );
    const [item] = applyOverrides([line], {
      [line.id]: { targetAmount: { currency: 'EUR', value: 5000 } },
    });
    // A target does not make an hourly price into a monthly one.
    expect(item.excludedFromTotals).toBe('unsupported-term');
  });

  it('ignores a pre-2026-07 asset-renewal override id', () => {
    // Those overrides live in the v1 storage key, which is no longer read. A
    // fallback here would be dead code dressed as a compatibility path.
    const [item] = applyOverrides([renewal], {
      'asset-renewal:car-1': {
        targetAmount: { currency: 'EUR', value: 55000 },
      },
    });
    expect(item.targetAmount).toBeUndefined();
  });

  it('does NOT fall back to a legacy id for happening lines', () => {
    const [line] = projectHappeningPriceLines(
      happening(),
      price('single', 1200),
      JAN,
    );
    const [item] = applyOverrides([line], {
      'happening:hap1': { targetAmount: { currency: 'EUR', value: 9999 } },
    });
    expect(item.targetAmount).toBeUndefined();
  });
});

// ── Rollup shape ────────────────────────────────────────────────────────────

describe('computeBudgetRollup', () => {
  it('returns an empty rollup for no items', () => {
    const rollup = computeBudgetRollup([], JAN);
    expect(rollup.byCurrency).toEqual([]);
    expect(rollup.excludedItems).toEqual([]);
    expect(rollup.window).toEqual(JAN);
  });

  it('groups by month, ascending, and totals each month', () => {
    const lines = projectHappeningPriceLines(
      happening({
        occurrenceDatesISO: ['2026-01-06', '2026-02-03', '2026-02-10'],
      }),
      price('single', 1000),
      { fromMonthISO: '2026-01', months: 2 },
    );
    const [eur] = computeBudgetRollup(lines, {
      fromMonthISO: '2026-01',
      months: 2,
    }).byCurrency;
    expect(eur.byMonth.map((m) => m.monthISO)).toEqual(['2026-01', '2026-02']);
    expect(eur.byMonth.map((m) => m.total.value)).toEqual([1000, 2000]);
    expect(eur.mostExpensiveMonthISO).toBe('2026-02');
  });

  it('months always sum to the window total', () => {
    const lines = projectHappeningPriceLines(
      happening({
        occurrenceDatesISO: windowMonthsISO(YEAR).map((m) => `${m}-15`),
      }),
      price('year', 100000),
      YEAR,
    );
    const [eur] = computeBudgetRollup(lines, YEAR).byCurrency;
    expect(eur.byMonth.reduce((s, m) => s + m.total.value, 0)).toBe(
      eur.windowTotal.value,
    );
  });

  it('keeps excluded items out of byCurrency but returns them to the caller', () => {
    const unsupported = projectHappeningPriceLines(
      happening(),
      price('hour', 900),
      JAN,
    );
    const summable = projectHappeningPriceLines(
      happening({ happeningID: 'hap2' }),
      price('month', 6000),
      JAN,
    );
    const rollup = computeBudgetRollup([...unsupported, ...summable], JAN);
    expect(rollup.byCurrency[0].windowTotal.value).toBe(6000);
    expect(rollup.excludedItems.map((i) => i.happeningID)).toEqual(['hap1']);
  });

  it('falls back to the line date when a line has no occurrence month', () => {
    const item: IBudgetLineItem = {
      id: 'x',
      title: 'x',
      dateISO: '2026-04-09',
      amount: { currency: 'EUR', value: 500 },
      monthlyAmount: { currency: 'EUR', value: 500 },
      source: 'happening',
    };
    const [eur] = computeBudgetRollup([item], JAN).byCurrency;
    expect(eur.byMonth[0].monthISO).toBe('2026-04');
  });
});

describe('gift classification', () => {
  it('marks a yearly gift happening as a gift line', () => {
    const [line] = projectHappeningPriceLines(
      happening({
        repeats: 'yearly',
        isGift: true,
        occurrenceDatesISO: ['2026-01-12'],
      }),
      price('single', 15000),
      JAN,
    );
    expect(line.source).toBe('gift');
  });

  it('does NOT mark a weekly happening as a gift even when flagged', () => {
    // isGift only means "gift" for a yearly occasion; a weekly gift is a
    // mislabelled recurring cost, and hiding it as a surprise would hide a
    // regular expense from the budget.
    const [line] = projectHappeningPriceLines(
      happening({ repeats: 'weekly', isGift: true }),
      price('single', 1200),
      JAN,
    );
    expect(line.source).toBe('happening');
  });

  it('does not mark a yearly non-gift happening as a gift', () => {
    const [line] = projectHappeningPriceLines(
      happening({ repeats: 'yearly', occurrenceDatesISO: ['2026-01-12'] }),
      price('single', 15000),
      JAN,
    );
    expect(line.source).toBe('happening');
  });
});

describe('defensive inputs', () => {
  it('rejects an invalid price term instead of inventing a billing duration', () => {
    expect(() =>
      projectHappeningPriceLines(
        happening(),
        price('month', 6000, { term: { unit: 'month', length: 0 } }),
        JAN,
      ),
    ).toThrow(RangeError);
  });

  it('drops empty member ids instead of creating a nameless bucket', () => {
    const [line] = projectHappeningPriceLines(
      happening({ memberIDs: ['', 'alex'] }),
      price('month', 6000),
      JAN,
    );
    expect(line.memberIDs).toEqual(['alex']);
  });

  it('shows a price with an unknown term unit instead of dropping it', () => {
    // A newer backend can introduce a term unit this build has never heard of.
    // Silently dropping the line would understate the budget.
    const [line] = projectHappeningPriceLines(
      happening(),
      price('single', 900, {
        term: { unit: 'fortnight' as PriceTermUnit, length: 1 },
      }),
      JAN,
    );
    expect(line.excludedFromTotals).toBe('unsupported-term');
    expect(line.amount.value).toBe(900);
  });

  it('attributes an asset renewal to its members', () => {
    const item = projectAssetRenewalLineItem({
      assetID: 'car-1',
      assetName: 'Car',
      kind: 'insurance',
      dueOn: '2026-01-05',
      amount: { currency: 'EUR', value: 62000 },
      memberIDs: ['alex@space1'],
    });
    expect(item.memberIDs).toEqual(['alex']);
  });

  it('breaks a same-date ordering tie by id, so the order is stable', () => {
    const items = projectBudgetLineItems(
      [],
      [
        happening({
          happeningID: 'zzz',
          occurrenceDatesISO: ['2026-01-06'],
          prices: [price('single', 100)],
        }),
        happening({
          happeningID: 'aaa',
          occurrenceDatesISO: ['2026-01-06'],
          prices: [price('single', 100)],
        }),
      ],
      JAN,
    );
    expect(items.map((i) => i.happeningID)).toEqual(['aaa', 'zzz']);
  });

  it('breaks a per-member spend tie by member id', () => {
    const lines = projectHappeningLines(
      happening({ memberIDs: ['zoe', 'adam'], prices: [price('month', 6000)] }),
      JAN,
    );
    const [eur] = computeBudgetRollup(lines, JAN).byCurrency;
    // Equal 3000/3000 split — ordering must still be deterministic.
    expect(eur.byMember.map((m) => m.memberID)).toEqual(['adam', 'zoe']);
  });
});

describe('a line with no monthlyAmount that was not flagged as excluded', () => {
  // Defensive: such a line should not exist, but if one reaches the rollup it
  // must count as zero and be grouped by its own currency — never crash, and
  // never silently borrow another line's currency.
  const malformed: IBudgetLineItem = {
    id: 'happening:hap9:single1:2026-01',
    title: 'Malformed',
    dateISO: '2026-01-09',
    occurrenceMonthISO: '2026-01',
    amount: { currency: 'USD', value: 500 },
    source: 'happening',
    isRegular: true,
    happeningID: 'hap9',
    priceID: 'single1',
    memberIDs: ['alex'],
  };

  it('groups it under its own currency and counts it as zero', () => {
    const rollup = computeBudgetRollup([malformed], JAN);
    expect(rollup.byCurrency).toHaveLength(1);
    const [usd] = rollup.byCurrency;
    expect(usd.currency).toBe('USD');
    expect(usd.windowTotal.value).toBe(0);
    expect(usd.regularMonthlyTotal.value).toBe(0);
    expect(usd.byMember[0]).toEqual({
      memberID: 'alex',
      regularMonthlyTotal: { currency: 'USD', value: 0 },
      windowTotal: { currency: 'USD', value: 0 },
    });
  });
});

describe('a regular line that is not a happening price', () => {
  // Commitments are normally keyed happeningID:priceID. A regular line without
  // them falls back to its own id, so it still contributes to the headline
  // rather than being dropped or merged with an unrelated line.
  it('keys the commitment by the line id', () => {
    const item: IBudgetLineItem = {
      id: 'custom-commitment',
      title: 'Custom',
      dateISO: '2026-01-09',
      occurrenceMonthISO: '2026-01',
      amount: { currency: 'EUR', value: 2500 },
      monthlyAmount: { currency: 'EUR', value: 2500 },
      source: 'happening',
      isRegular: true,
    };
    const [eur] = computeBudgetRollup([item], JAN).byCurrency;
    expect(eur.regularMonthlyTotal.value).toBe(2500);
  });
});

describe('commitment active range', () => {
  // (a) The case the whole-window fallback exists for.
  it('bills a yearly cadence + year term for the FULL annual amount over 12 months', () => {
    const lines = projectHappeningPriceLines(
      happening({ repeats: 'yearly', occurrenceDatesISO: ['2026-10-12'] }),
      price('year', 120000),
      YEAR,
    );
    expect(lines).toHaveLength(12);
    const [eur] = computeBudgetRollup(lines, YEAR).byCurrency;
    expect(eur.windowTotal.value).toBe(120000);
    expect(eur.regularMonthlyTotal.value).toBe(10000);
  });

  // (b) A commitment that ends must stop being billed.
  it('stops billing a term price after the commitment ends', () => {
    const lines = projectHappeningPriceLines(
      happening({
        repeats: 'weekly',
        occurrenceDatesISO: everyNDays('2026-01-06', 7, 12),
        activeToISO: '2026-03-31',
      }),
      price('month', 6000),
      YEAR,
    );
    expect(lines.map((l) => l.occurrenceMonthISO)).toEqual([
      '2026-01',
      '2026-02',
      '2026-03',
    ]);
    const [eur] = computeBudgetRollup(lines, YEAR).byCurrency;
    expect(eur.windowTotal.value).toBe(18000);
  });

  it('does not bill a term price before the commitment starts', () => {
    const lines = projectHappeningPriceLines(
      happening({
        repeats: 'monthly',
        occurrenceDatesISO: windowMonthsISO(YEAR).map((m) => `${m}-15`),
        activeFromISO: '2026-10-01',
      }),
      price('month', 6000),
      YEAR,
    );
    expect(lines.map((l) => l.occurrenceMonthISO)).toEqual([
      '2026-10',
      '2026-11',
      '2026-12',
    ]);
  });

  it('clips to both ends of the active range', () => {
    const lines = projectHappeningPriceLines(
      happening({
        repeats: 'weekly',
        occurrenceDatesISO: everyNDays('2026-01-06', 7, 52),
        activeFromISO: '2026-02-10',
        activeToISO: '2026-09-30',
      }),
      price('month', 6000),
      YEAR,
    );
    expect(lines).toHaveLength(8); // Feb..Sep inclusive
    const [eur] = computeBudgetRollup(lines, YEAR).byCurrency;
    expect(eur.windowTotal.value).toBe(48000);
  });

  it('still spreads an annual amount evenly across a clipped range', () => {
    // EUR 1200/yr over Feb..Sep is 8 months at EUR 100.
    const lines = projectHappeningPriceLines(
      happening({
        repeats: 'yearly',
        occurrenceDatesISO: ['2026-03-01'],
        activeFromISO: '2026-02-01',
        activeToISO: '2026-09-30',
      }),
      price('year', 120000),
      YEAR,
    );
    expect(lines).toHaveLength(8);
    const [eur] = computeBudgetRollup(lines, YEAR).byCurrency;
    expect(eur.windowTotal.value).toBe(80000);
  });

  it('produces no lines when the active range misses the window entirely', () => {
    expect(
      projectHappeningPriceLines(
        happening({
          repeats: 'weekly',
          occurrenceDatesISO: ['2026-01-06'],
          activeToISO: '2025-12-31',
        }),
        price('month', 6000),
        JAN,
      ),
    ).toEqual([]);
  });

  it('leaves single-term pricing driven by occurrences, not the range', () => {
    // A per-session price already bills only when sessions happen.
    const lines = projectHappeningPriceLines(
      happening({
        repeats: 'weekly',
        occurrenceDatesISO: ['2026-01-06', '2026-01-13'],
        activeToISO: '2026-12-31',
      }),
      price('single', 1200),
      YEAR,
    );
    expect(lines).toHaveLength(1);
    expect(lines[0].monthlyAmount?.value).toBe(2400);
  });
});

// ── Series-key precedence ───────────────────────────────────────────────────
//
// A happening budget line's id ends in the month it falls in, but its override
// is keyed WITHOUT the month, so one target covers every month the series bills
// in. These are the rules that keep that from over- or under-reaching.

describe('applyOverrides series-key precedence', () => {
  const YEAR12: IBudgetWindow = { fromMonthISO: '2026-01', months: 12 };

  /** Twelve monthly lines for one price of one weekly happening. */
  function monthlyLines(
    happeningID = 'hap1',
    priceID = 'month1',
  ): IBudgetLineItem[] {
    return projectHappeningPriceLines(
      happening({
        happeningID,
        occurrenceDatesISO: everyNDays('2026-01-06', 7, 52),
      }),
      price('month', 6000, { priceID }),
      YEAR12,
    );
  }

  const target = (value: number) => ({
    targetAmount: { currency: 'EUR', value },
  });

  it('lets ONE series key cover every month of a happening series', () => {
    // The bug this fixes: a target saved in January applied to January alone,
    // so the member re-set the same number every month and it lapsed in the
    // thirteenth.
    const lines = monthlyLines();
    expect(lines.length).toBe(12);

    const patched = applyOverrides(lines, {
      'happening:hap1:month1': target(7000),
    });

    expect(patched).toHaveLength(12);
    for (const item of patched) {
      expect(item.targetAmount?.value).toBe(7000);
      expect(item.monthlyAmount?.value).toBe(7000);
    }
  });

  it('does not let a series key reach another price on the same happening', () => {
    const single = monthlyLines('hap1', 'month1');
    const other = monthlyLines('hap1', 'single1');

    const patched = applyOverrides([...single, ...other], {
      'happening:hap1:month1': target(7000),
    });

    for (const item of patched) {
      expect(item.targetAmount?.value).toBe(
        item.priceID === 'month1' ? 7000 : undefined,
      );
    }
  });

  it('does not let a series key reach another happening', () => {
    const mine = monthlyLines('hap1', 'month1');
    const theirs = monthlyLines('hap2', 'month1');

    const patched = applyOverrides([...mine, ...theirs], {
      'happening:hap1:month1': target(7000),
    });

    for (const item of patched) {
      expect(item.targetAmount?.value).toBe(
        item.happeningID === 'hap1' ? 7000 : undefined,
      );
    }
  });

  it('still matches a renewal on its exact line id', () => {
    // Renewals are not happenings: their ids are already series level and must
    // keep matching exactly, unshortened.
    const renewal = projectAssetRenewalLineItem({
      assetID: 'car-1',
      assetName: 'Car',
      kind: 'insurance',
      dueOn: '2026-03-01',
      amount: { currency: 'EUR', value: 62000 },
    });

    const [item] = applyOverrides([renewal], {
      [renewal.id]: target(70000),
    });

    expect(item.targetAmount?.value).toBe(70000);
  });

  it('keeps two renewals of one asset apart', () => {
    const insurance = projectAssetRenewalLineItem({
      assetID: 'car-1',
      assetName: 'Car',
      kind: 'insurance',
      dueOn: '2026-03-01',
      amount: { currency: 'EUR', value: 62000 },
    });
    const service = projectAssetRenewalLineItem({
      assetID: 'car-1',
      assetName: 'Car',
      kind: 'service',
      dueOn: '2026-03-01',
    });

    const patched = applyOverrides([insurance, service], {
      [insurance.id]: target(70000),
    });

    expect(patched[0].targetAmount?.value).toBe(70000);
    expect(patched[1].targetAmount).toBeUndefined();
  });

  it('lets an exact per-month key win over the series key for that month', () => {
    // A target saved before the move to series keys was written under the full
    // per-month line id. The more specific statement wins for its own month;
    // the series target covers the rest. The two never blend.
    const lines = monthlyLines();

    const patched = applyOverrides(lines, {
      'happening:hap1:month1': target(7000),
      'happening:hap1:month1:2026-03': target(9900),
    });

    for (const item of patched) {
      expect(item.targetAmount?.value).toBe(
        item.occurrenceMonthISO === '2026-03' ? 9900 : 7000,
      );
    }
  });

  it('applies a legacy per-month key on its own, to its own month only', () => {
    const lines = monthlyLines();

    const patched = applyOverrides(lines, {
      'happening:hap1:month1:2026-03': target(9900),
    });

    for (const item of patched) {
      expect(item.targetAmount?.value).toBe(
        item.occurrenceMonthISO === '2026-03' ? 9900 : undefined,
      );
    }
  });

  it('carries a series-level surprise flag onto every month', () => {
    const patched = applyOverrides(monthlyLines(), {
      'happening:hap1:month1': { isSurprise: true },
    });

    expect(patched.every((item) => item.isSurprise === true)).toBe(true);
    // A flag alone must not change any amount.
    expect(patched.every((item) => item.monthlyAmount?.value === 6000)).toBe(
      true,
    );
  });

  it('does not resurrect the pre-2026-07 happening id shape', () => {
    const patched = applyOverrides(monthlyLines(), {
      'happening:hap1': target(9999),
    });

    expect(patched.every((item) => item.targetAmount === undefined)).toBe(true);
  });
});

describe('financial safety regressions', () => {
  it('never manufactures a negative final month for half-cent estimates', () => {
    const values = projectHappeningPriceLines(
      happening(),
      price('month', 1, { term: { unit: 'month', length: 2 } }),
      YEAR,
    ).map((line) => line.monthlyAmount?.value ?? 0);
    expect(values).toEqual([1, 1, 1, 1, 1, 1, 0, 0, 0, 0, 0, 0]);
    expect(values.reduce((a, b) => a + b, 0)).toBe(6);
  });

  it('retains active standing costs even without an attendance date in the window', () => {
    const lines = projectHappeningPriceLines(
      happening({ occurrenceDatesISO: [], activeFromISO: '2025-01-01' }),
      price('month', 6000),
      JAN,
    );
    expect(lines.map((line) => line.monthlyAmount?.value)).toEqual([6000]);
  });

  it('still excludes attendance prices without occurrences', () => {
    expect(
      projectHappeningPriceLines(
        happening({ occurrenceDatesISO: [] }),
        price('single', 1200),
        JAN,
      ),
    ).toEqual([]);
  });

  it('fails explicitly when occurrence multiplication exceeds safe minor units', () => {
    expect(() =>
      projectHappeningPriceLines(
        happening(),
        price('single', Number.MAX_SAFE_INTEGER, { expenseQuantity: 2 }),
        JAN,
      ),
    ).toThrow(RangeError);
  });

  it.each([NaN, Infinity, -1, 1.5, Number.MAX_SAFE_INTEGER + 1])(
    'rejects invalid source amount %s',
    (value) => {
      expect(() =>
        projectHappeningPriceLines(happening(), price('month', value), JAN),
      ).toThrow(RangeError);
    },
  );

  it('rounds a large safe rational without floating-point precision loss', () => {
    const amount = Number.MAX_SAFE_INTEGER;
    const [line] = projectHappeningPriceLines(
      happening(),
      price('year', amount),
      JAN,
    );
    const expected = Number(
      (BigInt(amount) * BigInt(2) + BigInt(12)) / BigInt(24),
    );
    expect(line.monthlyAmount?.value).toBe(expected);
  });

  it('rejects rollup overflow across individually valid amounts', () => {
    const lines = projectHappeningPriceLines(
      happening(),
      price('month', Number.MAX_SAFE_INTEGER),
      JAN,
    );
    expect(() => computeBudgetRollup([...lines, ...lines], JAN)).toThrow(
      RangeError,
    );
  });

  it.each([
    { fromMonthISO: '2026-13', months: 1 },
    { fromMonthISO: '2026-01', months: Infinity },
    { fromMonthISO: '2026-01', months: 0 },
    { fromMonthISO: '2026-01', months: 1.5 },
    { fromMonthISO: '2026-01', months: 121 },
    { fromMonthISO: '9999-12', months: 2 },
  ])('rejects invalid or unbounded window %j', (window) => {
    expect(() => windowMonthsISO(window)).toThrow(RangeError);
  });
});

it.each([NaN, Infinity, -1, 0.5, Number.MAX_SAFE_INTEGER + 1])(
  'does not silently drop malformed quantity %s through the public happening projection',
  (expenseQuantity) => {
    expect(() =>
      projectHappeningLines(
        happening({ prices: [price('month', 1000, { expenseQuantity })] }),
        JAN,
      ),
    ).toThrow(RangeError);
  },
);
