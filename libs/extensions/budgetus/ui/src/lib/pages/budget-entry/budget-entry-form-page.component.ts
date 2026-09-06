import {
  ChangeDetectionStrategy,
  Component,
  computed,
  DestroyRef,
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
  IPreviewBudgetEntryAllocationsRequest,
  IPreviewBudgetEntryAllocationsResponse,
  ISaveBudgetEntryRequest,
  FrozenEntryCommand,
  canManageBudgetEntries,
  parseMajorAmountToMinor,
  formatMinorAmount,
  AllocationPreviewCoordinator,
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
  private readonly destroyRef = inject(DestroyRef);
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
  protected readonly allocationPreviewPending = signal(false);
  protected readonly allocationPreviewReady = signal(true);
  protected readonly allocationPreviewError = signal('');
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
  private allocationIntent?: IPreviewBudgetEntryAllocationsRequest['intent'];
  private activePreviewRequest?: IPreviewBudgetEntryAllocationsRequest;
  private previewTimer?: ReturnType<typeof setTimeout>;
  private readonly previewCoordinator = new AllocationPreviewCoordinator();
  private observedEntry?: IBudgetEntry;
  private readonly command = new FrozenEntryCommand<
    ISaveBudgetEntryRequest,
    { entryID: string }
  >();
  private sub?: Subscription;
  private assetsSub?: Subscription;

  constructor() {
    super();
    this.destroyRef.onDestroy(() => this.resetAllocationPreview());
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
          this.resetAllocationPreview();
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
          this.resetAllocationPreview();
          if (spaceID) this.watchAssets(spaceID);
        });
  }
  protected contactChanged(args: ICheckChangedArgs): void {
    const ids = new Set(this.contactIDs());
    if (args.checked) ids.add(args.id);
    else ids.delete(args.id);
    this.contactIDs.set([...ids]);
    this.allocationDraftChanged();
    args.resolve();
  }
  protected assetChanged(id: string, checked: boolean): void {
    const ids = new Set(this.assetIDs());
    if (checked) ids.add(id);
    else ids.delete(id);
    this.assetIDs.set([...ids]);
    this.allocationDraftChanged();
  }
  protected reloadLatest(): void {
    if (!this.observedEntry) return;
    this.setEntry(this.observedEntry);
    this.reason = '';
    this.remoteChanged.set(false);
    this.command.clear();
    this.hasPendingRetry.set(false);
    this.currentOperationID = operationID();
    this.allocationDraftChanged();
  }
  protected stateChanged(): void {
    if (this.state === 'actual') this.frequency = 'once';
  }
  protected async save(): Promise<void> {
    if (this.saving()) return;
    this.error.set('');
    try {
      if (this.hasPendingRetry()) {
        this.saving.set(true);
        const response = await this.command.retry((frozen) =>
          this.store.save(frozen),
        );
        this.hasPendingRetry.set(false);
        this.currentOperationID = operationID();
        await this.navigateToSaved(response.entryID);
        return;
      }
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
      const hasSelections = this.contactIDs().length || this.assetIDs().length;
      const previewRequest = this.activePreviewRequest;
      const preview = previewRequest
        ? this.previewCoordinator.current(previewRequest)
        : undefined;
      if (
        hasSelections &&
        (!previewRequest ||
          !preview ||
          !this.previewMatchesCurrentDraft(previewRequest))
      ) {
        this.allocationDraftChanged();
        throw new Error(
          this.allocationPreviewError() ||
            'Wait for the server to verify the selected allocation.',
        );
      }
      const contacts = preview?.allocations.contacts ?? [];
      const assets = preview?.allocations.assets ?? [];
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
  protected allocationDraftChanged(): void {
    this.resetAllocationPreview(false);
    if (!this.contactIDs().length && !this.assetIDs().length) {
      this.allocationPreviewReady.set(true);
      return;
    }
    let request: IPreviewBudgetEntryAllocationsRequest;
    try {
      request = this.buildAllocationPreviewRequest();
    } catch {
      this.allocationPreviewReady.set(false);
      return;
    }
    this.allocationPreviewPending.set(true);
    this.previewTimer = setTimeout(
      () => void this.requestAllocationPreview(request),
      250,
    );
  }

  protected retryAllocationPreview(): void {
    this.allocationDraftChanged();
  }

  private async requestAllocationPreview(
    request: IPreviewBudgetEntryAllocationsRequest,
  ): Promise<void> {
    const generation = this.previewCoordinator.begin(request);
    this.activePreviewRequest = request;
    try {
      const response = await this.store.previewAllocations(request);
      if (
        response.entryID !== request.entryID ||
        response.basedOnRevision !== request.expectedRevision ||
        response.amountMinor !== request.amountMinor ||
        response.currency !== request.currency
      )
        throw new Error('The allocation preview did not match this draft.');
      if (!this.previewCoordinator.resolve(generation, request, response))
        return;
      this.allocationIntent = this.intentFromPreview(response);
      this.allocationPreviewPending.set(false);
      this.allocationPreviewReady.set(true);
      this.allocationPreviewError.set('');
    } catch (err) {
      if (!this.previewCoordinator.reject(generation, request)) return;
      this.allocationPreviewPending.set(false);
      this.allocationPreviewReady.set(false);
      this.allocationPreviewError.set(errorMessage(err));
    }
  }

  private buildAllocationPreviewRequest(): IPreviewBudgetEntryAllocationsRequest {
    const spaceID = this.$spaceID();
    if (!spaceID) throw new Error('Space is not available');
    const contactIDs = [...this.contactIDs()].sort();
    const assetIDs = [...this.assetIDs()].sort();
    const intent = this.intentForSelected(contactIDs, assetIDs);
    return {
      spaceID,
      entryID: this.entryID,
      expectedRevision: this.expectedRevision,
      amountMinor: parseMajorAmountToMinor(this.amount),
      currency: this.currency,
      ...(contactIDs.length ? { contactIDs } : {}),
      ...(assetIDs.length ? { assetIDs } : {}),
      ...(intent ? { intent } : {}),
    };
  }

  private previewMatchesCurrentDraft(
    request: IPreviewBudgetEntryAllocationsRequest,
  ): boolean {
    try {
      const current = this.buildAllocationPreviewRequest();
      return (
        current.spaceID === request.spaceID &&
        current.entryID === request.entryID &&
        current.expectedRevision === request.expectedRevision &&
        current.amountMinor === request.amountMinor &&
        current.currency === request.currency &&
        sameIDs(current.contactIDs, request.contactIDs) &&
        sameIDs(current.assetIDs, request.assetIDs)
      );
    } catch {
      return false;
    }
  }

  private intentForSelected(
    contactIDs: readonly string[],
    assetIDs: readonly string[],
  ): IPreviewBudgetEntryAllocationsRequest['intent'] | undefined {
    const intent = this.allocationIntent;
    if (!intent) return undefined;
    const contacts = sameIDs(
      contactIDs,
      intent.contacts?.map((v) => v.id),
    )
      ? intent.contacts
      : undefined;
    const assets = sameIDs(
      assetIDs,
      intent.assets?.map((v) => v.id),
    )
      ? intent.assets
      : undefined;
    return contacts?.length || assets?.length
      ? {
          previousAmountMinor: intent.previousAmountMinor,
          ...(contacts?.length ? { contacts } : {}),
          ...(assets?.length ? { assets } : {}),
        }
      : undefined;
  }

  private intentFromPreview(
    response: IPreviewBudgetEntryAllocationsResponse,
  ): IPreviewBudgetEntryAllocationsRequest['intent'] {
    return {
      previousAmountMinor: response.amountMinor,
      ...(response.allocations.contacts?.length
        ? { contacts: response.allocations.contacts }
        : {}),
      ...(response.allocations.assets?.length
        ? { assets: response.allocations.assets }
        : {}),
    };
  }

  private resetAllocationPreview(clearIntent = true): void {
    if (this.previewTimer) clearTimeout(this.previewTimer);
    this.previewTimer = undefined;
    this.previewCoordinator.invalidate();
    this.activePreviewRequest = undefined;
    this.allocationPreviewPending.set(false);
    this.allocationPreviewReady.set(false);
    this.allocationPreviewError.set('');
    if (clearIntent) this.allocationIntent = undefined;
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
    this.allocationIntent = {
      previousAmountMinor: entry.amountMinor,
      ...(this.originalContacts.length
        ? { contacts: this.originalContacts }
        : {}),
      ...(this.originalAssets.length ? { assets: this.originalAssets } : {}),
    };
    this.allocationDraftChanged();
  }
  private clearEntry(): void {
    this.expectedRevision = 0;
    this.title = '';
    this.amount = '';
    this.category = '';
    this.reason = '';
    this.contactIDs.set([]);
    this.assetIDs.set([]);
    this.resetAllocationPreview();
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

function sameIDs(
  left: readonly string[] | undefined,
  right: readonly string[] | undefined,
): boolean {
  const a = [...(left ?? [])].sort();
  const b = [...(right ?? [])].sort();
  return a.length === b.length && a.every((id, index) => id === b[index]);
}
