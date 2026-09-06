import { Injectable } from '@angular/core';
import { Observable, catchError, map, of } from 'rxjs';
import { ISpaceContext } from '@sneat/space-models';
import { IBudgetWindow } from '@sneat/extension-budgetus-contract';
import {
  IAssetRenewalSourceItem,
  IBudgetSourceObservation,
  IHappeningSourceItem,
} from './budgetus-source-types';

/**
 * The seam between the budget projection and wherever the real commitments live.
 *
 * An abstract class rather than an InjectionToken so it doubles as its own DI
 * token. `provideBudgetus()` binds it to {@link UnconfiguredBudgetusDataSource}; a host
 * app that has assetus/calendarius services overrides the binding:
 *
 * ```ts
 * { provide: BudgetusDataSource, useClass: SneatAppBudgetusDataSource }
 * ```
 *
 * Implementations take the full {@link ISpaceContext} (calendarius's
 * HappeningService needs the context, not a bare id) and the rollup window, so
 * they can ask their backends only for the range being shown.
 *
 * Implementations must NEVER be mocked in shipped code — a data source that
 * invents happenings would put fabricated money on a budget page. The demo
 * source below is the one deliberate exception, and it is only ever bound in
 * the standalone budgetus-app.
 */
export abstract class BudgetusDataSource {
  readonly sourceStatus: BudgetusSourceStatus = 'complete';
  readonly configured: boolean = true;
  abstract getAssetRenewals(
    space: ISpaceContext,
    window: IBudgetWindow,
  ): Observable<IAssetRenewalSourceItem[]>;

  /**
   * Happenings with at least one occurrence inside `window`, each carrying its
   * real occurrence dates, its prices, and its participants.
   */
  abstract getHappenings(
    space: ISpaceContext,
    window: IBudgetWindow,
  ): Observable<IHappeningSourceItem[]>;

  observeAssetRenewals(
    space: ISpaceContext,
    window: IBudgetWindow,
  ): Observable<IBudgetSourceObservation<IAssetRenewalSourceItem>> {
    return this.getAssetRenewals(space, window).pipe(
      map((items) => ({
        items,
        status: {
          sourceID: 'assetus-renewals' as const,
          state: 'complete' as const,
        },
      })),
      catchError((error: unknown) =>
        of({
          items: [],
          status: {
            sourceID: 'assetus-renewals' as const,
            state: 'unavailable' as const,
            reasons: [
              {
                code: 'source-read-failed' as const,
                message: sourceErrorMessage(error),
              },
            ],
          },
        }),
      ),
    );
  }

  observeHappenings(
    space: ISpaceContext,
    window: IBudgetWindow,
  ): Observable<IBudgetSourceObservation<IHappeningSourceItem>> {
    return this.getHappenings(space, window).pipe(
      map((items) => ({
        items,
        status: {
          sourceID: 'calendarius-happenings' as const,
          state: 'complete' as const,
        },
      })),
      catchError((error: unknown) =>
        of({
          items: [],
          status: {
            sourceID: 'calendarius-happenings' as const,
            state: 'unavailable' as const,
            reasons: [
              {
                code: 'source-read-failed' as const,
                message: sourceErrorMessage(error),
              },
            ],
          },
        }),
      ),
    );
  }
}

function sourceErrorMessage(error: unknown): string {
  return error instanceof Error ? error.message : 'Source read failed';
}
export type BudgetusSourceStatus =
  'complete' | 'partial' | 'unavailable' | 'unsupported';

/** Honest default for a host that has not wired source-extension projections. */
@Injectable()
export class UnconfiguredBudgetusDataSource extends BudgetusDataSource {
  override readonly sourceStatus = 'unsupported' as const;
  override readonly configured = false;
  getAssetRenewals(): Observable<IAssetRenewalSourceItem[]> {
    return of([]);
  }
  getHappenings(): Observable<IHappeningSourceItem[]> {
    return of([]);
  }
}

function isoDateInDays(days: number): string {
  const d = new Date();
  d.setDate(d.getDate() + days);
  return d.toISOString().slice(0, 10);
}

/** Every weekly occurrence on `weekday` within the window, as ISO dates. */
function weeklyOccurrences(weekday: number, window: IBudgetWindow): string[] {
  const [year, month] = window.fromMonthISO.split('-').map(Number);
  const cursor = new Date(year, month - 1, 1);
  const end = new Date(year, month - 1 + window.months, 1);
  while (cursor.getDay() !== weekday) {
    cursor.setDate(cursor.getDate() + 1);
  }
  const dates: string[] = [];
  while (cursor < end) {
    dates.push(
      `${cursor.getFullYear()}-${String(cursor.getMonth() + 1).padStart(2, '0')}-${String(
        cursor.getDate(),
      ).padStart(2, '0')}`,
    );
    cursor.setDate(cursor.getDate() + 7);
  }
  return dates;
}

function nextYearlyOccurrenceISO(monthDay: string): string {
  // monthDay is 'MM-DD'. Finds the next occurrence of that month/day, so demo
  // fixtures always look upcoming instead of baking a year into source control.
  const now = new Date();
  const [month, day] = monthDay.split('-').map(Number);
  let candidate = new Date(now.getFullYear(), month - 1, day);
  if (candidate.getTime() < now.getTime()) {
    candidate = new Date(now.getFullYear() + 1, month - 1, day);
  }
  return candidate.toISOString().slice(0, 10);
}

/**
 * Demo fixtures, so the budget page renders end-to-end in the standalone
 * budgetus-app without a live backend.
 *
 * Exported for development stories only. Shipped apps must explicitly opt in;
 * `provideBudgetus()` uses the honest unconfigured source.
 */
@Injectable()
export class DemoBudgetusDataSource extends BudgetusDataSource {
  getAssetRenewals(): Observable<IAssetRenewalSourceItem[]> {
    const renewals: IAssetRenewalSourceItem[] = [
      {
        assetID: 'car-1',
        assetName: 'Car',
        category: 'vehicle',
        kind: 'insurance',
        dueOn: isoDateInDays(62),
        amount: { currency: 'EUR', value: 62000 },
      },
      {
        assetID: 'home-1',
        assetName: 'Home',
        category: 'property',
        kind: 'insurance',
        dueOn: isoDateInDays(120),
        amount: { currency: 'EUR', value: 48000 },
      },
      {
        // No amount recorded — renders as "set a target", never summed.
        assetID: 'car-1',
        assetName: 'Car',
        category: 'vehicle',
        kind: 'service',
        dueOn: isoDateInDays(45),
      },
    ];
    return of(renewals);
  }

  getHappenings(
    space: ISpaceContext,
    window: IBudgetWindow,
  ): Observable<IHappeningSourceItem[]> {
    const happenings: IHappeningSourceItem[] = [
      {
        // A weekly club billed per session: costs more in a 5-session month.
        happeningID: 'chess-club',
        title: 'Chess club',
        repeats: 'weekly',
        occurrenceDatesISO: weeklyOccurrences(2, window),
        memberIDs: ['sam'],
        prices: [
          {
            priceID: 'single1',
            term: { unit: 'single', length: 1 },
            amountMinor: 1200,
            currency: 'EUR',
            expenseQuantity: 1,
          },
        ],
      },
      {
        // A weekly slot billed per MONTH: the monthly price, once a month.
        happeningID: 'swimming',
        title: 'Swimming lessons',
        repeats: 'weekly',
        occurrenceDatesISO: weeklyOccurrences(4, window),
        memberIDs: ['sam', 'alex'],
        prices: [
          {
            priceID: 'month1',
            term: { unit: 'month', length: 1 },
            amountMinor: 6000,
            currency: 'EUR',
            expenseQuantity: 1,
          },
        ],
      },
      {
        happeningID: 'mum-birthday',
        title: "Mum's 60th birthday",
        repeats: 'yearly',
        occurrenceDatesISO: [nextYearlyOccurrenceISO('10-12')],
        isGift: true,
        prices: [
          {
            priceID: 'single1',
            term: { unit: 'single', length: 1 },
            amountMinor: 15000,
            currency: 'EUR',
            expenseQuantity: 1,
          },
        ],
      },
    ];
    return of(happenings);
  }
}
