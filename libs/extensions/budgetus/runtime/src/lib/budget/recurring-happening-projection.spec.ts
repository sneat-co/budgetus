import { describe, expect, it } from 'vitest';
import {
  applyOverrides,
  computeBudgetRollup,
  projectBudgetLineItems,
} from './budget-projection';
import { IHappeningSourceItem } from './budgetus-source-types';

describe('recurring happening projection', () => {
  it('uses expense quantity once and attributes each occurrence to its own participants', () => {
    const happening: IHappeningSourceItem = {
      happeningID: 'class',
      title: 'Tuesday class',
      repeats: 'weekly',
      occurrenceDatesISO: ['2026-09-01', '2026-09-08'],
      occurrences: [
        {
          id: 'class:slot:2026-09-01',
          happeningID: 'class',
          slotID: 'slot',
          scheduledDateISO: '2026-09-01',
          effectiveDateISO: '2026-09-01',
          canceled: false,
          adjusted: false,
          effectiveSlot: { repeats: 'weekly', weekdays: ['tu'] },
          memberIDs: ['alice'],
        },
        {
          id: 'class:slot:2026-09-08',
          happeningID: 'class',
          slotID: 'slot',
          scheduledDateISO: '2026-09-08',
          effectiveDateISO: '2026-09-08',
          canceled: false,
          adjusted: true,
          effectiveSlot: { repeats: 'weekly', weekdays: ['tu'] },
          memberIDs: ['bob'],
        },
      ],
      memberIDs: ['alice'],
      prices: [
        {
          priceID: 'session',
          term: { unit: 'single', length: 1 },
          amountMinor: 2000,
          currency: 'EUR',
          expenseQuantity: 2,
        },
      ],
    };
    const window = { fromMonthISO: '2026-09', months: 1 };
    const items = projectBudgetLineItems([], [happening], window);
    expect(items[0].monthlyAmount?.value).toBe(8000);
    expect(items[0].occurrenceProvenance).toEqual({
      scheduledCount: 2,
      canceledCount: 0,
      adjustedCount: 1,
      priceQuantity: 2,
      estimateBasis: 'pre-adjustment-schedule',
    });
    const rollup = computeBudgetRollup(items, window);
    expect(
      Object.fromEntries(
        rollup.byCurrency[0].byMember.map((member) => [
          member.memberID,
          member.windowTotal.value,
        ]),
      ),
    ).toEqual({ alice: 4000, bob: 4000 });
  });

  it('rescales occurrence allocations to an exact override amount', () => {
    const item = {
      id: 'happening:utility:session:2026-09',
      title: 'Utility',
      dateISO: '2026-09-01',
      amount: { currency: 'EUR', value: 4 },
      monthlyAmount: { currency: 'EUR', value: 4 },
      memberAllocations: [
        { memberID: 'alice', amount: { currency: 'EUR', value: 3 } },
        { memberID: 'bob', amount: { currency: 'EUR', value: 1 } },
      ],
      isRegular: true,
      source: 'happening' as const,
    };
    const [overridden] = applyOverrides([item], {
      [item.id]: { targetAmount: { currency: 'EUR', value: 101 } },
    });
    const members = computeBudgetRollup([overridden], {
      fromMonthISO: '2026-09',
      months: 1,
    }).byCurrency[0].byMember;
    expect(members.map((member) => member.windowTotal.value)).toEqual([75, 26]);
  });

  it('does not attribute excluded lines through stale allocations', () => {
    const rollup = computeBudgetRollup(
      [
        {
          id: 'excluded',
          title: 'Unknown fee',
          dateISO: '2026-09-01',
          amount: { currency: 'EUR', value: 50 },
          memberAllocations: [
            { memberID: 'alice', amount: { currency: 'EUR', value: 50 } },
          ],
          excludedFromTotals: 'unsupported-term',
          isRegular: true,
          source: 'happening',
        },
      ],
      { fromMonthISO: '2026-09', months: 1 },
    );
    expect(rollup.byCurrency).toEqual([]);
  });

  it('apportions MAX_SAFE_INTEGER using exact integer products', () => {
    const maximum = Number.MAX_SAFE_INTEGER;
    const [currency] = computeBudgetRollup(
      [
        {
          id: 'maximum',
          title: 'Maximum',
          dateISO: '2026-09-01',
          amount: { currency: 'EUR', value: maximum },
          monthlyAmount: { currency: 'EUR', value: maximum },
          memberAllocations: [
            {
              memberID: 'alice',
              amount: { currency: 'EUR', value: maximum - 1 },
            },
            { memberID: 'bob', amount: { currency: 'EUR', value: 1 } },
          ],
          isRegular: false,
          source: 'happening',
        },
      ],
      { fromMonthISO: '2026-09', months: 1 },
    ).byCurrency;
    expect(currency.byMember.map((member) => member.windowTotal.value)).toEqual(
      [maximum - 1, 1],
    );
  });
});
