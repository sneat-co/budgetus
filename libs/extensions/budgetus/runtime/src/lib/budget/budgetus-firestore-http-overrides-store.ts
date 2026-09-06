import { Injectable, Injector, inject } from '@angular/core';
import { getFirestore } from 'firebase/firestore';
import { SneatApiService } from '@sneat/api';
import { IIdAndBriefAndDbo, SNEAT_FIREBASE_APP } from '@sneat/core';
import { IBudgetOverridePatch } from '@sneat/extension-budgetus-contract';
import { ModuleSpaceItemService } from '@sneat/space-services';
import { Observable, combineLatest, firstValueFrom } from 'rxjs';
import { map } from 'rxjs/operators';
import { assertStorableOverrideKey } from './budget-override-keys';
import {
  BudgetusOverridesStore,
  IBudgetOverrideEntry,
} from './budgetus-overrides-store';
import { LocalOverridesStorage } from './budgetus-local-overrides-storage';

/**
 * One override document as the backend stores it at
 * `/spaces/{spaceID}/ext/budgetus/overrides/{overrideKey}`.
 *
 * The amount is an integer number of MINOR UNITS, matching both the backend
 * record and this extension's one units convention. There is no `isSurprise`
 * field, and there is not meant to be one.
 */
export interface IBudgetOverrideDbo {
  readonly targetAmountMinor: number;
  readonly currency: string;
  /**
   * When the backend last wrote this override.
   *
   * The Go record types it as `time.Time`, which the Firestore client hands back
   * as a `Timestamp` object rather than a string — so this accepts both shapes
   * and {@link toISOString} narrows them. Typing it as `string` alone compiled
   * fine and would have produced `undefined` at runtime for every real
   * document, quietly disabling the comparison the migration depends on.
   */
  readonly updatedAt?: string | Date | { toDate(): Date };
  readonly updatedBy?: string;
}

/** A Firestore `updatedAt` in any of its shapes, as an ISO string. */
export function toISOString(
  value: string | Date | { toDate(): Date } | undefined,
): string | undefined {
  if (value === undefined || value === null) {
    return undefined;
  }
  if (typeof value === 'string') {
    return value;
  }
  if (value instanceof Date) {
    return value.toISOString();
  }
  if (typeof value.toDate === 'function') {
    return value.toDate().toISOString();
  }
  return undefined;
}

/** Request body of POST /v0/budgetus/overrides_set. */
interface ISetOverrideRequest {
  readonly spaceID: string;
  readonly overrideID: string;
  readonly targetAmountMinor: number;
  readonly currency: string;
}

/** Request body of POST /v0/budgetus/overrides_delete. */
interface IDeleteOverrideRequest {
  readonly spaceID: string;
  readonly overrideID: string;
}

/**
 * Overrides shared across a space: **target amounts only**.
 *
 * Reads come from client Firestore, which Firestore rules already gate on space
 * membership (`/spaces/{space}/{document=**}` grants a member a recursive read).
 * Writes go over HTTP, because the rules grant no write at all — that split is
 * the platform convention, and it is why this class needs both a Firestore
 * handle and an API client.
 *
 * ## What is shared, and what is not
 *
 * Only `targetAmount` leaves the device. `isSurprise` stays in `localStorage`
 * here exactly as it does in {@link LocalBudgetusOverridesStore}, and the two
 * are merged on read: shared targets first, local flags over the top.
 *
 * Surprise masking is a **per-device courtesy, not a secret.** It stops an
 * amount appearing on screen while someone is looking over your shoulder. It
 * does not hide anything from anyone: every member of the space can read the
 * target, the amount it overrides, and the line it belongs to. Keeping the flag
 * local is not what protects the surprise — it is simply that uploading "this
 * line is a gift" would tell the server and every other member's client exactly
 * which lines someone wanted unseen, which is a bigger leak than the flag
 * prevents. Do not describe this as private, and do not put a secret in it.
 *
 * ## Not the default binding
 *
 * `provideBudgetus()` binds {@link LocalBudgetusOverridesStore}. A host opts
 * into this one only once the budgetus backend routes are mounted in its API:
 *
 * ```ts
 * { provide: BudgetusOverridesStore, useClass: FirestoreHttpOverridesStore }
 * ```
 *
 * Binding it against a host whose API does not serve `/v0/budgetus/overrides_*`
 * makes every save fail. It fails loudly rather than silently, but it fails.
 */
@Injectable()
export class FirestoreHttpOverridesStore extends BudgetusOverridesStore {
  private readonly local = inject(LocalOverridesStorage);
  private readonly injector = inject(Injector);
  protected readonly api = inject(SneatApiService);

  private items?: ModuleSpaceItemService<IBudgetOverrideDbo, IBudgetOverrideDbo>;

  /** Targets written here are readable by every member of the space. */
  override get isShared(): boolean {
    return true;
  }

  /**
   * The shared half of the read: every override document in this space.
   *
   * Separated from the merge below so the merge — which is where the privacy
   * rule lives — can be exercised without a Firestore handle, and so the
   * Firestore client is not resolved at all by a host that binds this store but
   * never opens the budget page.
   */
  protected watchSharedOverrides(
    spaceID: string,
  ): Observable<IIdAndBriefAndDbo<IBudgetOverrideDbo, IBudgetOverrideDbo>[]> {
    if (!this.items) {
      this.items = new ModuleSpaceItemService<
        IBudgetOverrideDbo,
        IBudgetOverrideDbo
      >(
        this.injector,
        'budgetus',
        'overrides',
        getFirestore(this.injector.get(SNEAT_FIREBASE_APP)),
        this.api,
      );
    }
    return this.items.watchModuleSpaceItems<IBudgetOverrideDbo>(spaceID);
  }

  load(spaceID: string): Observable<Record<string, IBudgetOverrideEntry>> {
    return combineLatest([
      this.watchSharedOverrides(spaceID),
      this.local.watchAll(spaceID),
    ]).pipe(
      map(([shared, localOnly]) => {
        const merged: Record<string, IBudgetOverrideEntry> = {};
        for (const item of shared) {
          const dbo = item.dbo;
          if (!dbo || typeof dbo.targetAmountMinor !== 'number') {
            // A document without a readable amount is not a target. Skipping it
            // shows the projected figure, which is at least true.
            continue;
          }
          const updatedAt = toISOString(dbo.updatedAt);
          merged[item.id] = {
            targetAmount: {
              currency: dbo.currency,
              value: dbo.targetAmountMinor,
            },
            // Carried through, not dropped: the migration compares it to decide
            // which of two competing targets survives.
            ...(updatedAt ? { updatedAt } : {}),
          };
        }
        // Local flags go over the top, never under: the local copy is the only
        // copy of a surprise flag, and a shared entry carries no flag to lose.
        // A local targetAmount left over from before the migration is ignored
        // here on purpose — the space is the answer to "what is the target"
        // once a shared store is bound.
        for (const [key, patch] of Object.entries(localOnly)) {
          if (patch.isSurprise === undefined) {
            continue;
          }
          merged[key] = { ...merged[key], isSurprise: patch.isSurprise };
        }
        return merged;
      }),
    );
  }

  async save(
    spaceID: string,
    overrideKey: string,
    patch: IBudgetOverridePatch,
  ): Promise<void> {
    assertStorableOverrideKey(overrideKey);
    // The shared write goes FIRST, for the same reason delete removes the local
    // flag last: a flag stored against a target that then failed to save leaves
    // this device masking an amount the space never agreed to. Ordering the two
    // writes so the failure path leaves nothing behind costs nothing when they
    // both succeed.
    if (patch.targetAmount !== undefined) {
      const request: ISetOverrideRequest = {
        spaceID,
        overrideID: overrideKey,
        targetAmountMinor: patch.targetAmount.value,
        currency: patch.targetAmount.currency,
      };
      await firstValueFrom(
        this.api.post<void>('budgetus/overrides_set', request),
      );
    }
    if (patch.isSurprise !== undefined) {
      this.local.merge(spaceID, overrideKey, {
        isSurprise: patch.isSurprise,
      });
    }
  }

  async delete(spaceID: string, overrideKey: string): Promise<void> {
    assertStorableOverrideKey(overrideKey);
    const request: IDeleteOverrideRequest = { spaceID, overrideID: overrideKey };
    await firstValueFrom(
      this.api.post<void>('budgetus/overrides_delete', request),
    );
    // Only after the shared target is gone: a local flag removed ahead of a
    // failed request would unmask an amount whose target is still in place.
    this.local.remove(spaceID, overrideKey);
  }
}
