import { TestBed } from '@angular/core/testing';
import { Firestore as AngularFirestore } from 'firebase/firestore';
import { SneatApiService } from '@sneat/api';
import { firstValueFrom, of } from 'rxjs';
import { vi } from 'vitest';
import {
  BudgetusOverridesStore,
  BudgetusProjectionService,
} from '../budget';
import { BudgetusService } from './budgetus.service';

vi.mock('firebase/firestore', async (importOriginal) => {
  const original = await importOriginal<typeof import('firebase/firestore')>();
  return Object.assign({}, original, {
    collection: vi.fn(() => ({})),
  });
});

describe('BudgetusService', () => {
  it('exposes only true per-device courtesy flags without financial values', async () => {
    TestBed.configureTestingModule({
      providers: [
        BudgetusService,
        { provide: AngularFirestore, useValue: {} },
        { provide: SneatApiService, useValue: {} },
        { provide: BudgetusProjectionService, useValue: {} },
        {
          provide: BudgetusOverridesStore,
          useValue: {
            load: () =>
              of({
                masked: { isSurprise: true, targetAmount: 120 },
                visible: { isSurprise: false, targetAmount: 90 },
                unset: { targetAmount: 70 },
              }),
          },
        },
      ],
    });

    const service = TestBed.inject(BudgetusService);
    await expect(
      firstValueFrom(service.watchLocalCourtesyFlags('space-1')),
    ).resolves.toEqual({ masked: true });
  });
});
