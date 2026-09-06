import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { IBudgetOutlookResponse, IBudgetSourceEffect } from '../../entries';
import { SourceOutlookCardComponent } from './source-outlook-card.component';

describe('SourceOutlookCardComponent', () => {
  it('renders the server combined expected position without calculating from detail rows', async () => {
    await TestBed.configureTestingModule({
      imports: [SourceOutlookCardComponent],
    }).compileComponents();
    const fixture = TestBed.createComponent(SourceOutlookCardComponent);
    fixture.componentRef.setInput('outlook', {
      ...responseWithEffectFallback(),
      combinedExpected: [
        {
          currency: 'EUR',
          incomeMinor: 200_000,
          commitmentsMinor: 4_000,
          positionMinor: 196_000,
          status: 'complete',
          matchingStatus: 'not_available',
        },
      ],
    } satisfies IBudgetOutlookResponse);
    fixture.detectChanges();
    await fixture.whenStable();
    const text = fixture.nativeElement.textContent.replace(/\s+/g, ' ');

    expect(text).toMatch(/Expected income\s*€2,000\.00/);
    expect(text).toMatch(/Expected commitments\s*€40\.00/);
    expect(text).toMatch(/Expected position\s*€1,960\.00/);
    expect(text).toContain('may describe the same income or commitments');
    expect(text).not.toContain('€999.99 over');
  });

  it('renders unavailable totals and server source failures without summing detail rows', async () => {
    await TestBed.configureTestingModule({
      imports: [SourceOutlookCardComponent],
    }).compileComponents();
    const fixture = TestBed.createComponent(SourceOutlookCardComponent);
    fixture.componentRef.setInput('outlook', {
      fromMonthISO: '2026-09',
      months: 1,
      manualOutlook: [],
      sourceOutlook: {
        sourceStatuses: [
          {
            source: 'calendarius',
            status: 'incomplete',
            reason: 'record_limit',
            sourceID: 'calendarius',
            state: 'incomplete',
            reasons: [{ code: 'record_limit', message: 'record limit' }],
            queryWindow: { fromMonthISO: '2026-09', months: 1 },
            cap: 64,
          },
        ],
        byCurrency: [
          {
            currency: 'EUR',
            recordedActualMinor: 10_000,
            status: 'incomplete',
            months: [
              {
                monthISO: '2026-09',
                recordedActualMinor: 10_000,
                status: 'incomplete',
              },
            ],
            contacts: [],
            assets: [],
          },
        ],
        actualBills: [],
        topExpenses: [],
      },
      details: {
        items: [
          {
            effectID: 'detail-is-not-a-total',
            kind: 'actual',
            resolution: 'not_applicable',
            source: { happeningID: '', occurrenceID: '' },
            owner: {
              extensionID: 'splitus',
              entityType: 'bill',
              entityID: 'bill-1',
              spaceID: 'space-1',
            },
            title: 'Visible detail',
            currency: 'EUR',
            amountMinor: 99_999,
            periodStartDate: '2026-09-01',
            periodEndDate: '2026-09-30',
            attributionStatus: 'complete',
          },
        ],
        nextCursor: 'next',
      },
    } satisfies IBudgetOutlookResponse);
    fixture.detectChanges();
    await fixture.whenStable();
    const text = fixture.nativeElement.textContent.replace(/\s+/g, ' ');

    expect(text).toContain('Some information could not be loaded');
    expect(text).toContain('Some known commitments may be missing');
    expect(text).not.toContain('Read cap');
    expect(text).not.toContain('Server summary');
    expect(text).toContain('Known expected Unavailable');
    expect(text).toContain('Effective known cost Unavailable');
    expect(text).toMatch(/Recorded actual\s*€100\.00/);
    expect(text).toContain(
      'Totals above include all known items in this period',
    );
    expect(text).not.toContain('€999.99 over');
  });

  it('labels current owner attribution as an incomplete historic fallback', async () => {
    await TestBed.configureTestingModule({
      imports: [SourceOutlookCardComponent],
    }).compileComponents();
    const fixture = TestBed.createComponent(SourceOutlookCardComponent);
    fixture.componentRef.setInput('outlook', responseWithEffectFallback());
    fixture.detectChanges();
    await fixture.whenStable();

    expect(fixture.nativeElement.textContent).toContain(
      'historic attribution is incomplete',
    );
  });

  it('asks the member to choose one agreed pricing option', async () => {
    await TestBed.configureTestingModule({
      imports: [SourceOutlookCardComponent],
    }).compileComponents();
    const fixture = TestBed.createComponent(SourceOutlookCardComponent);
    const response = responseWithEffectFallback();
    fixture.componentRef.setInput('outlook', {
      ...response,
      sourceOutlook: {
        ...response.sourceOutlook,
        sourceStatuses: [
          {
            source: 'calendarius',
            status: 'incomplete',
            reason: 'pricing_option_not_selected',
            sourceID: 'calendarius-happenings',
            state: 'partial',
            reasons: [
              {
                code: 'pricing_option_not_selected',
                message: 'pricing_option_not_selected',
              },
            ],
            queryWindow: { fromMonthISO: '2026-09', months: 1 },
            cap: 100,
          },
        ],
      },
    } satisfies IBudgetOutlookResponse);
    fixture.detectChanges();
    await fixture.whenStable();

    expect(fixture.nativeElement.textContent).toContain(
      'Choose the agreed pricing option for activities with more than one price.',
    );
    expect(fixture.nativeElement.textContent).not.toContain(
      'pricing_option_not_selected',
    );
  });

  it('does not render a missing actual summary as zero', async () => {
    await TestBed.configureTestingModule({
      imports: [SourceOutlookCardComponent],
    }).compileComponents();
    const fixture = TestBed.createComponent(SourceOutlookCardComponent);
    fixture.componentRef.setInput('outlook', {
      ...responseWithEffectFallback(),
      details: { items: [] },
      sourceOutlook: {
        sourceStatuses: [],
        actualBills: [],
        topExpenses: [],
        byCurrency: [
          {
            currency: 'EUR',
            status: 'incomplete',
            months: [],
            contacts: [],
            assets: [],
          },
        ],
      },
    } satisfies IBudgetOutlookResponse);
    fixture.detectChanges();
    await fixture.whenStable();
    const text = fixture.nativeElement.textContent.replace(/\s+/g, ' ');

    expect(text).toMatch(/Recorded actual\s*Unavailable/);
    expect(text).not.toContain('€0.00');
  });

  it('renders server-owned receiver income summaries without deriving them from effects', async () => {
    await TestBed.configureTestingModule({
      imports: [SourceOutlookCardComponent],
    }).compileComponents();
    const fixture = TestBed.createComponent(SourceOutlookCardComponent);
    fixture.componentRef.setInput('outlook', {
      ...responseWithEffectFallback(),
      details: { items: [] },
      sourceOutlook: {
        sourceStatuses: [],
        actualBills: [],
        topExpenses: [],
        byCurrency: [
          {
            currency: 'EUR',
            knownExpectedMinor: 0,
            recordedActualMinor: 0,
            effectiveExpenseMinor: 0,
            knownExpectedIncomeMinor: 4_000,
            recordedActualIncomeMinor: 3_900,
            effectiveIncomeMinor: 3_900,
            status: 'complete',
            months: [
              {
                monthISO: '2026-09',
                knownExpectedMinor: 0,
                recordedActualMinor: 0,
                effectiveExpenseMinor: 0,
                knownExpectedIncomeMinor: 4_000,
                recordedActualIncomeMinor: 3_900,
                effectiveIncomeMinor: 3_900,
                status: 'complete',
              },
            ],
            contacts: [
              {
                id: 'teacher',
                knownExpectedMinor: 0,
                recordedActualMinor: 0,
                effectiveExpenseMinor: 0,
                knownExpectedIncomeMinor: 4_000,
                recordedActualIncomeMinor: 3_900,
                effectiveIncomeMinor: 3_900,
                status: 'complete',
                months: [],
              },
            ],
            assets: [],
          },
        ],
      },
    } satisfies IBudgetOutlookResponse);
    fixture.componentRef.setInput('contactNames', { teacher: 'Music teacher' });
    fixture.detectChanges();
    await fixture.whenStable();
    const text = fixture.nativeElement.textContent.replace(/\s+/g, ' ');

    expect(text).toMatch(/Known expected income\s*€40\.00/);
    expect(text).toMatch(/Recorded income\s*€39\.00/);
    expect(text).toMatch(/Effective known income\s*€39\.00/);
    expect(text).toMatch(/2026-09 known income\s*€39\.00/);
    expect(text).toMatch(/Person income · Music teacher\s*€39\.00/);
    expect(text).not.toContain('€100.00');
  });

  it('applies the per-device courtesy mask without changing server totals', async () => {
    await TestBed.configureTestingModule({
      imports: [SourceOutlookCardComponent],
    }).compileComponents();
    const fixture = TestBed.createComponent(SourceOutlookCardComponent);
    fixture.componentRef.setInput('outlook', responseWithEffectFallback());
    fixture.componentRef.setInput(
      'surpriseEffectIDs',
      new Set(['splitus:bill:bill-1']),
    );
    fixture.detectChanges();
    await fixture.whenStable();

    expect(fixture.nativeElement.textContent).toContain('Hidden surprise');
    expect(fixture.nativeElement.textContent).not.toContain('Electricity');
    fixture.componentRef.setInput('revealSurprises', true);
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('Electricity');
  });

  it('renders the server effect amount instead of repeating a monthly target', async () => {
    await TestBed.configureTestingModule({
      imports: [SourceOutlookCardComponent],
    }).compileComponents();
    const fixture = TestBed.createComponent(SourceOutlookCardComponent);
    fixture.componentRef.setInput('spaceID', 'space-1');
    const response = responseWithEffectFallback();
    fixture.componentRef.setInput('outlook', {
      ...response,
      details: {
        items: response.details.items.map((effect) => ({
          ...effect,
          amountMinor: 3_000,
          override: {
            overrideID: 'happening:h-1:price-1',
            currentTargetMinor: 12_000,
            editable: true,
          },
        })),
      },
    });
    fixture.detectChanges();
    await fixture.whenStable();

    expect(fixture.nativeElement.textContent).toContain('€30.00');
    expect(fixture.nativeElement.textContent).not.toContain('€120.00');
  });

  it('opens the owning record while keeping target adjustment separate', async () => {
    await TestBed.configureTestingModule({
      imports: [SourceOutlookCardComponent],
    }).compileComponents();
    const fixture = TestBed.createComponent(SourceOutlookCardComponent);
    fixture.componentRef.setInput('spaceID', 'space-1');
    const response = responseWithEffectFallback();
    fixture.componentRef.setInput('outlook', {
      ...response,
      details: {
        items: response.details.items.map((effect) => ({
          ...effect,
          override: {
            overrideID: 'bill:bill-1',
            currentTargetMinor: 10_000,
            editable: true,
          },
        })),
      },
    });
    const opened: IBudgetSourceEffect[] = [];
    const edited: IBudgetSourceEffect[] = [];
    fixture.componentInstance.openSource.subscribe((effect) =>
      opened.push(effect),
    );
    fixture.componentInstance.editEffect.subscribe((effect) =>
      edited.push(effect),
    );
    fixture.detectChanges();
    await fixture.whenStable();

    const sourceItem = Array.from<HTMLElement>(
      fixture.nativeElement.querySelectorAll('ion-item'),
    ).find((item) => item.textContent.includes('from splitus'));
    expect(sourceItem).toBeDefined();
    if (!sourceItem) throw new Error('source item was not rendered');
    sourceItem.click();
    expect(opened.map((effect) => effect.effectID)).toEqual([
      'splitus:bill:bill-1',
    ]);
    expect(edited).toEqual([]);

    const adjustButton = sourceItem.querySelector('ion-button') as HTMLElement;
    adjustButton.click();
    expect(edited.map((effect) => effect.effectID)).toEqual([
      'splitus:bill:bill-1',
    ]);
    expect(opened).toHaveLength(1);
  });

  it('does not link a source owner from another Space or invent a target seed', async () => {
    await TestBed.configureTestingModule({
      imports: [SourceOutlookCardComponent],
    }).compileComponents();
    const fixture = TestBed.createComponent(SourceOutlookCardComponent);
    const response = responseWithEffectFallback();
    fixture.componentRef.setInput('spaceID', 'space-b');
    fixture.componentRef.setInput('outlook', {
      ...response,
      details: {
        items: response.details.items.map((effect) => ({
          ...effect,
          override: { overrideID: 'bill:bill-1', editable: true },
        })),
      },
    });
    const opened: IBudgetSourceEffect[] = [];
    fixture.componentInstance.openSource.subscribe((effect) =>
      opened.push(effect),
    );
    fixture.detectChanges();
    await fixture.whenStable();

    const sourceItem = Array.from<HTMLElement>(
      fixture.nativeElement.querySelectorAll('ion-item'),
    ).find((item) => item.textContent.includes('from splitus'));
    expect(sourceItem).toBeDefined();
    sourceItem?.click();
    expect(opened).toEqual([]);
    expect(sourceItem?.textContent).toContain('Target adjustment unavailable');
    expect(sourceItem?.querySelector('ion-button')).toBeNull();
  });

  it('enables first-use target adjustment from the server monthly suggestion', async () => {
    await TestBed.configureTestingModule({
      imports: [SourceOutlookCardComponent],
    }).compileComponents();
    const fixture = TestBed.createComponent(SourceOutlookCardComponent);
    const response = responseWithEffectFallback();
    fixture.componentRef.setInput('spaceID', 'space-1');
    fixture.componentRef.setInput('outlook', {
      ...response,
      details: {
        items: response.details.items.map((effect) => ({
          ...effect,
          currency: undefined,
          override: {
            overrideID: 'asset-renewal:asset-1:insurance',
            suggestedTargetMinor: 12_000,
            currency: 'EUR' as const,
            editable: true,
          },
        })),
      },
    });
    const edited: IBudgetSourceEffect[] = [];
    fixture.componentInstance.editEffect.subscribe((effect) =>
      edited.push(effect),
    );
    fixture.detectChanges();
    await fixture.whenStable();

    const button = fixture.nativeElement.querySelector(
      'ion-button',
    ) as HTMLElement;
    expect(button.textContent).toContain('Adjust target');
    button.click();
    expect(edited).toHaveLength(1);
  });

  it('renders server paid, share and asset allocations independently', async () => {
    await TestBed.configureTestingModule({
      imports: [SourceOutlookCardComponent],
    }).compileComponents();
    const fixture = TestBed.createComponent(SourceOutlookCardComponent);
    const response = responseWithEffectFallback();
    const bill = {
      ...response.details.items[0],
      billID: 'bill-1',
      contactShares: [{ id: 'friend', amountMinor: 4_000 }],
      contactPayments: [{ id: 'family', amountMinor: 10_000 }],
      assetShares: [{ id: 'house', amountMinor: 10_000 }],
    };
    fixture.componentRef.setInput('outlook', {
      ...response,
      sourceOutlook: { ...response.sourceOutlook, actualBills: [bill] },
    });
    fixture.componentRef.setInput('contactNames', {
      friend: 'Friendly family',
      family: 'Our family',
    });
    fixture.componentRef.setInput('assetNames', { house: 'Shared house' });
    fixture.detectChanges();
    await fixture.whenStable();
    const text = fixture.nativeElement.textContent.replace(/\s+/g, ' ');

    expect(text).toMatch(/Share · Friendly family\s*€40\.00/);
    expect(text).toMatch(/Paid · Our family\s*€100\.00/);
    expect(text).toMatch(/Asset · Shared house\s*€100\.00/);
  });

  it('renders named parties and server-confirmed settlement without treating repayment as income', async () => {
    await TestBed.configureTestingModule({
      imports: [SourceOutlookCardComponent],
    }).compileComponents();
    const fixture = TestBed.createComponent(SourceOutlookCardComponent);
    const response = responseWithEffectFallback();
    const bill = {
      ...response.details.items[0],
      billID: 'bill-1',
      debtus: {
        status: 'settled' as const,
        obligations: [
          {
            lineID: 'line-1',
            debtorContactID: 'guest',
            creditorContactID: 'owner',
            currency: 'EUR' as const,
            principalAmount: '40.00',
            outstandingAmount: '0.00',
            repaidAmount: '40.00',
            creditAmount: '0.00',
            status: 'settled' as const,
          },
        ],
        settlementTarget: {
          route: 'debtus.source-obligations',
          spaceID: 'space-1',
          sourceNamespace: 'splitus',
          sourceRecordID: 'bill-1',
        },
      },
    };
    fixture.componentRef.setInput('outlook', {
      ...response,
      sourceOutlook: { ...response.sourceOutlook, actualBills: [bill] },
    });
    fixture.componentRef.setInput('contactNames', {
      guest: 'Friendly family',
      owner: 'Our family',
    });
    fixture.detectChanges();
    await fixture.whenStable();
    const text = fixture.nativeElement.textContent.replace(/\s+/g, ' ');

    expect(text).toContain('Friendly family owes Our family');
    expect(text).toContain('Original 40.00 EUR · outstanding 0.00 EUR');
    expect(text).toContain(
      'Settled. Repayment cleared this receivable and is not new income.',
    );
    expect(text).not.toContain('guest owes owner');
  });

  it('renders the server top-expense order without comparing currencies', async () => {
    await TestBed.configureTestingModule({
      imports: [SourceOutlookCardComponent],
    }).compileComponents();
    const fixture = TestBed.createComponent(SourceOutlookCardComponent);
    const response = responseWithEffectFallback();
    const first = { ...response.details.items[0], title: 'EUR server first' };
    const second = {
      ...first,
      effectID: 'gbp-effect',
      title: 'GBP server second',
      currency: 'GBP' as const,
      amountMinor: 1,
    };
    fixture.componentRef.setInput('outlook', {
      ...response,
      sourceOutlook: {
        ...response.sourceOutlook,
        topExpenses: [first, second],
      },
    });
    fixture.detectChanges();
    await fixture.whenStable();
    const text = fixture.nativeElement.textContent;

    expect(text.indexOf('EUR server first')).toBeLessThan(
      text.indexOf('GBP server second'),
    );
  });

  it('explains scheduled occurrence evidence as applying to the outlook window', async () => {
    await TestBed.configureTestingModule({
      imports: [SourceOutlookCardComponent],
    }).compileComponents();
    const fixture = TestBed.createComponent(SourceOutlookCardComponent);
    const response = responseWithEffectFallback();
    fixture.componentRef.setInput('outlook', {
      ...response,
      months: 3,
      details: {
        items: response.details.items.map((effect) => ({
          ...effect,
          occurrenceProvenance: {
            scheduledCount: 12,
            canceledCount: 1,
            adjustedCount: 2,
            priceQuantity: 1,
            estimateBasis: 'owner_issued_occurrences' as const,
            status: 'incomplete' as const,
            stableOccurrenceIDs: ['slot-1@2026-09-02'],
            uncertainties: [
              {
                code: 'cancellation_financial_effect_unknown' as const,
                occurrenceID: 'slot-1@2026-09-02',
              },
            ],
          },
        })),
      },
    } satisfies IBudgetOutlookResponse);
    fixture.detectChanges();
    await fixture.whenStable();
    const text = fixture.nativeElement.textContent.replace(/\s+/g, ' ');

    expect(text).toContain(
      'Across this 3 month outlook window: 12 scheduled occurrences × price quantity 1',
    );
    expect(text).toContain('2 date adjustments');
    expect(text).toContain(
      '1 marked canceled; whether the fee changes is unknown',
    );
    expect(text).toContain('Some occurrence details are incomplete');
    expect(text).not.toContain('this occurrence has 12');
  });
});

function responseWithEffectFallback(): IBudgetOutlookResponse {
  return {
    fromMonthISO: '2026-09',
    months: 1,
    manualOutlook: [],
    sourceOutlook: {
      sourceStatuses: [],
      byCurrency: [],
      actualBills: [],
      topExpenses: [],
    },
    details: {
      items: [
        {
          effectID: 'splitus:bill:bill-1',
          kind: 'actual',
          resolution: 'reconciled',
          source: { happeningID: 'h-1', occurrenceID: 'month:2026-09' },
          owner: {
            extensionID: 'splitus',
            entityType: 'bill',
            entityID: 'bill-1',
            spaceID: 'space-1',
          },
          title: 'Electricity',
          currency: 'EUR',
          amountMinor: 10_000,
          periodStartDate: '2026-09-01',
          periodEndDate: '2026-09-30',
          attributionStatus: 'incomplete',
          sourceAttributionBasis: 'current_owner_fallback',
        },
      ],
    },
  };
}
