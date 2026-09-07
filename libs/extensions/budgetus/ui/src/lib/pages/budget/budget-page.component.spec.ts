import { describe, expect, it } from 'vitest';
import {
  BudgetPageComponent,
  contactNames,
  courtesyEffectIDs,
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
    // openEditLineItemModal awaits modalCtrl.create() and modal.present()
    // before it calls onWillDismiss() and captures `dismiss` — each of those
    // awaits costs its own microtask tick, so a single `await
    // Promise.resolve()` is not reliably enough ticks to observe `dismiss`
    // assigned (flaky under CI scheduling). Poll microtasks until it is.
    while (!dismiss) {
      await Promise.resolve();
    }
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

describe('courtesyEffectIDs', () => {
  it('maps local flags through server override identity without inspecting money', () => {
    const effect = {
      effectID: 'server-effect',
      kind: 'expected' as const,
      resolution: 'expected',
      source: { happeningID: 'h-1', occurrenceID: 'month:2026-09' },
      owner: {
        extensionID: 'calendarius',
        entityType: 'happening',
        entityID: 'h-1',
        spaceID: 'space-1',
      },
      override: { overrideID: 'happening:h-1:price-1', editable: true },
      title: 'Gift class',
      periodStartDate: '2026-09-01',
      periodEndDate: '2026-09-30',
      attributionStatus: 'complete',
    };

    expect([
      ...courtesyEffectIDs(
        { 'happening:h-1:price-1': true },
        [effect],
      ),
    ]).toEqual(['server-effect']);
    expect([
      ...courtesyEffectIDs(
        { 'happening:h-1:price-1': false },
        [{ ...effect, amountMinor: 99_999 }],
      ),
    ]).toEqual([]);
  });
});
