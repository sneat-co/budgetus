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
  UnconfiguredBudgetusDataSource,
} from './lib/budget/budgetus-data-source';
export type {
  AssetRenewalKind,
  IAssetRenewalSourceItem,
  IBudgetActualBillParticipantSource,
  IBudgetActualBillSourceItem,
  IBudgetSourceObservation,
  IHappeningPriceSourceItem,
  IHappeningSourceItem,
  IPriceTerm,
  IUnrecognizedRoleLink,
  PriceTermUnit,
  RepeatPeriod,
} from './lib/budget/budgetus-source-types';
export { SplitusActualBillsSource } from './lib/budget/splitus-actual-bills-source';
export { CalendariusBudgetusDataSource } from './lib/budget/calendarius-budgetus-data-source';
export {
  applyOccurrenceAdjustments,
  happeningOccurrences,
  happeningOccurrenceDates,
  localDateISO,
  parseLocalDate,
  slotOccurrenceDates,
  slotsActiveRange,
  windowDateRange,
} from './lib/budget/happening-occurrences';
export type {
  DateRange,
  IHappeningOccurrence,
} from './lib/budget/happening-occurrences';

// Guarded helpers a host needs when mapping real records into source items.
export {
  defaultBudgetWindow,
  windowMonthsISO,
} from './lib/budget/budget-projection';
export type { IProjectedBudgetLineItem } from './lib/budget/budget-projection';

// WHO PAYS. A host maps records into source items; it does NOT get to decide
// who a cost belongs to, so the payer rule ships here and hosts read
// participants through it — never through the platform's getRelatedItemIDs,
// which throws on a related map that has no contactus key.
//
// This replaces `participantContactIDsFromRelated`, whose every-linked-contact
// reading became wrong the moment calendarius let a school link the TEACHER of
// a lesson: it billed them a share of the lesson they teach. The old name is
// gone rather than aliased — a function called "participants" that quietly
// returns payers is the same trap one layer down.
export {
  budgetPayerContactIDsFromRelated,
  BUDGET_PAYER_ROLE,
  happeningPayersFromRelated,
  hasLinkedContacts,
  isKnownHappeningRole,
  NON_PAYER_HAPPENING_ROLES,
  payerVerdictOfRoles,
} from './lib/budget/happening-payers';
export type {
  IHappeningPayers,
  PayerVerdict,
} from './lib/budget/happening-payers';
