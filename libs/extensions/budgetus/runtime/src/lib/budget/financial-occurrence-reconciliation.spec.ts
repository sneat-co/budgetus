import { IBudgetSourceStatus } from '@sneat/extension-budgetus-contract';
import { projectHappeningPriceLines } from './budget-projection';
import {
  IFinancialOccurrenceCandidateSource,
  reconcileMonthlyActualBills,
} from './financial-occurrence-reconciliation';
import { IBudgetActualBillSourceItem } from './budgetus-source-types';

const STATUS = {
  sourceID: 'calendarius-financial-occurrences',
  state: 'complete',
} as unknown as IBudgetSourceStatus;
const CANDIDATE: IFinancialOccurrenceCandidateSource = {
  happeningID: 'utility',
  occurrenceID: 'month:2026-09',
  periodStartDate: '2026-09-01',
  periodEndDate: '2026-09-30',
  priceID: 'monthly',
  currency: 'EUR',
  expectedMinor: 12000,
  pricingAvailability: 'available',
};
const BILL: IBudgetActualBillSourceItem = {
  billID: 'bill-september',
  title: 'Electricity',
  actualAmount: { currency: 'EUR', value: 10000 },
  participants: [
    { memberID: 'alice', paid: { currency: 'EUR', value: 10000 }, owed: { currency: 'EUR', value: 6000 }, initialReceivable: { currency: 'EUR', value: 4000 }, initialPayable: { currency: 'EUR', value: 0 } },
    { memberID: 'bob', paid: { currency: 'EUR', value: 0 }, owed: { currency: 'EUR', value: 4000 }, initialReceivable: { currency: 'EUR', value: 0 }, initialPayable: { currency: 'EUR', value: 4000 } },
  ],
  recordedAt: '2026-10-01T10:00:00Z',
  dateBasis: 'service-period',
  servicePeriod: { startDate: '2026-09-01', endDate: '2026-09-30' },
  recurringSource: { happeningID: 'utility', occurrenceID: 'month:2026-09' },
};

function monthlyLines() {
  return projectHappeningPriceLines(
    {
      happeningID: 'utility', title: 'Electricity', repeats: 'monthly',
      occurrenceDatesISO: ['2026-09-05', '2026-10-05'],
    },
    { priceID: 'monthly', term: { unit: 'month', length: 1 }, amountMinor: 12000, currency: 'EUR', expenseQuantity: 1 },
    { fromMonthISO: '2026-09', months: 2 },
  );
}

describe('reconcileMonthlyActualBills', () => {
  it('replaces only the exact covered month and attributes the actual owed shares', () => {
    const result = reconcileMonthlyActualBills('space1', monthlyLines(), [BILL], [CANDIDATE], STATUS);
    expect(result.lines.map((line) => line.monthlyAmount?.value)).toEqual([10000, 12000]);
    expect(result.lines[0].memberAllocations).toEqual([
      { memberID: 'alice', amount: { currency: 'EUR', value: 6000 } },
      { memberID: 'bob', amount: { currency: 'EUR', value: 4000 } },
    ]);
    expect(result.actualBills[0].projectionResolution).toEqual({
      state: 'matched',
      affectedLineItemIDs: ['happening:utility:monthly:2026-09'],
      replacedExpectedAmount: { currency: 'EUR', value: 12000 },
    });
  });

  it.each([
    ['unknown owner id', [], [BILL]],
    ['currency mismatch', [{ ...CANDIDATE, currency: 'GBP' }], [BILL]],
    ['source price mismatch', [{ ...CANDIDATE, priceID: 'other' }], [BILL]],
    ['conflicting duplicate', [CANDIDATE, { ...CANDIDATE, expectedMinor: 13000 }], [BILL]],
    ['multiple linked bills', [CANDIDATE], [BILL, { ...BILL, billID: 'bill-2' }]],
  ])('does not suppress the expectation for %s', (_label, candidates, bills) => {
    const result = reconcileMonthlyActualBills('space1', monthlyLines(), bills, candidates, STATUS);
    expect(result.lines[0].monthlyAmount?.value).toBe(12000);
    expect(result.status.state).toBe('partial');
    expect(result.actualBills.every((bill) => bill.projectionResolution?.state !== 'matched')).toBe(true);
  });

  it('does not treat a per-attendance aggregate as a monthly economic candidate', () => {
    const lines = projectHappeningPriceLines(
      { happeningID: 'utility', title: 'Sessions', repeats: 'weekly', occurrenceDatesISO: ['2026-09-01', '2026-09-08'] },
      { priceID: 'monthly', term: { unit: 'single', length: 1 }, amountMinor: 6000, currency: 'EUR', expenseQuantity: 1 },
      { fromMonthISO: '2026-09', months: 1 },
    );
    const result = reconcileMonthlyActualBills('space1', lines, [BILL], [CANDIDATE], STATUS);
    expect(result.lines[0].monthlyAmount?.value).toBe(12000);
    expect(result.actualBills[0].projectionResolution?.state).toBe('unmatched');
  });

  it('deduplicates identical owner candidates split across query chunks', () => {
    const result = reconcileMonthlyActualBills('space1', monthlyLines(), [BILL], [CANDIDATE, CANDIDATE], STATUS);
    expect(result.lines[0].monthlyAmount?.value).toBe(10000);
    expect(result.actualBills[0].projectionResolution?.state).toBe('matched');
  });

  it('refuses two owner identities that both claim the same projected line', () => {
    const secondBill = {
      ...BILL,
      billID: 'bill-other-owner-id',
      recurringSource: { happeningID: 'utility', occurrenceID: 'month:2026-09-other' },
    };
    const secondCandidate = { ...CANDIDATE, occurrenceID: 'month:2026-09-other' };
    const result = reconcileMonthlyActualBills(
      'space1', monthlyLines(), [BILL, secondBill], [CANDIDATE, secondCandidate], STATUS,
    );
    expect(result.lines[0].monthlyAmount?.value).toBe(12000);
    expect(result.actualBills.map((bill) => bill.projectionResolution?.state)).toEqual(['ambiguous', 'ambiguous']);
  });

  it('does not match while the owner query is partial', () => {
    const partial = { ...STATUS, state: 'partial' as const };
    const result = reconcileMonthlyActualBills('space1', monthlyLines(), [BILL], [CANDIDATE], partial);
    expect(result.lines[0].monthlyAmount?.value).toBe(12000);
    expect(result.actualBills[0].projectionResolution?.state).toBe('unmatched');
    expect(result.status.reasons?.[result.status.reasons.length - 1]?.code).toBe('source-reference-unresolved');
  });

  it('rejects duplicate members and unsafe allocation values', () => {
    const invalid = {
      ...BILL,
      participants: [BILL.participants[0], { ...BILL.participants[0], owed: { currency: 'EUR', value: Number.MAX_SAFE_INTEGER } }],
      actualAmount: { currency: 'EUR', value: Number.MAX_SAFE_INTEGER },
    };
    const result = reconcileMonthlyActualBills('space1', monthlyLines(), [invalid], [CANDIDATE], STATUS);
    expect(result.lines[0].monthlyAmount?.value).toBe(12000);
    expect(result.actualBills[0].projectionResolution?.state).toBe('unmatched');
  });
});
