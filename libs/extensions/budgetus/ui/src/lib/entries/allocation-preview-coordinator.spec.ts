import { describe, expect, it } from 'vitest';
import { AllocationPreviewCoordinator } from './allocation-preview-coordinator';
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
});
