import { createEnvironmentInjector, EnvironmentInjector } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { SneatApiService } from '@sneat/api';
import { SNEAT_FIREBASE_APP } from '@sneat/core';
import { initializeApp, deleteApp } from 'firebase/app';
import { of } from 'rxjs';
import { budgetusRoutes } from '../budgetus-routing';
import { BudgetOutlookService } from './budget-outlook.service';
import { vi } from 'vitest';
import { BudgetEntryStore, assetAttributionTitle } from './budget-entry-store';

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
  it('resolves Firebase and API from the authenticated session below the public root', async () => {
    const app = initializeApp(
      { projectId: 'demo-budgetus-composition' },
      'budgetus-session-composition',
    );
    const post = vi.fn(() => of({}));
    TestBed.configureTestingModule({});
    const root = TestBed.inject(EnvironmentInjector);
    const session = createEnvironmentInjector(
      [
        { provide: SNEAT_FIREBASE_APP, useValue: app },
        { provide: SneatApiService, useValue: { post } },
      ],
      root,
    );
    try {
      for (const path of [
        'budget',
        'new-entry',
        'entry/:entryID/edit',
        'entry/:entryID',
      ]) {
        const route = budgetusRoutes.find((item) => item.path === path)!;
        const child = createEnvironmentInjector(route.providers ?? [], session);
        try {
          expect(child.get(BudgetEntryStore)).toBeInstanceOf(BudgetEntryStore);
          await child
            .get(BudgetOutlookService)
            .get({
              spaceID: 'household',
              fromMonthISO: '2026-09',
              months: 1,
              pageSize: 50,
            });
        } finally {
          child.destroy();
        }
      }
      expect(post).toHaveBeenCalledTimes(4);
      expect(post).toHaveBeenLastCalledWith('budgetus/outlook', {
        spaceID: 'household',
        fromMonthISO: '2026-09',
        months: 1,
        pageSize: 50,
      });
    } finally {
      session.destroy();
      await deleteApp(app);
    }
  });
});
