import { Provider } from '@angular/core';
import { BUDGETUS_SERVICE } from '@sneat/extension-budgetus-contract';
import {
  BudgetusDataSource,
  BudgetusOverridesStore,
  BudgetusProjectionService,
  UnconfiguredBudgetusDataSource,
  LocalBudgetusOverridesStore,
  SplitusActualBillsSource,
} from './budget';
import { BudgetusService, ListService } from './services';

// The extension's single root register function: binds EVERY always-on contract
// token to its concrete implementation in one place, so a host enables the whole
// extension by calling provideBudgetus() once at bootstrap. Consumers
// depend only on the contract tokens/interfaces and never import this factory or
// the impl classes directly.
//
// Heavy, route-only capabilities (a details page that pulls in a sibling
// extension's service, etc.) are NOT bound here — ship them as lazy, route-scoped
// provider bundles instead, so they load only when their route is opened. See the
// README "Wiring extension services (DI)" section and the frontend-apps standard:
// https://github.com/sneat-co/sneat-libs/blob/main/docs/extension-standards/frontend-apps.md
export function provideBudgetus(): Provider[] {
  return [
    ListService,
    BudgetusProjectionService,
    SplitusActualBillsSource,
    // Per-device localStorage is the default, and the honest one: nothing here
    // reaches a server, so nothing here can fail on a route a host has not
    // mounted. A host whose API serves /v0/budgetus/overrides_* OVERRIDES this
    // binding after calling provideBudgetus(), which is what makes targets
    // follow a member across devices and become visible to the space:
    //   { provide: BudgetusOverridesStore, useClass: FirestoreHttpOverridesStore }
    { provide: BudgetusOverridesStore, useClass: LocalBudgetusOverridesStore },
    // The standalone app must disclose that extension projections are not wired.
    // without a backend. A host with real assetus/calendarius services
    // OVERRIDES this binding after calling provideBudgetus():
    //   { provide: BudgetusDataSource, useClass: SneatAppBudgetusDataSource }
    { provide: BudgetusDataSource, useClass: UnconfiguredBudgetusDataSource },
    BudgetusService,
    { provide: BUDGETUS_SERVICE, useExisting: BudgetusService },
  ];
}
