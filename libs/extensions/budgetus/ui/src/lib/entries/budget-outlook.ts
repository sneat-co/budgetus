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

export interface IBudgetCombinedExpectedOutlook {
  readonly currency: BudgetEntryCurrency;
  readonly incomeMinor?: number;
  readonly commitmentsMinor?: number;
  readonly positionMinor?: number;
  readonly status: BudgetSourceCompleteness;
  readonly matchingStatus: 'not_available' | 'not_needed';
}

export interface IBudgetOutlookSourceStatus {
  readonly source: string;
  readonly status: string;
  readonly reason?: string;
  readonly sourceID: string;
  readonly state: string;
  readonly reasons: readonly {
    readonly code: string;
    readonly message: string;
  }[];
  readonly queryWindow: {
    readonly fromMonthISO: string;
    readonly months: number;
  };
  readonly cap: number;
}

export type BudgetSourceCompleteness = 'complete' | 'incomplete';

export interface IBudgetSourcePeriodTotals {
  readonly monthISO: string;
  readonly knownExpectedMinor?: number;
  readonly recordedActualMinor?: number;
  readonly effectiveExpenseMinor?: number;
  readonly knownExpectedIncomeMinor?: number;
  readonly recordedActualIncomeMinor?: number;
  readonly effectiveIncomeMinor?: number;
  readonly status: BudgetSourceCompleteness;
}

export interface IBudgetSourceAttributionTotals {
  readonly id: string;
  readonly knownExpectedMinor?: number;
  readonly recordedActualMinor?: number;
  readonly effectiveExpenseMinor?: number;
  readonly knownExpectedIncomeMinor?: number;
  readonly recordedActualIncomeMinor?: number;
  readonly effectiveIncomeMinor?: number;
  readonly status: BudgetSourceCompleteness;
  readonly regularMonthlyMinor?: number;
  readonly months: readonly IBudgetSourcePeriodTotals[];
}

export interface IBudgetSourceCurrencyOutlook {
  readonly currency: BudgetEntryCurrency;
  readonly knownExpectedMinor?: number;
  readonly recordedActualMinor?: number;
  readonly effectiveExpenseMinor?: number;
  readonly knownExpectedIncomeMinor?: number;
  readonly recordedActualIncomeMinor?: number;
  readonly effectiveIncomeMinor?: number;
  readonly status: BudgetSourceCompleteness;
  readonly regularMonthlyMinor?: number;
  readonly mostExpensiveMonthISO?: string;
  readonly months: readonly IBudgetSourcePeriodTotals[];
  readonly contacts: readonly IBudgetSourceAttributionTotals[];
  readonly assets: readonly IBudgetSourceAttributionTotals[];
}

export interface IBudgetSourceIdentity {
  readonly ownerSpaceID?: string;
  readonly agreementID?: string;
  readonly enrollmentID?: string;
  readonly chargeID?: string;
  readonly happeningID: string;
  readonly occurrenceID: string;
  readonly priceID?: string;
}

export interface IBudgetSourceOwner {
  readonly extensionID: string;
  readonly entityType: string;
  readonly entityID: string;
  readonly spaceID: string;
}

export interface IBudgetSourceOverride {
  readonly overrideID: string;
  readonly currentTargetMinor?: number;
  /** Server-owned monthly baseline for first use; never one occurrence amount. */
  readonly suggestedTargetMinor?: number;
  readonly currency?: BudgetEntryCurrency;
  readonly unavailableReason?: string;
  readonly editable: boolean;
}

export interface IBudgetMoneyAllocation {
  readonly id: string;
  readonly amountMinor: number;
}

export interface IBudgetDebtusObligation {
  readonly lineID: string;
  readonly debtorContactID: string;
  readonly creditorContactID: string;
  readonly currency: BudgetEntryCurrency;
  readonly principalAmount: string;
  readonly outstandingAmount: string;
  readonly repaidAmount: string;
  readonly creditAmount: string;
  readonly status: 'unsettled' | 'part_settled' | 'settled';
}

export interface IBudgetDebtusStatus {
  readonly status: string;
  readonly obligations: readonly IBudgetDebtusObligation[];
  readonly settlementTarget: {
    readonly route: string;
    readonly spaceID: string;
    readonly sourceNamespace: string;
    readonly sourceRecordID: string;
    readonly lineID?: string;
  };
}

export interface IBudgetSourceEffect {
  readonly effectID: string;
  readonly kind: 'expected' | 'actual';
  readonly direction?: 'expense' | 'income' | 'transfer';
  readonly resolution: string;
  readonly source: IBudgetSourceIdentity;
  readonly owner: IBudgetSourceOwner;
  readonly override?: IBudgetSourceOverride;
  readonly billID?: string;
  readonly title: string;
  readonly currency?: BudgetEntryCurrency;
  readonly amountMinor?: number;
  readonly expectedMinor?: number;
  readonly targetExpectedMinor?: number;
  readonly capturedExpectedMinor?: number;
  readonly varianceMinor?: number;
  readonly currentVarianceMinor?: number;
  readonly periodStartDate: string;
  readonly periodEndDate: string;
  readonly basisDate?: string;
  readonly temporalBasis?: string;
  readonly billingTiming?: string;
  readonly dueDate?: string;
  readonly invoiceReconciliationEligible?: boolean;
  readonly diagnostics?: readonly string[];
  readonly regular?: boolean;
  readonly contactShares?: readonly IBudgetMoneyAllocation[];
  readonly expectedContactShares?: readonly IBudgetMoneyAllocation[];
  readonly targetExpectedContactShares?: readonly IBudgetMoneyAllocation[];
  readonly contactPayments?: readonly IBudgetMoneyAllocation[];
  readonly assetShares?: readonly IBudgetMoneyAllocation[];
  readonly expectedAssetShares?: readonly IBudgetMoneyAllocation[];
  readonly targetExpectedAssetShares?: readonly IBudgetMoneyAllocation[];
  readonly attributionStatus: string;
  readonly contactAttributionStatus?: string;
  readonly assetAttributionStatus?: string;
  readonly expectedContactAttributionStatus?: string;
  readonly expectedAssetAttributionStatus?: string;
  readonly sourceAttributionBasis?:
    'captured_at_acceptance' | 'current_owner_fallback';
  readonly unknownRoleLinks?: readonly string[];
  readonly debtus?: IBudgetDebtusStatus;
  /**
   * Owner-issued evidence for the complete requested outlook window.
   * Counts describe that window, not this individual effect row.
   */
  readonly occurrenceProvenance?: {
    readonly scheduledCount: number;
    readonly canceledCount: number;
    readonly adjustedCount: number;
    readonly priceQuantity: number;
    readonly estimateBasis: 'owner_issued_occurrences';
    readonly status: 'complete' | 'incomplete';
    readonly stableOccurrenceIDs: readonly string[];
    readonly uncertainties: readonly {
      readonly code:
        | 'occurrences_incomplete'
        | 'cancellation_financial_effect_unknown'
        | 'date_adjustment_financial_effect_unknown';
      readonly occurrenceID?: string;
    }[];
  };
}

export interface IBudgetOutlookResponse {
  readonly fromMonthISO: string;
  readonly months: number;
  readonly manualOutlook: readonly IBudgetManualCurrencyOutlook[];
  readonly combinedExpected?: readonly IBudgetCombinedExpectedOutlook[];
  readonly sourceOutlook: {
    readonly byCurrency: readonly IBudgetSourceCurrencyOutlook[];
    readonly sourceStatuses: readonly IBudgetOutlookSourceStatus[];
    readonly actualBills: readonly IBudgetSourceEffect[];
    readonly topExpenses: readonly IBudgetSourceEffect[];
  };
  readonly details: {
    readonly items: readonly IBudgetSourceEffect[];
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
