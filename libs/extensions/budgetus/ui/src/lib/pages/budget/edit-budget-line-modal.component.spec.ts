import {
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
    // A pile of amounts that are not exactly representable in binary.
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
