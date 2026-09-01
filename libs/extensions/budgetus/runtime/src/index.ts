export * from './lib/provide-budgetus';

// The data-source seam and the shapes a host must produce to override it.
//
// A host app with real assetus/calendarius services implements
// BudgetusDataSource and overrides the binding provideBudgetus() sets up:
//   { provide: BudgetusDataSource, useClass: SneatAppBudgetusDataSource }
// Everything a host needs to do that — and nothing else — is exported here.
export {
  BudgetusDataSource,
  DemoBudgetusDataSource,
} from './lib/budget/budgetus-data-source';
export type {
  AssetRenewalKind,
  IAssetRenewalSourceItem,
  IHappeningPriceSourceItem,
  IHappeningSourceItem,
  IPriceTerm,
  PriceTermUnit,
  RepeatPeriod,
} from './lib/budget/budgetus-source-types';

// Guarded helpers a host needs when mapping real records into source items.
// participantContactIDsFromRelated in particular must be used instead of the
// platform's getRelatedItemIDs, which throws on a related map that has no
// contactus key.
export {
  defaultBudgetWindow,
  normalizeMemberID,
  participantContactIDsFromRelated,
  windowMonthsISO,
} from './lib/budget/budget-projection';
