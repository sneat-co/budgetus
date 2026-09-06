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
} from './budget-entry';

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
  }
  watchEntries(spaceID: string): Observable<IBudgetEntry[]> {
    return this.watchModuleSpaceItems<IBudgetEntryDbo>(spaceID).pipe(
      map((items: IIdAndBriefAndDbo<IBudgetEntryDbo, IBudgetEntryDbo>[]) =>
        items.flatMap((item) =>
          item.dbo ? [{ id: item.id, ...item.dbo }] : [],
        ),
      ),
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
  watchRevisions(
    spaceID: string,
    entryID: string,
  ): Observable<IBudgetEntryRevisionDbo[]> {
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
      })
      .pipe(
        map((items) => items.flatMap((item) => (item.dbo ? [item.dbo] : []))),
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
}
