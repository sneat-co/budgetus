import {
  CalendarHappeningBriefsByID,
  ICalendarDayDbo,
  IHappeningDbo,
} from '@sneat/extension-calendarius-contract';
import { Injectable } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { SneatApiService } from '@sneat/api';
import { Firestore } from 'firebase/firestore';
import { firstValueFrom, of } from 'rxjs';
import { describe, expect, it } from 'vitest';
import {
  legacyRelatedFallbackIDs,
  observePricedRecurrings,
  resolveLegacyRelated,
  CalendariusBudgetusDataSource,
} from './calendarius-budgetus-data-source';
import {
  computeBudgetRollup,
  projectBudgetLineItems,
} from './budget-projection';

const RANGE = {
  from: new Date(2026, 8, 1),
  to: new Date(2026, 8, 30),
};

function recurring(
  overrides: Partial<CalendarHappeningBriefsByID[string]> = {},
): CalendarHappeningBriefsByID {
  return {
    utility: {
      type: 'recurring',
      status: 'active',
      kind: 'activity',
      title: 'Household utility',
      slots: {
        bill: {
          repeats: 'monthly',
          start: { date: '2026-01-15' },
        },
      },
      prices: [
        {
          id: 'expected',
          term: { unit: 'single', length: 1 },
          amount: { currency: 'EUR', value: 12000 },
          expenseQuantity: 1,
        },
      ],
      related: {
        contactus: { contacts: { alice: {} } },
        assetus: { assets: { house: {} } },
      },
      ...overrides,
    },
  };
}

describe('Calendarius Budgetus observation', () => {
  it('preserves legacy participants through the injected subscription pipeline', async () => {
    @Injectable()
    class LegacySource extends CalendariusBudgetusDataSource {
      protected override watchRecurringBriefs() {
        return of(recurring({ related: undefined }));
      }
      protected override watchDays() {
        return of({ days: [], failed: false });
      }
      protected override watchSingles() {
        return of({ items: [], capped: false });
      }
      protected override watchLegacyHappening() {
        return of({
          id: 'utility',
          dbo: {
            type: 'recurring' as const,
            status: 'active' as const,
            kind: 'activity' as const,
            title: 'Household utility',
            related: { contactus: { contacts: { alice: {} } } },
          },
        });
      }
    }
    TestBed.configureTestingModule({
      providers: [
        LegacySource,
        { provide: Firestore, useValue: {} },
        { provide: SneatApiService, useValue: {} },
      ],
    });
    const observation = await firstValueFrom(
      TestBed.inject(LegacySource).observeHappenings(
        { id: 'space1' },
        { fromMonthISO: '2026-09', months: 1 },
      ),
    );
    const lines = projectBudgetLineItems([], observation.items, {
      fromMonthISO: '2026-09',
      months: 1,
    });
    expect(lines[0].memberAllocations).toEqual([
      { memberID: 'alice', amount: { currency: 'EUR', value: 12000 } },
    ]);
  });

  it('resolves a legacy brief with no links from its full source document', () => {
    const briefs = recurring({ related: undefined });
    const item = observePricedRecurrings(
      briefs,
      { days: [], failed: false },
      RANGE,
      'space1',
    ).items[0];
    expect(legacyRelatedFallbackIDs(briefs, [item])).toEqual(['utility']);
    const [resolved] = resolveLegacyRelated(
      [item],
      new Map<string, IHappeningDbo>([
        [
          'utility',
          {
            type: 'recurring',
            status: 'active',
            kind: 'activity',
            title: 'Household utility',
            related: {
              contactus: { contacts: { alice: {} } },
              assetus: { assets: { house: {} } },
            },
          },
        ],
      ]),
    );
    expect(resolved.memberIDs).toEqual(['alice']);
    expect(resolved.relatedAssets).toEqual([{ assetID: 'house' }]);
    const lines = projectBudgetLineItems([], [resolved], {
      fromMonthISO: '2026-09',
      months: 1,
    });
    expect(lines[0].memberAllocations).toEqual([
      {
        memberID: 'alice',
        amount: { currency: 'EUR', value: 12000 },
      },
    ]);
    expect(
      computeBudgetRollup(lines, { fromMonthISO: '2026-09', months: 1 })
        .byCurrency[0].byMember[0].memberID,
    ).toBe('alice');
  });

  it('does not re-read a teacher-only brief as if its links were lost', () => {
    const briefs = recurring({
      related: {
        contactus: {
          contacts: {
            teacher: {
              rolesOfItem: {
                teacher: { created: { at: '2026-01-01', by: 'u1' } },
              },
            },
          },
        },
      },
    });
    const item = observePricedRecurrings(
      briefs,
      { days: [], failed: false },
      RANGE,
      'space1',
    ).items[0];
    expect(legacyRelatedFallbackIDs(briefs, [item])).toEqual([]);
  });

  it('keeps cancellation cost as a pre-adjustment estimate and reports uncertainty', () => {
    const day: ICalendarDayDbo = {
      happeningAdjustments: {
        utility: {
          slots: {
            bill: {
              canceled: { at: '2026-09-01T00:00:00Z', by: { uid: 'u1' } },
            },
          },
        },
      },
    };
    const observation = observePricedRecurrings(
      recurring(),
      { days: [{ id: '2026-09-15', dbo: day }], failed: false },
      RANGE,
      'space1',
    );
    expect(observation.items[0].occurrences?.[0]).toMatchObject({
      id: 'utility:bill:2026-09-15',
      canceled: true,
    });
    expect(observation.items[0].occurrenceDatesISO).toEqual(['2026-09-15']);
    expect(observation.status.reasons?.map((reason) => reason.code)).toContain(
      'cancellation-charge-unknown',
    );
  });

  it('uses adjusted participants without treating linked assets as payers', () => {
    const day: ICalendarDayDbo = {
      happeningAdjustments: {
        utility: {
          slots: {
            bill: {
              adjustment: {
                repeats: 'once',
                start: { date: '2026-09-16' },
                related: { contactus: { contacts: { bob: {} } } },
              },
            },
          },
        },
      },
    };
    const observation = observePricedRecurrings(
      recurring(),
      { days: [{ id: '2026-09-15', dbo: day }], failed: false },
      RANGE,
      'space1',
    );
    expect(observation.items[0].occurrences?.[0]).toMatchObject({
      effectiveDateISO: '2026-09-16',
      memberIDs: ['bob'],
    });
    expect(observation.items[0].memberIDs).toEqual(['alice']);
    expect(observation.items[0].relatedAssets).toEqual([{ assetID: 'house' }]);
  });

  it('keeps a standing price active even when no occurrence is expanded', () => {
    const observation = observePricedRecurrings(
      recurring({
        slots: { bill: { repeats: 'UNKNOWN', start: { date: '2026-01-15' } } },
        prices: [
          {
            id: 'monthly',
            term: { unit: 'month', length: 1 },
            amount: { currency: 'EUR', value: 12000 },
            expenseQuantity: 1,
          },
        ],
      }),
      { days: [], failed: false },
      RANGE,
      'space1',
    );
    expect(observation.items).toHaveLength(1);
    expect(observation.items[0].occurrences).toEqual([]);
    expect(observation.status.reasons?.map((reason) => reason.code)).toContain(
      'unsupported-recurrence',
    );
  });

  it.each([
    ['ended', { start: { date: '2025-01-15' }, end: { date: '2026-08-15' } }],
    ['future', { start: { date: '2026-10-15' } }],
  ])(
    'does not project a %s standing commitment outside the window',
    (_label, timing) => {
      const observation = observePricedRecurrings(
        recurring({
          slots: { bill: { repeats: 'monthly', ...timing } },
          prices: [
            {
              id: 'monthly',
              term: { unit: 'month', length: 1 },
              amount: { currency: 'EUR', value: 12000 },
              expenseQuantity: 1,
            },
          ],
        }),
        { days: [], failed: false },
        RANGE,
        'space1',
      );
      expect(observation.items).toEqual([]);
    },
  );

  it('degrades only adjustment accuracy when the bounded day read fails', () => {
    const observation = observePricedRecurrings(
      recurring(),
      { days: [], failed: true },
      RANGE,
      'space1',
    );
    expect(observation.items).toHaveLength(1);
    expect(observation.status.reasons?.map((reason) => reason.code)).toContain(
      'calendar-adjustments-unavailable',
    );
  });

  it('retains but flags a foreign-Space asset reference', () => {
    const observation = observePricedRecurrings(
      recurring({
        related: { assetus: { assets: { 'house@other-space': {} } } },
      }),
      { days: [], failed: false },
      RANGE,
      'space1',
    );
    expect(observation.items[0].relatedAssets).toEqual([
      { assetID: 'house', spaceID: 'other-space' },
    ]);
    expect(observation.status.reasons?.map((reason) => reason.code)).toContain(
      'foreign-related-reference',
    );
  });
});
