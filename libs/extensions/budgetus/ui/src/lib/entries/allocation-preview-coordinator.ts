import {
  IPreviewBudgetEntryAllocationsRequest,
  IPreviewBudgetEntryAllocationsResponse,
} from './budget-entry';

export type AllocationPreviewState = 'idle' | 'pending' | 'ready' | 'failed';

export class AllocationPreviewCoordinator {
  private generation = 0;
  private key = '';
  private response?: IPreviewBudgetEntryAllocationsResponse;
  private weightingIntent?: IPreviewBudgetEntryAllocationsRequest['intent'];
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

  setWeightingIntent(
    intent: IPreviewBudgetEntryAllocationsRequest['intent'] | undefined,
  ): void {
    this.weightingIntent = intent;
  }

  clearWeightingIntent(): void {
    this.weightingIntent = undefined;
  }

  weightingIntentFor(
    contactIDs: readonly string[],
    assetIDs: readonly string[],
  ): IPreviewBudgetEntryAllocationsRequest['intent'] | undefined {
    return allocationIntentForSelected(
      this.weightingIntent,
      contactIDs,
      assetIDs,
    );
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

export function allocationIntentForSelected(
  intent: IPreviewBudgetEntryAllocationsRequest['intent'] | undefined,
  contactIDs: readonly string[],
  assetIDs: readonly string[],
): IPreviewBudgetEntryAllocationsRequest['intent'] | undefined {
  if (!intent) return undefined;
  const contacts = sameAllocationIDs(contactIDs, intent.contacts)
    ? intent.contacts
    : undefined;
  const assets = sameAllocationIDs(assetIDs, intent.assets)
    ? intent.assets
    : undefined;
  return contacts?.length || assets?.length
    ? {
        previousAmountMinor: intent.previousAmountMinor,
        ...(contacts?.length ? { contacts } : {}),
        ...(assets?.length ? { assets } : {}),
      }
    : undefined;
}

function sameAllocationIDs(
  selected: readonly string[],
  allocations: readonly { id: string }[] | undefined,
): boolean {
  const left = [...selected].sort();
  const right = [...(allocations ?? [])].map((v) => v.id).sort();
  return left.length === right.length && left.every((id, i) => id === right[i]);
}
