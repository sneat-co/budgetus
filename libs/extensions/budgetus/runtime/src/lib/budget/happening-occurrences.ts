import { IBudgetWindow } from '@sneat/extension-budgetus-contract';
import {
  getWd2,
  IHappeningAdjustment,
  IHappeningSlot,
  Month,
  WeekdayCode2,
} from '@sneat/extension-calendarius-contract';

/** A closed calendar range, both ends inclusive, in local time. */
export interface DateRange {
  readonly from: Date;
  readonly to: Date;
}

/**
 * Expansion of calendarius slots into the REAL dates a happening occurs on.
 *
 * The budget cost model multiplies a per-session price by the number of times a
 * happening actually happened in a month, so a 5-Tuesday month must cost more
 * than a 4-Tuesday one. That only works if these are true calendar dates; a
 * cadence-derived approximation (52/12 weeks a month) would quietly flatten the
 * difference and put a wrong number on a budget page.
 *
 * Everything here works in LOCAL time on purpose: calendarius's own `getWd2()`
 * reads `Date.getDay()`, and slot weekdays are what the user picked in their own
 * timezone. Mixing in UTC would shift a Sunday-evening class onto Monday.
 *
 * Per-date adjustments are applied after expansion by
 * {@link applyOccurrenceAdjustments}. Calendar-day records are range queried by
 * document id, so only days that actually carry an adjustment are read.
 */

const MONTH_INDEX: Readonly<Record<Month, number>> = {
  January: 0,
  February: 1,
  March: 2,
  April: 3,
  May: 4,
  June: 5,
  July: 6,
  August: 7,
  September: 8,
  October: 9,
  November: 10,
  December: 11,
};

const pad2 = (n: number): string => (n < 10 ? `0${n}` : `${n}`);

/** `YYYY-MM-DD` of a date, read in local time (never `toISOString()`). */
export function localDateISO(d: Date): string {
  return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())}`;
}

/** Parses `YYYY-MM-DD` (ignoring any time suffix) into a local midnight date. */
export function parseLocalDate(iso?: string): Date | undefined {
  if (!iso) {
    return undefined;
  }
  const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(iso);
  if (!m) {
    return undefined;
  }
  const year = Number(m[1]);
  const month = Number(m[2]);
  const day = Number(m[3]);
  if (year < 1900 || year > 9999 || month < 1 || month > 12 || day < 1) {
    return undefined;
  }
  const d = new Date(year, month - 1, day);
  return d.getFullYear() === year &&
    d.getMonth() === month - 1 &&
    d.getDate() === day
    ? d
    : undefined;
}

/** The first and last calendar day the rollup window covers, inclusive. */
export function windowDateRange(window: IBudgetWindow): DateRange | undefined {
  const m = /^(\d{4})-(\d{2})$/.exec(window.fromMonthISO ?? '');
  if (!m) {
    return undefined;
  }
  if (
    !Number.isSafeInteger(window.months) ||
    window.months < 1 ||
    window.months > 120
  ) {
    return undefined;
  }
  const months = window.months;
  const year = Number(m[1]);
  const monthIndex = Number(m[2]) - 1;
  if (year < 1900 || year > 9999 || monthIndex < 0 || monthIndex > 11) {
    return undefined;
  }
  const to = new Date(year, monthIndex + months, 0);
  if (to.getFullYear() > 9999) {
    return undefined;
  }
  return {
    from: new Date(year, monthIndex, 1),
    // Day 0 of the month AFTER the last one is the last day of the last one.
    to,
  };
}

/** Local midnight of the Monday on or before `d`. */
function startOfWeek(d: Date): Date {
  // getDay(): 0=Sunday. Monday-based offset so a Sunday belongs to the week that
  // started six days earlier, matching the wd2 ordering calendarius uses.
  const offset = (d.getDay() + 6) % 7;
  return new Date(d.getFullYear(), d.getMonth(), d.getDate() - offset);
}

const DAY_MS = 24 * 60 * 60 * 1000;

function wholeWeeksBetween(from: Date, to: Date): number {
  return Math.round(
    (startOfWeek(to).getTime() - startOfWeek(from).getTime()) / (7 * DAY_MS),
  );
}

/**
 * Every date in `[from, to]` whose weekday is one of the slot's, taking only
 * every `everyNWeeks`-th week.
 *
 * Dates are rebuilt from (year, month, day) on each step rather than mutated
 * with `setDate`, so a DST transition cannot make a day repeat or vanish.
 */
function weekdayDates(
  weekdays: readonly string[],
  from: Date,
  to: Date,
  everyNWeeks: number,
  phaseAnchor: Date,
): string[] {
  if (!weekdays.length) {
    return [];
  }
  const dates: string[] = [];
  const y = from.getFullYear();
  const m = from.getMonth();
  const d0 = from.getDate();
  for (let i = 0; ; i++) {
    const d = new Date(y, m, d0 + i);
    if (d > to) {
      break;
    }
    if (!weekdays.includes(getWd2(d))) {
      continue;
    }
    if (
      everyNWeeks > 1 &&
      wholeWeeksBetween(phaseAnchor, d) % everyNWeeks !== 0
    ) {
      continue;
    }
    dates.push(localDateISO(d));
  }
  return dates;
}

/** Dates of the `weeks`-th occurrence of each weekday in each month of the range. */
function nthWeekdayOfMonthDates(
  weekdays: readonly string[],
  weeks: readonly number[],
  from: Date,
  to: Date,
): string[] {
  const dates: string[] = [];
  for (
    let cursor = new Date(from.getFullYear(), from.getMonth(), 1);
    cursor <= to;
    cursor = new Date(cursor.getFullYear(), cursor.getMonth() + 1, 1)
  ) {
    const year = cursor.getFullYear();
    const month = cursor.getMonth();
    const seen = new Map<string, number>();
    for (let day = 1; ; day++) {
      const d = new Date(year, month, day);
      if (d.getMonth() !== month) {
        break;
      }
      const wd = getWd2(d);
      if (!weekdays.includes(wd)) {
        continue;
      }
      const n = (seen.get(wd) ?? 0) + 1;
      seen.set(wd, n);
      if (weeks.includes(n) && d >= from && d <= to) {
        dates.push(localDateISO(d));
      }
    }
  }
  return dates.sort();
}

/** The slot's day-of-month in each month of the range, skipping short months. */
function dayOfMonthDates(day: number, from: Date, to: Date): string[] {
  const dates: string[] = [];
  for (
    let cursor = new Date(from.getFullYear(), from.getMonth(), 1);
    cursor <= to;
    cursor = new Date(cursor.getFullYear(), cursor.getMonth() + 1, 1)
  ) {
    const d = new Date(cursor.getFullYear(), cursor.getMonth(), day);
    // A 31st in a 30-day month rolls into the next month — that is not an
    // occurrence, so drop it rather than silently moving the cost.
    if (d.getMonth() !== cursor.getMonth()) {
      continue;
    }
    if (d >= from && d <= to) {
      dates.push(localDateISO(d));
    }
  }
  return dates;
}

/**
 * The real dates one slot occurs on inside `[from, to]`.
 *
 * Returns `[]` — never a guess — for any cadence this build cannot expand
 * honestly (`UNKNOWN`, a monthly slot with neither a day-of-month nor a
 * week/weekday pair, a yearly slot with no month/day).
 */
export function slotOccurrenceDates(
  slot: IHappeningSlot,
  from: Date,
  to: Date,
): string[] {
  const slotStart = parseLocalDate(slot.start?.date);
  const slotEnd = parseLocalDate(slot.end?.date);
  const rangeStart = slotStart && slotStart > from ? slotStart : from;
  const rangeEnd = slotEnd && slotEnd < to ? slotEnd : to;
  if (rangeStart > rangeEnd) {
    return [];
  }
  // A weekly/fortnightly slot with no weekdays recorded still happens — it
  // happens on the weekday its start date falls on. Dropping it silently would
  // remove a real, paid commitment from the budget.
  const weekdays: readonly WeekdayCode2[] = slot.weekdays?.length
    ? slot.weekdays
    : slotStart
      ? [getWd2(slotStart)]
      : [];
  switch (slot.repeats) {
    case 'once':
      return slotStart && slotStart >= rangeStart && slotStart <= rangeEnd
        ? [localDateISO(slotStart)]
        : [];
    case 'weekly':
      return weekdayDates(weekdays, rangeStart, rangeEnd, 1, rangeStart);
    case 'fortnightly':
      // Without a persisted anchor the alternate-week phase is unknowable.
      return slotStart
        ? weekdayDates(weekdays, rangeStart, rangeEnd, 2, slotStart)
        : [];
    case 'monthly':
      if (slot.day) {
        return dayOfMonthDates(slot.day, rangeStart, rangeEnd);
      }
      if (slot.weeks?.length && weekdays.length) {
        return nthWeekdayOfMonthDates(
          weekdays,
          slot.weeks,
          rangeStart,
          rangeEnd,
        );
      }
      // Go-created slots persist the anchor in start.date and have no separate
      // day field. Keep that calendar day and skip short months; rolling the
      // 31st into the next month would create a second occurrence there.
      return slotStart
        ? dayOfMonthDates(slotStart.getDate(), rangeStart, rangeEnd)
        : [];
    case 'yearly': {
      const monthIndex = slot.month
        ? MONTH_INDEX[slot.month]
        : slotStart?.getMonth();
      const day = slot.day ?? slotStart?.getDate();
      if (monthIndex === undefined || !day) {
        return [];
      }
      const dates: string[] = [];
      for (
        let year = rangeStart.getFullYear();
        year <= rangeEnd.getFullYear();
        year++
      ) {
        const occurrenceDate: Date = new Date(year, monthIndex, day);
        if (
          occurrenceDate.getMonth() === monthIndex &&
          occurrenceDate >= rangeStart &&
          occurrenceDate <= rangeEnd
        ) {
          dates.push(localDateISO(occurrenceDate));
        }
      }
      return dates;
    }
    default:
      return [];
  }
}

/**
 * The span a happening's commitment is actually live for inside the window:
 * the union of its slots' start/end dates, intersected with the window.
 *
 * This is what lets a term-priced commitment be spread correctly. A yearly
 * membership whose slot never ends is live for the whole window, so a
 * `per year` price spreads across all twelve months; a class whose slot ended
 * in March stops costing money in April instead of being billed to December.
 * A slot with no start/end contributes the window's own edge — an open-ended
 * commitment is live until something says otherwise.
 *
 * Returns `undefined` when there are no slots at all.
 */
export function slotsActiveRange(
  slots: Readonly<Record<string, IHappeningSlot>> | undefined,
  range: DateRange,
): { fromISO: string; toISO: string } | undefined {
  const all = Object.values(slots ?? {});
  if (!all.length) {
    return undefined;
  }
  let from: Date | undefined;
  let to: Date | undefined;
  for (const slot of all) {
    const start = parseLocalDate(slot.start?.date);
    const end = parseLocalDate(slot.end?.date);
    // Clip each slot to the window, then take the union across slots.
    const slotFrom = start && start > range.from ? start : range.from;
    const slotTo = end && end < range.to ? end : range.to;
    if (slotFrom > slotTo) {
      continue; // this slot is not live inside the window at all
    }
    from = !from || slotFrom < from ? slotFrom : from;
    to = !to || slotTo > to ? slotTo : to;
  }
  return from && to
    ? { fromISO: localDateISO(from), toISO: localDateISO(to) }
    : undefined;
}

/**
 * Every occurrence of a happening's slots in the window, ascending.
 *
 * Dates are NOT de-duplicated across slots: two slots landing on the same day
 * are two sessions, and a per-session price is owed twice.
 */
export function happeningOccurrenceDates(
  slots: Readonly<Record<string, IHappeningSlot>> | undefined,
  from: Date,
  to: Date,
): string[] {
  return Object.values(slots ?? {})
    .flatMap((slot) => slotOccurrenceDates(slot, from, to))
    .sort();
}

export interface IHappeningOccurrence {
  /** Stable across a date/time adjustment. */
  readonly id: string;
  readonly happeningID: string;
  readonly slotID: string;
  readonly scheduledDateISO: string;
  readonly effectiveDateISO: string;
  readonly canceled: boolean;
  readonly adjusted: boolean;
  readonly effectiveSlot: IHappeningSlot;
  /** Payers for this occurrence when a slot-level adjustment overrides them. */
  readonly memberIDs?: readonly string[];
}

/** Expands each slot separately so same-day sessions keep distinct identities. */
export function happeningOccurrences(
  happeningID: string,
  slots: Readonly<Record<string, IHappeningSlot>> | undefined,
  from: Date,
  to: Date,
): IHappeningOccurrence[] {
  return Object.entries(slots ?? {})
    .flatMap(([slotID, slot]) =>
      slotOccurrenceDates(slot, from, to).map((scheduledDateISO) => ({
        id: `${happeningID}:${slotID}:${scheduledDateISO}`,
        happeningID,
        slotID,
        scheduledDateISO,
        effectiveDateISO: scheduledDateISO,
        canceled: false,
        adjusted: false,
        effectiveSlot: slot,
      })),
    )
    .sort(
      (a, b) =>
        a.effectiveDateISO.localeCompare(b.effectiveDateISO) ||
        a.id.localeCompare(b.id),
    );
}

/** Applies a day record keyed by the occurrence's original scheduled date. */
export function applyOccurrenceAdjustments(
  occurrences: readonly IHappeningOccurrence[],
  adjustmentsByDate: ReadonlyMap<
    string,
    Readonly<Record<string, IHappeningAdjustment>>
  >,
): IHappeningOccurrence[] {
  return occurrences
    .map((occurrence) => {
      const adjustment = adjustmentsByDate.get(occurrence.scheduledDateISO)?.[
        occurrence.happeningID
      ]?.slots?.[occurrence.slotID];
      if (!adjustment) {
        return occurrence;
      }
      const effectiveSlot = adjustment.adjustment ?? occurrence.effectiveSlot;
      const effectiveDateISO =
        parseLocalDate(effectiveSlot.start?.date) !== undefined
          ? (effectiveSlot.start?.date?.slice(0, 10) ??
            occurrence.scheduledDateISO)
          : occurrence.scheduledDateISO;
      return {
        ...occurrence,
        effectiveSlot,
        effectiveDateISO,
        canceled: !!adjustment.canceled,
        adjusted: !!adjustment.adjustment,
      };
    })
    .sort(
      (a, b) =>
        a.effectiveDateISO.localeCompare(b.effectiveDateISO) ||
        a.id.localeCompare(b.id),
    );
}
