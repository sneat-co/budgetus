import { describe, expect, it } from 'vitest';
import { allocateEntryAmount } from './entry-allocation';

describe('allocateEntryAmount', () => {
  it('preserves weighted proportions with deterministic exact remainders', () => {
    expect(
      allocateEntryAmount(
        121,
        ['a', 'b'],
        [
          { id: 'a', amountMinor: 70 },
          { id: 'b', amountMinor: 30 },
        ],
      ),
    ).toEqual([
      { id: 'a', amountMinor: 85 },
      { id: 'b', amountMinor: 36 },
    ]);
  });
});
