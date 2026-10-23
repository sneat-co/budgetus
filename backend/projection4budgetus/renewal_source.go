package projection4budgetus

import "github.com/crediterra/money"

const MaxFinancialRenewalsPageSize = 64

// FinancialRenewalQuery is the consumer-owned read specification implemented
// by the Assetus owner facade and mechanically bound by the host.
type FinancialRenewalQuery struct {
	SpaceID  string
	FromDate string
	ToDate   string
	PageSize int
	Cursor   string
}

// FinancialRenewalItem contains only the owner facts Budgetus needs. It is a
// derived read shape, never a copied or independently editable source record.
type FinancialRenewalItem struct {
	AssetID       string
	AssetName     string
	Category      string
	Kind          string
	DueOn         string
	Period        string
	Amount        *money.Amount
	TemporalBasis string
}

type FinancialRenewalPage struct {
	Renewals           []FinancialRenewalItem
	OverdueRenewals    []FinancialRenewalItem
	HasMore            bool
	NextCursor         string
	SnapshotConsistent bool
	IncompleteReason   string
}
