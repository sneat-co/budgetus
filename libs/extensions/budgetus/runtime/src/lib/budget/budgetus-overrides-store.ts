import { Injectable } from '@angular/core';
import { IBudgetOverridePatch } from '@sneat/extension-budgetus-contract';

/**
 * Per-space budget overrides (target amount / surprise flag), in localStorage.
 *
 * The key is versioned. v1 held demo-era overrides keyed by ids that predate
 * per-price line identity (`happening:{happeningID}` with no price or month), so
 * they cannot be mapped onto a specific price and are deliberately DISCARDED
 * rather than silently reattached to the wrong line. Bumping the key is what
 * makes that discard explicit instead of leaving stale money on the page.
 *
 * Prototype persistence: the real store is Firestore at
 * `/spaces/{spaceID}/ext/budgetus/overrides/{lineItemId}`. Swapping the bodies
 * of load()/save() for that does not change this class's surface.
 */
@Injectable()
export class BudgetusOverridesStore {
  /** Bump when a change to line ids invalidates previously saved overrides. */
  static readonly STORAGE_VERSION = 'v2';

  private storageKey(spaceID: string): string {
    return `budgetus:overrides:${BudgetusOverridesStore.STORAGE_VERSION}:${spaceID}`;
  }

  load(spaceID: string): Record<string, IBudgetOverridePatch> {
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

  save(spaceID: string, lineItemId: string, patch: IBudgetOverridePatch): void {
    try {
      const all = this.load(spaceID);
      all[lineItemId] = { ...all[lineItemId], ...patch };
      localStorage.setItem(this.storageKey(spaceID), JSON.stringify(all));
    } catch (e) {
      // A full or unavailable localStorage must not take the budget page down.
      console.error('Failed to save budgetus override to localStorage', e);
    }
  }
}
