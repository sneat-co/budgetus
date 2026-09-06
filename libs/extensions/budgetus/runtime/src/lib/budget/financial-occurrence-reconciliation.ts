import { IBudgetSourceStatus, IMoney } from '@sneat/extension-budgetus-contract';
import { IProjectedBudgetLineItem } from './budget-projection';
import { IBudgetActualBillSourceItem } from './budgetus-source-types';

export interface IFinancialOccurrenceCandidateSource {
  readonly happeningID: string;
  readonly occurrenceID: string;
  readonly scheduledDate?: string;
  readonly periodStartDate: string;
  readonly periodEndDate: string;
  readonly priceID?: string;
  readonly currency?: string;
  readonly expectedMinor?: number;
  readonly pricingAvailability: 'available' | 'ambiguous' | 'unsupported';
}

export interface IReconciledBudgetSources {
  readonly lines: readonly IProjectedBudgetLineItem[];
  readonly actualBills: readonly IBudgetActualBillSourceItem[];
  readonly status: IBudgetSourceStatus;
}

/**
 * Replaces a verified monthly Calendarius expectation with its linked Splitus
 * actual. The owner-issued occurrence id is opaque: no date, amount, or id
 * parsing is used to manufacture a match.
 */
export function reconcileMonthlyActualBills(
  spaceID: string,
  lines: readonly IProjectedBudgetLineItem[],
  bills: readonly IBudgetActualBillSourceItem[],
  candidates: readonly IFinancialOccurrenceCandidateSource[],
  sourceStatus: IBudgetSourceStatus,
): IReconciledBudgetSources {
  const candidateGroups = groupBy(candidates, candidateKey);
  const linkedBills = bills.filter(
    (bill): bill is IBudgetActualBillSourceItem & { recurringSource: NonNullable<IBudgetActualBillSourceItem['recurringSource']> } =>
      bill.recurringSource !== undefined,
  );
  const billGroups = groupBy(
    linkedBills,
    (bill) => sourceKey(bill.recurringSource.happeningID, bill.recurringSource.occurrenceID),
  );
  const proposals = new Map<string, { bill: IBudgetActualBillSourceItem; expected: IMoney }[]>();
  const replacements = new Map<string, { bill: IBudgetActualBillSourceItem; expected: IMoney }>();
  const resolutions = new Map<string, 'matched' | 'unmatched' | 'ambiguous'>();
  let unresolved = false;

  for (const bill of bills) {
    const source = bill.recurringSource;
    if (!source) continue;
    const key = sourceKey(source.happeningID, source.occurrenceID);
    const rawCandidates = candidateGroups.get(key) ?? [];
    const distinct = distinctCandidates(rawCandidates);
    const billCount = billGroups.get(key)?.length ?? 0;
    if (billCount !== 1 || distinct.length > 1) {
      resolutions.set(bill.billID, 'ambiguous');
      unresolved = true;
      continue;
    }
    if (distinct.length === 0 || sourceStatus.state !== 'complete') {
      resolutions.set(bill.billID, 'unmatched');
      unresolved = true;
      continue;
    }
    const candidate = distinct[0];
    const monthISO = monthlyCandidateMonth(candidate);
    const eligible = monthISO
      ? lines.filter(
          (line) =>
            line.projectionBasis === 'standing-month' &&
            line.happeningID === candidate.happeningID &&
            line.priceID === candidate.priceID &&
            line.occurrenceMonthISO === monthISO &&
            !line.excludedFromTotals &&
            !line.targetAmount &&
            line.monthlyAmount?.currency === candidate.currency &&
            bill.actualAmount.currency === candidate.currency &&
            line.monthlyAmount?.value === candidate.expectedMinor,
        )
      : [];
    if (eligible.length !== 1 || !allocationsCoverBill(bill)) {
      resolutions.set(bill.billID, 'unmatched');
      unresolved = true;
      continue;
    }
    const candidateCurrency = candidate.currency;
    const candidateExpectedMinor = candidate.expectedMinor;
    if (!candidateCurrency || candidateExpectedMinor === undefined) {
      resolutions.set(bill.billID, 'unmatched');
      unresolved = true;
      continue;
    }
    const proposal = {
      bill,
      expected: { currency: candidateCurrency, value: candidateExpectedMinor },
    };
    proposals.set(eligible[0].id, [...(proposals.get(eligible[0].id) ?? []), proposal]);
  }
  for (const [lineID, lineProposals] of proposals) {
    if (lineProposals.length === 1) {
      replacements.set(lineID, lineProposals[0]);
      resolutions.set(lineProposals[0].bill.billID, 'matched');
      continue;
    }
    unresolved = true;
    for (const proposal of lineProposals) resolutions.set(proposal.bill.billID, 'ambiguous');
  }

  const reconciledLines = lines.map((line) => {
    const replacement = replacements.get(line.id);
    if (!replacement) return line;
    return {
      ...line,
      amount: replacement.bill.actualAmount,
      monthlyAmount: replacement.bill.actualAmount,
      targetAmount: undefined,
      memberIDs: replacement.bill.participants.map((participant) => participant.memberID),
      memberAllocations: replacement.bill.participants.map((participant) => ({
        memberID: participant.memberID,
        amount: participant.owed,
      })),
    };
  });
  const actualBills = bills.map((bill) => {
    const state = resolutions.get(bill.billID);
    if (!state) return bill;
    const replacement = [...replacements.entries()].find(([, value]) => value.bill.billID === bill.billID);
    return {
      ...bill,
      projectionResolution: {
        state,
        ...(replacement
          ? { affectedLineItemIDs: [replacement[0]], replacedExpectedAmount: replacement[1].expected }
          : {}),
      },
    };
  });
  return {
    lines: reconciledLines,
    actualBills,
    status:
      unresolved
        ? ({
            ...sourceStatus,
            state:
              sourceStatus.state === 'complete' ? 'partial' : sourceStatus.state,
            reasons: [
              ...(sourceStatus.reasons ?? []),
              {
                code: 'source-reference-unresolved',
                message: 'Some linked actual bills could not replace one exact monthly source expectation.',
              },
            ],
          } as IBudgetSourceStatus)
        : sourceStatus,
  };

  function sourceKey(happeningID: string, occurrenceID: string): string {
    return `${spaceID}\u0000${happeningID}\u0000${occurrenceID}`;
  }
  function candidateKey(candidate: IFinancialOccurrenceCandidateSource): string {
    return sourceKey(candidate.happeningID, candidate.occurrenceID);
  }
}

function monthlyCandidateMonth(candidate: IFinancialOccurrenceCandidateSource): string | undefined {
  if (
    candidate.scheduledDate !== undefined ||
    candidate.pricingAvailability !== 'available' ||
    !candidate.priceID ||
    !candidate.currency ||
    !Number.isSafeInteger(candidate.expectedMinor) ||
    candidate.expectedMinor === undefined ||
    candidate.expectedMinor <= 0
  ) return undefined;
  const match = /^(\d{4})-(\d{2})-01$/.exec(candidate.periodStartDate);
  if (!match) return undefined;
  const year = Number(match[1]);
  const month = Number(match[2]);
  if (month < 1 || month > 12) return undefined;
  const last = new Date(Date.UTC(year, month, 0)).getUTCDate();
  return candidate.periodEndDate === `${match[1]}-${match[2]}-${String(last).padStart(2, '0')}`
    ? `${match[1]}-${match[2]}`
    : undefined;
}

function allocationsCoverBill(bill: IBudgetActualBillSourceItem): boolean {
  if (!Number.isSafeInteger(bill.actualAmount.value) || bill.actualAmount.value < 0) return false;
  const memberIDs = new Set<string>();
  let total = 0n;
  for (const participant of bill.participants) {
    if (
      memberIDs.has(participant.memberID) ||
      participant.owed.currency !== bill.actualAmount.currency ||
      !Number.isSafeInteger(participant.owed.value) ||
      participant.owed.value < 0
    ) return false;
    memberIDs.add(participant.memberID);
    total += BigInt(participant.owed.value);
  }
  return total === BigInt(bill.actualAmount.value);
}

function groupBy<T>(items: readonly T[], keyOf: (item: T) => string): Map<string, T[]> {
  const groups = new Map<string, T[]>();
  for (const item of items) groups.set(keyOf(item), [...(groups.get(keyOf(item)) ?? []), item]);
  return groups;
}

function distinctCandidates(
  candidates: readonly IFinancialOccurrenceCandidateSource[],
): IFinancialOccurrenceCandidateSource[] {
  const distinct = new Map<string, IFinancialOccurrenceCandidateSource>();
  for (const candidate of candidates) distinct.set(JSON.stringify(candidate), candidate);
  return [...distinct.values()];
}
