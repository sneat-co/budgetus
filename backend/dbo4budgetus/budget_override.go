package dbo4budgetus

import (
	"fmt"
	"strings"
	"time"

	"github.com/strongo/validation"
)

// HappeningOverridePrefix is the first segment of a happening override id.
const HappeningOverridePrefix = "happening"

// overrideIDSeparator separates the segments of an override id.
const overrideIDSeparator = ":"

// MaxOverrideIDLength caps the length of an override id. Firestore's own limit
// on a document id is 1500 bytes; this is far tighter because every id this
// collection legitimately holds is a short composite of backend ids, and an id
// longer than this is a bug in the caller rather than a value worth storing.
const MaxOverrideIDLength = 200

// MaxTargetAmountMinor caps a budget target, in minor units (1234 == 12.34).
//
// 10^15 minor units is far above any budget a space plans against, even in a
// currency whose minor unit is tiny, so a real target is never rejected. What it
// does catch is the failure this cap exists for: an amount that arrived in the
// wrong units (a x100 or x10000 mistake) is refused at the boundary instead of
// being stored as money. The value is also chosen so that summing thousands of
// capped lines stays comfortably inside int64 — a rollup can never overflow into
// a negative total.
const MaxTargetAmountMinor = 1_000_000_000_000_000

// currencyCodeLength is the length of an ISO 4217 alphabetic currency code.
const currencyCodeLength = 3

// BudgetOverrideDbo is a member-set override of one budget line's target
// amount, persisted at /spaces/{spaceID}/ext/budgetus/overrides/{overrideID}.
//
// The document id IS the key (see NewHappeningSeriesOverrideID) and is not
// repeated as a field: one place for the identity means a rename cannot leave
// the two disagreeing about which line an amount belongs to.
//
// # What this record deliberately does NOT hold
//
// The frontend's override patch also carries an `isSurprise` flag, which masks
// an amount on screen so a gift is not spoiled for the person it is for. That
// flag is NOT stored here and never leaves the device that set it. Sharing it
// would mean the server, and every member's client, learns that a particular
// line is a surprise — which is more of a leak than the flag prevents. Say so
// plainly wherever the masking is implemented: it is a per-device courtesy, not
// a secret.
//
// # Money shape
//
// Currency plus int64 minor units, not crediterra's money.Amount. The frontend
// contract already speaks currency + integer minor units end to end, and
// introducing a second money shape on this path is exactly how the two halves
// of a conversion quietly start disagreeing by a factor of 100.
type BudgetOverrideDbo struct {
	// TargetAmountMinor is the target in minor units: 12.34 is 1234.
	TargetAmountMinor int64 `json:"targetAmountMinor" firestore:"targetAmountMinor"`

	// Currency is an ISO 4217 alphabetic code, upper case, e.g. "EUR".
	Currency string `json:"currency" firestore:"currency"`

	// UpdatedAt is when this override was last written. The migration from
	// per-device storage resolves a conflict by keeping the newer of the two,
	// so this field is load-bearing rather than diagnostic.
	UpdatedAt time.Time `json:"updatedAt" firestore:"updatedAt"`

	// UpdatedBy is the id of the member who last wrote this override.
	UpdatedBy string `json:"updatedBy" firestore:"updatedBy"`
}

// BudgetOverrideAuditHeadDbo retains the monotonically increasing revision
// after the live override is deleted, so recreating it cannot overwrite its
// earlier history. It lives outside the collection queried for live overrides.
type BudgetOverrideAuditHeadDbo struct {
	Revision int64 `json:"revision" firestore:"revision"`
}

// BudgetOverrideRevisionDbo is an immutable before/after record. A nil Before
// means create; a nil After means delete.
type BudgetOverrideRevisionDbo struct {
	Revision int64              `json:"revision" firestore:"revision"`
	Before   *BudgetOverrideDbo `json:"before,omitempty" firestore:"before,omitempty"`
	After    *BudgetOverrideDbo `json:"after,omitempty" firestore:"after,omitempty"`
	Actor    string             `json:"actor" firestore:"actor"`
	At       time.Time          `json:"at" firestore:"at"`
	Reason   string             `json:"reason,omitempty" firestore:"reason,omitempty"`
}

// Validate returns an error if the override is not valid.
func (v *BudgetOverrideDbo) Validate() error {
	if v.TargetAmountMinor < 0 {
		return validation.NewErrBadRecordFieldValue("targetAmountMinor",
			fmt.Sprintf("must not be negative, got %d", v.TargetAmountMinor))
	}
	if v.TargetAmountMinor > MaxTargetAmountMinor {
		return validation.NewErrBadRecordFieldValue("targetAmountMinor",
			fmt.Sprintf("exceeds the maximum of %d minor units, got %d", MaxTargetAmountMinor, v.TargetAmountMinor))
	}
	if v.Currency == "" {
		return validation.NewErrRecordIsMissingRequiredField("currency")
	}
	if err := validateCurrencyCode(v.Currency); err != nil {
		return validation.NewErrBadRecordFieldValue("currency", err.Error())
	}
	if v.UpdatedAt.IsZero() {
		return validation.NewErrRecordIsMissingRequiredField("updatedAt")
	}
	if v.UpdatedBy == "" {
		return validation.NewErrRecordIsMissingRequiredField("updatedBy")
	}
	return nil
}

// validateCurrencyCode enforces an ISO 4217 alphabetic code: exactly three
// upper-case ASCII letters. The list of real codes is deliberately not checked
// here — it changes without this module being redeployed, and rejecting a valid
// new code is a worse failure than storing an unknown three-letter one.
func validateCurrencyCode(currency string) error {
	if len(currency) != currencyCodeLength {
		return fmt.Errorf("expected %d characters, got %d: %q", currencyCodeLength, len(currency), currency)
	}
	for _, c := range currency {
		if c < 'A' || c > 'Z' {
			return fmt.Errorf("expected upper-case ASCII letters only, got %q", currency)
		}
	}
	return nil
}

// NewHappeningSeriesOverrideID builds the override id for a happening price.
//
// The id is SERIES level — "happening:{happeningID}:{priceID}" — with no month
// segment, even though a projected budget line's own id ends in the month it
// falls in. That is the whole point: a target set on a weekly class in January
// is a statement about the class, not about January, so one override covers
// every month the series bills in. Keying per month instead meant a member had
// to re-set the same target twelve times and watch it silently lapse in the
// thirteenth.
//
// The frontend matches a line to its override by taking this prefix off the
// line id, so the two constructions must stay in step.
func NewHappeningSeriesOverrideID(happeningID, priceID string) string {
	return strings.Join([]string{HappeningOverridePrefix, happeningID, priceID}, overrideIDSeparator)
}

// ValidateOverrideID checks that an override id can be stored as a Firestore
// document id and, for happening ids, that it is at the series level.
//
// The check is deliberately structural for every other kind of line. Asset
// renewals keep their own line ids ("asset-renewal:{assetID}:{kind}:{dueOn}")
// and a future line kind will bring an id shape this package has not been
// taught yet; refusing those would force a backend deploy for a frontend-only
// addition. What is NOT left structural is the happening shape, because that is
// where the series-level decision would silently be lost: a four-segment
// "happening:h1:p1:2026-01" is a per-month override wearing the series prefix,
// and storing one would reintroduce the bug the series key exists to fix.
func ValidateOverrideID(id string) error {
	if id == "" {
		return validation.NewErrRequestIsMissingRequiredField("overrideID")
	}
	if len(id) > MaxOverrideIDLength {
		return validation.NewErrBadRequestFieldValue("overrideID",
			fmt.Sprintf("must be at most %d characters, got %d", MaxOverrideIDLength, len(id)))
	}
	for _, c := range id {
		// Printable ASCII only, space excluded. Every id this collection
		// legitimately holds is built from backend ids joined by ":"; anything
		// outside that range is a control character or an encoding accident,
		// and a document id is a bad place to discover either.
		if c < '!' || c > '~' {
			return validation.NewErrBadRequestFieldValue("overrideID",
				fmt.Sprintf("must contain printable ASCII characters only, got %q", id))
		}
	}
	if strings.Contains(id, "/") {
		return validation.NewErrBadRequestFieldValue("overrideID", "must not contain '/'")
	}
	if id == "." || id == ".." {
		return validation.NewErrBadRequestFieldValue("overrideID", "must not be '.' or '..'")
	}
	if strings.HasPrefix(id, "__") && strings.HasSuffix(id, "__") {
		return validation.NewErrBadRequestFieldValue("overrideID", "must not be of the reserved __*__ form")
	}
	if err := validateHappeningOverrideID(id); err != nil {
		return err
	}
	return nil
}

// validateHappeningOverrideID enforces the series-level shape on a happening id
// and leaves every other id alone.
func validateHappeningOverrideID(id string) error {
	if !strings.HasPrefix(id, HappeningOverridePrefix+overrideIDSeparator) {
		return nil
	}
	segments := strings.Split(id, overrideIDSeparator)
	if len(segments) != 3 {
		return validation.NewErrBadRequestFieldValue("overrideID",
			fmt.Sprintf("a happening override must be series level, %q:{happeningID}:{priceID} with no month segment, got %q",
				HappeningOverridePrefix, id))
	}
	for i, segment := range segments {
		if segment == "" {
			return validation.NewErrBadRequestFieldValue("overrideID",
				fmt.Sprintf("segment %d of %q must not be empty", i, id))
		}
	}
	return nil
}
