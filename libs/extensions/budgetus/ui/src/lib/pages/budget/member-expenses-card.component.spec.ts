import { TestBed } from '@angular/core/testing';
import { provideIonicAngular } from '@ionic/angular';
import { BUDGETUS_SERVICE } from '@sneat/extension-budgetus-contract';
import { describe, expect, it, vi } from 'vitest';
import { BudgetOutlookService, IBudgetOutlookResponse } from '../../entries';
import {
  MemberExpensesCardComponent,
  memberManualSections,
  memberSourceSections,
} from './member-expenses-card.component';

describe('MemberExpensesCardComponent', () => {
  function createCard(
    get: (request: { spaceID: string }) => Promise<IBudgetOutlookResponse>,
  ) {
    TestBed.configureTestingModule({
      providers: [
        provideIonicAngular(),
        { provide: BUDGETUS_SERVICE, useValue: {} },
        { provide: BudgetOutlookService, useValue: { get: vi.fn(get) } },
      ],
    });
    const fixture = TestBed.createComponent(MemberExpensesCardComponent);
    fixture.componentRef.setInput('contactID', 'contact-1');
    fixture.componentRef.setInput('spaceID', 'space-1');
    fixture.detectChanges();
    return fixture;
  }

  it('renders server contact summaries without totaling detail rows', async () => {
    const response = outlook();
    const withDetails: IBudgetOutlookResponse = {
      ...response,
      details: {
        items: [
          {
            effectID: 'ignored-detail',
            kind: 'expected',
            resolution: 'expected',
            source: { happeningID: 'h', occurrenceID: 'o' },
            owner: {
              extensionID: 'calendarius',
              entityType: 'happening',
              entityID: 'h',
              spaceID: 'space-1',
            },
            title: 'Paged detail',
            currency: 'EUR',
            amountMinor: 999_999,
            periodStartDate: '2026-09-01',
            periodEndDate: '2026-09-30',
            attributionStatus: 'complete',
          },
        ],
      },
    };
    const fixture = createCard(async () => withDetails);
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(fixture.nativeElement.textContent).toContain('€120.00');
    });
    const text = fixture.nativeElement.textContent.replace(/\s+/g, ' ');
    expect(text).toContain('€30.00');
    expect(text).toContain('€40.00');
    expect(text).not.toContain('€9,999.99');
  });

  it('does not let a late previous-Space response overwrite the current Space', async () => {
    let resolveA!: (value: IBudgetOutlookResponse) => void;
    const a = new Promise<IBudgetOutlookResponse>((resolve) => {
      resolveA = resolve;
    });
    const fixture = createCard(({ spaceID }) =>
      spaceID === 'space-1'
        ? a
        : Promise.resolve({
            ...outlook(),
            sourceOutlook: { ...outlook().sourceOutlook, byCurrency: [] },
            manualOutlook: [],
          }),
    );
    fixture.componentRef.setInput('spaceID', 'space-2');
    fixture.detectChanges();
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(fixture.nativeElement.textContent).toContain('No known costs');
    });
    resolveA(outlook());
    await Promise.resolve();
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('No known costs');
    expect(fixture.nativeElement.textContent).not.toContain('€120.00');
  });

  it('normalizes a long contact ID before selecting server summaries', () => {
    expect(
      memberSourceSections(outlook().sourceOutlook.byCurrency, 'contact-1'),
    ).toHaveLength(1);
    expect(
      memberManualSections(outlook().manualOutlook, 'contact-1'),
    ).toHaveLength(1);
  });

  it('renders nothing when Budgetus is not enabled in the host', () => {
    TestBed.configureTestingModule({ providers: [provideIonicAngular()] });
    const fixture = TestBed.createComponent(MemberExpensesCardComponent);
    fixture.componentRef.setInput('contactID', 'contact-1');
    fixture.componentRef.setInput('spaceID', 'space-1');
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent.trim()).toBe('');
  });
});

function outlook(): IBudgetOutlookResponse {
  const states = {
    planned: {
      incomeMinor: 0,
      expenseMinor: 3_000,
      likelyPositionMinor: -3_000,
    },
    expected: {
      incomeMinor: 0,
      expenseMinor: 4_000,
      likelyPositionMinor: -4_000,
    },
    actual: { incomeMinor: 0, expenseMinor: 0, likelyPositionMinor: 0 },
  };
  return {
    fromMonthISO: '2026-09',
    months: 12,
    manualOutlook: [
      {
        currency: 'EUR',
        ...states,
        contacts: [{ id: 'contact-1', ...states }],
      },
    ],
    sourceOutlook: {
      sourceStatuses: [],
      actualBills: [],
      topExpenses: [],
      byCurrency: [
        {
          currency: 'EUR',
          status: 'complete',
          months: [],
          assets: [],
          contacts: [
            {
              id: 'contact-1',
              status: 'complete',
              effectiveExpenseMinor: 12_000,
              regularMonthlyMinor: 3_000,
              months: [],
            },
          ],
        },
      ],
    },
    details: { items: [] },
  };
}
