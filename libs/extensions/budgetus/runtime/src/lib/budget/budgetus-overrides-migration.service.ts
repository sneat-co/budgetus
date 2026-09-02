import { Injectable, inject } from '@angular/core';
import { firstValueFrom } from 'rxjs';
import {
  BudgetusOverridesStore,
  IBudgetOverrideEntry,
} from './budgetus-overrides-store';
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
 * quietly reword the promise the import is made under. Each sentence below is a
 * claim this service has to actually honour — the tests assert the BEHAVIOUR,
 * not the wording, because a test that only pins the words will keep passing
 * while the code stops matching them.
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

/** Why one local target was not imported. */
export type OverrideSkipReason =
  /** The space held a target edited more recently than this one. */
  | 'space-is-newer'
  /**
   * Both targets exist and neither can be shown to be newer, because the local
   * one predates stamping. Ties go to the space — see the class doc.
   */
  | 'local-is-unstamped';

/** What an import did, so a caller can tell the member. */
export interface IOverridesImportResult {
  /** Targets written into the space. */
  readonly imported: number;
  /** Targets left alone because the space already held a better answer. */
  readonly skipped: number;
  /** Why each skip happened, for a caller that wants to explain it. */
  readonly skippedByReason: Readonly<Record<OverrideSkipReason, number>>;
  /** Surprise flags left where they were. Never migrated, by design. */
  readonly localFlagsKept: number;
}

/** Thrown when an import is attempted against a per-device store. */
export class OverridesStoreNotSharedError extends Error {
  constructor() {
    super(
      'budgetus: the bound BudgetusOverridesStore is per-device, so there is ' +
        'nothing to import into. Bind a shared store (FirestoreHttpOverridesStore) ' +
        'before offering the import.',
    );
    this.name = 'OverridesStoreNotSharedError';
  }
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
 * ## Only against a shared store
 *
 * Both entry points refuse unless the bound store reports `isShared`. Run
 * against the default per-device store, an "import" reads its own output: it
 * finds every local target already present, imports nothing, reports a clean
 * run and burns the one-shot marker — after which the real migration can never
 * be offered, because the marker says this device was already asked. That is a
 * silent, permanent data-stranding bug, so it is refused rather than guarded by
 * a comment.
 *
 * ## What is NOT imported
 *
 * Surprise flags. They are per-device by design (see
 * {@link BudgetusOverridesStore}), so a device that masks a gift keeps masking
 * it and no other device learns which line is a gift. The local entry survives
 * the import for exactly that reason.
 *
 * ## Conflicts: the most recently edited target is kept
 *
 * Both sides carry `updatedAt`, and the newer one wins — which is what the
 * prompt promises. A local edit made this morning therefore beats a target
 * somebody set in the space last week, rather than being discarded for the
 * crime of being local.
 *
 * One case cannot be decided by comparison: a local target written before
 * stamping existed has no timestamp, and no timestamp can be invented for it.
 * There, the space wins. That is the conservative direction — the space's copy
 * is one somebody wrote deliberately through the backend and that other members
 * may already be planning against, whereas the unstamped local one is of
 * unknown age and visible to nobody. The member is told which targets were
 * skipped and why, so a genuinely newer local edit is re-enterable rather than
 * lost without trace.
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
   * Whether a host should show the import prompt: a shared store is bound, this
   * device holds at least one local target, and it has not already been asked
   * for this space.
   */
  shouldOfferImport(spaceID: string): boolean {
    if (!this.store.isShared) {
      return false;
    }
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
    if (!this.store.isShared) {
      throw new OverridesStoreNotSharedError();
    }
    this.local.writeFlag(this.markerKey(spaceID));
  }

  /**
   * Imports this device's local targets into the space.
   *
   * Call only after an explicit yes to {@link OVERRIDES_MIGRATION_PROMPT}.
   */
  async importLocalOverrides(spaceID: string): Promise<IOverridesImportResult> {
    if (!this.store.isShared) {
      throw new OverridesStoreNotSharedError();
    }
    const shared = await firstValueFrom(this.store.load(spaceID));
    const targets = this.localTargets(spaceID);

    let imported = 0;
    const skippedByReason: Record<OverrideSkipReason, number> = {
      'space-is-newer': 0,
      'local-is-unstamped': 0,
    };

    for (const [key, entry] of targets) {
      const skip = skipReason(entry, shared[key]);
      if (skip) {
        skippedByReason[skip]++;
        continue;
      }
      await this.store.save(spaceID, key, {
        targetAmount: entry.targetAmount,
      });
      // Drop only the amount. The surprise flag beside it, if any, is the only
      // copy of a per-device preference and is deliberately left behind.
      this.local.removeTargetAmount(spaceID, key);
      imported++;
    }

    this.local.writeFlag(this.markerKey(spaceID));
    return {
      imported,
      skipped: skippedByReason['space-is-newer'] + skippedByReason['local-is-unstamped'],
      skippedByReason,
      localFlagsKept: this.localFlagCount(spaceID),
    };
  }

  /** Local entries that carry a target amount, as [key, entry] pairs. */
  private localTargets(spaceID: string): [string, IBudgetOverrideEntry][] {
    return Object.entries(this.local.readAll(spaceID)).filter(
      ([, entry]) => entry.targetAmount !== undefined,
    );
  }

  private localFlagCount(spaceID: string): number {
    return Object.values(this.local.readAll(spaceID)).filter(
      (entry) => entry.isSurprise !== undefined,
    ).length;
  }
}

/**
 * Why this local target should not be imported, or `undefined` to import it.
 *
 * Exported so the rule is testable on its own, without a store or a space.
 */
export function skipReason(
  local: IBudgetOverrideEntry,
  shared: IBudgetOverrideEntry | undefined,
): OverrideSkipReason | undefined {
  if (shared?.targetAmount === undefined) {
    // Nothing to conflict with: the space has no answer for this line.
    return undefined;
  }
  if (local.updatedAt === undefined) {
    return 'local-is-unstamped';
  }
  if (shared.updatedAt === undefined) {
    // The space's copy is unstamped and the local one is not. A stamped edit is
    // the only one of the two whose age is known, so it is the one that can be
    // shown to be the most recent — which is what was promised.
    return undefined;
  }
  const localAt = Date.parse(local.updatedAt);
  const sharedAt = Date.parse(shared.updatedAt);
  // Parsed rather than compared as strings: two ISO instants that mean the same
  // moment can be written differently (a "+00:00" offset instead of "Z", or a
  // different number of fractional digits), and lexicographic order gets those
  // wrong. An unparseable stamp is treated as no stamp at all rather than as
  // NaN silently losing every comparison it takes part in.
  if (Number.isNaN(localAt)) {
    return 'local-is-unstamped';
  }
  if (Number.isNaN(sharedAt)) {
    return undefined;
  }
  return localAt > sharedAt ? undefined : 'space-is-newer';
}
