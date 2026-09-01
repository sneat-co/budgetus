import { Injectable, inject } from '@angular/core';
import {
  IBudgetOverridePatch,
  IBudgetRollup,
  IBudgetWindow,
} from '@sneat/extension-budgetus-contract';
import { ISpaceContext } from '@sneat/space-models';
import { BehaviorSubject, Observable, combineLatest } from 'rxjs';
import { map } from 'rxjs/operators';
import {
  applyOverrides,
  computeBudgetRollup,
  defaultBudgetWindow,
  projectBudgetLineItems,
} from './budget-projection';
import { BudgetusDataSource } from './budgetus-data-source';
import { BudgetusOverridesStore } from './budgetus-overrides-store';

// Composes the data source + overrides store + pure projection functions into
// the watchBudget()/setOverride() surface IBudgetusService exposes. Kept
// separate from BudgetusService so the wiring can be unit tested without
// dragging in ModuleSpaceItemService/Firestore.
@Injectable()
export class BudgetusProjectionService {
  private readonly dataSource = inject(BudgetusDataSource);
  private readonly overridesStore = inject(BudgetusOverridesStore);

  // Emits whenever an override is saved, so watchBudget() re-derives for every
  // subscriber without a round-trip to a backend.
  private readonly overridesChanged$ = new BehaviorSubject<void>(undefined);

  watchBudget(
    space: ISpaceContext,
    window?: IBudgetWindow,
  ): Observable<IBudgetRollup> {
    const rollupWindow = window ?? defaultBudgetWindow();
    return combineLatest([
      this.dataSource.getAssetRenewals(space, rollupWindow),
      this.dataSource.getHappenings(space, rollupWindow),
      this.overridesChanged$,
    ]).pipe(
      map(([renewals, happenings]) => {
        const items = projectBudgetLineItems(renewals, happenings, rollupWindow);
        const overrides = this.overridesStore.load(space.id);
        const withOverrides = applyOverrides(items, overrides);
        return computeBudgetRollup(withOverrides, rollupWindow);
      }),
    );
  }

  async setOverride(
    spaceID: string,
    lineItemId: string,
    patch: IBudgetOverridePatch,
  ): Promise<void> {
    this.overridesStore.save(spaceID, lineItemId, patch);
    this.overridesChanged$.next();
  }
}
