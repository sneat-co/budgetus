import { Injectable, inject } from '@angular/core';
import { IBudgetOverridePatch } from '@sneat/extension-budgetus-contract';
import { firstValueFrom } from 'rxjs';
import { BudgetusOverridesStore } from './budgetus-overrides-store';
import { LocalOverridesStorage } from './budgetus-local-overrides-storage';

/**
 * The exact words the prompt must say before anything is imported.
 *
 * The sentence about visibility is not decoration and must not be softened: a
 * target that has only ever been on one device is about to become readable by
 * every member of the space. Somebody who set "£400 — mum's 60th" as a private
 * note to self is entitled to know that before it moves, not after.
 *
 * The copy lives here, next to the code that acts on the answer, so a UI cannot
 * quietly reword the promise the import is made under.
 */
export const OVERRIDES_MIGRATION_PROMPT = {
  title: 'Share your budget targets with this space?',
  body:
    'The targets you have set are stored on this device only. Importing them ' +
    'moves them into the space, so they follow you to your other devices — ' +
    'and they become visible to everyone in this space.',
  detail:
    'Where a target already exists in the space, the one edited most recently ' +
    'is kept. Amounts you have chosen to hide stay hidden on this device only; ' +
    'they are not imported.',
  confirm: 'Import and share',
  dismiss: 'Keep them on this device',
} as const;

/** What an import did, so a caller can tell the member. */
export interface IOverridesImportResult {
  /** Targets written into the space. */
  readonly imported: number;
  /** Targets skipped because the space already held a newer one. */
  readonly skippedAsOlder: number;
  /** Surprise flags left where they were. Never migrated, by design. */
  readonly localFlagsKept: number;
}

/**
 * One-time import of this device's local budget targets into the space.
 *
 * ## Explicit, never silent
 *
 * Nothing here runs on its own. A host asks {@link shouldOfferImport} and, only
 * if a member says yes to {@link OVERRIDES_MIGRATION_PROMPT}, calls
 * {@link importLocalOverrides}. Moving somebody's private notes into a shared
 * space is not a housekeeping detail that can be done on their behalf.
 *
 * ## What is NOT imported
 *
 * Surprise flags. They are per-device by design (see
 * {@link BudgetusOverridesStore}), so a device that masks a gift keeps masking
 * it and no other device learns which line is a gift. The local entry survives
 * the import for exactly that reason.
 *
 * ## Conflicts
 *
 * Newest `updatedAt` wins. A local target is imported only when the space holds
 * no target for that key — a target already in the space was written through
 * the backend, which stamps it, and it is by definition newer than a local copy
 * that has been sitting unstamped on one device since before the space had a
 * store at all. Overwriting it would let a stale laptop silently undo an edit
 * somebody made on their phone this morning.
 *
 * ## Once per space, per device
 *
 * The marker is written after a completed run and after an explicit decline, so
 * a member is asked once and can get on with using the page. It is a
 * `localStorage` key, so a member who genuinely wants to be asked again on a
 * fresh device is.
 */
@Injectable({ providedIn: 'root' })
export class BudgetusOverridesMigrationService {
  private readonly local = inject(LocalOverridesStorage);
  private readonly store = inject(BudgetusOverridesStore);

  /** The one-shot marker key for a space, on this device. */
  markerKey(spaceID: string): string {
    return `budgetus:overrides:imported:${LocalOverridesStorage.STORAGE_VERSION}:${spaceID}`;
  }

  /**
   * Whether a host should show the import prompt: this device holds at least one
   * local target, and has not already been asked for this space.
   */
  shouldOfferImport(spaceID: string): boolean {
    if (this.local.readFlag(this.markerKey(spaceID))) {
      return false;
    }
    return this.localTargets(spaceID).length > 0;
  }

  /**
   * Records that this device has been asked and the member said no.
   *
   * Called on decline so the prompt does not reappear on the next page load.
   * Nothing is moved and nothing is deleted: a declined import leaves every
   * local target exactly where it was, still working, still per-device.
   */
  dismissImport(spaceID: string): void {
    this.local.writeFlag(this.markerKey(spaceID));
  }

  /**
   * Imports this device's local targets into the space.
   *
   * Call only after an explicit yes to {@link OVERRIDES_MIGRATION_PROMPT}.
   */
  async importLocalOverrides(
    spaceID: string,
  ): Promise<IOverridesImportResult> {
    const shared = await firstValueFrom(this.store.load(spaceID));
    const targets = this.localTargets(spaceID);

    let imported = 0;
    let skippedAsOlder = 0;
    for (const [key, patch] of targets) {
      if (shared[key]?.targetAmount !== undefined) {
        // The space already answers this key, and its answer is the newer one.
        skippedAsOlder++;
        continue;
      }
      await this.store.save(spaceID, key, {
        targetAmount: patch.targetAmount,
      });
      // Drop only the amount. The surprise flag beside it, if any, is the only
      // copy of a per-device preference and is deliberately left behind.
      this.local.removeTargetAmount(spaceID, key);
      imported++;
    }

    this.local.writeFlag(this.markerKey(spaceID));
    return {
      imported,
      skippedAsOlder,
      localFlagsKept: this.localFlagCount(spaceID),
    };
  }

  /** Local entries that carry a target amount, as [key, patch] pairs. */
  private localTargets(spaceID: string): [string, IBudgetOverridePatch][] {
    return Object.entries(this.local.readAll(spaceID)).filter(
      ([, patch]) => patch.targetAmount !== undefined,
    );
  }

  private localFlagCount(spaceID: string): number {
    return Object.values(this.local.readAll(spaceID)).filter(
      (patch) => patch.isSurprise !== undefined,
    ).length;
  }
}
