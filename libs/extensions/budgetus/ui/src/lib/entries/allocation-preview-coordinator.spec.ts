import { describe, expect, it } from 'vitest';
import {
  AllocationPreviewCoordinator,
  allocationPreviewKey,
} from './allocation-preview-coordinator';
import {
  IPreviewBudgetEntryAllocationsRequest,
  IPreviewBudgetEntryAllocationsResponse,
} from './budget-entry';

const request = (
  amountMinor: number,
  spaceID = 'space-a',
): IPreviewBudgetEntryAllocationsRequest => ({
  spaceID,
  entryID: 'entry',
  expectedRevision: 1,
  amountMinor,
  currency: 'EUR',
  contactIDs: ['b', 'a'],
});
const response = (
  amountMinor: number,
): IPreviewBudgetEntryAllocationsResponse => ({
  entryID: 'entry',
  basedOnRevision: 1,
  amountMinor,
  currency: 'EUR',
  allocations: { contacts: [{ id: 'a', amountMinor }] },
  strategies: { contacts: 'equal', assets: 'none' },
});

describe('AllocationPreviewCoordinator', () => {
  it('ignores an older response after a newer amount starts', () => {
    const coordinator = new AllocationPreviewCoordinator();
    const oldRequest = request(100);
    const oldGeneration = coordinator.begin(oldRequest);
    const currentRequest = request(121);
    const currentGeneration = coordinator.begin(currentRequest);
    expect(coordinator.resolve(oldGeneration, oldRequest, response(100))).toBe(
      false,
    );
    expect(
      coordinator.resolve(currentGeneration, currentRequest, response(121)),
    ).toBe(true);
    expect(coordinator.current(currentRequest)?.amountMinor).toBe(121);
  });

  it('invalidates a late response when the Space changes', () => {
    const coordinator = new AllocationPreviewCoordinator();
    const oldRequest = request(100);
    const generation = coordinator.begin(oldRequest);
    coordinator.invalidate();
    expect(coordinator.resolve(generation, oldRequest, response(100))).toBe(
      false,
    );
    expect(coordinator.current(request(100, 'space-b'))).toBeUndefined();
  });

  it('returns a proposal only for the exact current draft', () => {
    const coordinator = new AllocationPreviewCoordinator();
    const current = request(100);
    const generation = coordinator.begin(current);
    coordinator.resolve(generation, current, response(100));
    expect(
      coordinator.current({ ...current, currency: 'GBP' }),
    ).toBeUndefined();
    expect(
      coordinator.current({ ...current, contactIDs: ['a', 'c'] }),
    ).toBeUndefined();
  });

  it('keeps a failed current preview unavailable for save', () => {
    const coordinator = new AllocationPreviewCoordinator();
    const current = request(100);
    const generation = coordinator.begin(current);
    expect(coordinator.reject(generation, current)).toBe(true);
    expect(coordinator.state).toBe('failed');
    expect(coordinator.current(current)).toBeUndefined();
  });

  it('keeps the original equal weighting intent across successive amount edits', () => {
    const coordinator = new AllocationPreviewCoordinator();
    const requestForThree = {
      ...request(3),
      intent: coordinator.weightingIntentFor(['a', 'b'], []),
    };
    const generationForThree = coordinator.begin(requestForThree);
    coordinator.resolve(generationForThree, requestForThree, {
      ...response(3),
      allocations: {
        contacts: [
          { id: 'a', amountMinor: 2 },
          { id: 'b', amountMinor: 1 },
        ],
      },
    });
    // The rounded [2, 1] response is never promoted to user intent. A direct
    // equal split at 4 and a successive 3 -> 4 edit send the same no-intent
    // request and therefore receive the same server proposal.
    const requestForFour = {
      ...request(4),
      intent: coordinator.weightingIntentFor(['a', 'b'], []),
    };
    expect(requestForFour.intent).toBeUndefined();
    const generationForFour = coordinator.begin(requestForFour);
    coordinator.resolve(generationForFour, requestForFour, {
      ...response(4),
      allocations: {
        contacts: [
          { id: 'a', amountMinor: 2 },
          { id: 'b', amountMinor: 2 },
        ],
      },
    });
    expect(coordinator.current(requestForFour)?.allocations.contacts).toEqual([
      { id: 'a', amountMinor: 2 },
      { id: 'b', amountMinor: 2 },
    ]);
  });

  it('preserves persisted unequal ratios and correlates them in every request', () => {
    const persisted = {
      previousAmountMinor: 100,
      contacts: [
        { id: 'a', amountMinor: 70 },
        { id: 'b', amountMinor: 30 },
      ],
    } as const;
    const coordinator = new AllocationPreviewCoordinator();
    coordinator.setWeightingIntent(persisted);
    const first = {
      ...request(121),
      intent: coordinator.weightingIntentFor(['a', 'b'], []),
    };
    const generation = coordinator.begin(first);
    coordinator.resolve(generation, first, {
      ...response(121),
      allocations: {
        contacts: [
          { id: 'a', amountMinor: 85 },
          { id: 'b', amountMinor: 36 },
        ],
      },
    });
    const successive = {
      ...request(143),
      intent: coordinator.weightingIntentFor(['a', 'b'], []),
    };
    expect(first.intent).toEqual(persisted);
    expect(successive.intent).toEqual(persisted);
    expect(allocationPreviewKey(first)).not.toBe(
      allocationPreviewKey({
        ...first,
        intent: {
          previousAmountMinor: 121,
          contacts: [
            { id: 'a', amountMinor: 85 },
            { id: 'b', amountMinor: 36 },
          ],
        },
      }),
    );
  });
});
