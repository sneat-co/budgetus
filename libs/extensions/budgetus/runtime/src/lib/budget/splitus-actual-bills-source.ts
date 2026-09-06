import { inject, Injectable } from '@angular/core';
import {
  ISplitusBillV1,
  SPLITUS_BILL_CONTRACT_VERSION,
  SPLITUS_BILL_SERVICE_V1,
  parseExactDecimalString,
} from '@sneat/extension-splitus-contract';
import {
  IBudgetSourceStatus,
  IBudgetWindow,
  IMoney,
} from '@sneat/extension-budgetus-contract';
import { ISpaceContext } from '@sneat/space-models';
import { catchError, forkJoin, map, Observable, of, switchMap } from 'rxjs';
import {
  IBudgetActualBillSourceItem,
  IBudgetSourceObservation,
} from './budgetus-source-types';
import { windowDateRange } from './happening-occurrences';

const BILL_CAP = 50;

@Injectable({ providedIn: 'root' })
export class SplitusActualBillsSource {
  private readonly bills = inject(SPLITUS_BILL_SERVICE_V1, { optional: true });

  observe(
    space: ISpaceContext,
    window: IBudgetWindow,
  ): Observable<IBudgetSourceObservation<IBudgetActualBillSourceItem>> {
    const range = windowDateRange(window);
    const bills = this.bills;
    if (!bills || !space.id || !range) {
      return of({
        items: [],
        status: splitusStatus({ sourceID: 'splitus-bills', state: 'unsupported' }),
      });
    }
    return bills
      .listBills({
        contractVersion: SPLITUS_BILL_CONTRACT_VERSION,
        spaceID: space.id,
        pageSize: BILL_CAP,
      })
      .pipe(
        switchMap((page) => {
          const candidates = page.items.filter((item) =>
            item.period
              ? item.period.endDate >= iso(range.from) &&
                item.period.startDate <= iso(range.to)
              : item.createdAt.slice(0, 10) >= iso(range.from) &&
                item.createdAt.slice(0, 10) <= iso(range.to),
          );
          const details$ = candidates.map((item) =>
            bills
              .getBill({
                contractVersion: SPLITUS_BILL_CONTRACT_VERSION,
                spaceID: space.id,
                billID: item.billID,
              })
              .pipe(
                map(({ bill }) => ({ bill, failed: false as const })),
                catchError(() => of({ bill: undefined, failed: true as const })),
              ),
          );
          return (details$.length ? forkJoin(details$) : of([])).pipe(
            map((details) => {
              const mapped = details.map((entry) => {
                if (!entry.bill) return { failed: true as const };
                try {
                  return { failed: false as const, item: mapBill(entry.bill) };
                } catch {
                  return { failed: true as const };
                }
              });
              const failed = mapped.filter((entry) => entry.failed).length;
              const items = mapped.flatMap((entry) =>
                entry.item ? [entry.item] : [],
              );
              const recorded = items.filter((item) => item.dateBasis === 'recorded-at').length;
              const capped = !!page.nextCursor;
              const reasons = [
                ...(capped
                  ? [{ code: 'bill-list-cap-reached' as const, message: `Splitus bill reads reached the ${BILL_CAP}-record cap.` }]
                  : []),
                ...(failed
                  ? [{ code: 'bill-details-read-failed' as const, message: `${failed} Splitus bill detail read(s) failed.` }]
                  : []),
                ...(recorded
                  ? [{ code: 'bill-recording-date-used' as const, message: `${recorded} bill(s) have no service period and are placed by recording date.` }]
                  : []),
              ];
              return {
                items,
                status: splitusStatus({
                  sourceID: 'splitus-bills' as const,
                  state: reasons.length ? ('partial' as const) : ('complete' as const),
                  ...(reasons.length ? { reasons } : {}),
                  queryWindow: { fromDateISO: iso(range.from), toDateISO: iso(range.to) },
                  ...(capped ? { cap: { limit: BILL_CAP, observed: page.items.length } } : {}),
                }),
              };
            }),
          );
        }),
        catchError(() =>
          of({
            items: [],
            status: splitusStatus({
              sourceID: 'splitus-bills' as const,
              state: 'unavailable' as const,
              reasons: [{ code: 'source-read-failed' as const, message: 'Splitus bill list read failed.' }],
              queryWindow: { fromDateISO: iso(range.from), toDateISO: iso(range.to) },
            }),
          }),
        ),
      );
  }
}

// Remove this compatibility boundary when the provider batch publishes the
// additive Splitus source identifiers in Budgetus contract 0.2.7.
function splitusStatus(status: object): IBudgetSourceStatus {
  return status as IBudgetSourceStatus;
}

function mapBill(bill: ISplitusBillV1): IBudgetActualBillSourceItem {
  const currency = bill.currency;
  const paid = amountsByMember(bill.paidAllocations);
  const owed = amountsByMember(bill.owedAllocations);
  const actualMinor = minor(bill.actualAmount);
  if (sum(paid) !== actualMinor || sum(owed) !== actualMinor) {
    throw new RangeError('Splitus allocations must each cover the exact bill amount.');
  }
  const outstandingReceivable = new Map<string, bigint>();
  const outstandingPayable = new Map<string, bigint>();
  for (const obligation of bill.debtus?.obligations ?? []) {
    if (obligation.currency !== currency) {
      throw new RangeError('Debtus obligation currency does not match its Splitus bill.');
    }
    add(outstandingReceivable, obligation.creditorContactID, minor(obligation.outstandingAmount));
    add(outstandingPayable, obligation.debtorContactID, minor(obligation.outstandingAmount));
  }
  const memberIDs = new Set([...paid.keys(), ...owed.keys(), ...outstandingReceivable.keys(), ...outstandingPayable.keys()]);
  const actualAmount = money(currency, actualMinor);
  const expected = bill.recurringOccurrence?.expectedAmount;
  const expectedMinor = expected === undefined ? undefined : minor(expected);
  return {
    billID: bill.billID,
    title: bill.title?.trim() || 'Shared bill',
    actualAmount,
    participants: [...memberIDs].sort().map((memberID) => {
      const paidValue = paid.get(memberID) ?? 0n;
      const owedValue = owed.get(memberID) ?? 0n;
      return {
        memberID,
        paid: money(currency, paidValue),
        owed: money(currency, owedValue),
        initialReceivable: money(currency, paidValue > owedValue ? paidValue - owedValue : 0n),
        initialPayable: money(currency, owedValue > paidValue ? owedValue - paidValue : 0n),
        ...(bill.debtus
          ? {
              outstandingReceivable: money(currency, outstandingReceivable.get(memberID) ?? 0n),
              outstandingPayable: money(currency, outstandingPayable.get(memberID) ?? 0n),
            }
          : {}),
      };
    }),
    recordedAt: bill.createdAt,
    dateBasis: bill.utility?.period ? 'service-period' : 'recorded-at',
    ...(bill.utility?.period
      ? { servicePeriod: { startDate: bill.utility.period.startDate, endDate: bill.utility.period.endDate } }
      : {}),
    ...(bill.debtus ? { settlementStatus: bill.debtus.status } : {}),
    ...(bill.recurringOccurrence
      ? {
          recurringSource: {
            happeningID: bill.recurringOccurrence.happeningID,
            occurrenceID: bill.recurringOccurrence.occurrenceID,
            ...(expectedMinor === undefined
              ? {}
              : {
                  capturedExpectedAmount: money(currency, expectedMinor),
                  variance: signedMoney(currency, actualMinor - expectedMinor),
                }),
          },
        }
      : {}),
  };
}

function amountsByMember(
  allocations: ISplitusBillV1['paidAllocations'],
): Map<string, bigint> {
  const result = new Map<string, bigint>();
  for (const allocation of allocations) add(result, allocation.contactID, minor(allocation.amount));
  return result;
}

function sum(amounts: Map<string, bigint>): bigint {
  let total = 0n;
  for (const amount of amounts.values()) total += amount;
  return total;
}

function add(map: Map<string, bigint>, id: string, value: bigint): void {
  map.set(id, (map.get(id) ?? 0n) + value);
}

function minor(value: string): bigint {
  const parsed = parseExactDecimalString(value);
  const [whole, fraction] = parsed.split('.');
  return BigInt(whole) * 100n + BigInt(fraction);
}

function money(currency: string, value: bigint): IMoney {
  const asNumber = Number(value);
  if (!Number.isSafeInteger(asNumber)) throw new RangeError('Money amount exceeds safe minor-unit range.');
  return { currency, value: asNumber };
}

function signedMoney(currency: string, value: bigint): { currency: string; value: number } {
  return money(currency, value);
}

function iso(date: Date): string {
  const year = date.getFullYear();
  return `${year.toString().padStart(4, '0')}-${(date.getMonth() + 1).toString().padStart(2, '0')}-${date.getDate().toString().padStart(2, '0')}`;
}
