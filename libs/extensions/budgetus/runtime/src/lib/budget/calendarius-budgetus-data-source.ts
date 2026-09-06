import { inject, Injectable, Injector } from '@angular/core';
import { SneatApiService } from '@sneat/api';
import {
  CalendarHappeningBriefsByID,
  ICalendarDayDbo,
  ICalendarHappeningBrief,
  ICalendariusSpaceDbo,
  IHappeningDbo,
  IHappeningPrice,
  IHappeningSlot,
  RepeatPeriod as CalendariusRepeatPeriod,
} from '@sneat/extension-calendarius-contract';
import { IBudgetWindow } from '@sneat/extension-budgetus-contract';
import { ISpaceContext } from '@sneat/space-models';
import {
  ModuleSpaceItemService,
  SpaceModuleService,
} from '@sneat/space-services';
import { Firestore } from 'firebase/firestore';
import {
  catchError,
  combineLatest,
  map,
  Observable,
  of,
  shareReplay,
  switchMap,
} from 'rxjs';
import { BudgetusDataSource } from './budgetus-data-source';
import {
  IAssetRenewalSourceItem,
  IBudgetSourceObservation,
  IHappeningPriceSourceItem,
  IHappeningSourceItem,
  RepeatPeriod,
} from './budgetus-source-types';
import {
  applyOccurrenceAdjustments,
  DateRange,
  happeningOccurrences,
  slotsActiveRange,
  windowDateRange,
} from './happening-occurrences';
import {
  happeningPayersFromRelated,
  hasLinkedContacts,
} from './happening-payers';

class CalendariusSpaceRecordService extends SpaceModuleService<ICalendariusSpaceDbo> {
  constructor(injector: Injector, firestore: Firestore) {
    super(injector, 'calendarius', firestore);
  }
}

export interface ICalendarDaysRead {
  readonly days: readonly { id: string; dbo: ICalendarDayDbo }[];
  readonly failed: boolean;
}

interface ISinglesRead {
  readonly items: readonly IHappeningSourceItem[];
  readonly capped: boolean;
}

const SINGLES_CAP = 100;
const LEGACY_RELATED_FALLBACK_CAP = 50;

const CADENCE_BY_REPEATS: Readonly<
  Partial<Record<CalendariusRepeatPeriod, RepeatPeriod>>
> = {
  once: 'once',
  weekly: 'weekly',
  fortnightly: 'fortnightly',
  monthly: 'monthly',
  yearly: 'yearly',
};

/**
 * Read-only Calendarius-backed source shared by standalone Budgetus and hosts.
 * Mutations remain HTTPS-only; this adapter only observes Space-owned records.
 */
@Injectable()
export class CalendariusBudgetusDataSource extends BudgetusDataSource {
  private readonly injector = inject(Injector);
  private readonly firestore = inject(Firestore);
  private readonly api = inject(SneatApiService);
  private calendariusSpaceService?: CalendariusSpaceRecordService;
  private calendarDaysService?: ModuleSpaceItemService<ICalendarDayDbo, ICalendarDayDbo>;
  private happeningsService?: ModuleSpaceItemService<IHappeningDbo, IHappeningDbo>;

  private get calendariusSpace(): CalendariusSpaceRecordService {
    return (this.calendariusSpaceService ??= new CalendariusSpaceRecordService(
      this.injector,
      this.firestore,
    ));
  }

  private get calendarDays(): ModuleSpaceItemService<ICalendarDayDbo, ICalendarDayDbo> {
    return (this.calendarDaysService ??= new ModuleSpaceItemService(
      this.injector,
      'calendarius',
      'days',
      this.firestore,
      this.api,
    ));
  }

  private get happenings(): ModuleSpaceItemService<IHappeningDbo, IHappeningDbo> {
    return (this.happeningsService ??= new ModuleSpaceItemService(
      this.injector,
      'calendarius',
      'happenings',
      this.firestore,
      this.api,
    ));
  }

  getAssetRenewals(
    _space: ISpaceContext,
    _window: IBudgetWindow,
  ): Observable<IAssetRenewalSourceItem[]> {
    return of([]);
  }

  override observeAssetRenewals(
    _space: ISpaceContext,
    _window: IBudgetWindow,
  ): Observable<
    IBudgetSourceObservation<IAssetRenewalSourceItem>
  > {
    return of({
      items: [],
      status: { sourceID: 'assetus-renewals', state: 'unsupported' },
    });
  }

  getHappenings(
    space: ISpaceContext,
    window: IBudgetWindow,
  ): Observable<IHappeningSourceItem[]> {
    return this.observeHappenings(space, window).pipe(
      map((observation) => [...observation.items]),
    );
  }

  override observeHappenings(
    space: ISpaceContext,
    window: IBudgetWindow,
  ): Observable<IBudgetSourceObservation<IHappeningSourceItem>> {
    const range = windowDateRange(window);
    if (!space.id || !range) {
      return of({
        items: [],
        status: {
          sourceID: 'calendarius-happenings',
          state: 'unsupported',
          reasons: [
            {
              code: 'unsupported-recurrence',
              message: 'The requested budget window is invalid.',
            },
          ],
        },
      });
    }
    return combineLatest([
      this.watchRecurringBriefs(space.id),
      this.watchDays(space.id, range),
      this.watchSingles(space.id, range),
    ]).pipe(
      switchMap(([briefs, daysRead, singles]) => {
        const recurrings = observePricedRecurrings(
          briefs,
          daysRead,
          range,
          space.id,
        );
        const allMissingRelatedIDs = legacyRelatedFallbackIDs(
          briefs,
          recurrings.items,
        );
        const missingRelatedIDs = allMissingRelatedIDs.slice(
          0,
          LEGACY_RELATED_FALLBACK_CAP,
        );
        const legacyFallbackCapped =
          allMissingRelatedIDs.length > LEGACY_RELATED_FALLBACK_CAP;
        const resolved$ = missingRelatedIDs.length
          ? combineLatest(
              missingRelatedIDs.map((happeningID) =>
                this.watchLegacyHappening(space, happeningID)
                  .pipe(
                    map(({ dbo }) => ({
                      happeningID,
                      dbo,
                      failed: !dbo,
                    })),
                    catchError(() =>
                      of({ happeningID, dbo: undefined, failed: true }),
                    ),
                  ),
              ),
            )
          : of([]);
        return resolved$.pipe(
          map((resolved) => {
            const resolutionFailed = resolved.some((entry) => entry.failed);
            const resolvedByID = new Map(
              resolved.map((entry) => [entry.happeningID, entry.dbo]),
            );
            const recurringItems = resolveLegacyRelated(
              recurrings.items,
              resolvedByID,
            );
            const reasons = [
              ...(recurrings.status.reasons ?? []),
              ...(resolutionFailed
                ? [
                    {
                      code: 'source-read-failed' as const,
                      message:
                        'Legacy happening participant attribution could not be resolved.',
                    },
                  ]
                : []),
              ...(legacyFallbackCapped
                ? [
                    {
                      code: 'occurrence-cap-reached' as const,
                      message: `Legacy happening attribution reached the ${LEGACY_RELATED_FALLBACK_CAP}-record fallback cap.`,
                    },
                  ]
                : []),
              ...(singles.capped
                ? [
                    {
                      code: 'occurrence-cap-reached' as const,
                      message: `One-off happenings reached the ${SINGLES_CAP}-record read cap.`,
                    },
                  ]
                : []),
            ];
            return {
              items: [...recurringItems, ...singles.items],
              status: {
                ...recurrings.status,
                state: reasons.length
                  ? ('partial' as const)
                  : recurrings.status.state,
                ...(reasons.length ? { reasons } : {}),
                ...(singles.capped || legacyFallbackCapped
                  ? {
                      cap: {
                        limit: singles.capped
                          ? SINGLES_CAP
                          : LEGACY_RELATED_FALLBACK_CAP,
                        observed: singles.capped
                          ? SINGLES_CAP
                          : LEGACY_RELATED_FALLBACK_CAP,
                      },
                    }
                  : {}),
              },
            };
          }),
        );
      }),
      catchError((error: unknown) =>
        of({
          items: [],
          status: {
            sourceID: 'calendarius-happenings' as const,
            state: 'unavailable' as const,
            reasons: [
              {
                code: 'source-read-failed' as const,
                message:
                  error instanceof Error ? error.message : 'Source read failed',
              },
            ],
            queryWindow: queryWindow(range),
          },
        }),
      ),
      shareReplay({ bufferSize: 1, refCount: true }),
    );
  }

  protected watchRecurringBriefs(
    spaceID: string,
  ): Observable<CalendarHappeningBriefsByID | undefined> {
    return this.calendariusSpace
      .watchSpaceModuleRecord(spaceID)
      .pipe(map((record) => record.dbo?.recurringHappenings));
  }

  protected watchLegacyHappening(
    space: ISpaceContext,
    happeningID: string,
  ) {
    return this.happenings.watchModuleSpaceItem<IHappeningDbo>(
      space,
      happeningID,
    );
  }

  protected watchDays(
    spaceID: string,
    range: DateRange,
  ): Observable<ICalendarDaysRead> {
    return this.calendarDays
      .watchModuleSpaceItems(spaceID, {
        filter: [
          {
            field: '__name__',
            operator: '>=',
            value: localDateISO(range.from),
          },
          { field: '__name__', operator: '<=', value: localDateISO(range.to) },
        ],
      })
      .pipe(
        map((days) => ({
          days: days.map(({ id, dbo }) => ({ id, dbo })),
          failed: false,
        })),
        catchError(() => of({ days: [], failed: true })),
      );
  }

  protected watchSingles(
    spaceID: string,
    range: DateRange,
  ): Observable<ISinglesRead> {
    return this.happenings
      .watchModuleSpaceItems(spaceID, {
        filter: [
          { field: 'type', operator: '==', value: 'single' },
          { field: 'status', operator: '==', value: 'active' },
        ],
        limit: SINGLES_CAP,
      })
      .pipe(
        map((records) => ({
          items: records.flatMap(({ id, dbo }) => {
            const prices = expensePrices(dbo.prices);
            const occurrenceDatesISO = (dbo.dates ?? []).filter((dateISO) =>
              isWithin(dateISO, range),
            );
            if (!prices.length || !occurrenceDatesISO.length) return [];
            const payers = happeningPayersFromRelated(dbo.related);
            return [
              {
                happeningID: id,
                title: dbo.title,
                repeats: 'once' as const,
                occurrenceDatesISO,
                prices,
                memberIDs: payers.payerContactIDs,
                unrecognizedRoleLinks: payers.unrecognizedRoleLinks,
                relatedAssets: assetRefsFromRelated(dbo.related),
              },
            ];
          }),
          capped: records.length === SINGLES_CAP,
        })),
      );
  }
}

/** IDs whose old recurring brief lost every contact link and needs one bounded DBO read. */
export function legacyRelatedFallbackIDs(
  briefs: Readonly<CalendarHappeningBriefsByID> | undefined,
  items: readonly IHappeningSourceItem[],
): string[] {
  return items
    .filter(
      (item) =>
        !hasLinkedContacts(
          happeningPayersFromRelated(briefs?.[item.happeningID]?.related),
        ),
    )
    .map((item) => item.happeningID);
}

/** Applies source-owned related links from the bounded legacy fallback reads. */
export function resolveLegacyRelated(
  items: readonly IHappeningSourceItem[],
  dbosByID: ReadonlyMap<string, IHappeningDbo | null | undefined>,
): readonly IHappeningSourceItem[] {
  return items.map((item) => {
    const dbo = dbosByID.get(item.happeningID);
    if (!dbo) return item;
    const payers = happeningPayersFromRelated(dbo.related);
    return {
      ...item,
      memberIDs: payers.payerContactIDs,
      unrecognizedRoleLinks: payers.unrecognizedRoleLinks,
      relatedAssets: assetRefsFromRelated(dbo.related),
    };
  });
}

export function observePricedRecurrings(
  recurringHappenings: Readonly<CalendarHappeningBriefsByID> | undefined,
  daysRead: ICalendarDaysRead,
  range: DateRange,
  spaceID: string,
): IBudgetSourceObservation<IHappeningSourceItem> {
  const adjustmentsByDate = new Map(
    daysRead.days.map(({ id, dbo }) => [id, dbo.happeningAdjustments] as const),
  );
  let hasUnsupported = false;
  let hasCancellation = false;
  let hasForeignAssetRef = false;
  const items = Object.entries(recurringHappenings ?? {}).flatMap(
    ([happeningID, happening]) => {
      if (!happening || happening.status !== 'active') return [];
      const prices = expensePrices(happening.prices);
      if (!prices.length) return [];
      const slots = Object.values(happening.slots ?? {});
      const activeRange = slotsActiveRange(happening.slots, range);
      // Known slots that do not intersect the requested window are ended or
      // future commitments, so even a standing price must not be projected.
      if (slots.length && !activeRange) return [];
      if (!slots.length && hasStandingPrice(prices)) hasUnsupported = true;
      const baseOccurrences = happeningOccurrences(
        happeningID,
        happening.slots,
        range.from,
        range.to,
      );
      if (hasUnsupportedSchedule(happening.slots)) hasUnsupported = true;
      const occurrences = applyOccurrenceAdjustments(
        baseOccurrences,
        adjustmentsByDate,
      ).map((occurrence) => {
        const adjustedPayers = happeningPayersFromRelated(
          occurrence.effectiveSlot.related,
        );
        const basePayers = happeningPayersFromRelated(happening.related);
        return {
          ...occurrence,
          memberIDs: hasLinkedContacts(adjustedPayers)
            ? adjustedPayers.payerContactIDs
            : hasLinkedContacts(basePayers)
              ? basePayers.payerContactIDs
              : undefined,
        };
      });
      if (occurrences.some((occurrence) => occurrence.canceled)) {
        hasCancellation = true;
      }
      if (!occurrences.length && !hasStandingPrice(prices)) return [];
      const payers = happeningPayersFromRelated(happening.related);
      const relatedAssets = assetRefsFromRelated(happening.related);
      if (
        relatedAssets.some(
          (asset) => asset.spaceID && asset.spaceID !== spaceID,
        )
      ) {
        hasForeignAssetRef = true;
      }
      return [
        {
          happeningID,
          title: happening.title,
          repeats: cadenceOf(happening.slots),
          occurrences,
          occurrenceDatesISO: occurrences.map((occurrence) =>
            occurrence.canceled
              ? occurrence.scheduledDateISO
              : occurrence.effectiveDateISO,
          ),
          prices,
          activeFromISO: activeRange?.fromISO,
          activeToISO: activeRange?.toISO,
          memberIDs: payers.payerContactIDs,
          unrecognizedRoleLinks: payers.unrecognizedRoleLinks,
          relatedAssets,
        },
      ];
    },
  );

  const reasons = [
    ...(daysRead.failed
      ? [
          {
            code: 'calendar-adjustments-unavailable' as const,
            message: 'Date-specific schedule changes could not be loaded.',
          },
        ]
      : []),
    ...(items.length
      ? [
          {
            code: 'moved-in-occurrences-unknown' as const,
            message:
              'An occurrence moved into this window from outside it cannot yet be discovered.',
          },
        ]
      : []),
    ...(hasUnsupported
      ? [
          {
            code: 'unsupported-recurrence' as const,
            message: 'At least one recurrence cadence could not be expanded.',
          },
        ]
      : []),
    ...(hasCancellation
      ? [
          {
            code: 'cancellation-charge-unknown' as const,
            message:
              'Canceled occurrences remain in the pre-adjustment estimate because no fee-waiver policy is recorded.',
          },
        ]
      : []),
    ...(hasForeignAssetRef
      ? [
          {
            code: 'foreign-related-reference' as const,
            message:
              'A related Assetus reference belongs to another Space and is diagnostic only.',
          },
        ]
      : []),
  ];
  return {
    items,
    status: {
      sourceID: 'calendarius-happenings',
      state: reasons.length ? 'partial' : 'complete',
      ...(reasons.length ? { reasons } : {}),
      queryWindow: queryWindow(range),
    },
  };
}

function assetRefsFromRelated(
  related: ICalendarHappeningBrief['related'],
): readonly { assetID: string; spaceID?: string }[] {
  return Object.keys(related?.['assetus']?.['assets'] ?? {})
    .map((key) => {
      const separator = key.lastIndexOf('@');
      return separator > 0
        ? {
            assetID: key.slice(0, separator),
            spaceID: key.slice(separator + 1),
          }
        : { assetID: key };
    })
    .sort((a, b) =>
      `${a.assetID}@${a.spaceID ?? ''}`.localeCompare(
        `${b.assetID}@${b.spaceID ?? ''}`,
      ),
    );
}

function expensePrices(
  prices: readonly IHappeningPrice[] | undefined,
): IHappeningPriceSourceItem[] {
  return (prices ?? [])
    .filter((price) => (price.expenseQuantity ?? 0) >= 1)
    .map((price) => ({
      priceID: price.id,
      term: { unit: price.term.unit, length: price.term.length },
      amountMinor: price.amount.value,
      currency: price.amount.currency,
      expenseQuantity: price.expenseQuantity ?? 0,
    }));
}

function cadenceOf(
  slots: Readonly<Record<string, IHappeningSlot>> | undefined,
): RepeatPeriod {
  for (const slot of Object.values(slots ?? {})) {
    const cadence = CADENCE_BY_REPEATS[slot.repeats];
    if (cadence && cadence !== 'once') return cadence;
  }
  return 'once';
}

function hasUnsupportedSchedule(
  slots: Readonly<Record<string, IHappeningSlot>> | undefined,
): boolean {
  return Object.values(slots ?? {}).some(
    (slot) =>
      !CADENCE_BY_REPEATS[slot.repeats] ||
      (slot.repeats === 'fortnightly' && !slot.start?.date),
  );
}

function hasStandingPrice(
  prices: readonly IHappeningPriceSourceItem[],
): boolean {
  return prices.some((price) => price.term.unit !== 'single');
}

function queryWindow(range: DateRange) {
  return {
    fromDateISO: localDateISO(range.from),
    toDateISO: localDateISO(range.to),
  };
}

function localDateISO(date: Date): string {
  const pad = (value: number) => String(value).padStart(2, '0');
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

function isWithin(dateISO: string, range: DateRange): boolean {
  const date = dateISO.slice(0, 10);
  return date >= localDateISO(range.from) && date <= localDateISO(range.to);
}
