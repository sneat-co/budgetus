import { Injectable } from '@angular/core';
import { IBudgetOverridePatch } from '@sneat/extension-budgetus-contract';
import { BehaviorSubject, Observable } from 'rxjs';
import { map } from 'rxjs/operators';

/**
 * Raw per-device override storage in `localStorage`, shared by both stores.
 *
 * {@link LocalBudgetusOverridesStore} keeps everything here.
 * {@link FirestoreHttpOverridesStore} keeps only the surprise flags here, and
 * gets target amounts from the space.
 *
 * The key is versioned. v1 held demo-era overrides keyed by ids that predate
 * per-price line identity (`happening:{happeningID}` with no price or month), so
 * they cannot be mapped onto a specific price and are deliberately DISCARDED
 * rather than silently reattached to the wrong line. Bumping the key is what
 * makes that discard explicit instead of leaving stale money on the page.
 *
 * The v2 key is unchanged by the move to a space-backed store: an override
 * written before that move is still readable, which is what makes the migration
 * an import rather than a rescue.
 */
@Injectable({ providedIn: 'root' })
export class LocalOverridesStorage {
  /** Bump when a change to override keys invalidates previously saved data. */
  static readonly STORAGE_VERSION = 'v2';

  // One tick per write, so a store built on this can re-emit. Scoped to this
  // service instance rather than to a caller, so a save made anywhere refreshes
  // every open budget view. It carries no payload: reads go back to
  // localStorage, which is the only writer.
  private readonly changed$ = new BehaviorSubject<void>(undefined);

  storageKey(spaceID: string): string {
    return `budgetus:overrides:${LocalOverridesStorage.STORAGE_VERSION}:${spaceID}`;
  }

  /** Everything stored for this space right now. */
  readAll(spaceID: string): Record<string, IBudgetOverridePatch> {
    try {
      const raw = localStorage.getItem(this.storageKey(spaceID));
      return raw
        ? (JSON.parse(raw) as Record<string, IBudgetOverridePatch>)
        : {};
    } catch (e) {
      console.error('Failed to parse budgetus overrides from localStorage', e);
      return {};
    }
  }

  /** Everything stored for this space, re-emitted after every write. */
  watchAll(spaceID: string): Observable<Record<string, IBudgetOverridePatch>> {
    return this.changed$.pipe(map(() => this.readAll(spaceID)));
  }

  /** Merges `patch` into the entry under `overrideKey`. */
  merge(
    spaceID: string,
    overrideKey: string,
    patch: IBudgetOverridePatch,
  ): void {
    this.writeAll(spaceID, (all) => {
      all[overrideKey] = { ...all[overrideKey], ...patch };
    });
  }

  /** Removes the entry under `overrideKey` entirely. */
  remove(spaceID: string, overrideKey: string): void {
    this.writeAll(spaceID, (all) => {
      delete all[overrideKey];
    });
  }

  /**
   * Removes only the target amount under `overrideKey`, keeping any surprise
   * flag. Used by the migration: once a target lives in the space, the local
   * copy is a stale second answer to "what is the target", but the flag beside
   * it is still the only copy of a per-device preference.
   */
  removeTargetAmount(spaceID: string, overrideKey: string): void {
    this.writeAll(spaceID, (all) => {
      const entry = all[overrideKey];
      if (!entry) {
        return;
      }
      if (entry.isSurprise === undefined) {
        delete all[overrideKey];
        return;
      }
      all[overrideKey] = { isSurprise: entry.isSurprise };
    });
  }

  /** Reads a one-shot marker, e.g. "this device already offered the import". */
  readFlag(key: string): boolean {
    try {
      return localStorage.getItem(key) !== null;
    } catch (e) {
      // An unavailable localStorage means the marker cannot be read, which is
      // indistinguishable from "not set". Saying "not set" makes a prompt
      // appear again rather than silently never appearing.
      console.error('Failed to read budgetus flag from localStorage', e);
      return false;
    }
  }

  /** Writes a one-shot marker. */
  writeFlag(key: string): void {
    try {
      localStorage.setItem(key, new Date().toISOString());
    } catch (e) {
      console.error('Failed to write budgetus flag to localStorage', e);
    }
  }

  private writeAll(
    spaceID: string,
    mutate: (all: Record<string, IBudgetOverridePatch>) => void,
  ): void {
    try {
      const all = this.readAll(spaceID);
      mutate(all);
      localStorage.setItem(this.storageKey(spaceID), JSON.stringify(all));
    } catch (e) {
      // A full or unavailable localStorage must not take the budget page down.
      console.error('Failed to save budgetus override to localStorage', e);
    }
    // Tick even on failure: the in-memory view should re-read and show what is
    // actually stored, rather than keep displaying a value that did not save.
    this.changed$.next();
  }
}
