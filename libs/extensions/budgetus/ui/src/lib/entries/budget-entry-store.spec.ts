import { TestBed } from '@angular/core/testing';
import { SneatApiService } from '@sneat/api';
import { SNEAT_FIREBASE_APP } from '@sneat/core';
import { getFirestore } from 'firebase/firestore';
import { vi } from 'vitest';
import { BudgetEntryStore, assetAttributionTitle } from './budget-entry-store';

vi.mock('firebase/firestore', async (importOriginal) => {
  const original = await importOriginal<typeof import('firebase/firestore')>();
  return Object.assign({}, original, {
    collection: vi.fn(() => ({ type: 'collection' })),
    getFirestore: vi.fn(() => ({ type: 'firestore' })),
  });
});

describe('assetAttributionTitle', () => {
  it('uses the actual Assetus name field', () => {
    expect(assetAttributionTitle('asset-1', { name: 'Shared home' })).toBe(
      'Shared home',
    );
  });

  it('falls back through legacy labels and finally the ID', () => {
    expect(assetAttributionTitle('asset-1', { title: 'Car' })).toBe('Car');
    expect(
      assetAttributionTitle('asset-1', { brief: { title: 'House' } }),
    ).toBe('House');
    expect(assetAttributionTitle('asset-1', undefined)).toBe('asset-1');
  });
});

describe('BudgetEntryStore composition', () => {
  it('resolves Firestore from the host Firebase app token', () => {
    const firebaseApp = { name: 'host-app' };
    TestBed.configureTestingModule({
      providers: [
        BudgetEntryStore,
        { provide: SNEAT_FIREBASE_APP, useValue: firebaseApp },
        { provide: SneatApiService, useValue: {} },
      ],
    });

    expect(TestBed.inject(BudgetEntryStore)).toBeInstanceOf(BudgetEntryStore);
    expect(getFirestore).toHaveBeenCalledWith(firebaseApp);
  });
});
