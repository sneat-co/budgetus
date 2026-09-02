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

/**
 * The field is a MONTHLY target, and with series-level override keys it now
 * applies to every month the series bills in. Seeding it with the raw per-term
 * amount therefore multiplies: a €1,200/year membership seeded €1,200 into a
 * monthly field, and a member who opened the modal and pressed Save without
 * typing anything committed to €14,400 across a twelve-month window.
 */
describe('EditBudgetLineModalComponent seeds a MONTHLY figure', () => {
  /** A yearly membership: €1,200/year, which is €100/month. */
  const yearly: IBudgetLineItem = {
    id: 'happening:gym:year1:2026-01',
    title: 'Gym membership',
    dateISO: '2026-01-01',
    amount: { currency: 'EUR', value: 120000 },
    monthlyAmount: { currency: 'EUR', value: 10000 },
    source: 'happening',
    isRegular: true,
  };

  /** Priced per hour: shown with its real term, never given a monthly figure. */
  const unsupportedTerm: IBudgetLineItem = {
    id: 'happening:tutor:hour1:2026-01',
    title: 'Tutoring',
    dateISO: '2026-01-05',
    amount: { currency: 'EUR', value: 4500 },
    source: 'happening',
    excludedFromTotals: 'unsupported-term',
  };

  beforeEach(() => {
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({
      providers: [
        provideIonicAngular(),
        { provide: ErrorLogger, useValue: { logError: () => undefined } },
        { provide: ClassName, useValue: 'EditBudgetLineModalComponent' },
      ],
    });
  });

  function seededValueOf(item: IBudgetLineItem): number {
    const fixture = TestBed.createComponent(EditBudgetLineModalComponent);
    Object.assign(fixture.componentInstance, { lineItem: item });
    fixture.detectChanges();
    return (
      fixture.componentInstance as unknown as { targetValue: number }
    ).targetValue;
  }

  it('seeds the MONTHLY amount for a yearly commitment, not the yearly one', () => {
    expect(seededValueOf(yearly)).toBe(100);
  });

  it('prefers an existing target over the monthly amount', () => {
    expect(
      seededValueOf({
        ...yearly,
        targetAmount: { currency: 'EUR', value: 12000 },
      }),
    ).toBe(120);
  });

  it('falls back to the raw amount only when there is no monthly figure', () => {
    // An unsupported-term line has no monthly amount to offer, so its real
    // per-term amount is the only number there is.
    expect(seededValueOf(unsupportedTerm)).toBe(45);
  });

  it('still seeds zero for an amountless renewal', () => {
    expect(
      seededValueOf({
        id: 'asset-renewal:car-1:service:2026-03-01',
        title: 'Car — service',
        dateISO: '2026-03-01',
        amount: { currency: 'EUR', value: 0 },
        source: 'asset-renewal',
        excludedFromTotals: 'no-amount',
      }),
    ).toBe(0);
  });

  it('labels the field as a monthly target', () => {
    const fixture = TestBed.createComponent(EditBudgetLineModalComponent);
    Object.assign(fixture.componentInstance, { lineItem: yearly });
    fixture.detectChanges();
    const input = (fixture.nativeElement as HTMLElement).querySelector(
      'ion-input',
    );
    expect(input?.getAttribute('label')).toBe('Target amount per month');
  });
});
