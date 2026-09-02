import { Injectable } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { SneatApiService } from '@sneat/api';
import { IIdAndBriefAndDbo } from '@sneat/core';
import { BehaviorSubject, Observable, firstValueFrom, of, throwError } from 'rxjs';
import { take, toArray } from 'rxjs/operators';
import { LocalOverridesStorage } from './budgetus-local-overrides-storage';
import {
  FirestoreHttpOverridesStore,
  IBudgetOverrideDbo,
} from './budgetus-firestore-http-overrides-store';

const SPACE = 'space1';
const KEY = 'happening:hap1:month1';

type SharedDoc = IIdAndBriefAndDbo<IBudgetOverrideDbo, IBudgetOverrideDbo>;

function sharedDoc(id: string, dbo: Partial<IBudgetOverrideDbo>): SharedDoc {
  const full = {
    targetAmountMinor: 0,
    currency: 'EUR',
    ...dbo,
  } as IBudgetOverrideDbo;
  return { id, brief: full, dbo: full };
}

/** A record of every write the store attempted, and what the API answered. */
class FakeApi {
  readonly posts: { endpoint: string; body: unknown }[] = [];
  failWith?: Error;

  post<T>(endpoint: string, body: unknown): Observable<T> {
    this.posts.push({ endpoint, body });
    if (this.failWith) {
      return throwError(() => this.failWith);
    }
    return of(undefined as T);
  }
}

/**
 * The store with only its Firestore transport replaced. Every rule under test —
 * what is shared, what stays local, how the two merge — is the real code.
 */
@Injectable()
class TestableStore extends FirestoreHttpOverridesStore {
  readonly shared$ = new BehaviorSubject<SharedDoc[]>([]);

  protected override watchSharedOverrides(): Observable<SharedDoc[]> {
    return this.shared$;
  }
}

function createStore(api = new FakeApi()): {
  store: TestableStore;
  api: FakeApi;
  storage: LocalOverridesStorage;
} {
  TestBed.configureTestingModule({
    providers: [
      LocalOverridesStorage,
      { provide: SneatApiService, useValue: api },
      TestableStore,
    ],
  });
  return {
    store: TestBed.inject(TestableStore),
    api,
    storage: TestBed.inject(LocalOverridesStorage),
  };
}

describe('FirestoreHttpOverridesStore', () => {
  beforeEach(() => {
    localStorage.clear();
    TestBed.resetTestingModule();
  });

  describe('reading', () => {
    it('turns a shared document into a target amount', async () => {
      const { store } = createStore();
      store.shared$.next([
        sharedDoc(KEY, { targetAmountMinor: 7000, currency: 'EUR' }),
      ]);

      const overrides = await firstValueFrom(store.load(SPACE));
      expect(overrides[KEY].targetAmount).toEqual({
        currency: 'EUR',
        value: 7000,
      });
    });

    it('never exposes a surprise flag from the space', async () => {
      // Nothing shared can carry one — the backend record has no such field —
      // but if a document somehow did, it must not be honoured.
      const { store } = createStore();
      store.shared$.next([
        sharedDoc(KEY, {
          targetAmountMinor: 7000,
          ...({ isSurprise: true } as object),
        }),
      ]);

      const overrides = await firstValueFrom(store.load(SPACE));
      expect(overrides[KEY].isSurprise).toBeUndefined();
    });

    it('merges the local surprise flag over the shared target', async () => {
      const { store } = createStore();
      await store.save(SPACE, KEY, { isSurprise: true });
      store.shared$.next([sharedDoc(KEY, { targetAmountMinor: 7000 })]);

      const overrides = await firstValueFrom(store.load(SPACE));
      expect(overrides[KEY]).toEqual({
        targetAmount: { currency: 'EUR', value: 7000 },
        isSurprise: true,
      });
    });

    it('keeps a local surprise flag on a line the space has no target for', async () => {
      const { store } = createStore();
      await store.save(SPACE, KEY, { isSurprise: true });

      const overrides = await firstValueFrom(store.load(SPACE));
      expect(overrides[KEY]).toEqual({ isSurprise: true });
    });

    it('ignores a leftover local target: the space is the answer', async () => {
      // A target left in localStorage from before the migration is a stale
      // second answer to "what is the target". The space wins.
      const { store, storage } = createStore();
      storage.merge(SPACE, KEY, {
        targetAmount: { currency: 'EUR', value: 1111 },
      });
      store.shared$.next([sharedDoc(KEY, { targetAmountMinor: 7000 })]);

      const overrides = await firstValueFrom(store.load(SPACE));
      expect(overrides[KEY].targetAmount?.value).toBe(7000);
    });

    it('skips a document with no readable amount rather than showing a zero', async () => {
      const { store } = createStore();
      store.shared$.next([
        { id: KEY, brief: undefined, dbo: undefined } as unknown as SharedDoc,
      ]);

      expect(await firstValueFrom(store.load(SPACE))).toEqual({});
    });

    it('re-emits when the space changes, not only when this device writes', async () => {
      // This is the case the retired overridesChanged$ subject could never
      // carry: another member, or the same member on another device.
      const { store } = createStore();
      const emissions = firstValueFrom(
        store.load(SPACE).pipe(take(2), toArray()),
      );
      store.shared$.next([sharedDoc(KEY, { targetAmountMinor: 7000 })]);

      const [before, after] = await emissions;
      expect(before).toEqual({});
      expect(after[KEY].targetAmount?.value).toBe(7000);
    });
  });

  describe('writing', () => {
    it('posts a target to the overrides_set route in minor units', async () => {
      const { store, api } = createStore();
      await store.save(SPACE, KEY, {
        targetAmount: { currency: 'EUR', value: 7000 },
      });

      expect(api.posts).toEqual([
        {
          endpoint: 'budgetus/overrides_set',
          body: {
            spaceID: SPACE,
            overrideID: KEY,
            targetAmountMinor: 7000,
            currency: 'EUR',
          },
        },
      ]);
    });

    it('never posts a surprise flag anywhere', async () => {
      const { store, api, storage } = createStore();
      await store.save(SPACE, KEY, { isSurprise: true });

      expect(api.posts).toEqual([]);
      expect(storage.readAll(SPACE)[KEY].isSurprise).toBe(true);
      expect(storage.readAll(SPACE)[KEY].targetAmount).toBeUndefined();
    });

    it('splits a patch carrying both: target to the space, flag to the device', async () => {
      const { store, api, storage } = createStore();
      await store.save(SPACE, KEY, {
        targetAmount: { currency: 'EUR', value: 7000 },
        isSurprise: true,
      });

      expect(api.posts).toHaveLength(1);
      expect(api.posts[0].body).toEqual({
        spaceID: SPACE,
        overrideID: KEY,
        targetAmountMinor: 7000,
        currency: 'EUR',
      });
      expect(storage.readAll(SPACE)[KEY].isSurprise).toBe(true);
      expect(storage.readAll(SPACE)[KEY].targetAmount).toBeUndefined();
    });

    it('surfaces a failed write instead of reporting success', async () => {
      const api = new FakeApi();
      api.failWith = new Error('route not mounted');
      const { store } = createStore(api);

      await expect(
        store.save(SPACE, KEY, {
          targetAmount: { currency: 'EUR', value: 7000 },
        }),
      ).rejects.toThrow('route not mounted');
    });

    it('posts a delete to the overrides_delete route and clears the local flag', async () => {
      const { store, api, storage } = createStore();
      await store.save(SPACE, KEY, { isSurprise: true });
      await store.delete(SPACE, KEY);

      expect(api.posts).toEqual([
        {
          endpoint: 'budgetus/overrides_delete',
          body: { spaceID: SPACE, overrideID: KEY },
        },
      ]);
      expect(storage.readAll(SPACE)[KEY]).toBeUndefined();
    });

    it('keeps the local flag when the delete fails', async () => {
      // Unmasking an amount whose target is still in the space would show a
      // number the member had asked not to see.
      const { store, api, storage } = createStore();
      await store.save(SPACE, KEY, { isSurprise: true });
      api.failWith = new Error('route not mounted');

      await expect(store.delete(SPACE, KEY)).rejects.toThrow(
        'route not mounted',
      );
      expect(storage.readAll(SPACE)[KEY].isSurprise).toBe(true);
    });
  });
});

describe('FirestoreHttpOverridesStore key validation', () => {
  beforeEach(() => {
    localStorage.clear();
    TestBed.resetTestingModule();
  });

  it('refuses an ambiguous key before posting an opaque 400', async () => {
    // The backend would reject it with "must be series level", which reaches
    // the member as a failed save with no explanation of the actual cause.
    const { store, api } = createStore();
    await expect(
      store.save(SPACE, 'happening:hap:1:month1', {
        targetAmount: { currency: 'EUR', value: 7000 },
      }),
    ).rejects.toThrow(/contains a ":"/);

    expect(api.posts).toEqual([]);
  });

  it('refuses an ambiguous key on delete too', async () => {
    const { store, api } = createStore();
    await expect(
      store.delete(SPACE, 'happening:hap:1:month1'),
    ).rejects.toThrow(/contains a ":"/);
    expect(api.posts).toEqual([]);
  });

  it('declares itself shared, so the migration will run against it', () => {
    expect(createStore().store.isShared).toBe(true);
  });

  it('carries the shared updatedAt through, whatever shape Firestore gives it', async () => {
    // The Go record types this as time.Time, which arrives as a Timestamp
    // object rather than a string. Dropping it would disable the migration's
    // newest-wins comparison without any test noticing.
    const { store } = createStore();
    const iso = '2026-09-01T10:00:00.000Z';
    store.shared$.next([
      sharedDoc('a', { targetAmountMinor: 1, updatedAt: iso }),
      sharedDoc('b', {
        targetAmountMinor: 2,
        updatedAt: { toDate: () => new Date(iso) },
      }),
      sharedDoc('c', { targetAmountMinor: 3, updatedAt: new Date(iso) }),
      sharedDoc('d', { targetAmountMinor: 4 }),
    ]);

    const overrides = await firstValueFrom(store.load(SPACE));
    expect(overrides['a'].updatedAt).toBe(iso);
    expect(overrides['b'].updatedAt).toBe(iso);
    expect(overrides['c'].updatedAt).toBe(iso);
    expect(overrides['d'].updatedAt).toBeUndefined();
  });

  it('posts the shared target BEFORE storing the local flag', async () => {
    // A flag stored against a target that then failed to save leaves this
    // device masking an amount the space never agreed to.
    const api = new FakeApi();
    api.failWith = new Error('route not mounted');
    const { store, storage } = createStore(api);

    await expect(
      store.save(SPACE, KEY, {
        targetAmount: { currency: 'EUR', value: 7000 },
        isSurprise: true,
      }),
    ).rejects.toThrow('route not mounted');

    expect(storage.readAll(SPACE)[KEY]).toBeUndefined();
  });
});
