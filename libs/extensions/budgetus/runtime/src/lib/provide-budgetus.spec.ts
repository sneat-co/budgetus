import { BUDGETUS_SERVICE } from '@sneat/extension-budgetus-contract';
import {
  BudgetusDataSource,
  BudgetusOverridesStore,
  UnconfiguredBudgetusDataSource,
  LocalBudgetusOverridesStore,
} from './budget';
import { BudgetusService, ListService } from './services';
import { provideBudgetus } from './provide-budgetus';

describe('provideBudgetus', () => {
  it('provides ListService and BudgetusService and binds BUDGETUS_SERVICE to BudgetusService', () => {
    const providers = provideBudgetus();
    expect(providers).toContain(ListService);
    expect(providers).toContain(BudgetusService);
    expect(providers).toContainEqual({
      provide: BUDGETUS_SERVICE,
      useExisting: BudgetusService,
    });
  });

  it('defaults the overrides store to the per-device localStorage one', () => {
    // The honest default: nothing here reaches a server, so nothing here can
    // fail on a route a host has not mounted. A host opts into the shared
    // store by overriding this binding once its API serves the routes.
    const providers = provideBudgetus();
    expect(providers).toContainEqual({
      provide: BudgetusOverridesStore,
      useClass: LocalBudgetusOverridesStore,
    });
  });

  it('binds BudgetusDataSource to an honest unconfigured source', () => {
    const providers = provideBudgetus();
    expect(providers).toContainEqual({
      provide: BudgetusDataSource,
      useClass: UnconfiguredBudgetusDataSource,
    });
  });
});
