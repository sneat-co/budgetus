import { describe, expect, it } from 'vitest';
import { canManageBudgetEntries } from './budget-entry';
import { formatMinorAmount, parseMajorAmountToMinor } from './money-input';

describe('Budget entry input', () => {
  it('allows only roles trusted by the write endpoint', () => {
    expect(canManageBudgetEntries(['member', 'creator'])).toBe(false);
    expect(canManageBudgetEntries(['member', 'admin'])).toBe(true);
    expect(canManageBudgetEntries(['owner'])).toBe(true);
  });

  it('parses exact decimal input without implicit rounding', () => {
    expect(formatMinorAmount(Number.MAX_SAFE_INTEGER)).toBe(
      '90071992547409.91',
    );
    expect(
      parseMajorAmountToMinor(formatMinorAmount(Number.MAX_SAFE_INTEGER)),
    ).toBe(Number.MAX_SAFE_INTEGER);
    expect(() => parseMajorAmountToMinor('12.345')).toThrow('at most 2');
    expect(() => parseMajorAmountToMinor('90071992547410.00')).toThrow(
      'safe integer',
    );
  });
});
