import { Injectable } from '@angular/core';
import { IBudgetOverridePatch } from '@sneat/extension-budgetus-contract';
import { BehaviorSubject, Observable } from 'rxjs';
import { filter, map } from 'rxjs/operators';
import { IBudgetOverrideEntry } from './budgetus-overrides-store';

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

  // One tick per write, carrying the space that changed, so a store built on
  // this can re-emit. It carries no override data: reads go back to
  // localStorage, which is the only writer.
  //
  // The space id is on the tick because a write to one space used to wake every
  // open budget view in every other space, each re-deriving a whole rollup to
  // arrive at exactly what it was already showing. `undefined` is the initial
  // tick and means "everyone reads once".
  private readonly changed$ = new BehaviorSubject<string | undefined>(
    undefined,
  );

  storageKey(spaceID: string): string {
    return `budgetus:overrides:${LocalOverridesStorage.STORAGE_VERSION}:${spaceID}`;
  }

  /** Everything stored for this space right now. */
  readAll(spaceID: string): Record<string, IBudgetOverrideEntry> {
    try {
      const raw = localStorage.getItem(this.storageKey(spaceID));
      return raw
        ? (JSON.parse(raw) as Record<string, IBudgetOverrideEntry>)
        : {};
    } catch (e) {
      console.error('Failed to parse budgetus overrides from localStorage', e);
      return {};
    }
  }

  /** Everything stored for this space, re-emitted after every write to it. */
  watchAll(spaceID: string): Observable<Record<string, IBudgetOverrideEntry>> {
    return this.changed$.pipe(
      // `index === 0` is the value the BehaviorSubject replays to this
      // subscriber the moment it subscribes. It must always pass, whatever
      // space happened to be written to last, or a view opened after an
      // unrelated space's write would sit empty forever waiting for a tick of
      // its own. After that first read, only this space's writes wake it —
      // which is the point: a write to one space used to re-derive a whole
      // rollup in every other open space to arrive at what it already showed.
      filter(
        (changed, index) =>
          index === 0 || changed === undefined || changed === spaceID,
      ),
      map(() => this.readAll(spaceID)),
    );
  }

  /**
   * Merges `patch` into the entry under `overrideKey`, stamping the write.
   *
   * The stamp is what lets the migration honour "the most recently edited
   * target is kept" instead of merely claiming to. Entries written before
   * stamping existed keep no timestamp, and the migration decides that case
   * explicitly rather than inventing one here.
   */
  merge(
    spaceID: string,
    overrideKey: string,
    patch: IBudgetOverridePatch,
    now: () => Date = () => new Date(),
  ): void {
    this.writeAll(spaceID, (all) => {
      all[overrideKey] = {
        ...all[overrideKey],
        ...patch,
        updatedAt: now().toISOString(),
      };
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
      all[overrideKey] = {
        isSurprise: entry.isSurprise,
        ...(entry.updatedAt ? { updatedAt: entry.updatedAt } : {}),
      };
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
    mutate: (all: Record<string, IBudgetOverrideEntry>) => void,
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
    this.changed$.next(spaceID);
  }
}
