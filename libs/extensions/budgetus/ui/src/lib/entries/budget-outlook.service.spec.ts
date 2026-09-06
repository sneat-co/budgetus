import { TestBed } from '@angular/core/testing';
import { SneatApiService } from '@sneat/api';
import { of } from 'rxjs';
import { describe, expect, it, vi } from 'vitest';
import { IBudgetOutlookResponse } from './budget-outlook';
import {
  BUDGET_OUTLOOK_ENDPOINT,
  BudgetOutlookService,
} from './budget-outlook.service';

describe('BudgetOutlookService', () => {
  it('posts the bounded request and returns the authoritative response unchanged', async () => {
    const response: IBudgetOutlookResponse = {
      fromMonthISO: '2026-09',
      months: 3,
      manualOutlook: [],
      combinedExpected: [],
      sourceOutlook: {
        byCurrency: [],
        sourceStatuses: [
          {
            source: 'budgetus_entries',
            status: 'incomplete',
            reason: 'record_limit',
            sourceID: 'budgetus_entries',
            state: 'incomplete',
            reasons: [{ code: 'record_limit', message: 'record limit' }],
            queryWindow: { fromMonthISO: '2026-09', months: 3 },
            cap: 1000,
          },
        ],
        actualBills: [],
        topExpenses: [],
      },
      details: { items: [], nextCursor: 'server-cursor' },
    };
    const post = vi.fn(() => of(response));
    TestBed.configureTestingModule({
      providers: [
        BudgetOutlookService,
        { provide: SneatApiService, useValue: { post } },
      ],
    });
    const request = {
      spaceID: 'space-1',
      fromMonthISO: '2026-09',
      months: 3,
      pageSize: 100,
    };

    await expect(
      TestBed.inject(BudgetOutlookService).get(request),
    ).resolves.toBe(response);
    expect(post).toHaveBeenCalledWith(BUDGET_OUTLOOK_ENDPOINT, request);
  });
});
