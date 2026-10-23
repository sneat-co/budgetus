import { Injectable, inject } from '@angular/core';
import {
  IBudgetOverridePatch,
} from '@sneat/extension-budgetus-contract';
import { map, Observable } from 'rxjs';
import {
  BudgetusOverridesStore,
  overrideKeyForLineID,
} from '../budget';
import { ListService } from './list.service';

// The single concrete implementation bound to BUDGETUS_SERVICE. Financial
// outlook calculations come from the backend outlook facade; this service owns
// only list operations and local presentation/override persistence.
@Injectable()
export class BudgetusService extends ListService {
  private readonly overridesStore = inject(BudgetusOverridesStore);

  watchLocalCourtesyFlags(
    spaceID: string,
  ): Observable<Readonly<Record<string, boolean>>> {
    return this.overridesStore.load(spaceID).pipe(
      map((overrides) =>
        Object.fromEntries(
          Object.entries(overrides)
            .filter(([, override]) => override.isSurprise === true)
            .map(([overrideID]) => [overrideID, true]),
        ),
      ),
    );
  }

  setOverride(
    spaceID: string,
    lineItemId: string,
    patch: IBudgetOverridePatch,
  ): Promise<void> {
    return this.overridesStore.save(
      spaceID,
      overrideKeyForLineID(lineItemId),
      patch,
    );
  }
}
