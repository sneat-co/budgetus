import {
  BudgetEntryCurrency,
  BudgetEntryState,
  IBudgetEntry,
} from './budget-entry';

export interface IBudgetEntryStateTotals {
  readonly incomeMinor: number;
  readonly expenseMinor: number;
  readonly likelyPositionMinor: number;
}
export interface IBudgetEntryCurrencyOutlook {
  readonly currency: BudgetEntryCurrency;
  readonly planned: IBudgetEntryStateTotals;
  readonly expected: IBudgetEntryStateTotals;
  readonly actual: IBudgetEntryStateTotals;
}
const datePattern = /^(\d{4})-(\d{2})-(\d{2})$/;

export function assertValidAmountMinor(value: number): void {
  if (!Number.isSafeInteger(value) || value <= 0)
    throw new Error('Amount must be a positive safe integer in minor units');
}
export function parseMajorAmountToMinor(value: string): number {
  const normalized = value.trim();
  if (!/^(?:0|[1-9]\d*)(?:\.\d{1,2})?$/.test(normalized))
    throw new Error('Enter a positive amount with at most 2 decimal places');
  const [whole, fraction = ''] = normalized.split('.');
  const amount = Number(whole) * 100 + Number(fraction.padEnd(2, '0'));
  assertValidAmountMinor(amount);
  return amount;
}

export function formatMinorAmount(amountMinor: number): string {
  if (!Number.isSafeInteger(amountMinor))
    throw new Error('Money must use safe integer minor units');
  const value = BigInt(amountMinor);
  const absolute = value < 0n ? -value : value;
  return `${value < 0n ? '-' : ''}${absolute / 100n}.${String(absolute % 100n).padStart(2, '0')}`;
}
function parseDate(value: string): {
  year: number;
  month: number;
  day: number;
} {
  const match = datePattern.exec(value);
  if (!match) throw new Error(`Invalid date: ${value}`);
  const year = Number(match[1]),
    month = Number(match[2]),
    day = Number(match[3]);
  if (year < 1900 || year > 9999) throw new Error(`Invalid date: ${value}`);
  const date = new Date(Date.UTC(year, month - 1, day));
  if (
    date.getUTCFullYear() !== year ||
    date.getUTCMonth() !== month - 1 ||
    date.getUTCDate() !== day
  )
    throw new Error(`Invalid date: ${value}`);
  return { year, month, day };
}
function monthIndex(month: string): number {
  const d = parseDate(`${month}-01`);
  return d.year * 12 + d.month - 1;
}
function assertWindow(fromMonth: string, months: number): void {
  monthIndex(fromMonth);
  if (!Number.isSafeInteger(months) || months < 1 || months > 120)
    throw new Error('Forecast months must be a safe integer from 1 to 120');
}
function monthISO(index: number): string {
  return `${Math.floor(index / 12)}-${String((index % 12) + 1).padStart(2, '0')}`;
}
function daysInMonth(month: string): number {
  const d = parseDate(`${month}-01`);
  return new Date(Date.UTC(d.year, d.month, 0)).getUTCDate();
}

/** Returns one occurrence per active month, anchored to and clamped from startDate. */
export function entryOccurrenceDates(
  entry: IBudgetEntry,
  fromMonth: string,
  months: number,
): string[] {
  assertWindow(fromMonth, months);
  assertValidAmountMinor(entry.amountMinor);
  if (entry.state === 'actual' && entry.frequency !== 'once')
    throw new Error('Recorded actual entries must occur once');
  const start = parseDate(entry.startDate);
  if (entry.endDate) {
    parseDate(entry.endDate);
    if (entry.endDate < entry.startDate)
      throw new Error('End date must not be before start date');
  }
  const startMonth = `${start.year}-${String(start.month).padStart(2, '0')}`;
  const endMonth = entry.endDate?.slice(0, 7);
  const result: string[] = [];
  const windowStart = monthIndex(fromMonth);
  for (
    let index = windowStart;
    index < windowStart + Math.max(0, Math.floor(months));
    index++
  ) {
    const month = monthISO(index);
    if (
      index < monthIndex(startMonth) ||
      (endMonth && index > monthIndex(endMonth))
    )
      continue;
    if (entry.frequency === 'once' && index !== monthIndex(startMonth))
      continue;
    const occurrence = `${month}-${String(Math.min(start.day, daysInMonth(month))).padStart(2, '0')}`;
    if (!entry.endDate || occurrence <= entry.endDate) result.push(occurrence);
  }
  return result;
}
const emptyTotals = (): IBudgetEntryStateTotals => ({
  incomeMinor: 0,
  expenseMinor: 0,
  likelyPositionMinor: 0,
});
export function computeEntryOutlook(
  entries: readonly IBudgetEntry[],
  fromMonth: string,
  months: number,
): IBudgetEntryCurrencyOutlook[] {
  assertWindow(fromMonth, months);
  const byCurrency = new Map<
    BudgetEntryCurrency,
    Record<BudgetEntryState, IBudgetEntryStateTotals>
  >();
  for (const entry of entries) {
    if (entry.archived) continue;
    const count = entryOccurrenceDates(entry, fromMonth, months).length;
    if (!count) continue;
    const states = byCurrency.get(entry.currency) ?? {
      planned: emptyTotals(),
      expected: emptyTotals(),
      actual: emptyTotals(),
    };
    const current = states[entry.state],
      amount = entry.amountMinor * count;
    if (!Number.isSafeInteger(amount))
      throw new Error('Forecast total exceeds the safe integer range');
    const incomeMinor =
      current.incomeMinor + (entry.direction === 'income' ? amount : 0);
    const expenseMinor =
      current.expenseMinor + (entry.direction === 'expense' ? amount : 0);
    const likelyPositionMinor = incomeMinor - expenseMinor;
    if (
      ![incomeMinor, expenseMinor, likelyPositionMinor].every(
        Number.isSafeInteger,
      )
    )
      throw new Error('Forecast total exceeds the safe integer range');
    states[entry.state] = { incomeMinor, expenseMinor, likelyPositionMinor };
    byCurrency.set(entry.currency, states);
  }
  return [...byCurrency.entries()]
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([currency, states]) => ({ currency, ...states }));
}
export function assertAllocations(
  amountMinor: number,
  allocations: readonly { id: string; amountMinor: number }[] | undefined,
  label: string,
): void {
  if (!allocations?.length) return;
  const ids = new Set<string>();
  let sum = 0;
  for (const allocation of allocations) {
    if (!allocation.id.trim() || ids.has(allocation.id))
      throw new Error(`${label} allocations need unique IDs`);
    ids.add(allocation.id);
    assertValidAmountMinor(allocation.amountMinor);
    sum += allocation.amountMinor;
    if (!Number.isSafeInteger(sum))
      throw new Error(
        `${label} allocation total exceeds the safe integer range`,
      );
  }
  if (sum !== amountMinor)
    throw new Error(`${label} allocations must total the entry amount`);
}
