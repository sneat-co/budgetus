import { TestBed } from '@angular/core/testing';
import { Firestore as AngularFirestore } from 'firebase/firestore';
import { deleteApp, initializeApp, FirebaseApp } from 'firebase/app';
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
  });
});

describe('BudgetusService', () => {
  let app: FirebaseApp;
  let appCounter = 0;

  afterEach(async () => {
    if (app) {
      await deleteApp(app);
    }
  });

  // ModuleSpaceItemService (the base class behind ListService) resolves its
  // own Firestore instance from SNEAT_FIREBASE_APP whenever the subclass does
  // not pass an explicit Firestore into its constructor — ListService does
  // not, so this token must be provided or DI fails with NG0201 before any
  // test body runs.
  function setup(overridesStore: {
    load: () => Observable<Record<string, IBudgetOverrideEntry>>;
    save?: (...args: unknown[]) => Promise<void>;
  }): BudgetusService {
    app = initializeApp(
      { projectId: 'demo-budgetus-service' },
      `budgetus-service-${appCounter++}`,
    );
    TestBed.configureTestingModule({
      providers: [
        BudgetusService,
        { provide: AngularFirestore, useValue: {} },
        { provide: SNEAT_FIREBASE_APP, useValue: app },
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
