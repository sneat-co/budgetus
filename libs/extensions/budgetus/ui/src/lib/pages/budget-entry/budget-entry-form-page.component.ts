import {
  ChangeDetectionStrategy,
  Component,
  computed,
  inject,
  signal,
} from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute } from '@angular/router';
import {
  IonBackButton,
  IonButton,
  IonButtons,
  IonContent,
  IonHeader,
  IonInput,
  IonItem,
  IonList,
  IonNote,
  IonSelect,
  IonSelectOption,
  IonSpinner,
  IonText,
  IonTextarea,
  IonTitle,
  IonToolbar,
} from '@ionic/angular';
import {
  BudgetEntryCurrency,
  BudgetEntryDirection,
  BudgetEntryFrequency,
  BudgetEntryState,
  BudgetEntryStore,
  IBudgetEntry,
  IBudgetEntryAllocation,
  ISaveBudgetEntryRequest,
  assertAllocations,
  canManageBudgetEntries,
  parseMajorAmountToMinor,
} from '../../entries';
import {
  SpaceBaseComponent,
  SpaceComponentBaseParams,
} from '@sneat/space-components';
import { ClassName } from '@sneat/ui';
import { Subscription } from 'rxjs';

const todayISO = () => {
  const d = new Date();
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
};
const operationID = () =>
  globalThis.crypto?.randomUUID?.() ??
  `${Date.now()}-${Math.random().toString(36).slice(2)}`;
const newEntryID = () => `entry-${operationID()}`;

@Component({
  selector: 'budgetus-entry-form-page',
  templateUrl: './budget-entry-form-page.component.html',
  imports: [
    FormsModule,
    IonHeader,
    IonToolbar,
    IonButtons,
    IonBackButton,
    IonTitle,
    IonContent,
    IonList,
    IonItem,
    IonInput,
    IonSelect,
    IonSelectOption,
    IonTextarea,
    IonButton,
    IonSpinner,
    IonText,
    IonNote,
  ],
  providers: [
    { provide: ClassName, useValue: 'BudgetEntryFormPageComponent' },
    SpaceComponentBaseParams,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class BudgetEntryFormPageComponent extends SpaceBaseComponent {
  private readonly activatedRoute = inject(ActivatedRoute);
  private readonly store = inject(BudgetEntryStore);
  protected readonly entryID =
    this.activatedRoute.snapshot.paramMap.get('entryID') ?? newEntryID();
  protected readonly editing =
    !!this.activatedRoute.snapshot.paramMap.get('entryID');
  protected title = '';
  protected direction: BudgetEntryDirection = 'expense';
  protected state: BudgetEntryState = 'expected';
  protected amount = '';
  protected currency: BudgetEntryCurrency = 'EUR';
  protected frequency: BudgetEntryFrequency = 'monthly';
  protected startDate = todayISO();
  protected endDate = '';
  protected category = '';
  protected reason = '';
  protected contactIDs = '';
  protected assetIDs = '';
  protected readonly saving = signal(false);
  protected readonly loading = signal(this.editing);
  protected readonly error = signal('');
  private readonly userSpaces = signal<
    Record<string, { readonly roles: readonly string[] }>
  >({});
  protected readonly canEdit = computed(() =>
    canManageBudgetEntries(
      this.userSpaces()[this.$spaceID() ?? '']?.roles ?? [],
    ),
  );
  protected readonly pageTitle = computed(() =>
    this.editing ? 'Correct known item' : 'Add known item',
  );
  private expectedRevision = 0;
  private currentOperationID = operationID();
  private sub?: Subscription;

  constructor() {
    super();
    this.userService.userState
      .pipe(this.takeUntilDestroyed())
      .subscribe((state) => this.userSpaces.set(state.record?.spaces ?? {}));
    if (this.editing)
      this.spaceIDChanged$
        .pipe(this.takeUntilDestroyed())
        .subscribe((spaceID) => {
          this.sub?.unsubscribe();
          if (!spaceID) return;
          this.sub = this.store
            .watchEntry(spaceID, this.entryID)
            .pipe(this.takeUntilDestroyed())
            .subscribe({
              next: (entry) => {
                if (entry) this.setEntry(entry);
                else this.error.set('This entry was not found.');
                this.loading.set(false);
              },
              error: (err) => {
                this.error.set(
                  err instanceof Error ? err.message : String(err),
                );
                this.loading.set(false);
              },
            });
        });
  }
  protected stateChanged(): void {
    if (this.state === 'actual') this.frequency = 'once';
  }
  protected async save(): Promise<void> {
    if (this.saving()) return;
    this.error.set('');
    try {
      const spaceID = this.$spaceID();
      if (!spaceID) throw new Error('Space is not available');
      if (!this.canEdit())
        throw new Error(
          'Only Space owners and admins can save financial items',
        );
      const amountMinor = parseMajorAmountToMinor(this.amount);
      if (!this.title.trim()) throw new Error('Title is required');
      if (!/^\d{4}-\d{2}-\d{2}$/.test(this.startDate))
        throw new Error('Start date is required');
      if (this.state === 'actual' && this.frequency !== 'once')
        throw new Error('Recorded actual entries must occur once');
      if (this.editing && !this.reason.trim())
        throw new Error('Explain the correction so the history remains useful');
      const contacts = this.allocations(this.contactIDs, amountMinor);
      const assets = this.allocations(this.assetIDs, amountMinor);
      assertAllocations(amountMinor, contacts, 'Contact');
      assertAllocations(amountMinor, assets, 'Asset');
      const request: ISaveBudgetEntryRequest = {
        spaceID,
        entryID: this.entryID,
        operationID: this.currentOperationID,
        expectedRevision: this.expectedRevision,
        ...(this.reason.trim() ? { reason: this.reason.trim() } : {}),
        title: this.title.trim(),
        direction: this.direction,
        state: this.state,
        amountMinor,
        currency: this.currency,
        frequency: this.frequency,
        startDate: this.startDate,
        ...(this.endDate ? { endDate: this.endDate } : {}),
        ...(this.category.trim() ? { category: this.category.trim() } : {}),
        ...(contacts.length || assets.length
          ? {
              allocations: {
                ...(contacts.length ? { contacts } : {}),
                ...(assets.length ? { assets } : {}),
              },
            }
          : {}),
      };
      this.saving.set(true);
      const response = await this.store.save(request);
      this.currentOperationID = operationID();
      await this.spaceParams.spaceNavService.navigateForwardToSpacePage(
        this.space,
        `entry/${response.entryID}`,
        { replaceUrl: true },
      );
    } catch (err) {
      this.error.set(err instanceof Error ? err.message : String(err));
    } finally {
      this.saving.set(false);
    }
  }
  private allocations(
    value: string,
    amountMinor: number,
  ): IBudgetEntryAllocation[] {
    const ids = value
      .split(',')
      .map((id) => id.trim())
      .filter(Boolean);
    if (!ids.length) return [];
    const base = Math.floor(amountMinor / ids.length),
      remainder = amountMinor % ids.length;
    return ids.map((id, index) => ({
      id,
      amountMinor: base + (index < remainder ? 1 : 0),
    }));
  }
  private setEntry(entry: IBudgetEntry): void {
    this.expectedRevision = entry.revision;
    this.title = entry.title;
    this.direction = entry.direction;
    this.state = entry.state;
    this.amount = (entry.amountMinor / 100).toFixed(2);
    this.currency = entry.currency;
    this.frequency = entry.frequency;
    this.startDate = entry.startDate;
    this.endDate = entry.endDate ?? '';
    this.category = entry.category ?? '';
    this.contactIDs =
      entry.allocations?.contacts?.map((v) => v.id).join(', ') ?? '';
    this.assetIDs =
      entry.allocations?.assets?.map((v) => v.id).join(', ') ?? '';
  }
}
