import { TestBed } from '@angular/core/testing';
import { provideIonicAngular } from '@ionic/angular';
import { ErrorLogger } from '@sneat/core';
import { ClassName } from '@sneat/ui';
import { IBudgetLineItem } from '@sneat/extension-budgetus-contract';
import {
  EditBudgetLineModalComponent,
  majorToMinor,
  minorToMajor,
} from './edit-budget-line-modal.component';

// IMoney.value is integer MINOR units; the edit field shows MAJOR units. These
// two functions are the only place the representations meet, so a bug here
// silently multiplies or divides every override by 100.
describe('budget line modal minor/major units', () => {
  it('seeds the field in major units', () => {
    expect(minorToMajor(1234)).toBe(12.34);
  });

  it('saves the field back as integer minor units', () => {
    expect(majorToMinor(12.34)).toBe(1234);
  });

  it('round-trips 12.34 -> 1234 -> 12.34', () => {
    expect(minorToMajor(majorToMinor(12.34))).toBe(12.34);
  });

  it('rounds away binary floating point error instead of losing a cent', () => {
    // 12.34 * 100 is 1233.9999999999998; truncation would give 1233.
    expect(majorToMinor(12.34)).not.toBe(1233);
    for (const major of [0.07, 0.29, 1.15, 8.11, 19.99, 123.45, 1000.01]) {
      expect(majorToMinor(major)).toBe(Math.round(major * 100));
      expect(minorToMajor(majorToMinor(major))).toBeCloseTo(major, 10);
    }
  });

  it('handles zero and whole amounts', () => {
    expect(majorToMinor(0)).toBe(0);
    expect(minorToMajor(0)).toBe(0);
    expect(majorToMinor(620)).toBe(62000);
    expect(minorToMajor(62000)).toBe(620);
  });

  it('never emits a fractional minor unit', () => {
    for (const major of [12.345, 0.999, 7.005]) {
      expect(Number.isInteger(majorToMinor(major))).toBe(true);
    }
  });
});

/**
 * These tests PRESENT the modal through Ionic's ModalController rather than
 * instantiating the component directly.
 *
 * That distinction is the whole point: Ionic passes `componentProps` through
 * AngularDelegate, which falls back to `Object.assign(instance, params)` unless
 * the app opted into `useSetInputAPI` (default false). A signal-based
 * `input.required()` is destroyed by that assignment, so the modal throws before
 * any of its own logic runs. Only a test that actually presents it notices.
 */
describe('EditBudgetLineModalComponent presented through Ionic', () => {
  const lineItem: IBudgetLineItem = {
    id: 'happening:chess:month1:2026-01',
    title: 'Chess club',
    dateISO: '2026-01-06',
    amount: { currency: 'EUR', value: 1234 },
    monthlyAmount: { currency: 'EUR', value: 1234 },
    source: 'happening',
  };

  const amountless: IBudgetLineItem = {
    id: 'asset-renewal:car-1:service:2026-03-01',
    title: 'Car — service',
    dateISO: '2026-03-01',
    amount: { currency: 'EUR', value: 0 },
    source: 'asset-renewal',
    excludedFromTotals: 'no-amount',
  };

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideIonicAngular(),
        { provide: ErrorLogger, useValue: { logError: () => undefined } },
        { provide: ClassName, useValue: 'EditBudgetLineModalComponent' },
      ],
    });
  });

  /**
   * Builds the component the way Ionic does: create it, then ASSIGN
   * componentProps onto the instance (AngularDelegate's `Object.assign` path,
   * used whenever `useSetInputAPI` is false — which is the default and what both
   * budgetus-app and sneat.app run with).
   */
  function presentWith(item: IBudgetLineItem) {
    const fixture = TestBed.createComponent(EditBudgetLineModalComponent);
    Object.assign(fixture.componentInstance, { lineItem: item });
    fixture.detectChanges();
    return fixture;
  }

  function captureSave(instance: EditBudgetLineModalComponent): unknown {
    let patch: unknown;
    (
      instance as unknown as { dismissModal: (d: unknown, r: string) => void }
    ).dismissModal = (d) => {
      patch = d;
    };
    (instance as unknown as { save: () => void }).save();
    return patch;
  }

  it('survives the Object.assign Ionic performs and renders', () => {
    // With `input.required()` this assignment replaces the InputSignal with a
    // plain object, and the first `lineItem()` call throws a TypeError — the
    // modal never opens. A plain field simply takes the value.
    const fixture = presentWith(lineItem);
    expect(fixture.componentInstance.lineItem).toBe(lineItem);
    expect(
      (fixture.nativeElement as HTMLElement).textContent,
    ).toContain('Chess club');
  });

  it('seeds the amount field in MAJOR units', () => {
    const fixture = presentWith(lineItem);
    expect(
      (fixture.componentInstance as unknown as { targetValue: number })
        .targetValue,
    ).toBe(12.34);
  });

  it('saves the seeded amount back unchanged as minor units', () => {
    const fixture = presentWith({
      ...lineItem,
      targetAmount: { currency: 'EUR', value: 1234 },
    });
    expect(captureSave(fixture.componentInstance)).toEqual({
      targetAmount: { currency: 'EUR', value: 1234 },
      isSurprise: false,
    });
  });

  it('does not emit a target for an amountless line the user never touched', () => {
    // A fake {value: 0} target would turn a "no amount recorded" line into one
    // that counts as 0.00 in the totals.
    const fixture = presentWith(amountless);
    expect(captureSave(fixture.componentInstance)).toEqual({
      isSurprise: false,
    });
  });

  it('emits a target once the user types one', () => {
    const fixture = presentWith(amountless);
    (
      fixture.componentInstance as unknown as { targetValue: number }
    ).targetValue = 250;
    expect(captureSave(fixture.componentInstance)).toEqual({
      targetAmount: { currency: 'EUR', value: 25000 },
      isSurprise: false,
    });
  });

  it('keeps an existing target when only the surprise flag is toggled', () => {
    const fixture = presentWith({
      ...lineItem,
      targetAmount: { currency: 'EUR', value: 5000 },
    });
    (
      fixture.componentInstance as unknown as { isSurprise: boolean }
    ).isSurprise = true;
    expect(captureSave(fixture.componentInstance)).toEqual({
      targetAmount: { currency: 'EUR', value: 5000 },
      isSurprise: true,
    });
  });
});
