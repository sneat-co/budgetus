import { Injectable, Injector, inject } from '@angular/core';
import { Firestore as AngularFirestore } from 'firebase/firestore';
import { SneatApiService } from '@sneat/api';
import { IIdAndBriefAndDbo } from '@sneat/core';
import { IBudgetOverridePatch } from '@sneat/extension-budgetus-contract';
import { ModuleSpaceItemService } from '@sneat/space-services';
import { Observable, combineLatest, firstValueFrom } from 'rxjs';
import { map } from 'rxjs/operators';
import { BudgetusOverridesStore } from './budgetus-overrides-store';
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
  readonly updatedAt?: string;
  readonly updatedBy?: string;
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
        this.injector.get(AngularFirestore),
        this.api,
      );
    }
    return this.items.watchModuleSpaceItems<IBudgetOverrideDbo>(spaceID);
  }

  load(spaceID: string): Observable<Record<string, IBudgetOverridePatch>> {
    return combineLatest([
      this.watchSharedOverrides(spaceID),
      this.local.watchAll(spaceID),
    ]).pipe(
      map(([shared, localOnly]) => {
        const merged: Record<string, IBudgetOverridePatch> = {};
        for (const item of shared) {
          const dbo = item.dbo;
          if (!dbo || typeof dbo.targetAmountMinor !== 'number') {
            // A document without a readable amount is not a target. Skipping it
            // shows the projected figure, which is at least true.
            continue;
          }
          merged[item.id] = {
            targetAmount: {
              currency: dbo.currency,
              value: dbo.targetAmountMinor,
            },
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
    if (patch.isSurprise !== undefined) {
      this.local.merge(spaceID, overrideKey, {
        isSurprise: patch.isSurprise,
      });
    }
    if (patch.targetAmount === undefined) {
      return;
    }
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

  async delete(spaceID: string, overrideKey: string): Promise<void> {
    const request: IDeleteOverrideRequest = { spaceID, overrideID: overrideKey };
    await firstValueFrom(
      this.api.post<void>('budgetus/overrides_delete', request),
    );
    // Only after the shared target is gone: a local flag removed ahead of a
    // failed request would unmask an amount whose target is still in place.
    this.local.remove(spaceID, overrideKey);
  }
}
