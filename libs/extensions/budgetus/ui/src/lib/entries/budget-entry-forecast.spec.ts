import { describe, expect, it } from 'vitest';
import {
  assertAllocations,
  computeEntryOutlook,
  entryOccurrenceDates,
  parseMajorAmountToMinor,
  formatMinorAmount,
} from './budget-entry-forecast';
import { canManageBudgetEntries } from './budget-entry';
import { IBudgetEntry } from './budget-entry';

const entry = (patch: Partial<IBudgetEntry> = {}): IBudgetEntry => ({
  id: 'salary',
  title: 'Salary',
  direction: 'income',
  state: 'expected',
  amountMinor: 300000,
  currency: 'EUR',
  frequency: 'monthly',
  startDate: '2026-01-31',
  revision: 1,
  ...patch,
});
describe('budget entry forecast', () => {
  it('allows only the roles trusted by the write endpoint', () => {
    expect(canManageBudgetEntries(['member', 'creator'])).toBe(false);
    expect(canManageBudgetEntries(['member', 'admin'])).toBe(true);
    expect(canManageBudgetEntries(['owner'])).toBe(true);
  });
  it('anchors monthly recurrence and clamps to month end', () => {
    expect(entryOccurrenceDates(entry(), '2026-01', 3)).toEqual([
      '2026-01-31',
      '2026-02-28',
      '2026-03-31',
    ]);
    expect(
      entryOccurrenceDates(entry({ startDate: '2028-01-31' }), '2028-01', 2),
    ).toEqual(['2028-01-31', '2028-02-29']);
  });
  it('uses an inclusive start and end month range', () => {
    expect(
      entryOccurrenceDates(
        entry({ startDate: '2026-01-15', endDate: '2026-03-01' }),
        '2026-01',
        4,
      ),
    ).toHaveLength(2);
    expect(
      entryOccurrenceDates(
        entry({ startDate: '2026-01-31', endDate: '2026-03-18' }),
        '2026-01',
        3,
      ),
    ).toEqual(['2026-01-31', '2026-02-28']);
  });
  it('keeps planned, expected and recorded actual totals separate', () => {
    const result = computeEntryOutlook(
      [
        entry(),
        entry({ id: 'mortgage', direction: 'expense', amountMinor: 120000 }),
        entry({
          id: 'trip',
          direction: 'expense',
          state: 'planned',
          frequency: 'once',
          startDate: '2026-02-01',
          amountMinor: 50000,
        }),
        entry({
          id: 'paid',
          direction: 'expense',
          state: 'actual',
          frequency: 'once',
          startDate: '2026-01-03',
          amountMinor: 13700,
        }),
      ],
      '2026-01',
      2,
    )[0];
    expect(result.expected).toEqual({
      incomeMinor: 600000,
      expenseMinor: 240000,
      likelyPositionMinor: 360000,
    });
    expect(result.planned.expenseMinor).toBe(50000);
    expect(result.actual.expenseMinor).toBe(13700);
  });
  it('rejects recurring actuals, unsafe money and implicit rounding', () => {
    expect(formatMinorAmount(Number.MAX_SAFE_INTEGER)).toBe(
      '90071992547409.91',
    );
    expect(
      parseMajorAmountToMinor(formatMinorAmount(Number.MAX_SAFE_INTEGER)),
    ).toBe(Number.MAX_SAFE_INTEGER);
    expect(() =>
      entryOccurrenceDates(entry({ state: 'actual' }), '2026-01', 1),
    ).toThrow('must occur once');
    expect(() => parseMajorAmountToMinor('12.345')).toThrow('at most 2');
    expect(() => parseMajorAmountToMinor('90071992547410.00')).toThrow(
      'safe integer',
    );
  });
  it('rejects invalid or unbounded forecast windows', () => {
    for (const months of [0, -1, 1.5, 121, Number.POSITIVE_INFINITY])
      expect(() => entryOccurrenceDates(entry(), '2026-01', months)).toThrow();
    expect(() => entryOccurrenceDates(entry(), '2026-13', 1)).toThrow();
    expect(() =>
      entryOccurrenceDates(entry({ startDate: '1899-12-01' }), '2026-01', 1),
    ).toThrow();
  });
  it('requires each attribution dimension to total exactly', () => {
    expect(() =>
      assertAllocations(
        4000,
        [
          { id: 'a', amountMinor: 2000 },
          { id: 'b', amountMinor: 2000 },
        ],
        'Contact',
      ),
    ).not.toThrow();
    expect(() =>
      assertAllocations(4000, [{ id: 'a', amountMinor: 1000 }], 'Contact'),
    ).toThrow('must total');
    expect(() =>
      assertAllocations(
        Number.MAX_SAFE_INTEGER,
        [
          { id: 'a', amountMinor: Number.MAX_SAFE_INTEGER },
          { id: 'b', amountMinor: 1 },
        ],
        'Contact',
      ),
    ).toThrow('safe integer');
  });
});
