import { CurrencyPipe } from '@angular/common';
import {
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  inject,
  input,
  signal,
} from '@angular/core';
import { ISpaceContext } from '@sneat/space-models';
import {
  memberShareOfLine,
  normalizeMemberID,
} from '@sneat/extension-budgetus-contract';
import {
  IonBadge,
  IonCard,
  IonCardContent,
  IonCardHeader,
  IonCardSubtitle,
  IonCardTitle,
  IonItem,
  IonItemDivider,
  IonItemGroup,
  IonLabel,
  IonList,
  IonNote,
  IonSpinner,
  IonText,
} from '@ionic/angular';
import { Decimal64p2Pipe } from '@sneat/components';
import {
  BUDGETUS_SERVICE,
  IBudgetLineItem,
  IBudgetRollup,
  IBudgetusService,
  IMoney,
} from '@sneat/extension-budgetus-contract';
import { Subscription } from 'rxjs';

/** A line plus THIS member's share of it, in minor units. */
interface IMemberLine {
  readonly item: IBudgetLineItem;
  readonly shareMinor: number;
  /** True when the cost is split with other participants. */
  readonly isShared: boolean;
}

interface IMemberCurrencySection {
  readonly currency: string;
  readonly regularMonthlyTotal: IMoney;
  readonly windowTotal: IMoney;
  readonly byMonth: readonly {
    readonly monthISO: string;
    readonly total: IMoney;
    readonly items: readonly IMemberLine[];
  }[];
}

/**
 * One contact's share of the space budget, embeddable on a member page.
 *
 * The host renders this at `member/:contactID/budget`, passing the contact id.
 *
 * BUDGETUS_SERVICE is injected OPTIONALLY: a host that has not enabled budgetus
 * still renders member pages, and this card must disappear rather than blow them
 * up. With no service bound it renders nothing at all.
 */
@Component({
  selector: 'budgetus-member-expenses-card',
  templateUrl: './member-expenses-card.component.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    CurrencyPipe,
    Decimal64p2Pipe,
    IonCard,
    IonCardHeader,
    IonCardTitle,
    IonCardSubtitle,
    IonCardContent,
    IonList,
    IonItem,
    IonItemGroup,
    IonItemDivider,
    IonLabel,
    IonNote,
    IonBadge,
    IonSpinner,
    IonText,
  ],
})
export class MemberExpensesCardComponent {
  /** The contact whose expenses to show. */
  readonly contactID = input.required<string>();

  /**
   * The contact id as the projection buckets it.
   *
   * A route param can carry the long `contactID@spaceID` form; the projection
   * normalizes member ids, so comparing the raw param would match nothing.
   */
  protected readonly $memberID = computed(() =>
    normalizeMemberID(this.contactID()),
  );

  /** The space the contact belongs to. */
  readonly spaceID = input.required<string>();

  /**
   * The full space context, when the host page has one.
   *
   * Preferred over spaceID alone: a real data source may need the brief/dbo the
   * host already loaded rather than a bare id.
   */
  readonly space = input<ISpaceContext | undefined>(undefined);

  // Optional on purpose — see the class doc comment.
  private readonly budgetusService = inject<IBudgetusService | null>(
    BUDGETUS_SERVICE,
    { optional: true },
  );

  protected readonly $rollup = signal<IBudgetRollup | undefined>(undefined);
  protected readonly $error = signal<Error | undefined>(undefined);

  /** True when budgetus is not enabled in this app at all. */
  protected readonly hasService = !!this.budgetusService;

  protected readonly $loading = computed(
    () => this.hasService && this.$rollup() === undefined && !this.$error(),
  );

  /**
   * The lines attributable to this contact, per currency.
   *
   * Every figure on this card is this member's SHARE of the cost, using exactly
   * the split the rollup uses (memberShareOfLine). Mixing the two — a split
   * monthly headline over an unsplit window total — made a card read
   * "EUR 30/month" above "EUR 720 over 12 months".
   */
  protected readonly $sections = computed<IMemberCurrencySection[]>(() => {
    const rollup = this.$rollup();
    const contactID = this.$memberID();
    if (!rollup) {
      return [];
    }
    const sections: IMemberCurrencySection[] = [];
    for (const currency of rollup.byCurrency) {
      const byMonth = currency.byMonth
        .map((group) => ({
          monthISO: group.monthISO,
          items: group.items
            .filter((i) => i.memberIDs?.includes(contactID))
            .map<IMemberLine>((item) => ({
              item,
              shareMinor: memberShareOfLine(item, contactID),
              isShared: (item.memberIDs?.length ?? 0) > 1,
            })),
        }))
        .filter((group) => group.items.length > 0)
        .map((group) => ({
          monthISO: group.monthISO,
          items: group.items,
          total: {
            currency: currency.currency,
            value: group.items.reduce((sum, l) => sum + l.shareMinor, 0),
          },
        }));
      if (!byMonth.length) {
        continue;
      }
      const member = currency.byMember.find((m) => m.memberID === contactID);
      sections.push({
        currency: currency.currency,
        regularMonthlyTotal: member?.regularMonthlyTotal ?? {
          currency: currency.currency,
          value: 0,
        },
        windowTotal: {
          currency: currency.currency,
          value: byMonth.reduce((sum, g) => sum + g.total.value, 0),
        },
        byMonth,
      });
    }
    return sections;
  });

  constructor() {
    effect((onCleanup) => {
      const spaceID = this.spaceID();
      // Re-read the member id so the effect re-runs when the route param changes.
      this.$memberID();
      this.$rollup.set(undefined);
      this.$error.set(undefined);
      if (!this.budgetusService || !spaceID) {
        return;
      }
      const space = this.space() ?? { id: spaceID };
      const watch$ = this.budgetusService.watchBudgetForSpace
        ? this.budgetusService.watchBudgetForSpace(space)
        : this.budgetusService.watchBudget(spaceID);
      const sub: Subscription = watch$
        .subscribe({
          next: (rollup) => this.$rollup.set(rollup),
          error: (err: unknown) =>
            this.$error.set(err instanceof Error ? err : new Error(String(err))),
        });
      // Without this the previous subscription outlives every re-run and the
      // component's destruction — one live budget watch leaked per navigation.
      onCleanup(() => sub.unsubscribe());
    });
  }

  protected formatMonth(monthISO: string): string {
    if (!monthISO) {
      return '';
    }
    const [year, month] = monthISO.split('-').map(Number);
    return new Date(year, month - 1, 1).toLocaleDateString(undefined, {
      month: 'long',
      year: 'numeric',
    });
  }
}
