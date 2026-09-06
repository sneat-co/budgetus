import { BudgetEntryCurrency } from './budget-entry';

export interface IBudgetOutlookRequest {
  readonly spaceID: string;
  readonly fromMonthISO: string;
  readonly months: number;
  readonly pageSize: number;
  readonly cursor?: string;
}

export interface IBudgetOutlookStateTotals {
  readonly incomeMinor: number;
  readonly expenseMinor: number;
  readonly likelyPositionMinor: number;
}

export interface IBudgetOutlookStateBreakdown {
  readonly planned: IBudgetOutlookStateTotals;
  readonly expected: IBudgetOutlookStateTotals;
  readonly actual: IBudgetOutlookStateTotals;
}

export interface IBudgetOutlookMonth extends IBudgetOutlookStateBreakdown {
  readonly monthISO: string;
}

export interface IBudgetOutlookAttribution extends IBudgetOutlookStateBreakdown {
  readonly id: string;
  readonly months?: readonly IBudgetOutlookMonth[];
}

export interface IBudgetManualCurrencyOutlook extends IBudgetOutlookStateBreakdown {
  readonly currency: BudgetEntryCurrency;
  readonly months?: readonly IBudgetOutlookMonth[];
  readonly contacts?: readonly IBudgetOutlookAttribution[];
  readonly assets?: readonly IBudgetOutlookAttribution[];
}

export interface IBudgetOutlookSourceStatus {
  readonly source: string;
  readonly status: string;
  readonly reason?: string;
}

export interface IBudgetOutlookResponse {
  readonly fromMonthISO: string;
  readonly months: number;
  readonly manualOutlook: readonly IBudgetManualCurrencyOutlook[];
  readonly sourceOutlook: {
    readonly byCurrency: readonly unknown[];
    readonly sourceStatuses: readonly IBudgetOutlookSourceStatus[];
    readonly actualBills: readonly unknown[];
    readonly topExpenses: readonly unknown[];
  };
  readonly details: {
    readonly items: readonly unknown[];
    readonly nextCursor?: string;
  };
}

/**
 * Returns the page-independent server summary unchanged. Detail pagination must
 * never alter financial totals in a client.
 */
export function manualOutlookFromResponse(
  response: IBudgetOutlookResponse | undefined,
): readonly IBudgetManualCurrencyOutlook[] {
  return response?.manualOutlook ?? [];
}
