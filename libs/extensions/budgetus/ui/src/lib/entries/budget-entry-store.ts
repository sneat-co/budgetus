import { Injectable, Injector, inject } from '@angular/core';
import { SneatApiService, SneatFirestoreService } from '@sneat/api';
import { IIdAndBriefAndDbo } from '@sneat/core';
import {
  Firestore,
  CollectionReference,
  collection,
  orderBy,
} from 'firebase/firestore';
import { ModuleSpaceItemService } from '@sneat/space-services';
import { Observable, firstValueFrom, map } from 'rxjs';
import {
  IBudgetEntry,
  IBudgetEntryDbo,
  IBudgetEntryRevisionDbo,
  ISaveBudgetEntryRequest,
  ISaveBudgetEntryResponse,
  IPreviewBudgetEntryAllocationsRequest,
  IPreviewBudgetEntryAllocationsResponse,
} from './budget-entry';
import {
  IBudgetOutlookRequest,
  IBudgetOutlookResponse,
} from './budget-outlook';

export interface IBudgetEntryPage<T> {
  readonly items: readonly T[];
  readonly truncated: boolean;
}
export interface IBudgetAttributionOption {
  readonly id: string;
  readonly title: string;
}
export interface IAssetAttributionDbo {
  readonly name?: string;
  readonly title?: string;
  readonly brief?: { readonly title?: string };
}
export const assetAttributionTitle = (
  id: string,
  dbo: IAssetAttributionDbo | undefined,
): string => dbo?.name || dbo?.title || dbo?.brief?.title || id;
const PAGE_SIZE = 100;
const collectionItemDbo = <T>(item: {
  readonly dbo?: T | null;
}): T | undefined => item.dbo ?? (item as { readonly dto?: T }).dto;

@Injectable({ providedIn: 'root' })
export class BudgetEntryStore extends ModuleSpaceItemService<
  IBudgetEntryDbo,
  IBudgetEntryDbo
> {
  private readonly firestore: Firestore;
  private readonly revisionsReader: SneatFirestoreService<
    IBudgetEntryRevisionDbo,
    IBudgetEntryRevisionDbo
  >;
  private readonly assetsReader: SneatFirestoreService<
    IAssetAttributionDbo,
    IAssetAttributionDbo
  >;
  constructor() {
    const injector = inject(Injector);
    const firestore = injector.get(Firestore);
    super(
      injector,
      'budgetus',
      'entries',
      firestore,
      injector.get(SneatApiService),
    );
    this.firestore = firestore;
    this.revisionsReader = new SneatFirestoreService(injector);
    this.assetsReader = new SneatFirestoreService(injector);
  }
  watchEntries(spaceID: string): Observable<IBudgetEntry[]> {
    return this.watchEntriesPage(spaceID).pipe(map((page) => [...page.items]));
  }
  watchEntriesPage(
    spaceID: string,
  ): Observable<IBudgetEntryPage<IBudgetEntry>> {
    return this.watchModuleSpaceItems<IBudgetEntryDbo>(spaceID, {
      limit: PAGE_SIZE + 1,
    }).pipe(
      map((items: IIdAndBriefAndDbo<IBudgetEntryDbo, IBudgetEntryDbo>[]) => ({
        truncated: items.length > PAGE_SIZE,
        items: items
          .slice(0, PAGE_SIZE)
          .flatMap((item) => (item.dbo ? [{ id: item.id, ...item.dbo }] : [])),
      })),
    );
  }
  watchEntry(
    spaceID: string,
    entryID: string,
  ): Observable<IBudgetEntry | undefined> {
    return this.watchModuleSpaceItem<IBudgetEntryDbo>(
      { id: spaceID },
      entryID,
    ).pipe(
      map((item) => (item.dbo ? { id: item.id, ...item.dbo } : undefined)),
    );
  }
  watchAssets(spaceID: string): Observable<IBudgetAttributionOption[]> {
    const assets = collection(
      this.firestore,
      'spaces',
      spaceID,
      'ext',
      'assetus',
      'assets',
    ) as CollectionReference<IAssetAttributionDbo>;
    return this.assetsReader
      .watchByFilter(assets, { limit: PAGE_SIZE + 1 })
      .pipe(
        map((items) =>
          items.slice(0, PAGE_SIZE).map((item) => ({
            id: item.id,
            title: assetAttributionTitle(item.id, collectionItemDbo(item)),
          })),
        ),
      );
  }
  watchRevisions(
    spaceID: string,
    entryID: string,
  ): Observable<IBudgetEntryPage<IBudgetEntryRevisionDbo>> {
    const revisions = collection(
      this.firestore,
      'spaces',
      spaceID,
      'ext',
      'budgetus',
      'entries',
      entryID,
      'revisions',
    ) as CollectionReference<IBudgetEntryRevisionDbo>;
    return this.revisionsReader
      .watchByFilter(revisions, {
        orderBy: [orderBy('revision', 'desc')],
        limit: PAGE_SIZE + 1,
      })
      .pipe(
        map((items) => ({
          truncated: items.length > PAGE_SIZE,
          items: items.slice(0, PAGE_SIZE).flatMap((item) => {
            const dbo = collectionItemDbo(item);
            return dbo ? [dbo] : [];
          }),
        })),
      );
  }
  save(request: ISaveBudgetEntryRequest): Promise<ISaveBudgetEntryResponse> {
    return firstValueFrom(
      this.sneatApiService.post<ISaveBudgetEntryResponse>(
        'budgetus/entries_save',
        request,
      ),
    );
  }
  previewAllocations(
    request: IPreviewBudgetEntryAllocationsRequest,
  ): Promise<IPreviewBudgetEntryAllocationsResponse> {
    return firstValueFrom(
      this.sneatApiService.post<IPreviewBudgetEntryAllocationsResponse>(
        'budgetus/entries_allocations_preview',
        request,
      ),
    );
  }

  getOutlook(request: IBudgetOutlookRequest): Promise<IBudgetOutlookResponse> {
    return firstValueFrom(
      this.sneatApiService.post<IBudgetOutlookResponse>(
        'budgetus/outlook',
        request,
      ),
    );
  }
}
