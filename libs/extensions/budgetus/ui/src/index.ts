export * from './lib/budgetus-routing';
export * from './lib/entries';
export * from './lib/services/budgetus-core-services.module';
export * from './lib/space-menu/budgetus-space-menu.component';

// Embeddable on a host's member page at `member/:contactID/budget`. Optionally
// injects BUDGETUS_SERVICE, so it is safe to place on a page in an app that has
// not enabled budgetus.
export { MemberExpensesCardComponent } from './lib/pages/budget/member-expenses-card.component';

// The import prompt for moving per-device budget targets into the space. NOT
// mounted anywhere yet: a host places it once it has opted into the shared
// overrides store, since until then there is nothing to import into.
export {
  ImportBudgetTargetsCardComponent,
  type IImportBudgetTargetsPrompt,
} from './lib/pages/budget/import-budget-targets-card.component';
