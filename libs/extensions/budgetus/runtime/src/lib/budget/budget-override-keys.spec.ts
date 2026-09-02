import { happeningBudgetLineID } from '@sneat/extension-budgetus-contract';
import {
  assertStorableOverrideKey,
  happeningSeriesOverrideKey,
  overrideKeyForLineID,
  overrideKeyProblem,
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

describe('overrideKeyProblem', () => {
  it('accepts the key shapes both stores actually write', () => {
    for (const key of [
      'happening:hap1:month1',
      'asset-renewal:car-1:insurance:2026-03-01',
      'subscription:netflix',
    ]) {
      expect(overrideKeyProblem(key)).toBeUndefined();
    }
  });

  it('rejects a happening id or price id containing the separator', () => {
    // ":" is the separator, so such a key is ambiguous: overrideKeyForLineID
    // cannot find the month boundary. Left unchecked it degrades to a per-month
    // override against localStorage and to an opaque 400 against the backend —
    // two different wrong behaviours for one cause, neither explained.
    const problem = overrideKeyProblem('happening:hap:1:month1');
    expect(problem).toBeDefined();
    expect(problem).toContain('contains a ":"');
  });

  it('rejects a key that cannot be a document id', () => {
    expect(overrideKeyProblem('asset-renewal:a/b:insurance:2026-03-01')).toContain(
      '"/"',
    );
  });

  it('rejects an empty key', () => {
    expect(overrideKeyProblem('')).toBeDefined();
  });
});

describe('assertStorableOverrideKey', () => {
  it('says nothing for a storable key', () => {
    expect(() =>
      assertStorableOverrideKey('happening:hap1:month1'),
    ).not.toThrow();
  });

  it('throws a message naming the real cause', () => {
    expect(() => assertStorableOverrideKey('happening:hap:1:month1')).toThrow(
      /contains a ":"/,
    );
  });
});
