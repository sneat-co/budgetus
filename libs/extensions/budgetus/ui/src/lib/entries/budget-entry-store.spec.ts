import { TestBed } from '@angular/core/testing';
import { SneatApiService } from '@sneat/api';
import { Firestore } from 'firebase/firestore';
import { vi } from 'vitest';
import { BudgetEntryStore, assetAttributionTitle } from './budget-entry-store';

vi.mock('firebase/firestore', async (importOriginal) => {
  const original = await importOriginal<typeof import('firebase/firestore')>();
  return Object.assign({}, original, {
    collection: vi.fn(() => ({ type: 'collection' })),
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
  it('uses the Firestore instance provided through shared Space services', () => {
    const firestore = { type: 'host-firestore' };
    TestBed.configureTestingModule({
      providers: [
        BudgetEntryStore,
        { provide: Firestore, useValue: firestore },
        { provide: SneatApiService, useValue: {} },
      ],
    });

    expect(TestBed.inject(BudgetEntryStore)).toBeInstanceOf(BudgetEntryStore);
  });
});
