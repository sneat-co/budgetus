import { Injectable, inject } from '@angular/core';
import {
  IBudgetOverridePatch,
  IBudgetRollup,
  IBudgetWindow,
} from '@sneat/extension-budgetus-contract';
import { ISpaceContext } from '@sneat/space-models';
import { Observable, combineLatest } from 'rxjs';
import { map } from 'rxjs/operators';
import {
  applyOverrides,
  computeBudgetRollup,
  defaultBudgetWindow,
  projectBudgetLineItems,
} from './budget-projection';
import { overrideKeyForLineID } from './budget-override-keys';
import { BudgetusDataSource } from './budgetus-data-source';
import { BudgetusOverridesStore } from './budgetus-overrides-store';
import { SplitusActualBillsSource } from './splitus-actual-bills-source';

// Composes the data source + overrides store + pure projection functions into
// the watchBudget()/setOverride() surface IBudgetusService exposes. Kept
// separate from BudgetusService so the wiring can be unit tested without
// dragging in ModuleSpaceItemService/Firestore.
@Injectable()
export class BudgetusProjectionService {
  private readonly dataSource = inject(BudgetusDataSource);
  private readonly overridesStore = inject(BudgetusOverridesStore);
  private readonly actualBillsSource = inject(SplitusActualBillsSource);

  watchBudget(
    space: ISpaceContext,
    window?: IBudgetWindow,
  ): Observable<IBudgetRollup> {
    const rollupWindow = window ?? defaultBudgetWindow();
    // The overrides stream is a real leg of the combineLatest, carrying the
    // overrides themselves. It replaces a payload-free `overridesChanged$`
    // subject that existed only to make this re-run after a local write, and
    // which by construction could never carry a change made on another device
    // or by another member — the exact case a space-backed store exists for.
    return combineLatest([
      this.dataSource.observeAssetRenewals(space, rollupWindow),
      this.dataSource.observeHappenings(space, rollupWindow),
      this.actualBillsSource.observe(space, rollupWindow),
      this.overridesStore.load(space.id),
    ]).pipe(
      map(([renewals, happenings, actualBills, overrides]) => {
        const items = projectBudgetLineItems(
          renewals.items,
          happenings.items,
          rollupWindow,
        );
        const withOverrides = applyOverrides(items, overrides);
        const relatedAssetsByHappeningID = new Map(
          happenings.items.map((item) => [item.happeningID, item.relatedAssets]),
        );
        return {
          ...computeBudgetRollup(withOverrides, rollupWindow),
          actualBills: actualBills.items.map((bill) => ({
            ...bill,
            ...(bill.recurringSource && !bill.relatedAssets
              ? {
                  relatedAssets: relatedAssetsByHappeningID
                    .get(bill.recurringSource.happeningID)
                    ?.filter((asset) => !asset.spaceID || asset.spaceID === space.id),
                }
              : {}),
          })),
          sourceStatuses: [
            renewals.status,
            happenings.status,
            actualBills.status,
          ],
        };
      }),
    );
  }

  /**
   * Saves an override for the line `lineItemId` belongs to.
   *
   * The contract's surface is line-keyed, but a happening line id ends in the
   * month it falls in. Saving under it verbatim is how a member ended up
   * re-setting the same target every month, so the id is reduced to its series
   * key here — at the one place a save enters the store.
   */
  async setOverride(
    spaceID: string,
    lineItemId: string,
    patch: IBudgetOverridePatch,
  ): Promise<void> {
    await this.overridesStore.save(
      spaceID,
      overrideKeyForLineID(lineItemId),
      patch,
    );
  }

  /**
   * Removes the override covering `lineItemId`, restoring the projection.
   *
   * Not on `IBudgetusService`: the contract has no "clear this target" method,
   * so no UI reaches this yet. It exists because the store and the backend both
   * have a delete, and this is the one place that knows how to turn a line id
   * into the key they expect — leaving it out would mean the delete route has
   * no correct caller at all. A host wiring a "remove target" affordance needs
   * a contract addition first.
   */
  async clearOverride(spaceID: string, lineItemId: string): Promise<void> {
    await this.overridesStore.delete(spaceID, overrideKeyForLineID(lineItemId));
  }
}
