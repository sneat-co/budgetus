import { happeningBudgetLineID } from '@sneat/extension-budgetus-contract';
import {
  happeningSeriesOverrideKey,
  overrideKeyForLineID,
} from './budget-override-keys';

describe('happeningSeriesOverrideKey', () => {
  it('builds a three-segment key with no month', () => {
    expect(happeningSeriesOverrideKey('hap1', 'single1')).toBe(
      'happening:hap1:single1',
    );
  });

  it('is exactly the prefix of every month line the price produces', () => {
    // This is the relationship the whole feature rests on. If the contract's
    // line-id helper ever changes shape, this fails here rather than silently
    // detaching every saved target from its line.
    const key = happeningSeriesOverrideKey('hap1', 'single1');
    for (const monthISO of ['2026-01', '2026-02', '2026-12']) {
      expect(happeningBudgetLineID('hap1', 'single1', monthISO)).toBe(
        `${key}:${monthISO}`,
      );
    }
  });

  it('keeps two prices on one happening apart', () => {
    expect(happeningSeriesOverrideKey('hap1', 'single1')).not.toBe(
      happeningSeriesOverrideKey('hap1', 'month1'),
    );
  });
});

describe('overrideKeyForLineID', () => {
  it('drops the month from a happening line id', () => {
    expect(overrideKeyForLineID('happening:hap1:single1:2026-01')).toBe(
      'happening:hap1:single1',
    );
  });

  it('maps every month of one series onto one key', () => {
    const keys = ['2026-01', '2026-02', '2026-03'].map((monthISO) =>
      overrideKeyForLineID(happeningBudgetLineID('hap1', 'single1', monthISO)),
    );
    expect(new Set(keys).size).toBe(1);
  });

  it('leaves an asset renewal line id alone', () => {
    // A renewal id has four segments too, but it is not a happening: it already
    // names one event that happens once, so it is already at series level.
    const id = 'asset-renewal:car-1:insurance:2026-03-01';
    expect(overrideKeyForLineID(id)).toBe(id);
  });

  it('leaves an id of an unknown shape alone', () => {
    expect(overrideKeyForLineID('subscription:netflix')).toBe(
      'subscription:netflix',
    );
  });

  it('is idempotent — a key passed back in comes out unchanged', () => {
    const key = overrideKeyForLineID('happening:hap1:single1:2026-01');
    expect(overrideKeyForLineID(key)).toBe(key);
  });

  it('does not truncate a happening id that is not four segments', () => {
    expect(overrideKeyForLineID('happening:hap1')).toBe('happening:hap1');
    expect(overrideKeyForLineID('happening:hap1:single1:2026-01:extra')).toBe(
      'happening:hap1:single1:2026-01:extra',
    );
  });

  it('does not treat a merely happening-ish prefix as a happening', () => {
    expect(overrideKeyForLineID('happenings:a:b:c')).toBe('happenings:a:b:c');
  });
});
