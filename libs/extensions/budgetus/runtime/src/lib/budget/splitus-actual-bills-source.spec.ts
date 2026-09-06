import { TestBed } from '@angular/core/testing';
import {
  ISplitusBillServiceV1,
  ISplitusBillV1,
  SPLITUS_BILL_CONTRACT_VERSION,
  SPLITUS_BILL_SERVICE_V1,
} from '@sneat/extension-splitus-contract';
import { firstValueFrom, of, throwError } from 'rxjs';
import { SplitusActualBillsSource } from './splitus-actual-bills-source';

const SPACE = { id: 'space1' };
const WINDOW = { fromMonthISO: '2026-09', months: 1 };

function bill(overrides: Partial<ISplitusBillV1> = {}): ISplitusBillV1 {
  return {
    contractVersion: SPLITUS_BILL_CONTRACT_VERSION,
    spaceID: 'space1',
    billID: 'bill1',
    recorderUserID: 'user1',
    title: 'Electricity',
    billKind: 'utility',
    currency: 'EUR',
    actualAmount: '100.00',
    paidAllocations: [
      { allocationID: 'paid-alice', contactID: 'alice', amount: '100.00' },
    ],
    owedAllocations: [
      { allocationID: 'owed-alice', contactID: 'alice', amount: '60.00' },
      { allocationID: 'owed-bob', contactID: 'bob', amount: '40.00' },
    ],
    utility: {
      utilityKind: 'electricity',
      period: { startDate: '2026-09-01', endDate: '2026-09-30' },
    },
    recurringOccurrence: {
      happeningID: 'utility',
      occurrenceID: 'utility:monthly:2026-09-01',
      expectedAmount: '120.00',
      expectedComparison: 'decreased',
    },
    revision: '1',
    posting: { status: 'applied', operationKey: 'op1', inputDigest: 'digest' },
    debtus: {
      status: 'unsettled',
      settlementTarget: {
        route: 'debtus.source-obligations',
        spaceID: 'space1',
        sourceNamespace: 'splitus',
        sourceRecordID: 'bill1',
      },
      obligations: [
        {
          lineID: 'bob-to-alice',
          obligationIDs: ['obligation1'],
          debtorContactID: 'bob',
          creditorContactID: 'alice',
          currency: 'EUR',
          principalAmount: '40.00',
          outstandingAmount: '40.00',
          repaidAmount: '0.00',
          creditAmount: '0.00',
          status: 'unsettled',
          settlementTarget: {
            route: 'debtus.source-obligations',
            spaceID: 'space1',
            sourceNamespace: 'splitus',
            sourceRecordID: 'bill1',
            lineID: 'bob-to-alice',
          },
        },
      ],
    },
    createdAt: '2026-09-30T10:00:00Z',
    updatedAt: '2026-09-30T10:00:00Z',
    ...overrides,
  };
}

function createSource(
  getBill: ISplitusBillServiceV1['getBill'] = () =>
    of({ contractVersion: SPLITUS_BILL_CONTRACT_VERSION, bill: bill() }),
): SplitusActualBillsSource {
  const service: ISplitusBillServiceV1 = {
    createBill: () => throwError(() => new Error('not used')),
    listBills: () =>
      of({
        contractVersion: SPLITUS_BILL_CONTRACT_VERSION,
        pageSize: 50,
        items: [
          {
            contractVersion: SPLITUS_BILL_CONTRACT_VERSION,
            spaceID: 'space1',
            billID: 'bill1',
            title: 'Electricity',
            billKind: 'utility',
            utilityKind: 'electricity',
            period: { startDate: '2026-09-01', endDate: '2026-09-30' },
            currency: 'EUR',
            actualAmount: '100.00',
            ownPaidAmount: '100.00',
            ownOwedAmount: '60.00',
            postingStatus: 'applied',
            debtusSettlementStatus: 'unsettled',
            createdAt: '2026-09-30T10:00:00Z',
          },
        ],
      }),
    getBill,
  };
  TestBed.configureTestingModule({
    providers: [{ provide: SPLITUS_BILL_SERVICE_V1, useValue: service }],
  });
  return TestBed.inject(SplitusActualBillsSource);
}

describe('SplitusActualBillsSource', () => {
  it('counts the Space bill once and separates initial from current balances', async () => {
    const observation = await firstValueFrom(createSource().observe(SPACE, WINDOW));
    expect(observation.items).toHaveLength(1);
    expect(observation.items[0]).toMatchObject({
      actualAmount: { currency: 'EUR', value: 10000 },
      recurringSource: {
        capturedExpectedAmount: { currency: 'EUR', value: 12000 },
        variance: { currency: 'EUR', value: -2000 },
      },
      participants: [
        {
          memberID: 'alice',
          paid: { value: 10000 },
          owed: { value: 6000 },
          initialReceivable: { value: 4000 },
          initialPayable: { value: 0 },
          outstandingReceivable: { value: 4000 },
        },
        {
          memberID: 'bob',
          initialReceivable: { value: 0 },
          initialPayable: { value: 4000 },
          outstandingPayable: { value: 4000 },
        },
      ],
    });
  });

  it('reports a settled obligation as zero outstanding without income', async () => {
    const originalDebtus = bill().debtus;
    if (!originalDebtus) throw new Error('test bill must include Debtus state');
    const settled = bill({
      debtus: {
        ...originalDebtus,
        status: 'settled',
        obligations: originalDebtus.obligations.map((obligation) => ({
          ...obligation,
          status: 'settled',
          outstandingAmount: '0.00',
          repaidAmount: '40.00',
        })),
      },
    });
    const source = createSource(() =>
      of({ contractVersion: SPLITUS_BILL_CONTRACT_VERSION, bill: settled }),
    );
    const item = (await firstValueFrom(source.observe(SPACE, WINDOW))).items[0];
    expect(item.settlementStatus).toBe('settled');
    expect(item.participants.map((p) => [p.memberID, p.outstandingReceivable?.value, p.outstandingPayable?.value])).toEqual([
      ['alice', 0, 0],
      ['bob', 0, 0],
    ]);
    expect(item.actualAmount.value).toBe(10000);
  });

  it('keeps another bill readable when one detail request fails', async () => {
    const observation = await firstValueFrom(
      createSource(() => throwError(() => new Error('detail unavailable'))).observe(
        SPACE,
        WINDOW,
      ),
    );
    expect(observation.items).toEqual([]);
    expect(observation.status.state).toBe('partial');
    expect(observation.status.reasons?.map((reason) => reason.code)).toContain(
      'bill-details-read-failed',
    );
  });

  it('rejects a detail whose allocations do not cover the actual exactly', async () => {
    const invalid = bill({
      owedAllocations: [
        { allocationID: 'owed-alice', contactID: 'alice', amount: '99.99' },
      ],
    });
    const observation = await firstValueFrom(
      createSource(() =>
        of({ contractVersion: SPLITUS_BILL_CONTRACT_VERSION, bill: invalid }),
      ).observe(SPACE, WINDOW),
    );
    expect(observation.items).toEqual([]);
    expect(observation.status.state).toBe('partial');
  });
});
