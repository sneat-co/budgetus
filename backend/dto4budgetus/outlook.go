package dto4budgetus

import (
	"errors"
	"time"

	"github.com/sneat-co/budgetus/backend/projection4budgetus"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

const MaxOutlookMonths = 12

type OutlookRequest struct {
	SpaceID      coretypes.SpaceID `json:"spaceID"`
	FromMonthISO string            `json:"fromMonthISO"`
	Months       int               `json:"months"`
	PageSize     int               `json:"pageSize"`
	Cursor       string            `json:"cursor,omitempty"`
}

func (v OutlookRequest) Validate() error {
	if err := coretypes.ValidateSpaceID(v.SpaceID); err != nil {
		return err
	}
	from, err := time.Parse("2006-01", v.FromMonthISO)
	if err != nil || from.Format("2006-01") != v.FromMonthISO || from.Year() < 1900 || from.Year() > 9999 {
		return errors.New("fromMonthISO must be a real YYYY-MM month")
	}
	if v.Months < 1 || v.Months > MaxOutlookMonths || from.AddDate(0, v.Months-1, 0).Year() > 9999 {
		return errors.New("months must be from 1 through 12 within the supported calendar")
	}
	if v.PageSize < 1 || v.PageSize > 100 {
		return errors.New("pageSize must be from 1 through 100")
	}
	if len(v.Cursor) > 2048 {
		return errors.New("cursor is too long")
	}
	return nil
}

type OutlookSourceStatus struct {
	Source      string                   `json:"source"`
	Status      string                   `json:"status"`
	Reason      string                   `json:"reason,omitempty"`
	SourceID    string                   `json:"sourceID"`
	State       string                   `json:"state"`
	Reasons     []OutlookSourceReason    `json:"reasons"`
	QueryWindow OutlookSourceQueryWindow `json:"queryWindow"`
	Cap         int                      `json:"cap"`
}

type OutlookSourceReason struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
type OutlookSourceQueryWindow struct {
	FromMonthISO string `json:"fromMonthISO"`
	Months       int    `json:"months"`
}

type OutlookSource struct {
	ByCurrency     []projection4budgetus.CurrencySourceTotals `json:"byCurrency"`
	SourceStatuses []OutlookSourceStatus                      `json:"sourceStatuses"`
	ActualBills    []projection4budgetus.SourceEffect         `json:"actualBills"`
	TopExpenses    []projection4budgetus.SourceEffect         `json:"topExpenses"`
}

type OutlookDetails struct {
	Items      []projection4budgetus.SourceEffect `json:"items"`
	NextCursor string                             `json:"nextCursor,omitempty"`
}

type OutlookResponse struct {
	FromMonthISO     string                                                `json:"fromMonthISO"`
	Months           int                                                   `json:"months"`
	ManualOutlook    []projection4budgetus.ManualCurrencyOutlook           `json:"manualOutlook"`
	CombinedExpected []projection4budgetus.CombinedExpectedCurrencyOutlook `json:"combinedExpected"`
	SourceOutlook    OutlookSource                                         `json:"sourceOutlook"`
	Details          OutlookDetails                                        `json:"details"`
}
