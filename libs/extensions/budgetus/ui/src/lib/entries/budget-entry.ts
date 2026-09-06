export type BudgetEntryDirection = 'income' | 'expense';
export type BudgetEntryState = 'planned' | 'expected' | 'actual';
export type BudgetEntryFrequency = 'once' | 'monthly';
export type BudgetEntryCurrency = 'EUR' | 'GBP' | 'USD';

export interface IBudgetEntryAllocation {
  readonly id: string;
  readonly amountMinor: number;
}

export interface IBudgetEntryDbo {
  readonly title: string;
  readonly direction: BudgetEntryDirection;
  readonly state: BudgetEntryState;
  readonly amountMinor: number;
  readonly currency: BudgetEntryCurrency;
  readonly frequency: BudgetEntryFrequency;
  readonly startDate: string;
  readonly endDate?: string;
  readonly category?: string;
  readonly archived?: boolean;
  readonly allocations?: {
    readonly contacts?: readonly IBudgetEntryAllocation[];
    readonly assets?: readonly IBudgetEntryAllocation[];
  };
  readonly revision: number;
  readonly createdAt?: unknown;
  readonly createdBy?: string;
  readonly updatedAt?: unknown;
  readonly updatedBy?: string;
}
export interface IBudgetEntry extends IBudgetEntryDbo {
  readonly id: string;
}
export interface IBudgetEntryRevisionDbo {
  readonly revision: number;
  readonly before?: IBudgetEntryDbo;
  readonly after?: IBudgetEntryDbo;
  readonly actor?: string;
  readonly at?: unknown;
  readonly reason?: string;
  readonly operationID: string;
}
export interface ISaveBudgetEntryRequest {
  readonly spaceID: string;
  readonly entryID: string;
  readonly operationID: string;
  readonly expectedRevision: number;
  readonly reason?: string;
  readonly title: string;
  readonly direction: BudgetEntryDirection;
  readonly state: BudgetEntryState;
  readonly amountMinor: number;
  readonly currency: BudgetEntryCurrency;
  readonly frequency: BudgetEntryFrequency;
  readonly startDate: string;
  readonly endDate?: string;
  readonly archived?: boolean;
  readonly category?: string;
  readonly allocations?: {
    readonly contacts?: readonly IBudgetEntryAllocation[];
    readonly assets?: readonly IBudgetEntryAllocation[];
  };
}
export interface ISaveBudgetEntryResponse {
  readonly entryID: string;
  readonly revision: number;
  readonly updatedAt: string;
}

export type BudgetEntryAllocationStrategy =
  'none' | 'equal' | 'preserved_proportion';
export interface IPreviewBudgetEntryAllocationsRequest {
  readonly spaceID: string;
  readonly entryID: string;
  readonly expectedRevision: number;
  readonly amountMinor: number;
  readonly currency: BudgetEntryCurrency;
  readonly contactIDs?: readonly string[];
  readonly assetIDs?: readonly string[];
  readonly intent?: {
    readonly previousAmountMinor: number;
    readonly contacts?: readonly IBudgetEntryAllocation[];
    readonly assets?: readonly IBudgetEntryAllocation[];
  };
}
export interface IPreviewBudgetEntryAllocationsResponse {
  readonly entryID: string;
  readonly basedOnRevision: number;
  readonly amountMinor: number;
  readonly currency: BudgetEntryCurrency;
  readonly allocations: {
    readonly contacts?: readonly IBudgetEntryAllocation[];
    readonly assets?: readonly IBudgetEntryAllocation[];
  };
  readonly strategies: {
    readonly contacts: BudgetEntryAllocationStrategy;
    readonly assets: BudgetEntryAllocationStrategy;
  };
}

export function canManageBudgetEntries(roles: readonly string[]): boolean {
  return roles.some((role) => role === 'owner' || role === 'admin');
}
