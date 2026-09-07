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
  IonCard,
  IonCardContent,
  IonCardHeader,
  IonCardSubtitle,
  IonCardTitle,
  IonItem,
  IonLabel,
  IonList,
  IonNote,
  IonSpinner,
  IonText,
} from '@ionic/angular';
import { Decimal64p2Pipe } from '@sneat/components';
import {
  BUDGETUS_SERVICE,
  IBudgetusService,
  normalizeMemberID,
} from '@sneat/extension-budgetus-contract';
import {
  BudgetOutlookService,
  IBudgetManualCurrencyOutlook,
  IBudgetOutlookAttribution,
  IBudgetOutlookResponse,
  IBudgetSourceAttributionTotals,
  IBudgetSourceCurrencyOutlook,
} from '../../entries';

interface MemberManualSection {
  readonly currency: string;
  readonly attribution: IBudgetOutlookAttribution;
}

interface MemberSourceSection {
  readonly currency: string;
  readonly attribution: IBudgetSourceAttributionTotals;
}

/** Server-owned financial summaries for one Space contact. */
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
    IonLabel,
    IonNote,
    IonSpinner,
    IonText,
  ],
})
export class MemberExpensesCardComponent {
  readonly contactID = input.required<string>();
  readonly spaceID = input.required<string>();
  protected readonly $memberID = computed(() =>
    normalizeMemberID(this.contactID()),
  );

  // Optional extension-enablement marker only. Financial reads use the owner
  // facade below; this component never subscribes to the client projection.
  private readonly budgetusService = inject<IBudgetusService | null>(
    BUDGETUS_SERVICE,
    { optional: true },
  );
  private readonly outlookService = this.budgetusService
    ? inject(BudgetOutlookService)
    : null;
  protected readonly hasService =
    !!this.budgetusService && !!this.outlookService;
  protected readonly $outlook = signal<IBudgetOutlookResponse | undefined>(
    undefined,
  );
  protected readonly $error = signal<Error | undefined>(undefined);
  protected readonly $loading = computed(
    () => this.hasService && this.$outlook() === undefined && !this.$error(),
  );
  private requestGeneration = 0;

  protected readonly $manualSections = computed<readonly MemberManualSection[]>(
    () =>
      memberManualSections(this.$outlook()?.manualOutlook, this.$memberID()),
  );
  protected readonly $sourceSections = computed<readonly MemberSourceSection[]>(
    () =>
      memberSourceSections(
        this.$outlook()?.sourceOutlook.byCurrency,
        this.$memberID(),
      ),
  );

  constructor() {
    effect(() => {
      const spaceID = this.spaceID();
      this.$memberID();
      const generation = ++this.requestGeneration;
      this.$outlook.set(undefined);
      this.$error.set(undefined);
      if (!this.hasService || !spaceID) return;
      void this.load(spaceID, generation);
    });
  }

  private async load(spaceID: string, generation: number): Promise<void> {
    try {
      const outlook = await this.outlookService?.get({
        spaceID,
        fromMonthISO: currentMonthISO(),
        months: 12,
        pageSize: 1,
      });
      if (
        !outlook ||
        generation !== this.requestGeneration ||
        spaceID !== this.spaceID()
      )
        return;
      this.$outlook.set(outlook);
    } catch (err) {
      if (generation !== this.requestGeneration || spaceID !== this.spaceID())
        return;
      this.$error.set(err instanceof Error ? err : new Error(String(err)));
    }
  }

  protected formatMonth(monthISO: string): string {
    const [year, month] = monthISO.split('-').map(Number);
    return new Date(year, month - 1, 1).toLocaleDateString(undefined, {
      month: 'long',
      year: 'numeric',
    });
  }
}

export function memberManualSections(
  currencies: readonly IBudgetManualCurrencyOutlook[] | undefined,
  contactID: string,
): readonly MemberManualSection[] {
  return (currencies ?? []).flatMap((currency) => {
    const attribution = currency.contacts?.find(({ id }) => id === contactID);
    return attribution ? [{ currency: currency.currency, attribution }] : [];
  });
}

export function memberSourceSections(
  currencies: readonly IBudgetSourceCurrencyOutlook[] | undefined,
  contactID: string,
): readonly MemberSourceSection[] {
  return (currencies ?? []).flatMap((currency) => {
    const attribution = currency.contacts.find(({ id }) => id === contactID);
    return attribution ? [{ currency: currency.currency, attribution }] : [];
  });
}

function currentMonthISO(): string {
  const now = new Date();
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`;
}
