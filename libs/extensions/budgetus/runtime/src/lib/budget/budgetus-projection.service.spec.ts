import { Injectable } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import {
  IBudgetOverridePatch,
  IBudgetRollup,
} from '@sneat/extension-budgetus-contract';
import { BehaviorSubject, Observable, firstValueFrom, of } from 'rxjs';
import { take, toArray } from 'rxjs/operators';
import { BudgetusDataSource } from './budgetus-data-source';
import { BudgetusOverridesStore } from './budgetus-overrides-store';
import { BudgetusProjectionService } from './budgetus-projection.service';
import {
  IAssetRenewalSourceItem,
  IHappeningSourceItem,
} from './budgetus-source-types';

const SPACE = { id: 'space1' };
const WINDOW = { fromMonthISO: '2026-01', months: 3 };

@Injectable()
class StubDataSource extends BudgetusDataSource {
  getAssetRenewals(): Observable<IAssetRenewalSourceItem[]> {
    return of([]);
  }
  getHappenings(): Observable<IHappeningSourceItem[]> {
    return of([
      {
        happeningID: 'hap1',
        title: 'Swimming lessons',
        repeats: 'weekly',
        occurrenceDatesISO: ['2026-01-08', '2026-02-05', '2026-03-05'],
        prices: [
          {
            priceID: 'month1',
            term: { unit: 'month', length: 1 },
            amountMinor: 6000,
            currency: 'EUR',
            expenseQuantity: 1,
          },
        ],
      },
    ]);
  }
}

/** Records every key a save/delete arrives under. */
@Injectable()
class RecordingStore extends BudgetusOverridesStore {
  readonly saved: { key: string; patch: IBudgetOverridePatch }[] = [];
  readonly deleted: string[] = [];
  readonly overrides$ = new BehaviorSubject<
    Record<string, IBudgetOverridePatch>
  >({});

  load(): Observable<Record<string, IBudgetOverridePatch>> {
    return this.overrides$;
  }
  save(
    _spaceID: string,
    overrideKey: string,
    patch: IBudgetOverridePatch,
  ): Promise<void> {
    this.saved.push({ key: overrideKey, patch });
    return Promise.resolve();
  }
  delete(_spaceID: string, overrideKey: string): Promise<void> {
    this.deleted.push(overrideKey);
    return Promise.resolve();
  }
}

function createService(): {
  service: BudgetusProjectionService;
  store: RecordingStore;
} {
  TestBed.configureTestingModule({
    providers: [
      { provide: BudgetusDataSource, useClass: StubDataSource },
      RecordingStore,
      { provide: BudgetusOverridesStore, useExisting: RecordingStore },
      BudgetusProjectionService,
    ],
  });
  return {
    service: TestBed.inject(BudgetusProjectionService),
    store: TestBed.inject(RecordingStore),
  };
}

/** Every line's monthly amount, month by month, across the single currency. */
function monthlyAmounts(rollup: IBudgetRollup): (number | undefined)[] {
  return rollup.byCurrency
    .flatMap((currency) => currency.byMonth)
    .flatMap((month) => month.items)
    .map((item) => item.monthlyAmount?.value);
}

describe('BudgetusProjectionService', () => {
  beforeEach(() => TestBed.resetTestingModule());

  describe('setOverride', () => {
    it('reduces a happening line id to its series key before saving', () => {
      // The contract's surface is line-keyed and a happening line id ends in a
      // month. Saving it verbatim is how a target lapsed every month.
      const { service, store } = createService();
      service.setOverride(SPACE.id, 'happening:hap1:month1:2026-01', {
        targetAmount: { currency: 'EUR', value: 7000 },
      });

      expect(store.saved.map((s) => s.key)).toEqual(['happening:hap1:month1']);
    });

    it('leaves a renewal line id exactly as it is', () => {
      const { service, store } = createService();
      const id = 'asset-renewal:car-1:insurance:2026-03-01';
      service.setOverride(SPACE.id, id, {
        targetAmount: { currency: 'EUR', value: 70000 },
      });

      expect(store.saved.map((s) => s.key)).toEqual([id]);
    });

    it('passes the patch through untouched', () => {
      const { service, store } = createService();
      const patch = {
        targetAmount: { currency: 'EUR', value: 7000 },
        isSurprise: true,
      };
      service.setOverride(SPACE.id, 'happening:hap1:month1:2026-01', patch);

      expect(store.saved[0].patch).toEqual(patch);
    });
  });

  describe('clearOverride', () => {
    it('deletes under the series key', () => {
      const { service, store } = createService();
      service.clearOverride(SPACE.id, 'happening:hap1:month1:2026-02');

      expect(store.deleted).toEqual(['happening:hap1:month1']);
    });
  });

  describe('watchBudget', () => {
    it('applies the overrides the store emits', async () => {
      const { service, store } = createService();
      store.overrides$.next({
        'happening:hap1:month1': {
          targetAmount: { currency: 'EUR', value: 9000 },
        },
      });

      const rollup = await firstValueFrom(service.watchBudget(SPACE, WINDOW));
      expect(monthlyAmounts(rollup)).toEqual([9000, 9000, 9000]);
    });

    it('re-derives when the store emits again', async () => {
      // The store's stream IS the trigger now. The retired overridesChanged$
      // subject only ever fired for a write made in this tab, so a change made
      // by another member could never reach an open page.
      const { service, store } = createService();
      const emissions = firstValueFrom(
        service.watchBudget(SPACE, WINDOW).pipe(take(2), toArray()),
      );
      store.overrides$.next({
        'happening:hap1:month1': {
          targetAmount: { currency: 'EUR', value: 9000 },
        },
      });

      const [before, after] = await emissions;
      expect(monthlyAmounts(before)[0]).toBe(6000);
      expect(monthlyAmounts(after)[0]).toBe(9000);
    });

    it('projects the source amounts when there are no overrides', async () => {
      const { service } = createService();
      const rollup = await firstValueFrom(service.watchBudget(SPACE, WINDOW));
      expect(monthlyAmounts(rollup)).toEqual([6000, 6000, 6000]);
    });
  });
});
