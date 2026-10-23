import { describe, expect, it } from 'vitest';
import {
  IBudgetSourceEffect,
  IBudgetOutlookResponse,
  manualOutlookFromResponse,
} from './budget-outlook';

describe('manualOutlookFromResponse', () => {
  it('uses the server summary independently of paginated details', () => {
    const manualOutlook = [
      {
        currency: 'EUR' as const,
        planned: { incomeMinor: 0, expenseMinor: 0, likelyPositionMinor: 0 },
        expected: {
          incomeMinor: 300_000,
          expenseMinor: 120_000,
          likelyPositionMinor: 180_000,
        },
        actual: { incomeMinor: 0, expenseMinor: 0, likelyPositionMinor: 0 },
      },
    ];
    const response = (items: readonly unknown[]): IBudgetOutlookResponse => ({
      fromMonthISO: '2026-09',
      months: 3,
      manualOutlook,
      sourceOutlook: {
        byCurrency: [],
        sourceStatuses: [],
        actualBills: [],
        topExpenses: [],
      },
      details: {
        items: items as readonly IBudgetSourceEffect[],
        nextCursor: 'opaque',
      },
    });

    expect(manualOutlookFromResponse(response([]))).toBe(manualOutlook);
    expect(manualOutlookFromResponse(response([{ amountMinor: 1 }]))).toBe(
      manualOutlook,
    );
  });

  it('does not invent a zero summary before the server responds', () => {
    expect(manualOutlookFromResponse(undefined)).toEqual([]);
  });
});
