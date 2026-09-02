import { Observable } from 'rxjs';
import { IBudgetOverridePatch } from '@sneat/extension-budgetus-contract';

/**
 * A stored override: the contract's patch plus when it was last written.
 *
 * `updatedAt` is an ISO 8601 timestamp and is **load-bearing, not diagnostic** —
 * the migration decides which of two competing targets survives by comparing it,
 * and the prompt promises the member that the most recent edit is kept. A
 * comparison with nothing to compare is how that promise quietly becomes false.
 *
 * It is optional because an override written before stamping existed has no
 * timestamp and never will. That case is decided explicitly rather than
 * guessed: see `BudgetusOverridesMigrationService`.
 *
 * Every field is optional, so an implementation that returns a bare
 * `IBudgetOverridePatch` still satisfies this type — widening the store's read
 * type does not break an existing implementation.
 */
export interface IBudgetOverrideEntry extends IBudgetOverridePatch {
  /** ISO 8601 instant this override was last written, if it was stamped. */
  readonly updatedAt?: string;
}

/**
 * The seam between the budget projection and wherever overrides are kept.
 *
 * An abstract class rather than an InjectionToken so it doubles as its own DI
 * token, mirroring {@link BudgetusDataSource}. `provideBudgetus()` binds it to
 * {@link LocalBudgetusOverridesStore}; a host whose backend route is live
 * overrides the binding:
 *
 * ```ts
 * { provide: BudgetusOverridesStore, useClass: FirestoreHttpOverridesStore }
 * ```
 *
 * `load()` is an Observable, not a snapshot. That is the whole reason this is a
 * seam at all: a store backed by Firestore emits again when another member (or
 * the same member on another device) changes a target, and the budget page must
 * re-derive when it does. The previous synchronous surface forced the projection
 * service to keep a payload-free `overridesChanged$` subject purely to make
 * `combineLatest` re-run after a local write — a shape that could never carry a
 * change originating anywhere but this tab.
 *
 * ## Keys, not line ids
 *
 * The record is keyed by OVERRIDE KEY, not by budget-line id: a happening's key
 * drops the month segment so one target covers every month of the series. See
 * `overrideKeyForLineID`.
 *
 * ## Surprise flags are per-device
 *
 * `IBudgetOverridePatch.isSurprise` masks an amount on screen so a gift is not
 * spoiled. Implementations MUST keep it on the device that set it, even when
 * they share the target amount with the rest of the space. It is a courtesy to
 * whoever is looking over your shoulder, NOT a secret: anyone who can read the
 * space can read the amount, and the flag never travels to a server that could
 * be asked which lines are surprises.
 */
export abstract class BudgetusOverridesStore {
  /**
   * Whether this store shares targets with the rest of the space.
   *
   * `false` — the default, and the answer for any store that does not say
   * otherwise — means reads and writes never leave this device.
   *
   * The migration consults it, and refuses to run against a store that is not
   * shared. Importing "into" the per-device store is a no-op that reads its own
   * output: it would find nothing to move, report a clean zero-import run, and
   * burn the one-shot marker that the real migration depends on. Defaulting to
   * `false` means a store that forgets to declare itself is treated as local,
   * which is the safe direction: the prompt is withheld rather than wasted.
   */
  get isShared(): boolean {
    return false;
  }

  /**
   * Every override that applies to this space, keyed by override key, re-emitted
   * whenever any of them changes.
   */
  abstract load(
    spaceID: string,
  ): Observable<Record<string, IBudgetOverrideEntry>>;

  /**
   * Merges `patch` into the override stored under `overrideKey`.
   *
   * Resolves once the change is durable enough for the caller to rely on it —
   * for a shared store, once the backend has accepted the write.
   */
  abstract save(
    spaceID: string,
    overrideKey: string,
    patch: IBudgetOverridePatch,
  ): Promise<void>;

  /**
   * Removes the override stored under `overrideKey`, restoring the projected
   * amount. Removing one that is not there succeeds.
   */
  abstract delete(spaceID: string, overrideKey: string): Promise<void>;
}
