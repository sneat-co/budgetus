import { CurrencyPipe, DatePipe } from '@angular/common';
import {
  ChangeDetectionStrategy,
  Component,
  computed,
  inject,
  signal,
} from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import {
  IonBackButton,
  IonBadge,
  IonButton,
  IonButtons,
  IonCard,
  IonCardContent,
  IonCardHeader,
  IonCardSubtitle,
  IonCardTitle,
  IonContent,
  IonHeader,
  IonItem,
  IonLabel,
  IonList,
  IonNote,
  IonSpinner,
  IonText,
  IonTitle,
  IonToolbar,
} from '@ionic/angular';
import { Decimal64p2Pipe } from '@sneat/components';
import {
  CONTACTUS_SPACE_SERVICE,
  IContactWithBrief,
} from '@sneat/extension-contactus-contract';
import {
  BudgetEntryStore,
  IBudgetEntry,
  IBudgetEntryRevisionDbo,
  canManageBudgetEntries,
} from '../../entries';
import {
  SpaceBaseComponent,
  SpaceComponentBaseParams,
} from '@sneat/space-components';
import { ClassName } from '@sneat/ui';
import { Subscription, combineLatest } from 'rxjs';

@Component({
  selector: 'budgetus-entry-page',
  templateUrl: './budget-entry-page.component.html',
  imports: [
    CurrencyPipe,
    DatePipe,
    Decimal64p2Pipe,
    RouterLink,
    IonHeader,
    IonToolbar,
    IonButtons,
    IonBackButton,
    IonTitle,
    IonContent,
    IonCard,
    IonCardHeader,
    IonCardTitle,
    IonCardSubtitle,
    IonCardContent,
    IonList,
    IonItem,
    IonLabel,
    IonNote,
    IonBadge,
    IonButton,
    IonSpinner,
    IonText,
  ],
  providers: [
    { provide: ClassName, useValue: 'BudgetEntryPageComponent' },
    SpaceComponentBaseParams,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class BudgetEntryPageComponent extends SpaceBaseComponent {
  private readonly activatedRoute = inject(ActivatedRoute);
  private readonly store = inject(BudgetEntryStore);
  protected readonly entryID =
    this.activatedRoute.snapshot.paramMap.get('entryID') ?? '';
  protected readonly entry = signal<IBudgetEntry | undefined>(undefined);
  protected readonly revisions = signal<IBudgetEntryRevisionDbo[]>([]);
  protected readonly revisionsTruncated = signal(false);
  protected readonly loading = signal(true);
  protected readonly error = signal('');
  private readonly actorNames = signal<Readonly<Record<string, string>>>({});
  private readonly contactusSpaceService = inject(CONTACTUS_SPACE_SERVICE);
  private readonly userSpaces = signal<
    Record<string, { readonly roles: readonly string[] }>
  >({});
  protected readonly canEdit = computed(() =>
    canManageBudgetEntries(
      this.userSpaces()[this.$spaceID() ?? '']?.roles ?? [],
    ),
  );
  protected readonly editUrl = computed(() =>
    this.spacePageUrl(`entry/${this.entryID}/edit`),
  );
  private entrySub?: Subscription;
  private contactsSub?: Subscription;
  constructor() {
    super();
    this.userService.userState
      .pipe(this.takeUntilDestroyed())
      .subscribe((state) => this.userSpaces.set(state.record?.spaces ?? {}));
    this.spaceIDChanged$
      .pipe(this.takeUntilDestroyed())
      .subscribe((spaceID) => {
        this.entrySub?.unsubscribe();
        this.contactsSub?.unsubscribe();
        this.entry.set(undefined);
        this.revisions.set([]);
        this.actorNames.set({});
        this.revisionsTruncated.set(false);
        this.error.set('');
        this.loading.set(!!spaceID);
        if (!spaceID || !this.entryID) return;
        this.contactsSub = this.contactusSpaceService
          .watchContactBriefs(spaceID)
          .pipe(this.takeUntilDestroyed())
          .subscribe({
            next: (contacts) => this.actorNames.set(contactActorNames(contacts)),
            error: () => this.actorNames.set({}),
          });
        this.entrySub = combineLatest([
          this.store.watchEntry(spaceID, this.entryID),
          this.store.watchRevisions(spaceID, this.entryID),
        ])
          .pipe(this.takeUntilDestroyed())
          .subscribe({
            next: ([entry, revisions]) => {
              this.entry.set(entry);
              this.revisions.set([...revisions.items]);
              this.revisionsTruncated.set(revisions.truncated);
              this.loading.set(false);
              if (!entry) this.error.set('This entry was not found.');
            },
            error: (err) => {
              this.entry.set(undefined);
              this.revisions.set([]);
              this.revisionsTruncated.set(false);
              this.error.set(err instanceof Error ? err.message : String(err));
              this.loading.set(false);
            },
          });
      });
  }
  protected actorName(actor: string): string {
    return this.actorNames()[actor] || actor;
  }
  protected refList(
    items: readonly { id: string; amountMinor: number }[] | undefined,
  ): string {
    return (
      items
        ?.map((item) => `${item.id} (${(item.amountMinor / 100).toFixed(2)})`)
        .join(', ') ?? ''
    );
  }
  protected timestamp(value: unknown): Date | undefined {
    if (value instanceof Date) return value;
    if (value && typeof (value as { toDate?: unknown }).toDate === 'function')
      return (value as { toDate(): Date }).toDate();
    if (typeof value === 'string') return new Date(value);
    return undefined;
  }
}

export function contactActorNames(
  contacts: readonly IContactWithBrief[],
): Readonly<Record<string, string>> {
  return Object.fromEntries(
    contacts.flatMap(({ brief }) => {
      const name = brief.shortTitle?.trim() || brief.title?.trim();
      return brief.userID && name ? [[brief.userID, name]] : [];
    }),
  );
}
