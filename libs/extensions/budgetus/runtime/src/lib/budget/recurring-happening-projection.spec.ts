import { describe, expect, it } from 'vitest';
import {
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
});
