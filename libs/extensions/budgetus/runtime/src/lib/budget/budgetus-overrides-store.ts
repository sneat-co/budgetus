import { Observable } from 'rxjs';
import { IBudgetOverridePatch } from '@sneat/extension-budgetus-contract';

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
   * Every override that applies to this space, keyed by override key, re-emitted
   * whenever any of them changes.
   */
  abstract load(
    spaceID: string,
  ): Observable<Record<string, IBudgetOverridePatch>>;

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
