import { CurrencyPipe, DatePipe } from '@angular/common';
import {
  ChangeDetectionStrategy,
  Component,
  computed,
  inject,
  signal,
} from '@angular/core';
import { Router, RouterLink } from '@angular/router';
import {
  IonButton,
  IonButtons,
  IonCard,
  IonCardContent,
  IonCardHeader,
  IonCardSubtitle,
  IonCardTitle,
  IonContent,
  IonHeader,
  IonIcon,
  IonItem,
  IonLabel,
  IonList,
  IonMenuButton,
  IonNote,
  IonSpinner,
  IonText,
  IonTitle,
  IonToolbar,
  ModalController,
  ToastController,
} from '@ionic/angular';
import { Decimal64p2Pipe } from '@sneat/components';
import {
  BUDGETUS_SERVICE,
  IBudgetLineItem,
  IBudgetOverridePatch,
  IBudgetusService,
} from '@sneat/extension-budgetus-contract';
import {
  CONTACTUS_SPACE_SERVICE,
  IContactWithBrief,
} from '@sneat/extension-contactus-contract';
import {
  SpaceBaseComponent,
  SpaceComponentBaseParams,
} from '@sneat/space-components';
import { ClassName } from '@sneat/ui';
import { Subscription } from 'rxjs';
import { EditBudgetLineModalComponent } from './edit-budget-line-modal.component';
import { SourceOutlookCardComponent } from './source-outlook-card.component';
import {
  IBudgetAttributionOption,
  BudgetEntryStore,
  IBudgetEntry,
  IBudgetManualCurrencyOutlook,
  IBudgetOutlookResponse,
  IBudgetSourceEffect,
  BudgetOutlookService,
  manualOutlookFromResponse,
} from '../../entries';

// The Budget tab: a read-only rollup of derived budget lines (asset renewals +
// priced happenings), segregated per currency, grouped by month, and broken down
// per participant — with a per-line edit affordance for the target amount and
// the surprise-hide flag.
//
// Money is rendered `value | decimal64p2 | currency` throughout: IMoney.value is
// integer MINOR units, decimal64p2 divides by 100, CurrencyPipe formats. Never
// print a raw `value` — it is 100x the real amount.
@Component({
  selector: 'budgetus-budget-page',
  templateUrl: './budget-page.component.html',
  imports: [
    CurrencyPipe,
    DatePipe,
    Decimal64p2Pipe,
    RouterLink,
    IonHeader,
    IonToolbar,
    IonTitle,
    IonButtons,
    IonMenuButton,
    IonButton,
    IonIcon,
    IonContent,
    IonCard,
    IonCardHeader,
    IonCardTitle,
    IonCardSubtitle,
    IonCardContent,
    IonText,
    IonSpinner,
    IonList,
    IonItem,
    IonLabel,
    IonNote,
    SourceOutlookCardComponent,
  ],
  providers: [
    { provide: ClassName, useValue: 'BudgetPageComponent' },
    SpaceComponentBaseParams,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class BudgetPageComponent extends SpaceBaseComponent {
  private readonly router = inject(Router);
  private readonly budgetusService = inject<IBudgetusService>(BUDGETUS_SERVICE);
  private readonly modalCtrl = inject(ModalController);
  private readonly toastCtrl = inject(ToastController);
  private readonly entryStore = inject(BudgetEntryStore);
  private readonly outlookService = inject(BudgetOutlookService);
  private readonly contactusSpaceService = inject(CONTACTUS_SPACE_SERVICE);

  protected readonly $entries = signal<IBudgetEntry[] | undefined>(undefined);
  protected readonly $entriesTruncated = signal(false);
  protected readonly $entriesError = signal<Error | undefined>(undefined);
  protected readonly $outlook = signal<IBudgetOutlookResponse | undefined>(
    undefined,
  );
  protected readonly $outlookError = signal<Error | undefined>(undefined);
  protected readonly $outlookRefreshedAt = signal<Date | undefined>(undefined);
  protected readonly $assets = signal<readonly IBudgetAttributionOption[]>([]);
  protected readonly $contactNames = signal<Readonly<Record<string, string>>>(
    {},
  );
  protected readonly assetNames = computed<Readonly<Record<string, string>>>(
    () =>
      Object.fromEntries(this.$assets().map(({ id, title }) => [id, title])),
  );
  protected readonly outlookFromMonth = currentMonthISO();
  protected readonly outlookMonths = 3;
  protected readonly $manualOutlook = computed<
    readonly IBudgetManualCurrencyOutlook[]
  >(() => manualOutlookFromResponse(this.$outlook()));
  protected readonly $manualOutlookLoading = computed(
    () =>
      !!this.$spaceID() &&
      this.$outlook() === undefined &&
      !this.$outlookError(),
  );
  protected readonly $manualSourceStatus = computed(() =>
    this.$outlook()?.sourceOutlook.sourceStatuses.find(
      ({ source }) => source === 'budgetus_entries',
    ),
  );
  private readonly $localCourtesyFlags = signal<
    Readonly<Record<string, boolean>>
  >({});
  protected readonly $surpriseEffectIDs = computed(
    () =>
      courtesyEffectIDs(
        this.$localCourtesyFlags(),
        this.$outlook()?.details.items ?? [],
      ),
  );

  // Lets someone check the masked-vs-unmasked view without a second signed-in
  // user (surprise lines are hidden from the person they are for).
  protected readonly $revealSurprises = signal(false);

  private courtesyFlagsSub?: Subscription;
  private entriesSub?: Subscription;
  private assetsSub?: Subscription;
  private contactsSub?: Subscription;
  private outlookGeneration = 0;

  constructor() {
    super();
    this.spaceIDChanged$
      .pipe(this.takeUntilDestroyed())
      .subscribe((spaceID) => this.loadBudget(spaceID));
  }

  ionViewWillEnter(): void {
    const spaceID = this.$spaceID();
    if (!spaceID || this.$outlook() === undefined) return;
    this.$outlook.set(undefined);
    this.$outlookError.set(undefined);
    void this.loadOutlook(spaceID, ++this.outlookGeneration);
  }

  private loadBudget(spaceID: string | undefined): void {
    this.courtesyFlagsSub?.unsubscribe();
    this.entriesSub?.unsubscribe();
    this.assetsSub?.unsubscribe();
    this.contactsSub?.unsubscribe();
    this.$localCourtesyFlags.set({});
    this.$outlook.set(undefined);
    this.$outlookError.set(undefined);
    this.$outlookRefreshedAt.set(undefined);
    this.$entries.set(undefined);
    this.$entriesTruncated.set(false);
    this.$entriesError.set(undefined);
    const outlookGeneration = ++this.outlookGeneration;
    if (!spaceID) {
      this.$assets.set([]);
      this.$contactNames.set({});
      return;
    }
    this.$assets.set([]);
    this.$contactNames.set({});
    void this.loadOutlook(spaceID, outlookGeneration);
    this.contactsSub = this.contactusSpaceService
      .watchContactBriefs(spaceID)
      .pipe(this.takeUntilDestroyed())
      .subscribe({
        next: (contacts) => this.$contactNames.set(contactNames(contacts)),
        error: () => this.$contactNames.set({}),
      });
    this.assetsSub = this.entryStore
      .watchAssets(spaceID)
      .pipe(this.takeUntilDestroyed())
      .subscribe({
        next: (assets) => this.$assets.set(assets),
        error: () => this.$assets.set([]),
      });
    this.entriesSub = this.entryStore
      .watchEntriesPage(spaceID)
      .pipe(this.takeUntilDestroyed())
      .subscribe({
        next: (page) => {
          this.$entries.set([...page.items]);
          this.$entriesTruncated.set(page.truncated);
        },
        error: (err: unknown) =>
          this.$entriesError.set(
            err instanceof Error ? err : new Error(String(err)),
          ),
      });
    const courtesyFlags$ =
      this.budgetusService.watchLocalCourtesyFlags?.(spaceID);
    if (courtesyFlags$) {
      this.courtesyFlagsSub = courtesyFlags$
        .pipe(this.takeUntilDestroyed())
        .subscribe({
          next: (flags) => this.$localCourtesyFlags.set(flags),
          error: () => this.$localCourtesyFlags.set({}),
        });
    }
  }

  private async loadOutlook(
    spaceID: string,
    generation: number,
  ): Promise<void> {
    try {
      const outlook = await this.outlookService.get({
        spaceID,
        fromMonthISO: this.outlookFromMonth,
        months: this.outlookMonths,
        pageSize: 100,
      });
      if (generation !== this.outlookGeneration || spaceID !== this.$spaceID())
        return;
      this.$outlook.set(outlook);
      this.$outlookRefreshedAt.set(new Date());
    } catch (err) {
      if (generation !== this.outlookGeneration || spaceID !== this.$spaceID())
        return;
      this.$outlookError.set(
        err instanceof Error ? err : new Error(String(err)),
      );
    }
  }

  protected reload(): void {
    this.loadBudget(this.$spaceID());
  }

  protected entryUrl(entry: IBudgetEntry): string {
    return this.spacePageUrl(`entry/${entry.id}`);
  }

  protected stateTitle(state: 'planned' | 'expected' | 'actual'): string {
    return state === 'actual'
      ? 'Recorded actual'
      : state === 'expected'
        ? 'Known expected'
        : 'Planned';
  }

  protected contactName(contactID: string): string {
    return this.$contactNames()[contactID] || contactID;
  }

  protected settlementUrl(): string {
    return this.spacePageUrl('source-obligations');
  }

  protected settlementParams(billID: string): Readonly<Record<string, string>> {
    return { sourceNamespace: 'splitus', sourceRecordID: billID };
  }

  protected editSourceEffect(effect: IBudgetSourceEffect): void {
    const overrideID = effect.override?.overrideID;
    const currency = effect.override?.currency ?? effect.currency;
    const targetMinor =
      effect.override?.currentTargetMinor ??
      effect.override?.suggestedTargetMinor;
    if (
      !overrideID ||
      !effect.override?.editable ||
      !currency ||
      targetMinor === undefined
    ) {
      void this.presentToast(
        'Target adjustment is unavailable until a reliable monthly amount is known',
        true,
      );
      return;
    }
    const item: IBudgetLineItem = {
      id: overrideID,
      title: effect.title,
      dateISO: effect.basisDate || effect.periodStartDate,
      amount: { currency, value: targetMinor },
      ...(effect.override.currentTargetMinor === undefined
        ? { monthlyAmount: { currency, value: targetMinor } }
        : { targetAmount: { currency, value: targetMinor } }),
      source:
        effect.owner.extensionID === 'assetus' ? 'asset-renewal' : 'happening',
      ...(effect.amountMinor === undefined
        ? { excludedFromTotals: 'no-amount' }
        : {}),
    };
    void this.openEditLineItemModal(item);
  }

  protected openSourceEffect(effect: IBudgetSourceEffect): void {
    const owner = effect.owner;
    if (owner.spaceID !== this.$spaceID()) {
      void this.presentToast(
        'This source belongs to another space and cannot be opened here',
        true,
      );
      return;
    }
    let relativeURL: string | undefined;
    if (
      owner.extensionID === 'calendarius' &&
      owner.entityType === 'happening'
    ) {
      relativeURL = `happening/${encodeURIComponent(owner.entityID)}`;
    } else if (
      owner.extensionID === 'assetus' &&
      owner.entityType === 'asset'
    ) {
      relativeURL = `asset/${encodeURIComponent(owner.entityID)}`;
    } else if (owner.extensionID === 'splitus' && owner.entityType === 'bill') {
      relativeURL = `bill/${encodeURIComponent(owner.entityID)}`;
    }
    if (relativeURL) {
      void this.router.navigateByUrl(this.spacePageUrl(relativeURL));
    }
  }

  protected async openEditLineItemModal(item: IBudgetLineItem): Promise<void> {
    if (item.isSurprise && !this.$revealSurprises()) {
      // Masked lines cannot be meaningfully edited without revealing them —
      // avoids editing a line whose title currently reads "Hidden surprise".
      await this.presentToast(
        'Reveal surprises first to edit this line',
        false,
      );
      return;
    }
    const openingSpaceID = this.$spaceID();
    if (!openingSpaceID) return;
    const modal = await this.modalCtrl.create({
      component: EditBudgetLineModalComponent,
      componentProps: { lineItem: item },
    });
    await modal.present();
    const { data, role } = await modal.onWillDismiss();
    if (role === 'cancel' || !data) {
      return;
    }
    if (this.$spaceID() !== openingSpaceID) {
      await this.presentToast(
        'Space changed while editing. Your changes were not saved.',
        true,
      );
      return;
    }
    try {
      await this.budgetusService.setOverride(
        openingSpaceID,
        item.id,
        data as IBudgetOverridePatch,
      );
      this.$outlook.set(undefined);
      this.$outlookError.set(undefined);
      void this.loadOutlook(openingSpaceID, ++this.outlookGeneration);
      await this.presentToast('Budget updated', false);
    } catch (err) {
      this.errorLogger.logError(err, 'Failed to save budget override');
      await this.presentToast('Failed to save changes', true);
    }
  }

  private async presentToast(message: string, isError: boolean): Promise<void> {
    const toast = await this.toastCtrl.create({
      message,
      duration: isError ? undefined : 2000,
      color: isError ? 'danger' : undefined,
      position: isError ? 'middle' : undefined,
      buttons: [{ role: 'cancel', text: 'OK' }],
    });
    await toast.present();
  }
}

export function contactNames(
  contacts: readonly IContactWithBrief[],
): Readonly<Record<string, string>> {
  return Object.fromEntries(
    contacts.map(({ id, brief }) => [
      id,
      brief.shortTitle?.trim() || brief.title?.trim() || id,
    ]),
  );
}

export function courtesyEffectIDs(
  flags: Readonly<Record<string, boolean>>,
  effects: readonly IBudgetSourceEffect[],
): ReadonlySet<string> {
  return new Set(
    effects
      .filter(
        (effect) =>
          !!effect.override?.overrideID &&
          flags[effect.override.overrideID] === true,
      )
      .map(({ effectID }) => effectID),
  );
}

function currentMonthISO(): string {
  const d = new Date();
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`;
}
