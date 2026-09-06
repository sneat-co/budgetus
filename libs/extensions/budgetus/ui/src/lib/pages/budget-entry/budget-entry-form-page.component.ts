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
  IonCheckbox,
  IonLabel,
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
  ContactsChecklistComponent,
  ICheckChangedArgs,
} from '@sneat/extension-contactus-ui';
import {
  BudgetEntryCurrency,
  BudgetEntryDirection,
  BudgetEntryFrequency,
  BudgetEntryState,
  BudgetEntryStore,
  IBudgetEntry,
  IBudgetEntryAllocation,
  ISaveBudgetEntryRequest,
  FrozenEntryCommand,
  assertAllocations,
  canManageBudgetEntries,
  parseMajorAmountToMinor,
  allocateEntryAmount,
  formatMinorAmount,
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
const errorMessage = (error: unknown): string =>
  error instanceof Error
    ? error.message
    : typeof error === 'string'
      ? error
      : 'The request failed. Check the connection and try again.';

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
    IonCheckbox,
    IonLabel,
    ContactsChecklistComponent,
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
  protected readonly contactIDs = signal<readonly string[]>([]);
  protected readonly assetIDs = signal<readonly string[]>([]);
  protected readonly assets = signal<readonly { id: string; title: string }[]>(
    [],
  );
  protected readonly saving = signal(false);
  protected readonly loading = signal(this.editing);
  protected readonly error = signal('');
  protected readonly remoteChanged = signal(false);
  protected readonly hasPendingRetry = signal(false);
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
  private seeded = false;
  private originalContacts: readonly IBudgetEntryAllocation[] = [];
  private originalAssets: readonly IBudgetEntryAllocation[] = [];
  private observedEntry?: IBudgetEntry;
  private readonly command = new FrozenEntryCommand<
    ISaveBudgetEntryRequest,
    { entryID: string }
  >();
  private sub?: Subscription;
  private assetsSub?: Subscription;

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
          this.assetsSub?.unsubscribe();
          this.assets.set([]);
          this.seeded = false;
          this.clearEntry();
          this.loading.set(!!spaceID);
          if (!spaceID) return;
          this.watchAssets(spaceID);
          this.sub = this.store
            .watchEntry(spaceID, this.entryID)
            .pipe(this.takeUntilDestroyed())
            .subscribe({
              next: (entry) => {
                this.observedEntry = entry;
                if (entry && !this.seeded) {
                  this.setEntry(entry);
                  this.seeded = true;
                } else if (entry && entry.revision !== this.expectedRevision) {
                  this.remoteChanged.set(true);
                } else if (!entry) this.error.set('This entry was not found.');
                this.loading.set(false);
              },
              error: (err) => {
                this.clearEntry();
                this.error.set(
                  err instanceof Error ? err.message : String(err),
                );
                this.loading.set(false);
              },
            });
        });
    else
      this.spaceIDChanged$
        .pipe(this.takeUntilDestroyed())
        .subscribe((spaceID) => {
          this.assetsSub?.unsubscribe();
          this.assets.set([]);
          if (spaceID) this.watchAssets(spaceID);
        });
  }
  protected contactChanged(args: ICheckChangedArgs): void {
    const ids = new Set(this.contactIDs());
    if (args.checked) ids.add(args.id);
    else ids.delete(args.id);
    this.contactIDs.set([...ids]);
    args.resolve();
  }
  protected assetChanged(id: string, checked: boolean): void {
    const ids = new Set(this.assetIDs());
    if (checked) ids.add(id);
    else ids.delete(id);
    this.assetIDs.set([...ids]);
  }
  protected reloadLatest(): void {
    if (!this.observedEntry) return;
    this.setEntry(this.observedEntry);
    this.reason = '';
    this.remoteChanged.set(false);
    this.command.clear();
    this.hasPendingRetry.set(false);
    this.currentOperationID = operationID();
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
      const contacts = this.allocations(
        this.contactIDs(),
        amountMinor,
        this.originalContacts,
      );
      const assets = this.allocations(
        this.assetIDs(),
        amountMinor,
        this.originalAssets,
      );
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
      this.hasPendingRetry.set(true);
      this.saving.set(true);
      const response = await this.command.send(request, (frozen) =>
        this.store.save(frozen),
      );
      this.hasPendingRetry.set(false);
      this.currentOperationID = operationID();
      await this.navigateToSaved(response.entryID);
    } catch (err) {
      const status = (err as { status?: unknown })?.status;
      if (status === 400 || status === 409 || status === 403) {
        this.command.clear();
        this.hasPendingRetry.set(false);
        this.currentOperationID = operationID();
      }
      this.error.set(errorMessage(err));
    } finally {
      this.saving.set(false);
    }
  }
  private async navigateToSaved(entryID: string): Promise<void> {
    await this.spaceParams.spaceNavService.navigateForwardToSpacePage(
      this.space,
      `entry/${entryID}`,
      { replaceUrl: true },
    );
  }
  private allocations(
    ids: readonly string[],
    amountMinor: number,
    original: readonly IBudgetEntryAllocation[],
  ): IBudgetEntryAllocation[] {
    return allocateEntryAmount(amountMinor, ids, original);
  }
  private setEntry(entry: IBudgetEntry): void {
    this.expectedRevision = entry.revision;
    this.title = entry.title;
    this.direction = entry.direction;
    this.state = entry.state;
    this.amount = formatMinorAmount(entry.amountMinor);
    this.currency = entry.currency;
    this.frequency = entry.frequency;
    this.startDate = entry.startDate;
    this.endDate = entry.endDate ?? '';
    this.category = entry.category ?? '';
    this.contactIDs.set(entry.allocations?.contacts?.map((v) => v.id) ?? []);
    this.assetIDs.set(entry.allocations?.assets?.map((v) => v.id) ?? []);
    this.originalContacts = entry.allocations?.contacts ?? [];
    this.originalAssets = entry.allocations?.assets ?? [];
  }
  private clearEntry(): void {
    this.expectedRevision = 0;
    this.title = '';
    this.amount = '';
    this.category = '';
    this.reason = '';
    this.contactIDs.set([]);
    this.assetIDs.set([]);
  }
  private watchAssets(spaceID: string): void {
    this.assetsSub = this.store
      .watchAssets(spaceID)
      .pipe(this.takeUntilDestroyed())
      .subscribe({
        next: (assets) => this.assets.set(assets),
        error: () => this.assets.set([]),
      });
  }
}
