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

interface IMemberCurrencySection {
  readonly currency: string;
  readonly regularMonthlyTotal: IMoney;
  readonly windowTotal: IMoney;
  readonly byMonth: readonly {
    readonly monthISO: string;
    readonly total: IMoney;
    readonly items: readonly IBudgetLineItem[];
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
  /** The space the contact belongs to. */
  readonly spaceID = input.required<string>();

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
   * A line shared by several participants shows its FULL amount here — the
   * per-member split lives on the budget page's breakdown. What this card
   * answers is "what is this person signed up for", not "what fraction of the
   * household total do they represent".
   */
  protected readonly $sections = computed<IMemberCurrencySection[]>(() => {
    const rollup = this.$rollup();
    const contactID = this.contactID();
    if (!rollup) {
      return [];
    }
    const sections: IMemberCurrencySection[] = [];
    for (const currency of rollup.byCurrency) {
      const byMonth = currency.byMonth
        .map((group) => ({
          monthISO: group.monthISO,
          items: group.items.filter((i) => i.memberIDs?.includes(contactID)),
        }))
        .filter((group) => group.items.length > 0)
        .map((group) => ({
          monthISO: group.monthISO,
          items: group.items,
          total: {
            currency: currency.currency,
            value: group.items.reduce(
              (sum, i) => sum + (i.monthlyAmount?.value ?? 0),
              0,
            ),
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

  private sub?: Subscription;

  constructor() {
    effect(() => {
      const spaceID = this.spaceID();
      // Re-read contactID so the effect re-runs when the route param changes.
      this.contactID();
      this.sub?.unsubscribe();
      this.$rollup.set(undefined);
      this.$error.set(undefined);
      if (!this.budgetusService || !spaceID) {
        return;
      }
      this.sub = this.budgetusService.watchBudget(spaceID).subscribe({
        next: (rollup) => this.$rollup.set(rollup),
        error: (err: unknown) =>
          this.$error.set(err instanceof Error ? err : new Error(String(err))),
      });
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
