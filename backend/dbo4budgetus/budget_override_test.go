package dbo4budgetus

import (
	"strings"
	"testing"
	"time"
)

func validOverride() BudgetOverrideDbo {
	return BudgetOverrideDbo{
		TargetAmountMinor: 7000,
		Currency:          "EUR",
		UpdatedAt:         time.Date(2026, 9, 2, 10, 0, 0, 0, time.UTC),
		UpdatedBy:         "user1",
	}
}

func TestBudgetOverrideDbo_Validate_acceptsAValidOverride(t *testing.T) {
	dbo := validOverride()
	if err := dbo.Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}
}

func TestBudgetOverrideDbo_Validate_acceptsAZeroTarget(t *testing.T) {
	// Budgeting nothing for a line is a real decision, and it is not the same
	// statement as having no override at all (which is what delete is for).
	dbo := validOverride()
	dbo.TargetAmountMinor = 0
	if err := dbo.Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil for a zero target", err)
	}
}

func TestBudgetOverrideDbo_Validate_acceptsTheMaximumTarget(t *testing.T) {
	dbo := validOverride()
	dbo.TargetAmountMinor = MaxTargetAmountMinor
	if err := dbo.Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil at exactly the cap", err)
	}
}

func TestBudgetOverrideDbo_Validate_rejectsANegativeTarget(t *testing.T) {
	dbo := validOverride()
	dbo.TargetAmountMinor = -1
	err := dbo.Validate()
	if err == nil {
		t.Fatal("Validate() = nil, want an error for a negative target")
	}
	if !strings.Contains(err.Error(), "targetAmountMinor") {
		t.Errorf("error %q does not name the offending field", err)
	}
}

func TestBudgetOverrideDbo_Validate_rejectsATargetOverTheCap(t *testing.T) {
	dbo := validOverride()
	dbo.TargetAmountMinor = MaxTargetAmountMinor + 1
	err := dbo.Validate()
	if err == nil {
		t.Fatal("Validate() = nil, want an error above the cap")
	}
	if !strings.Contains(err.Error(), "targetAmountMinor") {
		t.Errorf("error %q does not name the offending field", err)
	}
}

func TestBudgetOverrideDbo_Validate_rejectsAMissingCurrency(t *testing.T) {
	dbo := validOverride()
	dbo.Currency = ""
	if err := dbo.Validate(); err == nil {
		t.Fatal("Validate() = nil, want an error for a missing currency")
	}
}

func TestBudgetOverrideDbo_Validate_rejectsAMalformedCurrency(t *testing.T) {
	// An amount whose currency is unreadable is not money, it is a number.
	for _, currency := range []string{"EU", "EURO", "eur", "E1R", "€€€"} {
		t.Run(currency, func(t *testing.T) {
			dbo := validOverride()
			dbo.Currency = currency
			err := dbo.Validate()
			if err == nil {
				t.Fatalf("Validate() = nil, want an error for currency %q", currency)
			}
			if !strings.Contains(err.Error(), "currency") {
				t.Errorf("error %q does not name the offending field", err)
			}
		})
	}
}

func TestBudgetOverrideDbo_Validate_rejectsAMissingUpdatedAt(t *testing.T) {
	// The migration resolves a conflict by keeping the newer record, so a
	// record with no timestamp would always lose or always win by accident.
	dbo := validOverride()
	dbo.UpdatedAt = time.Time{}
	if err := dbo.Validate(); err == nil {
		t.Fatal("Validate() = nil, want an error for a zero updatedAt")
	}
}

func TestBudgetOverrideDbo_Validate_rejectsAMissingUpdatedBy(t *testing.T) {
	dbo := validOverride()
	dbo.UpdatedBy = ""
	if err := dbo.Validate(); err == nil {
		t.Fatal("Validate() = nil, want an error for a missing updatedBy")
	}
}

func TestNewHappeningSeriesOverrideID_hasNoMonthSegment(t *testing.T) {
	id := NewHappeningSeriesOverrideID("hap1", "single1")
	if want := "happening:hap1:single1"; id != want {
		t.Fatalf("NewHappeningSeriesOverrideID() = %q, want %q", id, want)
	}
	// The projected budget line id for the same price in January is
	// "happening:hap1:single1:2026-01". The override key is exactly its prefix
	// with the month dropped — that is what makes one target cover every month.
	if !strings.HasPrefix("happening:hap1:single1:2026-01", id+":") {
		t.Errorf("%q is not the series prefix of the January line id", id)
	}
	if err := ValidateOverrideID(id); err != nil {
		t.Errorf("ValidateOverrideID(%q) = %v, want nil", id, err)
	}
}

func TestValidateOverrideID_acceptsRealIDShapes(t *testing.T) {
	for _, id := range []string{
		"happening:hap1:single1",
		"happening:hap-1:price_1",
		"asset-renewal:car-1:insurance:2026-03-01",
		// An id shape this package has not been taught yet must still be
		// storable: a new line kind is a frontend addition, not a deploy.
		"subscription:netflix",
	} {
		t.Run(id, func(t *testing.T) {
			if err := ValidateOverrideID(id); err != nil {
				t.Fatalf("ValidateOverrideID(%q) = %v, want nil", id, err)
			}
		})
	}
}

func TestValidateOverrideID_rejectsAPerMonthHappeningID(t *testing.T) {
	// This is the decision the series key exists to hold: a four-segment
	// happening id is a per-month override, and storing one reintroduces the
	// "re-set the same target every month" bug.
	err := ValidateOverrideID("happening:hap1:single1:2026-01")
	if err == nil {
		t.Fatal("ValidateOverrideID() = nil, want an error for a per-month happening id")
	}
	if !strings.Contains(err.Error(), "series level") {
		t.Errorf("error %q does not explain that the id must be series level", err)
	}
}

func TestValidateOverrideID_rejectsAnIncompleteHappeningID(t *testing.T) {
	// Two segments means no price id: the override would cover every price on
	// the happening, which is not what the caller can have meant.
	if err := ValidateOverrideID("happening:hap1"); err == nil {
		t.Fatal("ValidateOverrideID() = nil, want an error for a happening id with no price")
	}
}

func TestValidateOverrideID_rejectsAnEmptyHappeningSegment(t *testing.T) {
	for _, id := range []string{"happening::single1", "happening:hap1:"} {
		t.Run(id, func(t *testing.T) {
			if err := ValidateOverrideID(id); err == nil {
				t.Fatalf("ValidateOverrideID(%q) = nil, want an error for an empty segment", id)
			}
		})
	}
}

func TestValidateOverrideID_rejectsAnEmptyID(t *testing.T) {
	if err := ValidateOverrideID(""); err == nil {
		t.Fatal("ValidateOverrideID(\"\") = nil, want an error")
	}
}

func TestValidateOverrideID_rejectsAnOverlongID(t *testing.T) {
	id := strings.Repeat("a", MaxOverrideIDLength+1)
	if err := ValidateOverrideID(id); err == nil {
		t.Fatal("ValidateOverrideID() = nil, want an error above the length cap")
	}
	if err := ValidateOverrideID(strings.Repeat("a", MaxOverrideIDLength)); err != nil {
		t.Fatalf("ValidateOverrideID() = %v, want nil at exactly the length cap", err)
	}
}

func TestValidateOverrideID_rejectsCharactersADocumentIDCannotHold(t *testing.T) {
	for name, id := range map[string]string{
		"slash":     "happening:a/b:price1",
		"space":     "line 1",
		"newline":   "line\n1",
		"tab":       "line\t1",
		"non-ascii": "lineé",
		"dot":       ".",
		"dot-dot":   "..",
		"reserved":  "__name__",
	} {
		t.Run(name, func(t *testing.T) {
			if err := ValidateOverrideID(id); err == nil {
				t.Fatalf("ValidateOverrideID(%q) = nil, want an error", id)
			}
		})
	}
}

func TestValidateOverrideID_acceptsAnIDThatMerelyStartsWithUnderscores(t *testing.T) {
	// Only the fully reserved __*__ form is refused; a leading underscore on
	// its own is an ordinary character.
	if err := ValidateOverrideID("__draft"); err != nil {
		t.Fatalf("ValidateOverrideID() = %v, want nil", err)
	}
}

func TestBudgetusSpaceDbo_Validate(t *testing.T) {
	dbo := new(BudgetusSpaceDbo)
	if err := dbo.Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}
}
