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
  SHARED_BUDGET_MEMBER_ID,
} from '@sneat/extension-budgetus-contract';
import {
  AssetRenewalKind,
  IAssetRenewalSourceItem,
  IHappeningPriceSourceItem,
  IHappeningSourceItem,
  IPriceTerm,
} from './budgetus-source-types';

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

const RENEWAL_KIND_LABEL: Record<AssetRenewalKind, string> = {
  insurance: 'insurance renewal',
  service: 'service',
  tax: 'tax',
  nct: 'NCT',
  warranty: 'warranty renewal',
  other: 'renewal',
};

/**
 * Currency used to render a line that carries no amount at all. Such lines are
 * excluded from every total, so this only affects the "set a target" affordance.
 */
const NO_AMOUNT_CURRENCY = 'EUR';

/** Half-up rounding to whole minor units. */
function halfUp(value: number): number {
  return Math.floor(value + 0.5);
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
  const [year, month] = window.fromMonthISO.split('-').map(Number);
  const months: string[] = [];
  for (let i = 0; i < Math.max(1, window.months); i++) {
    const d = new Date(year, month - 1 + i, 1);
    months.push(monthOf(d));
  }
  return months;
}

// ── Member helpers ──────────────────────────────────────────────────────────

/**
 * Strips the `@spaceID` suffix from a contact id.
 *
 * Related items belonging to another space are keyed `contactID@spaceID`. Left
 * as-is, the same person shows up as two members with half the cost each.
 */
export function normalizeMemberID(memberID: string): string {
  const at = memberID.indexOf('@');
  return at > 0 ? memberID.slice(0, at) : memberID;
}

/** Distinct, normalized, non-empty member ids, in a stable order. */
function normalizeMemberIDs(memberIDs?: readonly string[]): string[] {
  if (!memberIDs?.length) {
    return [];
  }
  const seen = new Set<string>();
  for (const id of memberIDs) {
    const normalized = normalizeMemberID(id);
    if (normalized) {
      seen.add(normalized);
    }
  }
  return Array.from(seen).sort((a, b) => a.localeCompare(b));
}

/**
 * Participant contact ids out of a happening's `related` map — guarded.
 *
 * `related` is keyed `{module}/{collection}/{itemID}`, and a happening can carry
 * related items with no `contactus` key at all. The platform's own
 * `getRelatedItemIDs` throws on that shape, so hosts should read participants
 * through here instead of calling it directly.
 *
 * Returns `[]` for anything unexpected — a budget must never fail to render
 * because a happening has an unusual relationship map.
 */
export function participantContactIDsFromRelated(related: unknown): string[] {
  if (!related || typeof related !== 'object') {
    return [];
  }
  const contactus = (related as Record<string, unknown>)['contactus'];
  if (!contactus || typeof contactus !== 'object') {
    return [];
  }
  const contacts = (contactus as Record<string, unknown>)['contacts'];
  if (!contacts || typeof contacts !== 'object') {
    return [];
  }
  return normalizeMemberIDs(Object.keys(contacts as Record<string, unknown>));
}

// ── Cost model ──────────────────────────────────────────────────────────────

/** True when a price is flagged as an expense. */
export function isExpensePrice(price: IHappeningPriceSourceItem): boolean {
  return price.expenseQuantity >= 1;
}

/**
 * How many of the price's term fit in one month, or `null` when the term cannot
 * be converted honestly.
 *
 * `single` is excluded here on purpose: its cost comes from counting real
 * occurrences, not from a per-month factor.
 */
function termsPerMonth(term: IPriceTerm): number | null {
  const length = term.length >= 1 ? term.length : 1;
  switch (term.unit) {
    case 'week':
      return 52 / 12 / length;
    case 'month':
      return 1 / length;
    case 'quarter':
      return 1 / (3 * length);
    case 'year':
      return 1 / (12 * length);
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
 * Splits `total` across `months` so the months sum EXACTLY to the window total
 * for this commitment.
 *
 * Every month carries the same nominal figure except the last, which absorbs
 * the rounding remainder. Without this, twelve independently-rounded months can
 * drift up to 6 cents away from the annual figure shown beside them.
 */
function allocateEvenly(exactMonthly: number, monthCount: number): number[] {
  const nominal = halfUp(exactMonthly);
  const exactTotal = halfUp(exactMonthly * monthCount);
  const amounts = new Array<number>(monthCount).fill(nominal);
  amounts[monthCount - 1] = exactTotal - nominal * (monthCount - 1);
  return amounts;
}

interface IMonthOccurrences {
  /** How many times the happening occurs in this month. */
  readonly count: number;
  /** The first occurrence date in this month, used as the line's date. */
  readonly firstDateISO: string;
}

/** Distinct window months a happening actually occurs in, ascending. */
function occurrenceMonthsIn(
  happening: IHappeningSourceItem,
  windowMonths: ReadonlySet<string>,
): Map<string, IMonthOccurrences> {
  const months = new Map<string, IMonthOccurrences>();
  for (const dateISO of happening.occurrenceDatesISO) {
    const monthISO = monthISOOf(dateISO);
    if (!windowMonths.has(monthISO)) {
      continue;
    }
    const seen = months.get(monthISO);
    months.set(
      monthISO,
      seen
        ? { count: seen.count + 1, firstDateISO: seen.firstDateISO }
        : { count: 1, firstDateISO: dateISO },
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
): IBudgetLineItem[] {
  const months = occurrenceMonthsIn(
    happening,
    new Set(windowMonthsISO(window)),
  );
  if (months.size === 0) {
    return [];
  }

  const quantity = Math.max(1, price.expenseQuantity);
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
  };

  const monthList = Array.from(months.entries());
  const lineBase = (monthISO: string, firstDateISO: string) => ({
    ...base,
    id: happeningBudgetLineID(happening.happeningID, price.priceID, monthISO),
    dateISO: firstDateISO,
    occurrenceMonthISO: monthISO,
    termLabel: termLabelOf(price.term),
  });

  // `single`: the cost IS the number of times it happened this month.
  if (price.term.unit === 'single') {
    return monthList.map(([monthISO, occurrences]) => ({
      ...lineBase(monthISO, occurrences.firstDateISO),
      monthlyAmount: {
        currency: price.currency,
        value: price.amountMinor * quantity * occurrences.count,
      },
    }));
  }

  // Everything else is a term-based commitment: cadence is irrelevant to cost.
  const perMonth = termsPerMonth(price.term);

  // No honest monthly figure exists — a per-day/hour/minute/second price (or a
  // term unit a newer backend introduced that this build does not know). Show
  // the real amount with its real term rather than guessing one, or dropping the
  // line and understating the budget.
  if (perMonth === null) {
    return monthList.map(([monthISO, occurrences]) => ({
      ...lineBase(monthISO, occurrences.firstDateISO),
      excludedFromTotals: 'unsupported-term' as BudgetLineExclusionReason,
    }));
  }

  const exactMonthly = price.amountMinor * quantity * perMonth;
  const allocated = allocateEvenly(exactMonthly, monthList.length);

  return monthList.map(([monthISO, occurrences], i) => ({
    ...lineBase(monthISO, occurrences.firstDateISO),
    monthlyAmount: { currency: price.currency, value: allocated[i] },
  }));
}

/** Every budget line a happening produces across its expense-flagged prices. */
export function projectHappeningLines(
  happening: IHappeningSourceItem,
  window: IBudgetWindow,
): IBudgetLineItem[] {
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
    title: `${renewal.assetName} — ${RENEWAL_KIND_LABEL[renewal.kind]}`,
    dateISO: renewal.dueOn,
    amount: renewal.amount ?? { currency: NO_AMOUNT_CURRENCY, value: 0 },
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
): IBudgetLineItem[] {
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
 * The pre-2026-07 id shape for an asset-renewal line (`asset-renewal:{assetID}`,
 * no kind/due-date suffix), so overrides saved under the old ambiguous id keep
 * applying.
 *
 * Only renewals keep a legacy fallback. Demo-era happening-line overrides are
 * deliberately dropped: their ids predate per-price identity and cannot be
 * mapped onto a specific price.
 */
function legacyAssetRenewalLineItemId(item: IBudgetLineItem): string {
  return `asset-renewal:${item.sourceRef}`;
}

export function applyOverrides(
  items: readonly IBudgetLineItem[],
  overridesByLineItemId: Readonly<Record<string, IBudgetOverridePatch>>,
): IBudgetLineItem[] {
  return items.map((item) => {
    const override =
      overridesByLineItemId[item.id] ??
      (item.source === 'asset-renewal'
        ? overridesByLineItemId[legacyAssetRenewalLineItemId(item)]
        : undefined);
    if (!override) {
      return item;
    }
    const patched: IBudgetLineItem = {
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
      : { ...rest, monthlyAmount: override.targetAmount };
  });
}

// ── Rollup ──────────────────────────────────────────────────────────────────

/** The commitment a line belongs to — several months share one. */
function commitmentKeyOf(item: IBudgetLineItem): string {
  return item.happeningID && item.priceID
    ? `${item.happeningID}:${item.priceID}`
    : item.id;
}

/**
 * Splits a value across members so the parts sum EXACTLY back to it.
 *
 * A shared cost belongs to its participants equally; the odd minor units go to
 * the first members by id so the split is deterministic rather than arbitrary.
 */
function splitAcrossMembers(
  value: number,
  memberIDs: readonly string[],
): Map<string, number> {
  const shares = new Map<string, number>();
  if (memberIDs.length === 0) {
    shares.set(SHARED_BUDGET_MEMBER_ID, value);
    return shares;
  }
  const base = Math.trunc(value / memberIDs.length);
  let remainder = value - base * memberIDs.length;
  for (const memberID of memberIDs) {
    const extra = remainder > 0 ? 1 : 0;
    remainder -= extra;
    shares.set(memberID, base + extra);
  }
  return shares;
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
        value: monthItems.reduce((sum, i) => sum + summableValueOf(i), 0),
      },
      items: monthItems,
    }));

  const windowTotal: IMoney = {
    currency,
    value: byMonth.reduce((sum, g) => sum + g.total.value, 0),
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
    const sum = values.reduce((a, b) => a + b, 0);
    nominalByCommitment.set(key, halfUp(sum / values.length));
  }
  const regularMonthlyTotal: IMoney = {
    currency,
    value: Array.from(nominalByCommitment.values()).reduce((a, b) => a + b, 0),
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
    const shares = splitAcrossMembers(
      summableValueOf(item),
      item.memberIDs ?? [],
    );
    for (const [memberID, share] of shares) {
      windowByMember.set(
        memberID,
        (windowByMember.get(memberID) ?? 0) + share,
      );
    }
  }

  // Each regular commitment's nominal monthly figure is attributed once, using
  // the members of its first line — the participants do not change month to
  // month within a commitment.
  const regularByMember = new Map<string, number>();
  const seenCommitments = new Set<string>();
  for (const item of items) {
    if (!item.isRegular) {
      continue;
    }
    const key = commitmentKeyOf(item);
    if (seenCommitments.has(key)) {
      continue;
    }
    seenCommitments.add(key);
    const shares = splitAcrossMembers(
      nominalByCommitment.get(key) ?? 0,
      item.memberIDs ?? [],
    );
    for (const [memberID, share] of shares) {
      regularByMember.set(memberID, (regularByMember.get(memberID) ?? 0) + share);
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
