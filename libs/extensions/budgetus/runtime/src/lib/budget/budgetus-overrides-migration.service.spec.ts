import { Injectable } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { IBudgetOverridePatch } from '@sneat/extension-budgetus-contract';
import { BehaviorSubject, Observable } from 'rxjs';
import { LocalOverridesStorage } from './budgetus-local-overrides-storage';
import { LocalBudgetusOverridesStore } from './budgetus-local-overrides-store';
import {
  BudgetusOverridesMigrationService,
  OverridesStoreNotSharedError,
  OVERRIDES_MIGRATION_PROMPT,
  skipReason,
} from './budgetus-overrides-migration.service';
import {
  BudgetusOverridesStore,
  IBudgetOverrideEntry,
} from './budgetus-overrides-store';

const SPACE = 'space1';
const KEY = 'happening:hap1:month1';
const OTHER_KEY = 'asset-renewal:car-1:insurance:2026-03-01';

const EARLIER = '2026-08-01T10:00:00.000Z';
const LATER = '2026-09-01T10:00:00.000Z';

const eur = (value: number) => ({ currency: 'EUR', value });

/** A space-backed store: records writes, and can start with existing targets. */
@Injectable()
class RecordingStore extends BudgetusOverridesStore {
  readonly saved: { key: string; patch: IBudgetOverridePatch }[] = [];
  readonly shared$ = new BehaviorSubject<Record<string, IBudgetOverrideEntry>>(
    {},
  );

  override get isShared(): boolean {
    return true;
  }

  load(): Observable<Record<string, IBudgetOverrideEntry>> {
    return this.shared$;
  }
  save(
    _spaceID: string,
    overrideKey: string,
    patch: IBudgetOverridePatch,
  ): Promise<void> {
    this.saved.push({ key: overrideKey, patch });
    this.shared$.next({ ...this.shared$.value, [overrideKey]: patch });
    return Promise.resolve();
  }
  delete(): Promise<void> {
    return Promise.resolve();
  }
}

function createService(): {
  service: BudgetusOverridesMigrationService;
  store: RecordingStore;
  storage: LocalOverridesStorage;
} {
  TestBed.configureTestingModule({
    providers: [
      LocalOverridesStorage,
      RecordingStore,
      { provide: BudgetusOverridesStore, useExisting: RecordingStore },
      BudgetusOverridesMigrationService,
    ],
  });
  return {
    service: TestBed.inject(BudgetusOverridesMigrationService),
    store: TestBed.inject(RecordingStore),
    storage: TestBed.inject(LocalOverridesStorage),
  };
}

/** The service wired to the DEFAULT per-device store, as a host would have it. */
function createServiceWithLocalStore(): {
  service: BudgetusOverridesMigrationService;
  storage: LocalOverridesStorage;
} {
  TestBed.configureTestingModule({
    providers: [
      LocalOverridesStorage,
      LocalBudgetusOverridesStore,
      { provide: BudgetusOverridesStore, useExisting: LocalBudgetusOverridesStore },
      BudgetusOverridesMigrationService,
    ],
  });
  return {
    service: TestBed.inject(BudgetusOverridesMigrationService),
    storage: TestBed.inject(LocalOverridesStorage),
  };
}

/** Writes a local target with an explicit stamp. */
function seedLocalTarget(
  storage: LocalOverridesStorage,
  key: string,
  value: number,
  updatedAt?: string,
): void {
  storage.merge(SPACE, key, { targetAmount: eur(value) }, () =>
    updatedAt ? new Date(updatedAt) : new Date(),
  );
  if (updatedAt === undefined) {
    // Simulate an entry written before stamping existed: strip the stamp back
    // out, which is the one state this storage can no longer produce itself.
    const all = storage.readAll(SPACE);
    const unstamped: Record<string, unknown> = { ...all[key] };
    delete unstamped['updatedAt'];
    localStorage.setItem(
      storage.storageKey(SPACE),
      JSON.stringify({ ...all, [key]: unstamped }),
    );
  }
}

// ── The conflict rule ────────────────────────────────────────────────────────
//
// The prompt promises "the one edited most recently is kept". These test that
// BEHAVIOUR. A test that only asserted the wording would keep passing while the
// implementation silently did something else — which is exactly what happened.

describe('skipReason', () => {
  it('imports when the space has no target for the line', () => {
    expect(skipReason({ targetAmount: eur(7000), updatedAt: EARLIER }, undefined))
      .toBeUndefined();
  });

  it('imports a local target edited more recently than the space one', () => {
    expect(
      skipReason(
        { targetAmount: eur(7000), updatedAt: LATER },
        { targetAmount: eur(9000), updatedAt: EARLIER },
      ),
    ).toBeUndefined();
  });

  it('keeps the space target when it is the more recent edit', () => {
    expect(
      skipReason(
        { targetAmount: eur(7000), updatedAt: EARLIER },
        { targetAmount: eur(9000), updatedAt: LATER },
      ),
    ).toBe('space-is-newer');
  });

  it('keeps the space target on an exact tie', () => {
    expect(
      skipReason(
        { targetAmount: eur(7000), updatedAt: LATER },
        { targetAmount: eur(9000), updatedAt: LATER },
      ),
    ).toBe('space-is-newer');
  });

  it('keeps the space target when the local one predates stamping', () => {
    expect(
      skipReason(
        { targetAmount: eur(7000) },
        { targetAmount: eur(9000), updatedAt: EARLIER },
      ),
    ).toBe('local-is-unstamped');
  });

  it('imports a stamped local target over an unstamped space one', () => {
    // Only one of the two has a knowable age, so it is the only one that can be
    // shown to be the most recent.
    expect(
      skipReason(
        { targetAmount: eur(7000), updatedAt: EARLIER },
        { targetAmount: eur(9000) },
      ),
    ).toBeUndefined();
  });

  it('compares instants, not strings', () => {
    // Same moment, two spellings. Lexicographically "+00:00" sorts before "Z",
    // so a string comparison would call the local one older and discard it.
    expect(
      skipReason(
        { targetAmount: eur(7000), updatedAt: '2026-09-01T11:00:00+00:00' },
        { targetAmount: eur(9000), updatedAt: '2026-09-01T10:00:00.000Z' },
      ),
    ).toBeUndefined();
  });

  it('treats an unparseable local stamp as unstamped, not as an old one', () => {
    expect(
      skipReason(
        { targetAmount: eur(7000), updatedAt: 'not a date' },
        { targetAmount: eur(9000), updatedAt: EARLIER },
      ),
    ).toBe('local-is-unstamped');
  });

  it('imports when the space stamp is unparseable', () => {
    expect(
      skipReason(
        { targetAmount: eur(7000), updatedAt: EARLIER },
        { targetAmount: eur(9000), updatedAt: 'not a date' },
      ),
    ).toBeUndefined();
  });
});

describe('OVERRIDES_MIGRATION_PROMPT', () => {
  it('tells the member their targets become visible to the space', () => {
    // Not decoration. A target that has only ever been on one device is about
    // to become readable by every member; softening this sentence would make
    // the import something the member did not actually agree to.
    expect(OVERRIDES_MIGRATION_PROMPT.body).toContain('visible to everyone');
  });

  it('promises the newest edit wins, which skipReason above actually does', () => {
    expect(OVERRIDES_MIGRATION_PROMPT.detail).toContain('most recently');
  });

  it('says hidden amounts stay on this device and are not imported', () => {
    expect(OVERRIDES_MIGRATION_PROMPT.detail).toContain('not imported');
  });
});

describe('BudgetusOverridesMigrationService', () => {
  beforeEach(() => {
    localStorage.clear();
    TestBed.resetTestingModule();
  });

  // ── The per-device store guard ────────────────────────────────────────────

  describe('against the default per-device store', () => {
    it('never offers the import', () => {
      // load() would return the local entries themselves, so an "import" reads
      // its own output: nothing to move, a clean zero-import run, and a burnt
      // marker that blocks the real migration forever.
      const { service, storage } = createServiceWithLocalStore();
      seedLocalTarget(storage, KEY, 7000, EARLIER);

      expect(service.shouldOfferImport(SPACE)).toBe(false);
    });

    it('refuses an import instead of burning the marker', () => {
      const { service, storage } = createServiceWithLocalStore();
      seedLocalTarget(storage, KEY, 7000, EARLIER);

      return service.importLocalOverrides(SPACE).then(
        () => {
          throw new Error('expected the import to be refused');
        },
        (e) => {
          expect(e).toBeInstanceOf(OverridesStoreNotSharedError);
          expect(storage.readFlag(service.markerKey(SPACE))).toBe(false);
          // And the targets are untouched, still working per-device.
          expect(storage.readAll(SPACE)[KEY].targetAmount?.value).toBe(7000);
        },
      );
    });

    it('refuses a dismiss instead of burning the marker', () => {
      const { service, storage } = createServiceWithLocalStore();
      seedLocalTarget(storage, KEY, 7000, EARLIER);

      expect(() => service.dismissImport(SPACE)).toThrow(
        OverridesStoreNotSharedError,
      );
      expect(storage.readFlag(service.markerKey(SPACE))).toBe(false);
    });

    it('leaves the real migration offerable once a shared store is bound', () => {
      const local = createServiceWithLocalStore();
      seedLocalTarget(local.storage, KEY, 7000, EARLIER);
      expect(local.service.shouldOfferImport(SPACE)).toBe(false);

      TestBed.resetTestingModule();
      const shared = createService();

      expect(shared.service.shouldOfferImport(SPACE)).toBe(true);
    });
  });

  describe('shouldOfferImport', () => {
    it('is false when this device holds no local targets', () => {
      const { service } = createService();
      expect(service.shouldOfferImport(SPACE)).toBe(false);
    });

    it('is false when the only local entry is a surprise flag', () => {
      const { service, storage } = createService();
      storage.merge(SPACE, KEY, { isSurprise: true });

      expect(service.shouldOfferImport(SPACE)).toBe(false);
    });

    it('is true when this device holds a local target', () => {
      const { service, storage } = createService();
      seedLocalTarget(storage, KEY, 7000, EARLIER);

      expect(service.shouldOfferImport(SPACE)).toBe(true);
    });

    it('is false once for this space, and still true for another', async () => {
      const { service, storage } = createService();
      seedLocalTarget(storage, KEY, 7000, EARLIER);
      storage.merge('space2', KEY, { targetAmount: eur(7000) });

      await service.importLocalOverrides(SPACE);

      expect(service.shouldOfferImport(SPACE)).toBe(false);
      expect(service.shouldOfferImport('space2')).toBe(true);
    });
  });

  describe('dismissImport', () => {
    it('stops the prompt reappearing without moving or deleting anything', () => {
      const { service, store, storage } = createService();
      seedLocalTarget(storage, KEY, 7000, EARLIER);

      service.dismissImport(SPACE);

      expect(service.shouldOfferImport(SPACE)).toBe(false);
      expect(store.saved).toEqual([]);
      expect(storage.readAll(SPACE)[KEY].targetAmount?.value).toBe(7000);
    });
  });

  describe('importLocalOverrides', () => {
    it('writes each local target into the space under its own key', async () => {
      const { service, store, storage } = createService();
      seedLocalTarget(storage, KEY, 7000, EARLIER);
      seedLocalTarget(storage, OTHER_KEY, 70000, EARLIER);

      const result = await service.importLocalOverrides(SPACE);

      expect(result.imported).toBe(2);
      expect(store.saved.map((s) => s.key).sort()).toEqual(
        [KEY, OTHER_KEY].sort(),
      );
    });

    it('removes the imported target locally, so there is one answer', async () => {
      const { service, storage } = createService();
      seedLocalTarget(storage, KEY, 7000, EARLIER);

      await service.importLocalOverrides(SPACE);

      expect(storage.readAll(SPACE)[KEY]).toBeUndefined();
    });

    it('never migrates a surprise flag, and leaves it working locally', async () => {
      const { service, store, storage } = createService();
      seedLocalTarget(storage, KEY, 7000, EARLIER);
      storage.merge(SPACE, KEY, { isSurprise: true });

      const result = await service.importLocalOverrides(SPACE);

      expect(store.saved).toHaveLength(1);
      expect(store.saved[0].patch).toEqual({ targetAmount: eur(7000) });
      expect(store.saved[0].patch.isSurprise).toBeUndefined();
      // The flag survives, alone, because it is the only copy there is.
      expect(storage.readAll(SPACE)[KEY].isSurprise).toBe(true);
      expect(storage.readAll(SPACE)[KEY].targetAmount).toBeUndefined();
      expect(result.localFlagsKept).toBe(1);
    });

    it('IMPORTS a local target edited after the space one', async () => {
      // The promise the prompt makes. Before this fix a strictly newer local
      // edit was discarded for the crime of being local.
      const { service, store, storage } = createService();
      store.shared$.next({
        [KEY]: { targetAmount: eur(9000), updatedAt: EARLIER },
      });
      seedLocalTarget(storage, KEY, 7000, LATER);

      const result = await service.importLocalOverrides(SPACE);

      expect(result.imported).toBe(1);
      expect(store.saved).toEqual([
        { key: KEY, patch: { targetAmount: eur(7000) } },
      ]);
    });

    it('keeps the space target when it is the more recent edit', async () => {
      const { service, store, storage } = createService();
      store.shared$.next({
        [KEY]: { targetAmount: eur(9000), updatedAt: LATER },
      });
      seedLocalTarget(storage, KEY, 7000, EARLIER);

      const result = await service.importLocalOverrides(SPACE);

      expect(result.imported).toBe(0);
      expect(result.skipped).toBe(1);
      expect(result.skippedByReason['space-is-newer']).toBe(1);
      expect(store.saved).toEqual([]);
    });

    it('keeps the space target when the local one predates stamping', async () => {
      const { service, store, storage } = createService();
      store.shared$.next({
        [KEY]: { targetAmount: eur(9000), updatedAt: LATER },
      });
      seedLocalTarget(storage, KEY, 7000, undefined);

      const result = await service.importLocalOverrides(SPACE);

      expect(result.imported).toBe(0);
      expect(result.skippedByReason['local-is-unstamped']).toBe(1);
    });

    it('leaves a skipped local target alone rather than deleting it', async () => {
      const { service, store, storage } = createService();
      store.shared$.next({
        [KEY]: { targetAmount: eur(9000), updatedAt: LATER },
      });
      seedLocalTarget(storage, KEY, 7000, EARLIER);

      await service.importLocalOverrides(SPACE);

      expect(storage.readAll(SPACE)[KEY].targetAmount?.value).toBe(7000);
    });

    it('imports what it can while skipping what the space answers better', async () => {
      const { service, store, storage } = createService();
      store.shared$.next({
        [KEY]: { targetAmount: eur(9000), updatedAt: LATER },
      });
      seedLocalTarget(storage, KEY, 7000, EARLIER);
      seedLocalTarget(storage, OTHER_KEY, 70000, EARLIER);

      const result = await service.importLocalOverrides(SPACE);

      expect(result).toEqual({
        imported: 1,
        skipped: 1,
        skippedByReason: { 'space-is-newer': 1, 'local-is-unstamped': 0 },
        localFlagsKept: 0,
      });
      expect(store.saved.map((s) => s.key)).toEqual([OTHER_KEY]);
    });

    it('is one-shot: a second run imports nothing', async () => {
      const { service, store, storage } = createService();
      seedLocalTarget(storage, KEY, 7000, EARLIER);

      await service.importLocalOverrides(SPACE);
      const second = await service.importLocalOverrides(SPACE);

      expect(second.imported).toBe(0);
      expect(store.saved).toHaveLength(1);
    });

    it('marks the space as done even when there was nothing to import', async () => {
      const { service } = createService();
      const result = await service.importLocalOverrides(SPACE);

      expect(result.imported).toBe(0);
      expect(service.shouldOfferImport(SPACE)).toBe(false);
    });

    it('keys the one-shot marker by space and storage version', () => {
      const { service } = createService();
      expect(service.markerKey(SPACE)).toBe(
        'budgetus:overrides:imported:v2:space1',
      );
    });
  });
});
