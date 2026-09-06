import { TestBed } from '@angular/core/testing';
import { SneatApiService } from '@sneat/api';
import { SNEAT_FIREBASE_APP } from '@sneat/core';
import { firstValueFrom, Observable, of } from 'rxjs';
import { vi } from 'vitest';
import {
  BudgetusOverridesStore,
  IBudgetOverrideEntry,
} from '../budget';
import { BudgetusService } from './budgetus.service';

vi.mock('firebase/firestore', async (importOriginal) => {
  const original = await importOriginal<typeof import('firebase/firestore')>();
  return Object.assign({}, original, {
    collection: vi.fn(() => ({})),
    getFirestore: vi.fn(() => ({})),
  });
});

describe('BudgetusService', () => {
  function setup(overridesStore: {
    load: () => Observable<Record<string, IBudgetOverrideEntry>>;
    save?: (...args: unknown[]) => Promise<void>;
  }): BudgetusService {
    TestBed.configureTestingModule({
      providers: [
        BudgetusService,
        { provide: SNEAT_FIREBASE_APP, useValue: {} },
        { provide: SneatApiService, useValue: {} },
        {
          provide: BudgetusOverridesStore,
          useValue: overridesStore,
        },
      ],
    });

    return TestBed.inject(BudgetusService);
  }

  it('exposes only true per-device courtesy flags without financial values', async () => {
    const service = setup({
      load: () =>
        of({
          masked: {
            isSurprise: true,
            targetAmount: { currency: 'EUR', value: 120 },
          },
          visible: {
            isSurprise: false,
            targetAmount: { currency: 'EUR', value: 90 },
          },
          unset: { targetAmount: { currency: 'EUR', value: 70 } },
        }),
    });
    await expect(
      firstValueFrom(service.watchLocalCourtesyFlags('space-1')),
    ).resolves.toEqual({ masked: true });
  });

  it('normalizes an occurrence line id before saving an override', async () => {
    const saved: unknown[][] = [];
    const service = setup({
      load: () => of({}),
      save: async (...args: unknown[]) => {
        saved.push(args);
      },
    });

    await service.setOverride('space-1', 'happening:h-1:price-1:2026-09', {
      targetAmount: { currency: 'EUR', value: 4_000 },
    });

    expect(saved).toEqual([
      [
        'space-1',
        'happening:h-1:price-1',
        { targetAmount: { currency: 'EUR', value: 4_000 } },
      ],
    ]);
  });
});
