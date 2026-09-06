import {
  IBudgetSourceStatus,
  IMoney,
} from '@sneat/extension-budgetus-contract';
import { IHappeningOccurrence } from './happening-occurrences';

/**
 * Facts observed from an authorized owning source, with explicit completeness.
 * Future AI estimates must remain distinct from these verified source facts and
 * from recorded actuals; they must not overwrite either provenance category.
 */
export interface IBudgetSourceObservation<T> {
  readonly items: readonly T[];
  readonly status: IBudgetSourceStatus;
}

export interface IBudgetActualBillParticipantSource {
  readonly memberID: string;
  readonly paid: IMoney;
  readonly owed: IMoney;
  readonly initialReceivable: IMoney;
  readonly initialPayable: IMoney;
  readonly outstandingReceivable?: IMoney;
  readonly outstandingPayable?: IMoney;
}

export interface IBudgetActualBillSourceItem {
  readonly billID: string;
  readonly title: string;
  readonly actualAmount: IMoney;
  readonly participants: readonly IBudgetActualBillParticipantSource[];
  readonly recordedAt: string;
  readonly dateBasis: 'service-period' | 'recorded-at';
  readonly servicePeriod?: { readonly startDate: string; readonly endDate: string };
  readonly settlementStatus?: 'unsettled' | 'part_settled' | 'settled';
  readonly recurringSource?: {
    readonly happeningID: string;
    readonly occurrenceID: string;
    readonly capturedExpectedAmount?: IMoney;
    readonly variance?: { readonly currency: string; readonly value: number };
  };
  readonly relatedAssets?: readonly { readonly assetID: string; readonly spaceID?: string }[];
  readonly projectionResolution?: {
    readonly state: 'matched' | 'unmatched' | 'ambiguous';
    readonly affectedLineItemIDs?: readonly string[];
    readonly replacedExpectedAmount?: IMoney;
  };
}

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
  'insurance' | 'service' | 'tax' | 'nct' | 'warranty' | 'other';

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
  /** Rich occurrence identity and adjustment state when the source supports it. */
  readonly occurrences?: readonly IHappeningOccurrence[];
  /** Assetus links retained for diagnostics; never treated as participants. */
  readonly relatedAssets?: readonly {
    readonly assetID: string;
    readonly spaceID?: string;
  }[];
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
   * The contacts this cost is split across — its PAYERS, not everyone linked
   * to the happening.
   *
   * A host must build this with `budgetPayerContactIDsFromRelated`, which
   * applies the payer rule (see `happening-payers.ts`): a teacher, organizer or
   * assistant is linked to a lesson without owing anything for it, and handing
   * them in here would charge them a share of it.
   *
   * May arrive in the long `contactID@spaceID` form; the projection normalizes
   * them so one contact never lands in two buckets. Empty means the cost is
   * shared rather than attributable — it is never split across non-payers.
   */
  readonly memberIDs?: readonly string[];
  /**
   * Contacts left OUT of {@link memberIDs} because their role on the happening
   * is not one this build understands.
   *
   * Reported on every line the happening produces so an incomplete split is
   * visible rather than silent — see `happening-payers.ts` for why an
   * unrecognised role is never guessed at.
   */
  readonly unrecognizedRoleLinks?: readonly IUnrecognizedRoleLink[];
  /** Yearly gift-ish happenings render as 'gift' lines and can be hidden. */
  readonly isGift?: boolean;
}

/**
 * One contact whose role on a happening budgetus could not interpret, and the
 * role names that could not be interpreted.
 *
 * `contactID` is always the short form. `roles` lists only the UNKNOWN roles —
 * a contact linked as `teacher` and `coach` reports `['coach']`, because the
 * teacher half is understood perfectly well.
 */
export interface IUnrecognizedRoleLink {
  readonly contactID: string;
  readonly roles: readonly string[];
}
