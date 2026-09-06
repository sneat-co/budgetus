import {
  BudgetLineExclusionReason,
  DEFAULT_BUDGET_WINDOW_MONTHS,
  happeningBudgetLineID,
  IBudgetCurrencyRollup,
  IBudgetLineItem,
  IBudgetMonthGroup,
  IBudgetOverridePatch,
  IBudgetRollup,
  IBudgetWindow,
  IMemberBudgetTotals,
  IMoney,
  monthISOOf,
  splitMinorUnitsAcrossMembers,
} from '@sneat/extension-budgetus-contract';
import { overrideKeyForLineID } from './budget-override-keys';
import {
  AssetRenewalKind,
  IAssetRenewalSourceItem,
  IHappeningPriceSourceItem,
  IHappeningSourceItem,
  IPriceTerm,
  IUnrecognizedRoleLink,
} from './budgetus-source-types';
import { normalizeMemberIDs } from './happening-payers';

// The read-model projection: turns source items (asset renewals + priced
// happenings) into budget lines, then rolls them up per currency, per month and
// per member. Nothing here is persisted; it is recomputed on every read.
//
// ── Units ──────────────────────────────────────────────────────────────────
// Every amount is an INTEGER number of MINOR UNITS (cents). There is no second
// convention anywhere in this file. Division happens only at the edges, and
// rounding is HALF-UP.
//
// ── Cost model ─────────────────────────────────────────────────────────────
// For each expense-flagged price of a happening:
//
//   term.unit  | monthly cost                        | cadence
//   -----------|-------------------------------------|--------------------
//   single     | amount x occurrences in that month  | DRIVES the cost
//   week       | amount x 52/12 / term.length        | ignored
//   month      | amount / term.length                | ignored
//   quarter    | amount / (3 x term.length)          | ignored
//   year       | amount / (12 x term.length)         | ignored
//   day/hour/  | EXCLUDED — shown, never summed      | ignored
//   minute/sec |                                     |
//
// Term multiplication is NEVER combined with occurrence expansion. A price
// quoted per month on a weekly slot costs the monthly amount once a month — not
// the monthly amount times 4.33. `single` is the one term whose cost genuinely
// scales with how often the thing happens, which is why it is also the only one
// that reads occurrence dates (and so charges more in a 5-Tuesday month than a
// 4-Tuesday one).

/**
 * Last-resort English labels, used only when a data source supplies no `title`.
 *
 * budgetus is locale-neutral; a host that shows renewals to real users should
 * supply its own titles rather than rely on these. 'nct' in particular names an
 * Irish vehicle test.
 */
const FALLBACK_RENEWAL_KIND_LABEL: Record<AssetRenewalKind, string> = {
  insurance: 'insurance renewal',
  service: 'service',
  tax: 'tax',
  nct: 'NCT',
  warranty: 'warranty renewal',
  other: 'renewal',
};

/**
 * Last-resort currency for a line that carries no amount, used only when the
 * data source supplies none. Such lines are excluded from every total, so this
 * affects nothing but the "set a target" affordance.
 */
const FALLBACK_NO_AMOUNT_CURRENCY = 'EUR';

const ZERO = BigInt(0);
const ONE = BigInt(1);
const TWO = BigInt(2);
const MAX_SAFE = BigInt(Number.MAX_SAFE_INTEGER);

/** Reject invalid source values before arithmetic can discard a cent. */
function minorInteger(value: number): bigint {
  if (!Number.isSafeInteger(value) || value < 0) {
    throw new RangeError('Budget amounts must be nonnegative safe integers');
  }
  return BigInt(value);
}

function safeAmount(value: bigint): number {
  if (value < ZERO || value > MAX_SAFE) {
    throw new RangeError('Budget total exceeds the supported money range');
  }
  return Number(value);
}

function sumAmounts(values: readonly number[]): number {
  return safeAmount(
    values.reduce((sum, value) => sum + minorInteger(value), ZERO),
  );
}

/** Half-up rounding of a nonnegative rational, without floating point. */
function roundedRatio(numerator: bigint, denominator: bigint): bigint {
  return (numerator * TWO + denominator) / (denominator * TWO);
}

// ── Window helpers ──────────────────────────────────────────────────────────

/** `YYYY-MM` of a date. */
function monthOf(date: Date): string {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}`;
}

/** The default rollup window: 12 months starting this month. */
export function defaultBudgetWindow(now: Date = new Date()): IBudgetWindow {
  return {
    fromMonthISO: monthOf(now),
    months: DEFAULT_BUDGET_WINDOW_MONTHS,
  };
}

/** Every `YYYY-MM` the window covers, ascending. */
export function windowMonthsISO(window: IBudgetWindow): string[] {
  if (
    !/^[0-9]{4}-(0[1-9]|1[0-2])$/.test(window.fromMonthISO) ||
    !Number.isSafeInteger(window.months) ||
    window.months < 1 ||
    window.months > 120
  ) {
    throw new RangeError(
      'Budget window must contain 1 to 120 valid calendar months',
    );
  }
  const [year, month] = window.fromMonthISO.split('-').map(Number);
  if (year < 1900 || year * 12 + month - 1 + window.months > 10000 * 12) {
    throw new RangeError('Budget window is outside supported calendar years');
  }
  const months: string[] = [];
  for (let i = 0; i < Math.max(1, window.months); i++) {
    const d = new Date(year, month - 1 + i, 1);
    months.push(monthOf(d));
  }
  return months;
}

// ── Diagnostics ─────────────────────────────────────────────────────────────

/**
 * A budget line, plus what the projection needs to say about how it was built.
 *
 * The extra field is deliberately NOT on the contract's `IBudgetLineItem`: it
 * reports on budgetus' own payer rule, which is a property of this projection
 * rather than of the read model every consumer shares. Promote it to the
 * contract when a second producer needs to emit one, not before.
 */
export interface IProjectedBudgetLineItem extends IBudgetLineItem {
  /** Internal evidence about how this line was normalized. */
  readonly projectionBasis?: 'per-occurrence' | 'standing-month';
  /**
   * Contacts left out of this line's cost split because their role on the
   * happening could not be interpreted — see `happening-payers.ts`.
   *
   * Absent when every role was understood, which is every happening in the
   * data today. Its presence means the split shown is incomplete on purpose.
   */
  readonly unrecognizedRoleLinks?: readonly IUnrecognizedRoleLink[];
}

// ── Cost model ──────────────────────────────────────────────────────────────

/** True when a price is flagged as an expense. */
export function isExpensePrice(price: IHappeningPriceSourceItem): boolean {
  if (
    !Number.isSafeInteger(price.expenseQuantity) ||
    price.expenseQuantity < 0
  ) {
    throw new RangeError(
      `Invalid budget expense quantity for price ${price.priceID}`,
    );
  }
  return price.expenseQuantity >= 1;
}

/**
 * How many of the price's term fit in one month, or `null` when the term cannot
 * be converted honestly.
 *
 * `single` is excluded here on purpose: its cost comes from counting real
 * occurrences, not from a per-month factor.
 */
function termsPerMonth(term: IPriceTerm): readonly [bigint, bigint] | null {
  if (!Number.isSafeInteger(term.length) || term.length < 1) {
    throw new RangeError(
      'Budget price term length must be a positive safe integer',
    );
  }
  const length = BigInt(term.length);
  switch (term.unit) {
    case 'week':
      return [BigInt(52), BigInt(12) * length];
    case 'month':
      return [ONE, length];
    case 'quarter':
      return [ONE, BigInt(3) * length];
    case 'year':
      return [ONE, BigInt(12) * length];
    default:
      return null;
  }
}

/** A human-readable rendering of a term, for lines we cannot sum. */
function termLabelOf(term: IPriceTerm): string {
  if (term.unit === 'single') {
    return 'per session';
  }
  return term.length === 1
    ? `per ${term.unit}`
    : `per ${term.length} ${term.unit}s`;
}

/**
 * Round the window total once, then apportion whole minor units evenly.
 * Earlier months win remainder ties. No month can become negative and no pair
 * differs by more than one minor unit, even for a half-cent monthly estimate.
 */
function allocateEvenly(
  numerator: bigint,
  denominator: bigint,
  monthCount: number,
): number[] {
  if (!monthCount) return [];
  const count = BigInt(monthCount);
  const total = roundedRatio(numerator * count, denominator);
  safeAmount(total);
  const base = total / count;
  const remainder = total % count;
  return Array.from({ length: monthCount }, (_, index) =>
    safeAmount(base + (BigInt(index) < remainder ? ONE : ZERO)),
  );
}

interface IMonthOccurrences {
  /** How many times the happening occurs in this month. */
  readonly count: number;
  /** The first occurrence date in this month, used as the line's date. */
  readonly firstDateISO: string;
  readonly canceledCount: number;
  readonly adjustedCount: number;
  readonly memberIDsByOccurrence: readonly (readonly string[] | undefined)[];
}

/** Distinct window months a happening actually occurs in, ascending. */
function occurrenceMonthsIn(
  happening: IHappeningSourceItem,
  windowMonths: ReadonlySet<string>,
): Map<string, IMonthOccurrences> {
  const months = new Map<string, IMonthOccurrences>();
  const occurrences = happening.occurrences?.length
    ? happening.occurrences.map((occurrence) => ({
        dateISO: occurrence.canceled
          ? occurrence.scheduledDateISO
          : occurrence.effectiveDateISO,
        canceled: occurrence.canceled,
        adjusted: occurrence.adjusted,
        memberIDs: occurrence.memberIDs,
      }))
    : happening.occurrenceDatesISO.map((dateISO) => ({
        dateISO,
        canceled: false,
        adjusted: false,
        memberIDs: undefined,
      }));
  for (const occurrence of occurrences) {
    const { dateISO } = occurrence;
    const monthISO = monthISOOf(dateISO);
    if (!windowMonths.has(monthISO)) {
      continue;
    }
    const seen = months.get(monthISO);
    months.set(
      monthISO,
      seen
        ? {
            count: seen.count + 1,
            firstDateISO: seen.firstDateISO,
            canceledCount: seen.canceledCount + Number(occurrence.canceled),
            adjustedCount: seen.adjustedCount + Number(occurrence.adjusted),
            memberIDsByOccurrence: [
              ...seen.memberIDsByOccurrence,
              occurrence.memberIDs,
            ],
          }
        : {
            count: 1,
            firstDateISO: dateISO,
            canceledCount: Number(occurrence.canceled),
            adjustedCount: Number(occurrence.adjusted),
            memberIDsByOccurrence: [occurrence.memberIDs],
          },
    );
  }
  return new Map(
    Array.from(months.entries()).sort(([a], [b]) => a.localeCompare(b)),
  );
}

/**
 * Projects one expense-flagged price of a happening into one line per month it
 * costs money in.
 */
export function projectHappeningPriceLines(
  happening: IHappeningSourceItem,
  price: IHappeningPriceSourceItem,
  window: IBudgetWindow,
): IProjectedBudgetLineItem[] {
  const months = occurrenceMonthsIn(
    happening,
    new Set(windowMonthsISO(window)),
  );
  if (
    months.size === 0 &&
    (price.term.unit === 'single' || happening.repeats === 'once')
  ) {
    return [];
  }

  const amountMinor = minorInteger(price.amountMinor);
  if (
    !Number.isSafeInteger(price.expenseQuantity) ||
    price.expenseQuantity < 1
  ) {
    throw new RangeError(
      'Budget expense quantity must be a positive safe integer',
    );
  }
  const quantity = BigInt(price.expenseQuantity);
  const isRegular = happening.repeats !== 'once';
  const memberIDs = normalizeMemberIDs(happening.memberIDs);
  const isGiftLine = !!happening.isGift && happening.repeats === 'yearly';
  const amount: IMoney = {
    currency: price.currency,
    value: price.amountMinor,
  };

  const base = {
    title: happening.title,
    amount,
    source: isGiftLine ? ('gift' as const) : ('happening' as const),
    sourceRef: happening.happeningID,
    happeningID: happening.happeningID,
    priceID: price.priceID,
    isRegular,
    ...(memberIDs.length ? { memberIDs } : {}),
    ...(happening.relatedAssets?.length
      ? { relatedAssets: happening.relatedAssets }
      : {}),
    // Carried onto every line the happening produces, so a member looking at
    // one month sees the same caveat as one looking at the year.
    ...(happening.unrecognizedRoleLinks?.length
      ? { unrecognizedRoleLinks: happening.unrecognizedRoleLinks }
      : {}),
  };

  const lineBase = (monthISO: string, dateISO: string) => ({
    ...base,
    id: happeningBudgetLineID(happening.happeningID, price.priceID, monthISO),
    dateISO,
    occurrenceMonthISO: monthISO,
    termLabel: termLabelOf(price.term),
  });

  // `single`: the cost IS the number of times it happened this month, so this is
  // the one term that bills only in months the happening actually occurs in.
  if (price.term.unit === 'single') {
    return Array.from(months.entries()).map(([monthISO, occurrences]) => {
      const allocations = new Map<string, number>();
      const occurrenceAmount = safeAmount(amountMinor * quantity);
      for (const occurrenceMemberIDs of occurrences.memberIDsByOccurrence) {
        for (const [memberID, share] of splitMinorUnitsAcrossMembers(
          occurrenceAmount,
          occurrenceMemberIDs ?? memberIDs,
        )) {
          allocations.set(
            memberID,
            sumAmounts([allocations.get(memberID) ?? 0, share]),
          );
        }
      }
      const monthlyValue = safeAmount(
        amountMinor * quantity * BigInt(occurrences.count),
      );
      if (sumAmounts(Array.from(allocations.values())) !== monthlyValue) {
        throw new RangeError('Occurrence allocations do not equal line total');
      }
      return {
        ...lineBase(monthISO, occurrences.firstDateISO),
        projectionBasis: 'per-occurrence' as const,
        memberAllocations: Array.from(allocations, ([memberID, value]) => ({
          memberID,
          amount: { currency: price.currency, value },
        })),
        occurrenceProvenance: {
          scheduledCount: occurrences.count,
          canceledCount: occurrences.canceledCount,
          adjustedCount: occurrences.adjustedCount,
          priceQuantity: price.expenseQuantity,
          estimateBasis: 'pre-adjustment-schedule' as const,
        },
        monthlyAmount: {
          currency: price.currency,
          value: monthlyValue,
        },
      };
    });
  }

  // Every other term is a standing commitment: you pay per unit of TIME, not per
  // occurrence. It therefore bills in every month it is in force — NOT only in
  // the months the activity happens to fall in.
  //
  // Billing a term price only in months-with-occurrences understates the budget
  // by exactly the sparseness of the cadence: an annual membership billed on one
  // date would show 1/12 of its cost, a quarterly one 4/12, and a monthly one
  // billed on the 31st would skip the five months that have no 31st.
  const billedMonths = commitmentMonthsIn(happening, window, months);

  // No honest monthly figure exists — a per-day/hour/minute/second price (or a
  // term unit a newer backend introduced that this build does not know). Show
  // the real amount with its real term rather than guessing one, or dropping the
  // line and understating the budget.
  const perMonth = termsPerMonth(price.term);
  if (perMonth === null) {
    return billedMonths.map(({ monthISO, dateISO }) => ({
      ...lineBase(monthISO, dateISO),
      excludedFromTotals: 'unsupported-term' as BudgetLineExclusionReason,
    }));
  }

  const allocated = allocateEvenly(
    amountMinor * quantity * perMonth[0],
    perMonth[1],
    billedMonths.length,
  );

  return billedMonths.map(({ monthISO, dateISO }, i) => ({
    ...lineBase(monthISO, dateISO),
    ...(price.term.unit === 'month' && price.term.length === 1
      ? { projectionBasis: 'standing-month' as const }
      : {}),
    monthlyAmount: { currency: price.currency, value: allocated[i] },
  }));
}

interface IBilledMonth {
  readonly monthISO: string;
  readonly dateISO: string;
}

/**
 * The months a standing (non-`single`) commitment is in force within the window.
 *
 * A one-off happening bills only in the month it happens.
 *
 * Otherwise the months are the window clipped to the commitment's ACTIVE RANGE
 * (`activeFromISO`..`activeToISO`), so a membership that starts in March or ends
 * in September is billed for exactly those months.
 *
 * When the host supplies no range, the commitment is treated as in force for the
 * whole window. That is what amortises an annual membership into twelve equal
 * months instead of parking its cost on its single renewal date — and it is why
 * the fallback cannot instead be "first to last occurrence month": a yearly
 * commitment has exactly ONE occurrence in a twelve-month window, so that rule
 * would bill 1/12 of its real cost. The trade-off is that without a range a
 * commitment that has quietly ended keeps being billed; hosts that know the end
 * date should always send it.
 */
function commitmentMonthsIn(
  happening: IHappeningSourceItem,
  window: IBudgetWindow,
  occurrenceMonths: ReadonlyMap<string, IMonthOccurrences>,
): IBilledMonth[] {
  if (happening.repeats === 'once') {
    return Array.from(occurrenceMonths.entries()).map(
      ([monthISO, occurrences]) => ({
        monthISO,
        dateISO: occurrences.firstDateISO,
      }),
    );
  }
  const activeFrom = happening.activeFromISO
    ? monthISOOf(happening.activeFromISO)
    : undefined;
  const activeTo = happening.activeToISO
    ? monthISOOf(happening.activeToISO)
    : undefined;
  return windowMonthsISO(window)
    .filter(
      (monthISO) =>
        (!activeFrom || monthISO >= activeFrom) &&
        (!activeTo || monthISO <= activeTo),
    )
    .map((monthISO) => ({
      monthISO,
      // Months the activity does not fall in are still billed; date them to the
      // start of the month so the line still sorts sensibly.
      dateISO: occurrenceMonths.get(monthISO)?.firstDateISO ?? `${monthISO}-01`,
    }));
}

/** Every budget line a happening produces across its expense-flagged prices. */
export function projectHappeningLines(
  happening: IHappeningSourceItem,
  window: IBudgetWindow,
): IProjectedBudgetLineItem[] {
  const prices = (happening.prices ?? []).filter(isExpensePrice);
  return prices.flatMap((price) =>
    projectHappeningPriceLines(happening, price, window),
  );
}

export function projectAssetRenewalLineItem(
  renewal: IAssetRenewalSourceItem,
): IBudgetLineItem {
  const memberIDs = normalizeMemberIDs(renewal.memberIDs);
  // The id includes kind + due date (not just assetID) so two renewals of the
  // same asset (car insurance + car service) never share an id: a shared id made
  // saving an override on one silently rewrite the other.
  const item: IBudgetLineItem = {
    id: `asset-renewal:${renewal.assetID}:${renewal.kind}:${renewal.dueOn}`,
    title:
      renewal.title ??
      `${renewal.assetName} — ${FALLBACK_RENEWAL_KIND_LABEL[renewal.kind]}`,
    dateISO: renewal.dueOn,
    amount: renewal.amount ?? {
      currency: renewal.currency ?? FALLBACK_NO_AMOUNT_CURRENCY,
      value: 0,
    },
    source: 'asset-renewal',
    sourceRef: renewal.assetID,
    occurrenceMonthISO: monthISOOf(renewal.dueOn),
    ...(memberIDs.length ? { memberIDs } : {}),
  };
  if (renewal.amount) {
    return { ...item, monthlyAmount: renewal.amount };
  }
  // No amount recorded: show it, let the user set a target, never sum a zero.
  return { ...item, excludedFromTotals: 'no-amount' };
}

/** Projects raw sources into line items, sorted by date. */
export function projectBudgetLineItems(
  renewals: readonly IAssetRenewalSourceItem[],
  happenings: readonly IHappeningSourceItem[],
  window: IBudgetWindow,
): IProjectedBudgetLineItem[] {
  const windowMonths = new Set(windowMonthsISO(window));
  const items = [
    ...renewals
      .filter((r) => windowMonths.has(monthISOOf(r.dueOn)))
      .map(projectAssetRenewalLineItem),
    ...happenings.flatMap((h) => projectHappeningLines(h, window)),
  ];
  return items.sort(
    (a, b) => a.dateISO.localeCompare(b.dateISO) || a.id.localeCompare(b.id),
  );
}

// ── Overrides ───────────────────────────────────────────────────────────────

/**
 * Applies saved overrides onto the matching lines.
 *
 * Two keys can match one line, and they are tried in this order:
 *
 * 1. **The line's own id.** Asset renewals are keyed this way — an id already
 *    naming one event that happens once. So are overrides saved before the move
 *    to series keys, which were written under the full per-month happening id.
 * 2. **The line's series key** (`overrideKeyForLineID`), which for a happening
 *    drops the month. This is what makes ONE target cover every month a weekly
 *    class bills in, instead of a member re-setting the same number twelve
 *    times and watching it lapse in the thirteenth.
 *
 * Exact wins because it is the more specific statement: a member who once set a
 * target for January alone still gets that number in January, while the series
 * target covers every other month. The two never silently blend.
 *
 * There is deliberately NO fallback to the pre-2026-07 `asset-renewal:{assetID}`
 * id shape. Overrides saved under those ids live in the v1 localStorage key,
 * which the versioned store no longer reads at all, so a fallback here could
 * only ever match an id that is not in the map it is handed — dead code that
 * reads like a working compatibility path.
 */
export function applyOverrides<T extends IBudgetLineItem>(
  items: readonly T[],
  overridesByKey: Readonly<Record<string, IBudgetOverridePatch>>,
): T[] {
  return items.map((item) => {
    const override =
      overridesByKey[item.id] ?? overridesByKey[overrideKeyForLineID(item.id)];
    if (!override) {
      return item;
    }
    const patched: T = {
      ...item,
      ...(override.targetAmount !== undefined
        ? { targetAmount: override.targetAmount }
        : {}),
      ...(override.isSurprise !== undefined
        ? { isSurprise: override.isSurprise }
        : {}),
    };
    if (override.targetAmount === undefined) {
      return patched;
    }
    // A target is the number the user wants to plan against, so it becomes the
    // amount that gets summed. Setting one on an amountless renewal is exactly
    // the "set a target" flow: it makes the line countable.
    const { excludedFromTotals, ...rest } = patched;
    return excludedFromTotals === 'unsupported-term'
      ? { ...patched, monthlyAmount: override.targetAmount }
      : // `rest` is `T` minus one OPTIONAL property, which is still a T at
        // runtime; TypeScript cannot see that through a generic spread.
        ({ ...rest, monthlyAmount: override.targetAmount } as T);
  });
}

// ── Rollup ──────────────────────────────────────────────────────────────────

/** The commitment a line belongs to — several months share one. */
function commitmentKeyOf(item: IBudgetLineItem): string {
  return item.happeningID && item.priceID
    ? `${item.happeningID}:${item.priceID}`
    : item.id;
}

function summableValueOf(item: IBudgetLineItem): number {
  return item.monthlyAmount?.value ?? 0;
}

/**
 * Rolls line items up per currency, per month and per member.
 *
 * Amounts are never summed across currencies, and lines flagged
 * `excludedFromTotals` are kept out entirely — they come back on
 * `IBudgetRollup.excludedItems` so the UI can still show them.
 */
export function computeBudgetRollup(
  items: readonly IBudgetLineItem[],
  window: IBudgetWindow,
): IBudgetRollup {
  const excludedItems = items.filter((i) => !!i.excludedFromTotals);
  const summable = items.filter((i) => !i.excludedFromTotals);

  const byCurrencyMap = new Map<string, IBudgetLineItem[]>();
  for (const item of summable) {
    const currency = item.monthlyAmount?.currency ?? item.amount.currency;
    const group = byCurrencyMap.get(currency);
    if (group) {
      group.push(item);
    } else {
      byCurrencyMap.set(currency, [item]);
    }
  }

  const byCurrency = Array.from(byCurrencyMap.entries())
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([currency, currencyItems]) =>
      rollupOneCurrency(currency, currencyItems),
    );

  return { byCurrency, window, excludedItems };
}

function rollupOneCurrency(
  currency: string,
  items: readonly IBudgetLineItem[],
): IBudgetCurrencyRollup {
  const byMonthMap = new Map<string, IBudgetLineItem[]>();
  for (const item of items) {
    const monthISO = item.occurrenceMonthISO ?? monthISOOf(item.dateISO);
    const group = byMonthMap.get(monthISO);
    if (group) {
      group.push(item);
    } else {
      byMonthMap.set(monthISO, [item]);
    }
  }

  const byMonth: IBudgetMonthGroup[] = Array.from(byMonthMap.entries())
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([monthISO, monthItems]) => ({
      monthISO,
      total: {
        currency,
        value: sumAmounts(monthItems.map(summableValueOf)),
      },
      items: monthItems,
    }));

  const windowTotal: IMoney = {
    currency,
    value: sumAmounts(byMonth.map((g) => g.total.value)),
  };

  let mostExpensiveMonthISO = '';
  let highest = -Infinity;
  for (const group of byMonth) {
    if (group.total.value > highest) {
      highest = group.total.value;
      mostExpensiveMonthISO = group.monthISO;
    }
  }

  // The "X/month" headline figure: each regular commitment contributes its
  // AVERAGE monthly cost across the months it runs, so a per-session price on a
  // weekly slot reports a representative month rather than whichever month the
  // window happens to start in.
  const regularByCommitment = new Map<string, number[]>();
  for (const item of items) {
    if (!item.isRegular) {
      continue;
    }
    const key = commitmentKeyOf(item);
    const values = regularByCommitment.get(key);
    if (values) {
      values.push(summableValueOf(item));
    } else {
      regularByCommitment.set(key, [summableValueOf(item)]);
    }
  }
  const nominalByCommitment = new Map<string, number>();
  for (const [key, values] of regularByCommitment) {
    const sum = minorInteger(sumAmounts(values));
    nominalByCommitment.set(
      key,
      safeAmount(roundedRatio(sum, BigInt(values.length))),
    );
  }
  const regularMonthlyTotal: IMoney = {
    currency,
    value: sumAmounts(Array.from(nominalByCommitment.values())),
  };

  return {
    currency,
    byMonth,
    windowTotal,
    regularMonthlyTotal,
    mostExpensiveMonthISO,
    byMember: rollupByMember(currency, items, nominalByCommitment),
  };
}

function rollupByMember(
  currency: string,
  items: readonly IBudgetLineItem[],
  nominalByCommitment: ReadonlyMap<string, number>,
): IMemberBudgetTotals[] {
  const windowByMember = new Map<string, number>();
  for (const item of items) {
    const shares = sharesForItem(item);
    for (const [memberID, share] of shares) {
      windowByMember.set(
        memberID,
        sumAmounts([windowByMember.get(memberID) ?? 0, share]),
      );
    }
  }

  const regularByMember = new Map<string, number>();
  const linesByCommitment = new Map<string, IBudgetLineItem[]>();
  for (const item of items) {
    if (!item.isRegular) {
      continue;
    }
    const key = commitmentKeyOf(item);
    linesByCommitment.set(key, [...(linesByCommitment.get(key) ?? []), item]);
  }
  for (const [key, commitmentLines] of linesByCommitment) {
    const totals = new Map<string, number>();
    for (const line of commitmentLines) {
      for (const [memberID, share] of sharesForItem(line)) {
        totals.set(memberID, sumAmounts([totals.get(memberID) ?? 0, share]));
      }
    }
    const nominal = nominalByCommitment.get(key) ?? 0;
    const total = sumAmounts(Array.from(totals.values()));
    const memberIDs = Array.from(totals.keys()).sort();
    const nominalShares =
      total > 0
        ? allocateByWeights(nominal, memberIDs, totals, total)
        : splitMinorUnitsAcrossMembers(nominal, memberIDs);
    for (const [memberID, share] of nominalShares) {
      regularByMember.set(
        memberID,
        sumAmounts([regularByMember.get(memberID) ?? 0, share]),
      );
    }
  }

  const memberIDs = new Set([
    ...windowByMember.keys(),
    ...regularByMember.keys(),
  ]);

  return Array.from(memberIDs)
    .map((memberID) => ({
      memberID,
      regularMonthlyTotal: {
        currency,
        value: regularByMember.get(memberID) ?? 0,
      },
      windowTotal: { currency, value: windowByMember.get(memberID) ?? 0 },
    }))
    .sort(
      (a, b) =>
        b.windowTotal.value - a.windowTotal.value ||
        a.memberID.localeCompare(b.memberID),
    );
}

function sharesForItem(item: IBudgetLineItem): ReadonlyMap<string, number> {
  if (item.excludedFromTotals) {
    return new Map();
  }
  if (item.memberAllocations?.length) {
    const currency = item.monthlyAmount?.currency ?? item.amount.currency;
    const weights = new Map<string, number>();
    for (const allocation of item.memberAllocations) {
      const [memberID] = normalizeMemberIDs([allocation.memberID]);
      if (!memberID || weights.has(memberID)) {
        throw new RangeError('Budget member allocations contain duplicate IDs');
      }
      if (allocation.amount.currency !== currency) {
        throw new RangeError(
          'Budget member allocation currency does not match line',
        );
      }
      minorInteger(allocation.amount.value);
      weights.set(memberID, allocation.amount.value);
    }
    const totalWeight = sumAmounts(Array.from(weights.values()));
    const effectiveAmount = summableValueOf(item);
    if (!item.targetAmount && totalWeight !== effectiveAmount) {
      throw new RangeError('Budget member allocations do not equal line total');
    }
    if (totalWeight === 0) {
      return splitMinorUnitsAcrossMembers(effectiveAmount, [...weights.keys()]);
    }
    return allocateByWeights(
      effectiveAmount,
      [...weights.keys()].sort(),
      weights,
      totalWeight,
    );
  }
  return splitMinorUnitsAcrossMembers(
    summableValueOf(item),
    item.memberIDs ?? [],
  );
}

function allocateByWeights(
  amount: number,
  memberIDs: readonly string[],
  weights: ReadonlyMap<string, number>,
  totalWeight: number,
): ReadonlyMap<string, number> {
  const result = new Map<string, number>();
  const amountMinor = minorInteger(amount);
  const total = minorInteger(totalWeight);
  if (total === ZERO) {
    throw new RangeError('Budget allocation weight must be positive');
  }
  let assigned = ZERO;
  memberIDs.forEach((memberID, index) => {
    const weight = minorInteger(weights.get(memberID) ?? 0);
    const share =
      index === memberIDs.length - 1
        ? amountMinor - assigned
        : (amountMinor * weight) / total;
    result.set(memberID, safeAmount(share));
    assigned += share;
  });
  return result;
}
