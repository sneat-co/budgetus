package facade4budgetus

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/budgetus/backend/const4budgetus"
	"github.com/sneat-co/budgetus/backend/dal4budgetus"
	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
	"github.com/sneat-co/budgetus/backend/dto4budgetus"
	"github.com/sneat-co/budgetus/backend/projection4budgetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dal4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-core-modules/userus/dbo4userus"
	"github.com/sneat-co/sneat-ext-contracts/calendarius/calendariusmodels"
	"github.com/sneat-co/sneat-ext-contracts/splitus/contract4splitus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
)

const maxOutlookOwnerRecords = 1000

var outlookOwnerRecordLimit = maxOutlookOwnerRecords
var executeOutlookQuery = dal.ExecuteQueryAndReadAllToRecords
var applyRegularMonthlySummary = projection4budgetus.ApplyRegularMonthlySummary
var applyHappeningOverrides = projection4budgetus.ApplyHappeningOverrides
var addAssetRenewals = projection4budgetus.AddAssetRenewals
var pageSourceProjection = projection4budgetus.PageSourceProjection
var loadOutlookOverridesForService = loadOutlookOverrides
var projectSourceEffects = projection4budgetus.ProjectSourceEffects
var combineExpectedOutlook = projection4budgetus.CombineExpectedOutlook

var ErrInvalidOutlookRequest = errors.New("invalid Budgetus outlook request")
var errAmbiguousBillPeriod = errors.New("utility bill spans multiple calendar months")

type BillDetailsProvider interface {
	ListBillDetails(context.Context, string, contract4splitus.ListBillsV1Request) ([]contract4splitus.BillV1, *string, error)
}

type FinancialRenewalProvider interface {
	ListFinancialRenewals(facade.ContextWithUser, projection4budgetus.FinancialRenewalQuery) (projection4budgetus.FinancialRenewalPage, error)
}

type OutlookService struct {
	FinancialCommitments      calendariusmodels.FinancialCommitmentSource
	FinancialAgreementCharges calendariusmodels.FinancialAgreementChargeSource
	Bills                     BillDetailsProvider
	FinancialRenewals         FinancialRenewalProvider
}

func (s OutlookService) Get(ctx facade.ContextWithUser, request dto4budgetus.OutlookRequest) (dto4budgetus.OutlookResponse, error) {
	if err := request.Validate(); err != nil {
		return dto4budgetus.OutlookResponse{}, fmt.Errorf("%w: %v", ErrInvalidOutlookRequest, err)
	}
	entries, manualComplete, err := loadOutlookEntries(ctx, request.SpaceID)
	if err != nil {
		return dto4budgetus.OutlookResponse{}, err
	}
	response := dto4budgetus.OutlookResponse{
		FromMonthISO:     request.FromMonthISO,
		Months:           request.Months,
		ManualOutlook:    make([]projection4budgetus.ManualCurrencyOutlook, 0),
		CombinedExpected: make([]projection4budgetus.CombinedExpectedCurrencyOutlook, 0),
		SourceOutlook:    dto4budgetus.OutlookSource{ByCurrency: make([]projection4budgetus.CurrencySourceTotals, 0), SourceStatuses: make([]dto4budgetus.OutlookSourceStatus, 0), ActualBills: make([]projection4budgetus.SourceEffect, 0), TopExpenses: make([]projection4budgetus.SourceEffect, 0)},
		Details:          dto4budgetus.OutlookDetails{Items: make([]projection4budgetus.SourceEffect, 0)},
	}
	if manualComplete {
		response.ManualOutlook, err = projection4budgetus.ProjectManualEntries(entries, projection4budgetus.ManualEntryWindow{FromMonth: request.FromMonthISO, Months: request.Months})
		if err != nil {
			return dto4budgetus.OutlookResponse{}, fmt.Errorf("project Budgetus entries: %w", err)
		}
		response.SourceOutlook.SourceStatuses = append(response.SourceOutlook.SourceStatuses, dto4budgetus.OutlookSourceStatus{Source: "budgetus_entries", Status: "complete"})
	} else {
		response.SourceOutlook.SourceStatuses = append(response.SourceOutlook.SourceStatuses, dto4budgetus.OutlookSourceStatus{Source: "budgetus_entries", Status: "incomplete", Reason: "record_limit"})
	}
	userID := ctx.User().GetUserID()
	charges := make([]calendariusmodels.FinancialAgreementChargeFact, 0)
	coverages := make([]calendariusmodels.FinancialAgreementCoverageFact, 0)
	chargesComplete, chargesReason := true, ""
	agreementChargesConfigured := s.FinancialAgreementCharges != nil
	if agreementChargesConfigured {
		charges, coverages, chargesComplete, chargesReason = s.loadAgreementCharges(ctx, userID, request)
	}
	coverageForProjection := coverages
	if !chargesComplete {
		// Partial coverage authority must never suppress a source catalog fact.
		coverageForProjection = []calendariusmodels.FinancialAgreementCoverageFact{}
	}
	candidates, occurrenceProvenance, calendarComplete, calendarReason := s.loadCommitments(ctx, userID, request, coverageForProjection)
	bills, billsComplete, billsReason := s.loadBills(ctx, userID, request)
	renewals, renewalsComplete, renewalsReason := s.loadFinancialRenewals(ctx, request)
	overrides, overridesComplete, overrideErr := loadOutlookOverridesForService(ctx, request.SpaceID)
	if overrideErr != nil {
		return dto4budgetus.OutlookResponse{}, overrideErr
	}
	if !overridesComplete {
		renewalsComplete, renewalsReason = false, "override_record_limit"
	}
	response.SourceOutlook.SourceStatuses = append(response.SourceOutlook.SourceStatuses,
		ownerStatus("calendarius", calendarComplete, calendarReason),
		ownerStatus("splitus", billsComplete, billsReason),
		ownerStatus("assetus", renewalsComplete, renewalsReason),
	)
	if agreementChargesConfigured {
		response.SourceOutlook.SourceStatuses = append(response.SourceOutlook.SourceStatuses, ownerStatus("calendarius_agreements", chargesComplete, chargesReason))
	}
	populateSourceStatusContracts(response.SourceOutlook.SourceStatuses, request)
	if !calendarComplete || !billsComplete {
		if request.Cursor != "" {
			return dto4budgetus.OutlookResponse{}, fmt.Errorf("%w: outlook sources changed or are incomplete; refresh from the first page", ErrInvalidOutlookRequest)
		}
		response.CombinedExpected, err = projection4budgetus.CombineExpectedOutlook(response.ManualOutlook, response.SourceOutlook.ByCurrency, manualComplete, false)
		return response, err
	}
	if !chargesComplete && request.Cursor != "" {
		return dto4budgetus.OutlookResponse{}, fmt.Errorf("%w: agreement charge source changed or is incomplete; refresh from the first page", ErrInvalidOutlookRequest)
	}
	legacyBills, err := projection4budgetus.BillsWithoutReconciledAgreementCharges(charges, bills)
	if err != nil {
		return dto4budgetus.OutlookResponse{}, fmt.Errorf("match Splitus bills to owner financial agreement charges: %w", err)
	}
	projection, err := projectSourceEffects(candidates, legacyBills)
	if err != nil {
		return dto4budgetus.OutlookResponse{}, fmt.Errorf("project owner financial effects: %w", err)
	}
	projection4budgetus.AttachOccurrenceProvenance(&projection, occurrenceProvenance)
	projection4budgetus.SetProjectionSpaceOwner(&projection, string(request.SpaceID))
	if err = projection4budgetus.AddFinancialAgreementCharges(&projection, charges, bills); err != nil {
		return dto4budgetus.OutlookResponse{}, fmt.Errorf("project owner financial agreement charges: %w", err)
	}
	if err = applyHappeningOverrides(&projection, overrides); err != nil {
		return dto4budgetus.OutlookResponse{}, fmt.Errorf("apply Budgetus happening overrides: %w", err)
	}
	if err = addAssetRenewals(&projection, string(request.SpaceID), renewals, overrides); err != nil {
		return dto4budgetus.OutlookResponse{}, fmt.Errorf("project Assetus renewals: %w", err)
	}
	if err = applyRegularMonthlySummary(&projection, request.FromMonthISO, request.Months); err != nil {
		return dto4budgetus.OutlookResponse{}, fmt.Errorf("summarize regular owner financial effects: %w", err)
	}
	if !renewalsComplete {
		projection.IncompleteReasons = append(projection.IncompleteReasons, renewalsReason)
		projection4budgetus.WithholdSourceTotals(&projection)
	}
	if !chargesComplete {
		projection.IncompleteReasons = append(projection.IncompleteReasons, chargesReason)
		projection4budgetus.WithholdSourceTotals(&projection)
	}
	reconciliationStatus := dto4budgetus.OutlookSourceStatus{Source: "reconciliation", Status: "complete"}
	if calendarReason != "" {
		projection.IncompleteReasons = append(projection.IncompleteReasons, calendarReason)
		projection4budgetus.WithholdSourceTotals(&projection)
	}
	for _, total := range projection.Totals {
		if total.Status != "complete" {
			reconciliationStatus.Status = "incomplete"
			reconciliationStatus.Reason = "unresolved_source_effect"
			break
		}
	}
	if len(projection.IncompleteReasons) > 0 {
		reconciliationStatus.Status = "incomplete"
		reconciliationStatus.Reason = "unresolved_source_effect"
	}
	response.SourceOutlook.SourceStatuses = append(response.SourceOutlook.SourceStatuses, reconciliationStatus)
	populateSourceStatusContracts(response.SourceOutlook.SourceStatuses, request)
	response.SourceOutlook.ByCurrency = projection.Totals
	response.CombinedExpected, err = combineExpectedOutlook(response.ManualOutlook, projection.Totals, manualComplete, len(projection.IncompleteReasons) == 0)
	if err != nil {
		return dto4budgetus.OutlookResponse{}, fmt.Errorf("combine expected outlook: %w", err)
	}
	response.SourceOutlook.ActualBills = projection4budgetus.ActualBillEffects(projection)
	if calendarReason == "" {
		response.SourceOutlook.TopExpenses = projection4budgetus.TopExpenseEffects(projection, 10)
	}
	digest := outlookContentDigest(response.ManualOutlook, projection)
	offset, err := decodeOutlookCursor(request, digest)
	if err != nil {
		return dto4budgetus.OutlookResponse{}, fmt.Errorf("%w: %v", ErrInvalidOutlookRequest, err)
	}
	page, err := pageSourceProjection(projection, request.PageSize, offset)
	if err != nil {
		return dto4budgetus.OutlookResponse{}, fmt.Errorf("%w: %v", ErrInvalidOutlookRequest, err)
	}
	response.Details.Items = page.Effects
	if page.NextOffset != nil {
		response.Details.NextCursor = encodeOutlookCursor(request, *page.NextOffset, digest)
	}
	return response, nil
}

func populateSourceStatusContracts(statuses []dto4budgetus.OutlookSourceStatus, request dto4budgetus.OutlookRequest) {
	for i := range statuses {
		status := &statuses[i]
		status.SourceID, status.State = status.Source, status.Status
		if status.Reason == "provider_unavailable" {
			status.State = "unavailable"
		}
		status.QueryWindow = dto4budgetus.OutlookSourceQueryWindow{FromMonthISO: request.FromMonthISO, Months: request.Months}
		switch status.Source {
		case "calendarius", "assetus":
			status.Cap = 64
		case "calendarius_agreements":
			status.Cap = calendariusmodels.MaxFinancialAgreementChargePageSize
		case "splitus":
			status.Cap = contract4splitus.MaxBillListPageSize
		case "budgetus_entries":
			status.Cap = maxOutlookOwnerRecords
		}
		status.Reasons = make([]dto4budgetus.OutlookSourceReason, 0, 1)
		if status.Reason != "" {
			status.Reasons = append(status.Reasons, dto4budgetus.OutlookSourceReason{Code: status.Reason, Message: strings.ReplaceAll(status.Reason, "_", " ")})
		}
	}
}

func (s OutlookService) loadFinancialRenewals(ctx facade.ContextWithUser, request dto4budgetus.OutlookRequest) ([]projection4budgetus.FinancialRenewalItem, bool, string) {
	if s.FinancialRenewals == nil {
		return []projection4budgetus.FinancialRenewalItem{}, false, "provider_unavailable"
	}
	start, _ := time.Parse("2006-01", request.FromMonthISO)
	end := start.AddDate(0, request.Months, -1)
	response, err := s.FinancialRenewals.ListFinancialRenewals(ctx, projection4budgetus.FinancialRenewalQuery{
		SpaceID: string(request.SpaceID), FromDate: start.Format(time.DateOnly), ToDate: end.Format(time.DateOnly), PageSize: projection4budgetus.MaxFinancialRenewalsPageSize,
	})
	if err != nil {
		return []projection4budgetus.FinancialRenewalItem{}, false, "owner_query_failed"
	}
	if response.Renewals == nil || response.OverdueRenewals == nil {
		return []projection4budgetus.FinancialRenewalItem{}, false, "invalid_owner_record"
	}
	if response.HasMore != (response.NextCursor != "") || response.SnapshotConsistent && (response.HasMore || response.IncompleteReason != "") || !response.SnapshotConsistent && response.IncompleteReason == "" {
		return []projection4budgetus.FinancialRenewalItem{}, false, "invalid_owner_record"
	}
	items := append(append(make([]projection4budgetus.FinancialRenewalItem, 0, len(response.Renewals)+len(response.OverdueRenewals)), response.Renewals...), response.OverdueRenewals...)
	if !response.SnapshotConsistent {
		return items, false, response.IncompleteReason
	}
	// Overdue entries are reminders with unknown payment status. Keep them in
	// detail for surprise prevention; their absent amount keeps them excluded
	// from trusted totals.
	return items, true, ""
}

func loadOutlookEntries(ctx facade.ContextWithUser, spaceID coretypes.SpaceID) (entries []dbo4budgetus.EntrySnapshot, complete bool, err error) {
	err = dal4spaceus.RunSpaceWorkerWithUserContext(ctx, spaceID, func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, _ *dal4spaceus.SpaceWorkerParams) error {
		actor := dbo4userus.NewUserEntry(ctx.User().GetUserID())
		if actorErr := tx.Get(ctx, actor.Record); actorErr != nil {
			if record.IsNotFound(actorErr) {
				return facade.ErrUnauthorized
			}
			return fmt.Errorf("load Budgetus outlook actor: %w", actorErr)
		}
		if actor.Data.Spaces[string(spaceID)] == nil {
			return facade.ErrUnauthorized
		}
		parent := dbo4spaceus.NewSpaceModuleItemKey(spaceID, const4budgetus.ExtensionID, const4budgetus.EntriesCollection, "entry").Parent()
		collection := dal.NewCollectionRef(const4budgetus.EntriesCollection, "", parent)
		query := dal.From(collection).NewQuery().OrderBy(dal.Ascending(dal.DocumentID())).Limit(outlookOwnerRecordLimit + 1)
		structured := query.SelectIntoRecord(func() record.Record {
			return record.NewRecordWithData(record.NewIncompleteKey(const4budgetus.EntriesCollection, reflect.String, parent), new(dbo4budgetus.EntryDbo))
		})
		records, queryErr := executeOutlookQuery(ctx, structured, tx, dal.WithLimit(outlookOwnerRecordLimit+1))
		if queryErr != nil && !errors.Is(queryErr, dal.ErrLimitReached) {
			return queryErr
		}
		complete = len(records) <= outlookOwnerRecordLimit
		if !complete {
			return nil
		}
		entries = make([]dbo4budgetus.EntrySnapshot, 0, len(records))
		for _, item := range records {
			entry := item.Data().(*dbo4budgetus.EntryDbo)
			if err := entry.Validate(); err != nil {
				return fmt.Errorf("invalid persisted Budgetus entry %s: %w", item.Key().ID, err)
			}
			entries = append(entries, entry.EntrySnapshot)
		}
		return nil
	})
	return entries, complete, err
}

func loadOutlookOverrides(ctx facade.ContextWithUser, spaceID coretypes.SpaceID) (overrides map[string]dbo4budgetus.BudgetOverrideDbo, complete bool, err error) {
	overrides = make(map[string]dbo4budgetus.BudgetOverrideDbo)
	err = dal4spaceus.RunSpaceWorkerWithUserContext(ctx, spaceID, func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, _ *dal4spaceus.SpaceWorkerParams) error {
		actor := dbo4userus.NewUserEntry(ctx.User().GetUserID())
		if actorErr := tx.Get(ctx, actor.Record); actorErr != nil {
			if record.IsNotFound(actorErr) {
				return facade.ErrUnauthorized
			}
			return fmt.Errorf("load Budgetus outlook override actor: %w", actorErr)
		}
		if actor.Data.Spaces[string(spaceID)] == nil {
			return facade.ErrUnauthorized
		}
		parent := dal4budgetus.NewOverrideKey(spaceID, "override").Parent()
		collection := dal.NewCollectionRef(const4budgetus.OverridesCollection, "", parent)
		query := dal.From(collection).NewQuery().OrderBy(dal.Ascending(dal.DocumentID())).Limit(outlookOwnerRecordLimit + 1)
		structured := query.SelectIntoRecord(func() record.Record {
			return record.NewRecordWithData(record.NewIncompleteKey(const4budgetus.OverridesCollection, reflect.String, parent), new(dbo4budgetus.BudgetOverrideDbo))
		})
		records, queryErr := executeOutlookQuery(ctx, structured, tx, dal.WithLimit(outlookOwnerRecordLimit+1))
		if queryErr != nil && !errors.Is(queryErr, dal.ErrLimitReached) {
			return queryErr
		}
		complete = len(records) <= outlookOwnerRecordLimit
		if !complete {
			return nil
		}
		for _, item := range records {
			value := item.Data().(*dbo4budgetus.BudgetOverrideDbo)
			id, ok := item.Key().ID.(string)
			if !ok || id == "" {
				return errors.New("Budgetus override query returned an invalid document ID")
			}
			if validateErr := value.Validate(); validateErr != nil {
				return fmt.Errorf("invalid persisted Budgetus override %s: %w", id, validateErr)
			}
			overrides[id] = *value
		}
		return nil
	})
	return overrides, complete, err
}

func (s OutlookService) loadCommitments(ctx context.Context, userID string, request dto4budgetus.OutlookRequest, coverages []calendariusmodels.FinancialAgreementCoverageFact) ([]calendariusmodels.FinancialOccurrenceCandidate, map[projection4budgetus.SourceIdentity]projection4budgetus.OccurrenceProvenance, bool, string) {
	if s.FinancialCommitments == nil {
		return []calendariusmodels.FinancialOccurrenceCandidate{}, map[projection4budgetus.SourceIdentity]projection4budgetus.OccurrenceProvenance{}, false, "provider_unavailable"
	}
	facts := make([]calendariusmodels.FinancialCommitmentFact, 0)
	query := calendariusmodels.FinancialCommitmentQuery{SpaceID: string(request.SpaceID), FromMonthISO: request.FromMonthISO, Months: request.Months, PageSize: calendariusmodels.MaxFinancialCommitmentPageSize}
	seenCursors := make(map[string]struct{})
	for {
		page, err := s.FinancialCommitments.ListFinancialCommitments(ctx, userID, query)
		if err != nil || page.Validate() != nil {
			return nil, nil, false, "owner_query_failed"
		}
		if page.IncompleteReason != "" {
			return nil, nil, false, page.IncompleteReason
		}
		if len(facts) > outlookOwnerRecordLimit-len(page.Facts) {
			return nil, nil, false, "record_limit"
		}
		for _, fact := range page.Facts {
			if fact.SpaceID != string(request.SpaceID) {
				return nil, nil, false, "invalid_owner_record"
			}
		}
		facts = append(facts, page.Facts...)
		if !page.HasMore {
			break
		}
		if _, exists := seenCursors[page.NextCursor]; exists || page.NextCursor == query.Cursor {
			return nil, nil, false, "invalid_owner_cursor"
		}
		seenCursors[page.NextCursor] = struct{}{}
		query.Cursor = page.NextCursor
	}
	facts, coverageDiagnostics := legacyFactsOutsideAgreementCoverage(facts, coverages)
	items, provenance, diagnostics, err := projection4budgetus.ProjectFinancialCommitmentsWithProvenance(facts)
	if err != nil {
		return nil, nil, false, "invalid_owner_record"
	}
	diagnostics = append(diagnostics, coverageDiagnostics...)
	if len(diagnostics) > 0 {
		for _, diagnostic := range diagnostics {
			if strings.HasPrefix(diagnostic, "pricing_option_not_selected:") {
				return items, provenance, true, "pricing_option_not_selected"
			}
			return items, provenance, true, "owner_facts_incomplete"
		}
	}
	return items, provenance, true, ""
}

type agreementEnrollmentCoverage struct {
	whole    bool
	subjects map[string]struct{}
}

// legacyFactsOutsideAgreementCoverage removes a legacy catalog projection only
// when owner-issued coverage proves that the selected agreement governs the
// same whole happening or every subject attributed by the legacy fact. Partial
// subject coverage stays visible and makes the source incomplete; subtracting
// one subject's share would invent financial semantics the owner did not issue.
func legacyFactsOutsideAgreementCoverage(facts []calendariusmodels.FinancialCommitmentFact, coverages []calendariusmodels.FinancialAgreementCoverageFact) ([]calendariusmodels.FinancialCommitmentFact, []string) {
	coverage := make(map[string]*agreementEnrollmentCoverage)
	for _, ownerCoverage := range coverages {
		if ownerCoverage.EnrollmentScope == nil {
			continue
		}
		key := ownerCoverage.OwnerSpaceID + "\x00" + ownerCoverage.HappeningID
		item := coverage[key]
		if item == nil {
			item = &agreementEnrollmentCoverage{subjects: make(map[string]struct{})}
			coverage[key] = item
		}
		if ownerCoverage.EnrollmentScope.Kind == calendariusmodels.FinancialEnrollmentScopeWholeHappening {
			item.whole = true
		}
		for _, subject := range ownerCoverage.EnrollmentScope.Subjects {
			item.subjects[subject.ExtensionID+"\x00"+subject.EntityID] = struct{}{}
		}
	}
	remaining := make([]calendariusmodels.FinancialCommitmentFact, 0, len(facts))
	diagnostics := make([]string, 0)
	for _, fact := range facts {
		item := coverage[fact.SpaceID+"\x00"+fact.HappeningID]
		if item == nil {
			remaining = append(remaining, fact)
			continue
		}
		if item.whole {
			continue
		}
		subjects := legacyFactSubjects(fact)
		covered, overlap := len(subjects) > 0, false
		for subject := range subjects {
			_, exists := item.subjects[subject]
			covered = covered && exists
			overlap = overlap || exists
		}
		if covered {
			continue
		}
		remaining = append(remaining, fact)
		if overlap {
			diagnostics = append(diagnostics, "agreement_scope_overlap_unresolved:"+fact.HappeningID)
		}
	}
	return remaining, diagnostics
}

func legacyFactSubjects(fact calendariusmodels.FinancialCommitmentFact) map[string]struct{} {
	result := make(map[string]struct{})
	for _, id := range fact.AssetIDs {
		result[calendariusmodels.FinancialEnrollmentSubjectAssetus+"\x00"+id] = struct{}{}
	}
	for _, link := range fact.ContactLinks {
		result[calendariusmodels.FinancialEnrollmentSubjectContactus+"\x00"+link.ContactID] = struct{}{}
	}
	for _, occurrence := range fact.Occurrences {
		for _, link := range occurrence.ContactLinks {
			result[calendariusmodels.FinancialEnrollmentSubjectContactus+"\x00"+link.ContactID] = struct{}{}
		}
	}
	return result
}

func (s OutlookService) loadAgreementCharges(ctx context.Context, userID string, request dto4budgetus.OutlookRequest) ([]calendariusmodels.FinancialAgreementChargeFact, []calendariusmodels.FinancialAgreementCoverageFact, bool, string) {
	if s.FinancialAgreementCharges == nil {
		return []calendariusmodels.FinancialAgreementChargeFact{}, []calendariusmodels.FinancialAgreementCoverageFact{}, false, "provider_unavailable"
	}
	query := calendariusmodels.FinancialAgreementChargeQuery{ReportingSpaceID: string(request.SpaceID), FromMonthISO: request.FromMonthISO, Months: request.Months, PageSize: calendariusmodels.MaxFinancialAgreementChargePageSize}
	charges := make([]calendariusmodels.FinancialAgreementChargeFact, 0)
	var coverages []calendariusmodels.FinancialAgreementCoverageFact
	seenCharges := make(map[string]struct{})
	seenCursors := make(map[string]struct{})
	snapshotDigest := ""
	for {
		page, err := s.FinancialAgreementCharges.ListFinancialAgreementCharges(ctx, userID, query)
		if err != nil || page.Validate() != nil {
			return charges, coverages, false, "owner_query_failed"
		}
		if !page.SnapshotConsistent {
			return append(charges, page.Charges...), coverages, false, page.IncompleteReason
		}
		if snapshotDigest == "" {
			snapshotDigest = page.SnapshotDigest
			coverages = append(make([]calendariusmodels.FinancialAgreementCoverageFact, 0, len(page.Coverages)), page.Coverages...)
		} else if page.SnapshotDigest != snapshotDigest {
			return charges, coverages, false, "owner_snapshot_changed"
		} else if !reflect.DeepEqual(page.Coverages, coverages) {
			return charges, coverages, false, "invalid_owner_record"
		}
		if len(charges) > outlookOwnerRecordLimit-len(page.Charges) {
			return charges, coverages, false, "record_limit"
		}
		for _, coverage := range page.Coverages {
			if coverage.ReportingSpaceID != string(request.SpaceID) {
				return nil, nil, false, "invalid_owner_record"
			}
		}
		for _, charge := range page.Charges {
			if charge.ReportingSpaceID != string(request.SpaceID) {
				return nil, nil, false, "invalid_owner_record"
			}
			key := charge.OwnerSpaceID + "\x00" + charge.AgreementID + "\x00" + charge.ChargeID
			if _, exists := seenCharges[key]; exists {
				return nil, nil, false, "invalid_owner_record"
			}
			seenCharges[key] = struct{}{}
		}
		charges = append(charges, page.Charges...)
		if !page.HasMore {
			return charges, coverages, true, ""
		}
		if _, exists := seenCursors[page.NextCursor]; exists || page.NextCursor == query.Cursor {
			return charges, coverages, false, "invalid_owner_cursor"
		}
		seenCursors[page.NextCursor] = struct{}{}
		query.Cursor = page.NextCursor
	}
}

func (s OutlookService) loadBills(ctx context.Context, userID string, request dto4budgetus.OutlookRequest) ([]contract4splitus.BillV1, bool, string) {
	if s.Bills == nil {
		return []contract4splitus.BillV1{}, false, "provider_unavailable"
	}
	start, _ := time.Parse("2006-01", request.FromMonthISO)
	exclusiveEnd := start.AddDate(0, request.Months, 0)
	items := make([]contract4splitus.BillV1, 0)
	var cursor *string
	seenCursors := make(map[string]struct{})
	scanned := 0
	for {
		page, next, err := s.Bills.ListBillDetails(ctx, userID, contract4splitus.ListBillsV1Request{ContractVersion: contract4splitus.BillContractVersion, SpaceID: string(request.SpaceID), PageSize: contract4splitus.MaxBillListPageSize, Cursor: cursor})
		if err != nil {
			return nil, false, "owner_query_failed"
		}
		if scanned > outlookOwnerRecordLimit-len(page) {
			return nil, false, "record_limit"
		}
		scanned += len(page)
		for _, bill := range page {
			if bill.SpaceID != string(request.SpaceID) {
				return nil, false, "invalid_owner_record"
			}
			included, filterErr := billInOutlookWindow(bill, start, exclusiveEnd)
			if filterErr != nil {
				if errors.Is(filterErr, errAmbiguousBillPeriod) {
					return nil, false, "ambiguous_period_allocation"
				}
				return nil, false, "invalid_owner_record"
			}
			if included {
				items = append(items, bill)
			}
		}
		if next == nil {
			return items, true, ""
		}
		if *next == "" {
			return nil, false, "invalid_owner_cursor"
		}
		if _, exists := seenCursors[*next]; exists || cursor != nil && *next == *cursor {
			return nil, false, "invalid_owner_cursor"
		}
		seenCursors[*next] = struct{}{}
		cursor = next
	}
}

func billInOutlookWindow(bill contract4splitus.BillV1, start, exclusiveEnd time.Time) (bool, error) {
	if bill.Utility != nil {
		periodStart, err := time.Parse("2006-01-02", bill.Utility.Period.StartDate)
		if err != nil {
			return false, err
		}
		periodEnd, err := time.Parse("2006-01-02", bill.Utility.Period.EndDate)
		if err != nil {
			return false, err
		}
		overlaps := !periodEnd.Before(start) && periodStart.Before(exclusiveEnd)
		if !overlaps {
			return false, nil
		}
		if periodStart.Year() != periodEnd.Year() || periodStart.Month() != periodEnd.Month() {
			return false, errAmbiguousBillPeriod
		}
		return true, nil
	}
	recordedAt, err := time.Parse(time.RFC3339, bill.CreatedAt)
	if err != nil {
		return false, err
	}
	// Splitus timestamps are absolute instants. Calendar-month inclusion uses UTC
	// until Spaces expose an authoritative financial timezone.
	return !recordedAt.Before(start) && recordedAt.Before(exclusiveEnd), nil
}

func ownerStatus(source string, complete bool, reason string) dto4budgetus.OutlookSourceStatus {
	if complete && reason == "" {
		return dto4budgetus.OutlookSourceStatus{Source: source, Status: "complete"}
	}
	return dto4budgetus.OutlookSourceStatus{Source: source, Status: "incomplete", Reason: reason}
}

type outlookCursor struct {
	SpaceID       string `json:"spaceID"`
	FromMonthISO  string `json:"fromMonthISO"`
	Months        int    `json:"months"`
	Offset        int    `json:"offset"`
	ContentDigest string `json:"contentDigest"`
}

func encodeOutlookCursor(request dto4budgetus.OutlookRequest, offset int, digest string) string {
	b, _ := json.Marshal(outlookCursor{SpaceID: string(request.SpaceID), FromMonthISO: request.FromMonthISO, Months: request.Months, Offset: offset, ContentDigest: digest})
	return base64.RawURLEncoding.EncodeToString(b)
}

func decodeOutlookCursor(request dto4budgetus.OutlookRequest, digest string) (int, error) {
	if request.Cursor == "" {
		return 0, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(request.Cursor)
	if err != nil {
		return 0, errors.New("invalid outlook cursor")
	}
	var cursor outlookCursor
	if err := json.Unmarshal(b, &cursor); err != nil || cursor.SpaceID != string(request.SpaceID) || cursor.FromMonthISO != request.FromMonthISO || cursor.Months != request.Months || cursor.Offset < 0 || cursor.ContentDigest != digest {
		return 0, errors.New("outlook cursor does not match this request")
	}
	return cursor.Offset, nil
}

func outlookContentDigest(manual []projection4budgetus.ManualCurrencyOutlook, source projection4budgetus.SourceProjection) string {
	b, _ := json.Marshal(struct {
		Manual []projection4budgetus.ManualCurrencyOutlook `json:"manual"`
		Source projection4budgetus.SourceProjection        `json:"source"`
	}{Manual: manual, Source: source})
	return fmt.Sprintf("%x", sha256.Sum256(b))
}
