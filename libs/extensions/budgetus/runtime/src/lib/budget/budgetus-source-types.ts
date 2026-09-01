import { IMoney } from '@sneat/extension-budgetus-contract';

// The shapes a budgetus data source must produce.
//
// These are deliberately NOT the assetus/calendarius contract types: budgetus
// does not depend on those packages (it would drag two extension trees into
// every app that shows a budget). The host app owns the mapping — see
// budgetus-data-source.ts for the seam it implements.
//
// Everything monetary here is in INTEGER MINOR UNITS, matching IMoney. A data
// source that has major-unit values must convert before it gets here; there is
// exactly one unit convention on this side of the seam.

export type AssetRenewalKind =
  | 'insurance'
  | 'service'
  | 'tax'
  | 'nct'
  | 'warranty'
  | 'other';

export interface IAssetRenewalSourceItem {
  readonly assetID: string;
  readonly assetName: string;
  /**
   * The line's display title, supplied by the host.
   *
   * Prefer this over letting the projection compose one: budgetus is
   * locale-neutral and has no business naming a renewal kind (`nct` is an Irish
   * vehicle test, not a universal concept). The composed fallback exists only so
   * a data source that has not been localized still renders something.
   */
  readonly title?: string;
  readonly category?: string;
  readonly kind: AssetRenewalKind;
  /** ISO date (yyyy-mm-dd). */
  readonly dueOn: string;
  /**
   * Absent when the source records no amount (assetus has no premium field on
   * most renewal kinds). Such a line is rendered as a "set a target" affordance
   * and excluded from totals — never summed as a fake zero.
   */
  readonly amount?: IMoney;
  /**
   * The currency to show a "set a target" affordance in when {@link amount} is
   * absent. Supplied by the host, which knows the space's currency; budgetus
   * must not assume one.
   */
  readonly currency?: string;
  /** Contact ids this renewal is attributable to. Empty means shared. */
  readonly memberIDs?: readonly string[];
}

/**
 * How often a happening's slot repeats.
 *
 * This is the full calendarius RepeatPeriod, not the demo's `'once' | 'yearly'`.
 * It is only ever used to describe the happening; the cost model reads actual
 * occurrence dates rather than inferring counts from the cadence.
 */
export type RepeatPeriod =
  | 'once'
  | 'daily'
  | 'weekly'
  | 'fortnightly'
  | 'monthly'
  | 'quarterly'
  | 'yearly';

/** The unit a price's term is quoted in (calendarius TermUnit). */
export type PriceTermUnit =
  | 'single'
  | 'second'
  | 'minute'
  | 'hour'
  | 'day'
  | 'week'
  | 'month'
  | 'quarter'
  | 'year';

export interface IPriceTerm {
  readonly unit: PriceTermUnit;
  /** How many units the price covers, e.g. `{unit:'month', length:3}`. >= 1. */
  readonly length: number;
}

/**
 * One price attached to a happening.
 *
 * A happening may carry several (a drop-in rate AND a monthly pass); each one
 * the user flags as an expense becomes its own budget line, keyed by `priceID`.
 */
export interface IHappeningPriceSourceItem {
  /** Backend-stable price id — the line-identity anchor. */
  readonly priceID: string;
  readonly term: IPriceTerm;
  /** Integer minor units. */
  readonly amountMinor: number;
  readonly currency: string;
  /**
   * The expense flag, written by the backend as 0|1. Anything >= 1 means "this
   * price is an expense"; a value > 1 is treated as a multiplier (e.g. two
   * children on the same price) rather than being silently clamped.
   */
  readonly expenseQuantity: number;
}

export interface IHappeningSourceItem {
  readonly happeningID: string;
  readonly title: string;
  readonly repeats: RepeatPeriod;
  /**
   * The ACTUAL dates this happening occurs on inside the requested window,
   * ascending.
   *
   * Real dates, not a cadence to extrapolate from — this is what makes a
   * 5-Tuesday month cost more than a 4-Tuesday one for a per-session price.
   */
  readonly occurrenceDatesISO: readonly string[];
  /**
   * When the happening's COMMITMENT starts, as an ISO date (inclusive).
   *
   * Occurrence dates say when the activity happens; they cannot say when a
   * standing commitment begins or ends. A term price (per week/month/quarter/
   * year) is billed for every month it is in force, so without this the
   * projection has to assume "in force for the whole window" — which overcharges
   * a commitment that started late or has already ended.
   *
   * Supply both ends whenever the host knows them.
   */
  readonly activeFromISO?: string;

  /** When the commitment stops being in force, as an ISO date (inclusive). */
  readonly activeToISO?: string;

  /** Every price on the happening; unflagged ones are ignored by the rollup. */
  readonly prices?: readonly IHappeningPriceSourceItem[];
  /**
   * Participants, as contact ids.
   *
   * May arrive in the long `contactID@spaceID` form; the projection normalizes
   * them so one contact never lands in two buckets.
   */
  readonly memberIDs?: readonly string[];
  /** Yearly gift-ish happenings render as 'gift' lines and can be hidden. */
  readonly isGift?: boolean;
}
