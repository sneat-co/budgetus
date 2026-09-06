import { Injectable, inject } from '@angular/core';
import {
  IBudgetOverridePatch,
  IBudgetRollup,
  IBudgetWindow,
} from '@sneat/extension-budgetus-contract';
import { ISpaceContext } from '@sneat/space-models';
import { Observable } from 'rxjs';
import { BudgetusProjectionService } from '../budget/budgetus-projection.service';
import {
  BudgetusDataSource,
  BudgetusSourceStatus,
} from '../budget/budgetus-data-source';
import { ListService } from './list.service';

// The single concrete implementation bound to BUDGETUS_SERVICE (see
// provide-budgetus.ts). Extends ListService (the pre-existing lists
// scaffold) so IBudgetusService's full surface — the lists methods plus the
// Budget tab's watchBudget()/setOverride() — is satisfied by one class,
// without touching list.service.ts. The budget-specific logic itself lives in
// BudgetusProjectionService (composition over the pure projection functions +
// data source + overrides store), which this class simply delegates to.
@Injectable()
export class BudgetusService extends ListService {
  private readonly projection = inject(BudgetusProjectionService);
  private readonly dataSource = inject(BudgetusDataSource);
  get sourceStatus(): BudgetusSourceStatus {
    return this.dataSource.sourceStatus;
  }

  watchBudget(
    spaceID: string,
    window?: IBudgetWindow,
  ): Observable<IBudgetRollup> {
    // The contract's surface is id-keyed, but the data source seam takes a full
    // space context (calendarius's HappeningService needs one). A bare id is a
    // valid ISpaceContext, so callers that only have an id still work; callers
    // that hold the real context should use watchBudgetForSpace instead, so the
    // data source gets the brief/dbo it may already have loaded.
    return this.watchBudgetForSpace({ id: spaceID }, window);
  }

  watchBudgetForSpace(
    space: ISpaceContext,
    window?: IBudgetWindow,
  ): Observable<IBudgetRollup> {
    return this.projection.watchBudget(space, window);
  }

  setOverride(
    spaceID: string,
    lineItemId: string,
    patch: IBudgetOverridePatch,
  ): Promise<void> {
    return this.projection.setOverride(spaceID, lineItemId, patch);
  }
}
