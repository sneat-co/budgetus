// Package dto4budgetus holds the request and response payloads of the budgetus
// HTTP API.
package dto4budgetus

import (
	"fmt"
	"strings"
	"time"

	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
)

// SetOverrideRequest sets the target amount of one budget line for a whole
// space. The override id is the SERIES key for a happening price
// ("happening:{happeningID}:{priceID}") or the line id for anything else.
//
// The id is supplied by the caller and is deterministic, so setting the same
// target twice is the same write twice: the second call overwrites the first
// document rather than creating a second one. That is what makes a retry after
// a dropped response safe.
//
// There is deliberately no surprise flag on this request. Masking an amount on
// screen stays on the device that asked for it; see BudgetOverrideDbo.
type SetOverrideRequest struct {
	dto4spaceus.SpaceRequest
	OverrideID        string `json:"overrideID"`
	TargetAmountMinor int64  `json:"targetAmountMinor"`
	Currency          string `json:"currency"`
	Reason            string `json:"reason,omitempty"`
}

// Validate validates the request.
func (v SetOverrideRequest) Validate() error {
	if err := v.SpaceRequest.Validate(); err != nil {
		return err
	}
	if err := dbo4budgetus.ValidateOverrideID(v.OverrideID); err != nil {
		return err
	}
	if err := validateOverrideReason(v.Reason); err != nil {
		return err
	}
	// The amount and currency are validated by the DBO the facade builds, so
	// the caps live in exactly one place rather than being restated here and
	// slowly drifting apart from what actually gets stored.
	dbo := dbo4budgetus.BudgetOverrideDbo{
		TargetAmountMinor: v.TargetAmountMinor,
		Currency:          v.NormalizedCurrency(),
		// UpdatedAt/UpdatedBy are set by the facade from the request context,
		// never by the caller, so they are stubbed here purely to reach the
		// amount and currency checks.
		UpdatedAt: time.Unix(1, 0),
		UpdatedBy: "validate",
	}
	return dbo.Validate()
}

// NormalizedCurrency is the currency as it will be stored: trimmed and upper
// cased, so "eur" and "EUR " do not become two currencies for one space.
func (v SetOverrideRequest) NormalizedCurrency() string {
	return strings.ToUpper(strings.TrimSpace(v.Currency))
}

// SetOverrideResponse is returned by a successful set.
type SetOverrideResponse struct {
	OverrideID string    `json:"overrideID"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// DeleteOverrideRequest removes one override, restoring the projected amount.
// Deleting an override that is not there succeeds: the caller asked for the
// override to be gone, and it is.
type DeleteOverrideRequest struct {
	dto4spaceus.SpaceRequest
	OverrideID string `json:"overrideID"`
	Reason     string `json:"reason,omitempty"`
}

// Validate validates the request.
func (v DeleteOverrideRequest) Validate() error {
	if err := v.SpaceRequest.Validate(); err != nil {
		return err
	}
	if err := dbo4budgetus.ValidateOverrideID(v.OverrideID); err != nil {
		return err
	}
	return validateOverrideReason(v.Reason)
}

func validateOverrideReason(reason string) error {
	if len(reason) > 500 || strings.TrimSpace(reason) != reason {
		return fmt.Errorf("reason must be at most 500 bytes and not padded")
	}
	for _, r := range reason {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("reason contains a control character")
		}
	}
	return nil
}
