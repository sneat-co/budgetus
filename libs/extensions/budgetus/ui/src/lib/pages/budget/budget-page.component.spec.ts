import { describe, expect, it } from 'vitest';
import {
  BudgetPageComponent,
  budgetProjectionResolutionMessage,
  contactNames,
  resolvedLineItemIDs,
  surpriseEffectIDs,
} from './budget-page.component';

describe('BudgetPage override lifecycle', () => {
  it('seeds first-use editing from the authoritative server monthly suggestion', () => {
    let opened: unknown;
    const component = Object.create(BudgetPageComponent.prototype) as {
      openEditLineItemModal: (item: unknown) => Promise<void>;
      editSourceEffect: (effect: unknown) => void;
      presentToast: () => Promise<void>;
    };
    component.openEditLineItemModal = async (item: unknown) => {
      opened = item;
    };
    component.presentToast = async () => undefined;

    component.editSourceEffect({
      effectID: 'calendar-effect',
      kind: 'expected',
      resolution: 'expected',
      source: { happeningID: 'h-1', occurrenceID: 'o-1' },
      owner: {
        extensionID: 'calendarius',
        entityType: 'happening',
        entityID: 'h-1',
        spaceID: 'space-1',
      },
      override: {
        overrideID: 'happening:h-1:price-1',
        suggestedTargetMinor: 4_000,
        currency: 'EUR',
        editable: true,
      },
      title: 'Music lessons',
      amountMinor: 1_500,
      periodStartDate: '2026-09-01',
      periodEndDate: '2026-09-30',
      attributionStatus: 'complete',
    });

    expect(opened).toMatchObject({
      id: 'happening:h-1:price-1',
      amount: { currency: 'EUR', value: 4_000 },
      monthlyAmount: { currency: 'EUR', value: 4_000 },
    });
    expect(opened).not.toMatchObject({
      amount: { value: 1_500 },
    });
  });

  it('does not save a modal result into a different Space', async () => {
    let currentSpaceID = 'space-a';
    let dismiss!: (result: { data: unknown; role: string }) => void;
    const saved: unknown[] = [];
    const toasts: string[] = [];
    const component = Object.create(BudgetPageComponent.prototype) as {
      $spaceID: () => string;
      $revealSurprises: () => boolean;
      modalCtrl: {
        create: () => Promise<{
          present: () => Promise<void>;
          onWillDismiss: () => Promise<{ data: unknown; role: string }>;
        }>;
      };
      budgetusService: { setOverride: (...args: unknown[]) => Promise<void> };
      presentToast: (message: string) => Promise<void>;
      openEditLineItemModal: (item: unknown) => Promise<void>;
    };
    component.$spaceID = () => currentSpaceID;
    component.$revealSurprises = () => true;
    component.modalCtrl = {
      create: async () => ({
        present: async () => undefined,
        onWillDismiss: () =>
          new Promise((resolve) => {
            dismiss = resolve;
          }),
      }),
    };
    component.budgetusService = {
      setOverride: async (...args: unknown[]) => {
        saved.push(args);
      },
    };
    component.presentToast = async (message: string) => {
      toasts.push(message);
    };

    const editing = component.openEditLineItemModal({
      id: 'happening:h-1:price-1',
      title: 'Lessons',
      source: 'happening',
      dateISO: '2026-09-01',
      amount: { currency: 'EUR', value: 4_000 },
    });
    await Promise.resolve();
    currentSpaceID = 'space-b';
    dismiss({
      role: 'save',
      data: { targetAmount: { currency: 'EUR', value: 4_000 } },
    });
    await editing;

    expect(saved).toEqual([]);
    expect(toasts).toContain(
      'Space changed while editing. Your changes were not saved.',
    );
  });
});

describe('BudgetPage helpers', () => {
  it('names shared bill participants from Space contacts', () => {
    expect(
      contactNames([
        {
          id: 'alice',
          brief: {
            type: 'person',
            shortTitle: 'Alice',
            title: 'Alice Example',
          },
        },
        {
          id: 'bob',
          brief: { type: 'person', shortTitle: ' ', title: 'Bob Example' },
        },
      ]),
    ).toEqual({ alice: 'Alice', bob: 'Bob Example' });
  });

  it('keeps a stable identifier when a Space contact has no display title', () => {
    expect(
      contactNames([{ id: 'contact-1', brief: { type: 'person' } }]),
    ).toEqual({ 'contact-1': 'contact-1' });
  });
});

describe('surpriseEffectIDs', () => {
  it('correlates courtesy flags to authoritative happening effects', () => {
    const ids = surpriseEffectIDs(
      {
        window: { fromMonthISO: '2026-09', months: 1 },
        excludedItems: [],
        byCurrency: [
          {
            currency: 'EUR',
            windowTotal: { currency: 'EUR', value: 100 },
            regularMonthlyTotal: { currency: 'EUR', value: 100 },
            mostExpensiveMonthISO: '2026-09',
            byMonth: [
              {
                monthISO: '2026-09',
                total: { currency: 'EUR', value: 100 },
                items: [
                  {
                    id: 'legacy-month-line',
                    title: 'Gift class',
                    dateISO: '2026-09-01',
                    amount: { currency: 'EUR', value: 100 },
                    source: 'happening',
                    happeningID: 'h-1',
                    priceID: 'price-1',
                    isSurprise: true,
                  },
                ],
              },
            ],
            byMember: [],
          },
        ],
      },
      [
        {
          effectID: 'server-effect',
          kind: 'expected',
          resolution: 'expected',
          source: {
            happeningID: 'h-1',
            occurrenceID: 'month:2026-09',
            priceID: 'price-1',
          },
          owner: {
            extensionID: 'calendarius',
            entityType: 'happening',
            entityID: 'h-1',
            spaceID: 'space-1',
          },
          title: 'Gift class',
          periodStartDate: '2026-09-01',
          periodEndDate: '2026-09-30',
          attributionStatus: 'complete',
        },
      ],
    );
    expect([...ids]).toEqual(['server-effect']);
  });
});

describe('budgetProjectionResolutionMessage', () => {
  it('explains that only an exact source match replaces expected cost', () => {
    expect(
      budgetProjectionResolutionMessage({
        state: 'matched',
        affectedLineItemIDs: ['calendar:utility:2026-09'],
        replacedExpectedAmount: { currency: 'EUR', value: 12000 },
      }),
    ).toContain('actual replaces that expectation');
  });

  it.each(['unmatched', 'ambiguous'] as const)(
    'does not claim replacement for an %s bill',
    (state) => {
      expect(budgetProjectionResolutionMessage({ state })).toContain(
        'No expectation was replaced',
      );
    },
  );
});

describe('resolvedLineItemIDs', () => {
  it('locks only lines replaced through an exact source match', () => {
    expect([
      ...resolvedLineItemIDs([
        {
          projectionResolution: {
            state: 'matched',
            affectedLineItemIDs: ['expected-september'],
          },
        },
        {
          projectionResolution: {
            state: 'ambiguous',
            affectedLineItemIDs: ['still-expected'],
          },
        },
      ]),
    ]).toEqual(['expected-september']);
  });
});
