import { Injectable } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { IBudgetOverridePatch } from '@sneat/extension-budgetus-contract';
import { BehaviorSubject, Observable } from 'rxjs';
import { LocalOverridesStorage } from './budgetus-local-overrides-storage';
import {
  BudgetusOverridesMigrationService,
  OVERRIDES_MIGRATION_PROMPT,
} from './budgetus-overrides-migration.service';
import { BudgetusOverridesStore } from './budgetus-overrides-store';

const SPACE = 'space1';
const KEY = 'happening:hap1:month1';
const OTHER_KEY = 'asset-renewal:car-1:insurance:2026-03-01';

/** A space-backed store: records writes, and can start with existing targets. */
@Injectable()
class RecordingStore extends BudgetusOverridesStore {
  readonly saved: { key: string; patch: IBudgetOverridePatch }[] = [];
  readonly shared$ = new BehaviorSubject<
    Record<string, IBudgetOverridePatch>
  >({});

  load(): Observable<Record<string, IBudgetOverridePatch>> {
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

describe('OVERRIDES_MIGRATION_PROMPT', () => {
  it('tells the member their targets become visible to the space', () => {
    // Not decoration. A target that has only ever been on one device is about
    // to become readable by every member; softening this sentence would make
    // the import something the member did not actually agree to.
    expect(OVERRIDES_MIGRATION_PROMPT.body).toContain('visible to everyone');
  });

  it('says the newest edit wins on a conflict', () => {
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

  describe('shouldOfferImport', () => {
    it('is false when this device holds no local targets', () => {
      const { service } = createService();
      expect(service.shouldOfferImport(SPACE)).toBe(false);
    });

    it('is false when the only local entry is a surprise flag', () => {
      // Flags are never migrated, so there is nothing to offer to import.
      const { service, storage } = createService();
      storage.merge(SPACE, KEY, { isSurprise: true });

      expect(service.shouldOfferImport(SPACE)).toBe(false);
    });

    it('is true when this device holds a local target', () => {
      const { service, storage } = createService();
      storage.merge(SPACE, KEY, {
        targetAmount: { currency: 'EUR', value: 7000 },
      });

      expect(service.shouldOfferImport(SPACE)).toBe(true);
    });

    it('is false once for this space, and still true for another', async () => {
      const { service, storage } = createService();
      storage.merge(SPACE, KEY, {
        targetAmount: { currency: 'EUR', value: 7000 },
      });
      storage.merge('space2', KEY, {
        targetAmount: { currency: 'EUR', value: 7000 },
      });

      await service.importLocalOverrides(SPACE);

      expect(service.shouldOfferImport(SPACE)).toBe(false);
      expect(service.shouldOfferImport('space2')).toBe(true);
    });
  });

  describe('dismissImport', () => {
    it('stops the prompt reappearing without moving or deleting anything', () => {
      const { service, store, storage } = createService();
      storage.merge(SPACE, KEY, {
        targetAmount: { currency: 'EUR', value: 7000 },
      });

      service.dismissImport(SPACE);

      expect(service.shouldOfferImport(SPACE)).toBe(false);
      expect(store.saved).toEqual([]);
      expect(storage.readAll(SPACE)[KEY].targetAmount?.value).toBe(7000);
    });
  });

  describe('importLocalOverrides', () => {
    it('writes each local target into the space under its own key', async () => {
      const { service, store, storage } = createService();
      storage.merge(SPACE, KEY, {
        targetAmount: { currency: 'EUR', value: 7000 },
      });
      storage.merge(SPACE, OTHER_KEY, {
        targetAmount: { currency: 'EUR', value: 70000 },
      });

      const result = await service.importLocalOverrides(SPACE);

      expect(result.imported).toBe(2);
      expect(store.saved.map((s) => s.key).sort()).toEqual(
        [KEY, OTHER_KEY].sort(),
      );
    });

    it('removes the imported target locally, so there is one answer', async () => {
      const { service, storage } = createService();
      storage.merge(SPACE, KEY, {
        targetAmount: { currency: 'EUR', value: 7000 },
      });

      await service.importLocalOverrides(SPACE);

      expect(storage.readAll(SPACE)[KEY]).toBeUndefined();
    });

    it('never migrates a surprise flag, and leaves it working locally', async () => {
      const { service, store, storage } = createService();
      storage.merge(SPACE, KEY, {
        targetAmount: { currency: 'EUR', value: 7000 },
        isSurprise: true,
      });

      const result = await service.importLocalOverrides(SPACE);

      expect(store.saved).toHaveLength(1);
      expect(store.saved[0].patch).toEqual({
        targetAmount: { currency: 'EUR', value: 7000 },
      });
      expect(store.saved[0].patch.isSurprise).toBeUndefined();
      // The flag survives, alone, because it is the only copy there is.
      expect(storage.readAll(SPACE)[KEY]).toEqual({ isSurprise: true });
      expect(result.localFlagsKept).toBe(1);
    });

    it('keeps the space target when both sides hold one', async () => {
      // A target already in the space came through the backend, which stamped
      // it. A local copy has been sitting unstamped on one device since before
      // the space had a store at all, so the space's is the newer edit.
      const { service, store, storage } = createService();
      store.shared$.next({
        [KEY]: { targetAmount: { currency: 'EUR', value: 9000 } },
      });
      storage.merge(SPACE, KEY, {
        targetAmount: { currency: 'EUR', value: 7000 },
      });

      const result = await service.importLocalOverrides(SPACE);

      expect(result.imported).toBe(0);
      expect(result.skippedAsOlder).toBe(1);
      expect(store.saved).toEqual([]);
    });

    it('leaves a skipped local target alone rather than deleting it', async () => {
      const { service, store, storage } = createService();
      store.shared$.next({
        [KEY]: { targetAmount: { currency: 'EUR', value: 9000 } },
      });
      storage.merge(SPACE, KEY, {
        targetAmount: { currency: 'EUR', value: 7000 },
      });

      await service.importLocalOverrides(SPACE);

      expect(storage.readAll(SPACE)[KEY].targetAmount?.value).toBe(7000);
    });

    it('imports what it can while skipping what the space already answers', async () => {
      const { service, store, storage } = createService();
      store.shared$.next({
        [KEY]: { targetAmount: { currency: 'EUR', value: 9000 } },
      });
      storage.merge(SPACE, KEY, {
        targetAmount: { currency: 'EUR', value: 7000 },
      });
      storage.merge(SPACE, OTHER_KEY, {
        targetAmount: { currency: 'EUR', value: 70000 },
      });

      const result = await service.importLocalOverrides(SPACE);

      expect(result).toEqual({
        imported: 1,
        skippedAsOlder: 1,
        localFlagsKept: 0,
      });
      expect(store.saved.map((s) => s.key)).toEqual([OTHER_KEY]);
    });

    it('is one-shot: a second run imports nothing', async () => {
      const { service, store, storage } = createService();
      storage.merge(SPACE, KEY, {
        targetAmount: { currency: 'EUR', value: 7000 },
      });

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
