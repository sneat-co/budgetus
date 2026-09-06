import {
  IPreviewBudgetEntryAllocationsRequest,
  IPreviewBudgetEntryAllocationsResponse,
} from './budget-entry';

export type AllocationPreviewState = 'idle' | 'pending' | 'ready' | 'failed';

export class AllocationPreviewCoordinator {
  private generation = 0;
  private key = '';
  private response?: IPreviewBudgetEntryAllocationsResponse;
  state: AllocationPreviewState = 'idle';

  begin(request: IPreviewBudgetEntryAllocationsRequest): number {
    this.generation += 1;
    this.key = allocationPreviewKey(request);
    this.response = undefined;
    this.state = 'pending';
    return this.generation;
  }

  resolve(
    generation: number,
    request: IPreviewBudgetEntryAllocationsRequest,
    response: IPreviewBudgetEntryAllocationsResponse,
  ): boolean {
    if (
      generation !== this.generation ||
      allocationPreviewKey(request) !== this.key
    )
      return false;
    this.response = response;
    this.state = 'ready';
    return true;
  }

  reject(
    generation: number,
    request: IPreviewBudgetEntryAllocationsRequest,
  ): boolean {
    if (
      generation !== this.generation ||
      allocationPreviewKey(request) !== this.key
    )
      return false;
    this.response = undefined;
    this.state = 'failed';
    return true;
  }

  current(
    request: IPreviewBudgetEntryAllocationsRequest,
  ): IPreviewBudgetEntryAllocationsResponse | undefined {
    return this.state === 'ready' && allocationPreviewKey(request) === this.key
      ? this.response
      : undefined;
  }

  invalidate(): void {
    this.generation += 1;
    this.key = '';
    this.response = undefined;
    this.state = 'idle';
  }
}

export function allocationPreviewKey(
  request: IPreviewBudgetEntryAllocationsRequest,
): string {
  const allocations = (
    values: readonly { id: string; amountMinor: number }[] | undefined,
  ) => [...(values ?? [])].sort((a, b) => a.id.localeCompare(b.id));
  return JSON.stringify({
    ...request,
    contactIDs: [...(request.contactIDs ?? [])].sort(),
    assetIDs: [...(request.assetIDs ?? [])].sort(),
    intent: request.intent
      ? {
          previousAmountMinor: request.intent.previousAmountMinor,
          contacts: allocations(request.intent.contacts),
          assets: allocations(request.intent.assets),
        }
      : undefined,
  });
}
