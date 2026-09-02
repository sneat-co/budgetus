import { Injectable, inject } from '@angular/core';
import { IBudgetOverridePatch } from '@sneat/extension-budgetus-contract';
import { Observable } from 'rxjs';
import { assertStorableOverrideKey } from './budget-override-keys';
import {
  BudgetusOverridesStore,
  IBudgetOverrideEntry,
} from './budgetus-overrides-store';
import { LocalOverridesStorage } from './budgetus-local-overrides-storage';

/**
 * Overrides kept on this device only, in `localStorage`.
 *
 * The default binding, and the honest one until a host has the budgetus backend
 * routes mounted: nothing here reaches a server, so nothing here can fail on a
 * route that is not deployed. Both halves of an override — the target amount and
 * the surprise flag — stay local, exactly as before.
 *
 * The cost is what it has always been: a target set on a laptop is invisible on
 * a phone, and invisible to everyone else in the space. That is what
 * {@link FirestoreHttpOverridesStore} fixes, for the target amount.
 */
@Injectable()
export class LocalBudgetusOverridesStore extends BudgetusOverridesStore {
  private readonly storage = inject(LocalOverridesStorage);

  load(spaceID: string): Observable<Record<string, IBudgetOverrideEntry>> {
    return this.storage.watchAll(spaceID);
  }

  save(
    spaceID: string,
    overrideKey: string,
    patch: IBudgetOverridePatch,
  ): Promise<void> {
    try {
      // Refused here rather than stored: an ambiguous key saves cleanly to
      // localStorage and then applies to one month instead of the series, which
      // looks to the member exactly like the bug the series key removed.
      assertStorableOverrideKey(overrideKey);
    } catch (e) {
      return Promise.reject(e);
    }
    this.storage.merge(spaceID, overrideKey, patch);
    return Promise.resolve();
  }

  delete(spaceID: string, overrideKey: string): Promise<void> {
    try {
      assertStorableOverrideKey(overrideKey);
    } catch (e) {
      return Promise.reject(e);
    }
    this.storage.remove(spaceID, overrideKey);
    return Promise.resolve();
  }
}
