package dto4budgetus

import (
	"strings"
	"testing"

	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

func validSetRequest() SetOverrideRequest {
	return SetOverrideRequest{
		SpaceRequest:      dto4spaceus.SpaceRequest{SpaceID: "space1"},
		OverrideID:        "happening:hap1:single1",
		TargetAmountMinor: 7000,
		Currency:          "EUR",
	}
}

func TestSetOverrideRequest_Validate_acceptsAValidRequest(t *testing.T) {
	if err := validSetRequest().Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}
}

func TestSetOverrideRequest_Validate_rejectsAMissingSpaceID(t *testing.T) {
	request := validSetRequest()
	request.SpaceID = ""
	if err := request.Validate(); err == nil {
		t.Fatal("Validate() = nil, want an error for a missing spaceID")
	}
}

func TestSetOverrideRequest_Validate_rejectsABadOverrideID(t *testing.T) {
	request := validSetRequest()
	request.OverrideID = "happening:hap1:single1:2026-01"
	err := request.Validate()
	if err == nil {
		t.Fatal("Validate() = nil, want an error for a per-month happening id")
	}
	if !strings.Contains(err.Error(), "series level") {
		t.Errorf("error %q does not explain the series-level rule", err)
	}
}

func TestSetOverrideRequest_Validate_rejectsAnAmountTheRecordWouldRefuse(t *testing.T) {
	// The caps live on the DBO; this proves the request cannot slip past them.
	for name, mutate := range map[string]func(*SetOverrideRequest){
		"negative":     func(r *SetOverrideRequest) { r.TargetAmountMinor = -1 },
		"over the cap": func(r *SetOverrideRequest) { r.TargetAmountMinor = dbo4budgetus.MaxTargetAmountMinor + 1 },
		"no currency":  func(r *SetOverrideRequest) { r.Currency = "" },
		"bad currency": func(r *SetOverrideRequest) { r.Currency = "EURO" },
	} {
		t.Run(name, func(t *testing.T) {
			request := validSetRequest()
			mutate(&request)
			if err := request.Validate(); err == nil {
				t.Fatalf("Validate() = nil, want an error for %s", name)
			}
		})
	}
}

func TestSetOverrideRequest_NormalizedCurrency(t *testing.T) {
	// "eur" and "EUR " must not become two currencies for one space.
	for input, want := range map[string]string{
		"EUR":   "EUR",
		"eur":   "EUR",
		" EUR ": "EUR",
		"eUr":   "EUR",
	} {
		t.Run(input, func(t *testing.T) {
			request := validSetRequest()
			request.Currency = input
			if got := request.NormalizedCurrency(); got != want {
				t.Fatalf("NormalizedCurrency() = %q, want %q", got, want)
			}
			if err := request.Validate(); err != nil {
				t.Fatalf("Validate() = %v, want nil — normalization happens before the check", err)
			}
		})
	}
}

func TestDeleteOverrideRequest_Validate_acceptsAValidRequest(t *testing.T) {
	request := DeleteOverrideRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: "space1"},
		OverrideID:   "asset-renewal:car-1:insurance:2026-03-01",
	}
	if err := request.Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}
}

func TestDeleteOverrideRequest_Validate_rejectsAMissingSpaceID(t *testing.T) {
	request := DeleteOverrideRequest{OverrideID: "happening:hap1:single1"}
	if err := request.Validate(); err == nil {
		t.Fatal("Validate() = nil, want an error for a missing spaceID")
	}
}

func TestDeleteOverrideRequest_Validate_rejectsABadOverrideID(t *testing.T) {
	request := DeleteOverrideRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: "space1"},
		OverrideID:   "",
	}
	if err := request.Validate(); err == nil {
		t.Fatal("Validate() = nil, want an error for an empty override id")
	}
}

func TestValidate_rejectsAMalformedSpaceIDInsteadOfLettingItPanic(t *testing.T) {
	// coretypes.NewSpaceKey panics on a space id containing anything but
	// lower-case alphanumerics and underscores, and dto4spaceus's own Validate
	// only rejects an empty one — so without this check a request body carrying
	// "my-space" takes the route down instead of returning a 400.
	for name, check := range map[string]func(string) error{
		"set": func(spaceID string) error {
			request := validSetRequest()
			request.SpaceID = coretypes.SpaceID(spaceID)
			return request.Validate()
		},
		"delete": func(spaceID string) error {
			request := DeleteOverrideRequest{
				SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: coretypes.SpaceID(spaceID)},
				OverrideID:   "happening:hap1:single1",
			}
			return request.Validate()
		},
	} {
		t.Run(name, func(t *testing.T) {
			for _, spaceID := range []string{"my-space", "space/1", "space 1", "space.1"} {
				err := check(spaceID)
				if err == nil {
					t.Errorf("Validate() = nil for spaceID %q, want an error", spaceID)
					continue
				}
				if !strings.Contains(err.Error(), "spaceID") {
					t.Errorf("error %q for spaceID %q does not name the field", err, spaceID)
				}
			}
		})
	}
}
