package api4budgetus

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sneat-co/budgetus/backend/dto4budgetus"
	"github.com/sneat-co/sneat-go-core/apicore"
	"github.com/sneat-co/sneat-go-core/apicore/verify"
	"github.com/sneat-co/sneat-go-core/facade"
)

// --- Auth scaffolding --------------------------------------------------------
//
// The handlers call apicore.VerifyAuthenticatedRequestAndDecodeBody with
// verify.DefaultJsonWithAuthRequired, which is the auth step
// (apicore.VerifyRequestAndCreateUserContext) followed by the JSON decode. Only
// the auth step is substituted here; the real decode stays in place so
// body-decoding behaviour is still exercised. This mirrors the pattern used by
// sneat-go-backend's own handler tests and by api4assetus.

type mockUserContext struct {
	facade.UserContext
	userID string
}

func (m mockUserContext) GetUserID() string { return m.userID }

type mockContextWithUser struct {
	facade.ContextWithUser
	ctx  context.Context
	user facade.UserContext
}

func (m mockContextWithUser) User() facade.UserContext { return m.user }
func (m mockContextWithUser) Value(key any) any        { return m.ctx.Value(key) }

// authAsUser makes requests look authenticated.
func authAsUser(t *testing.T) {
	t.Helper()
	old := apicore.VerifyRequestAndCreateUserContext
	apicore.VerifyRequestAndCreateUserContext = func(w http.ResponseWriter, r *http.Request, options verify.RequestOptions) (facade.ContextWithUser, error) {
		return mockContextWithUser{ctx: t.Context(), user: mockUserContext{userID: "u1"}}, nil
	}
	t.Cleanup(func() { apicore.VerifyRequestAndCreateUserContext = old })
}

// authRejected makes requests look unauthenticated, exactly as the real
// verifier does for a missing or bad token.
func authRejected(t *testing.T) {
	t.Helper()
	old := apicore.VerifyRequestAndCreateUserContext
	apicore.VerifyRequestAndCreateUserContext = func(w http.ResponseWriter, r *http.Request, options verify.RequestOptions) (facade.ContextWithUser, error) {
		w.WriteHeader(http.StatusUnauthorized)
		return nil, facade.ErrUnauthenticated
	}
	t.Cleanup(func() { apicore.VerifyRequestAndCreateUserContext = old })
}

const (
	validSetJSON    = `{"spaceID":"space1","overrideID":"happening:hap1:single1","targetAmountMinor":7000,"currency":"EUR"}`
	validDeleteJSON = `{"spaceID":"space1","overrideID":"happening:hap1:single1"}`
)

func newPostRequest(path, body string) *http.Request {
	return httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
}

var errBoom = errors.New("boom")

// --- Routes ------------------------------------------------------------------

func TestRegisterHttpRoutes_registersBudgetusBusinessRoutes(t *testing.T) {
	type reg struct{ method, path string }
	var got []reg
	handle := func(method, path string, _ http.HandlerFunc) {
		got = append(got, reg{method, path})
	}

	RegisterHttpRoutes(handle)

	want := []reg{
		{http.MethodPost, "/v0/budgetus/entries_save"},
		{http.MethodPost, "/v0/budgetus/entries_allocations_preview"},
		{http.MethodPost, "/v0/budgetus/overrides_set"},
		{http.MethodPost, "/v0/budgetus/overrides_delete"},
	}
	if len(got) != len(want) {
		t.Fatalf("registered %d routes, want %d: %+v", len(got), len(want), got)
	}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("route %d = %+v, want %+v", i, got[i], w)
		}
	}
}

func TestRegisterHttpRoutes_registersPostOperations(t *testing.T) {
	// Mutations, authoritative previews, and cross-owner aggregates use authenticated POST operations.
	handle := func(method, path string, _ http.HandlerFunc) {
		if method != http.MethodPost {
			t.Errorf("Budgetus operation %s %s is not a POST", method, path)
		}
	}
	RegisterHttpRoutes(handle)
}

func TestRegisterHttpRoutesRegistersConfiguredOutlook(t *testing.T) {
	var found bool
	RegisterHttpRoutes(func(method, path string, _ http.HandlerFunc) {
		if method == http.MethodPost && path == "/v0/budgetus/outlook" {
			found = true
		}
	}, outlookGetterFunc(func(facade.ContextWithUser, dto4budgetus.OutlookRequest) (dto4budgetus.OutlookResponse, error) {
		return dto4budgetus.OutlookResponse{}, nil
	}))
	if !found {
		t.Fatal("configured outlook route was not registered")
	}
}

// --- overrides_set -----------------------------------------------------------

func TestHttpPostSetOverride_returns200WithTheStoredOverride(t *testing.T) {
	authAsUser(t)
	old := setOverride
	t.Cleanup(func() { setOverride = old })
	updatedAt := time.Date(2026, 9, 2, 10, 0, 0, 0, time.UTC)
	setOverride = func(ctx facade.ContextWithUser, request dto4budgetus.SetOverrideRequest) (dto4budgetus.SetOverrideResponse, error) {
		return dto4budgetus.SetOverrideResponse{OverrideID: request.OverrideID, UpdatedAt: updatedAt}, nil
	}

	w := httptest.NewRecorder()
	httpPostSetOverride(w, newPostRequest("/v0/budgetus/overrides_set", validSetJSON))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "happening:hap1:single1") {
		t.Errorf("body %q does not contain the override id", w.Body.String())
	}
}

func TestHttpPostSetOverride_passesTheDecodedBodyToTheFacade(t *testing.T) {
	authAsUser(t)
	old := setOverride
	t.Cleanup(func() { setOverride = old })
	var got dto4budgetus.SetOverrideRequest
	setOverride = func(ctx facade.ContextWithUser, request dto4budgetus.SetOverrideRequest) (dto4budgetus.SetOverrideResponse, error) {
		got = request
		return dto4budgetus.SetOverrideResponse{}, nil
	}

	httpPostSetOverride(httptest.NewRecorder(), newPostRequest("/v0/budgetus/overrides_set", validSetJSON))

	if got.SpaceID != "space1" {
		t.Errorf("SpaceID = %q, want %q", got.SpaceID, "space1")
	}
	if got.OverrideID != "happening:hap1:single1" {
		t.Errorf("OverrideID = %q", got.OverrideID)
	}
	if got.TargetAmountMinor != 7000 {
		t.Errorf("TargetAmountMinor = %d, want 7000 — the wire form is minor units", got.TargetAmountMinor)
	}
	if got.Currency != "EUR" {
		t.Errorf("Currency = %q, want EUR", got.Currency)
	}
}

func TestHttpPostSetOverride_requiresAuthenticationAndNeverCallsTheFacade(t *testing.T) {
	authRejected(t)
	old := setOverride
	t.Cleanup(func() { setOverride = old })
	called := false
	setOverride = func(facade.ContextWithUser, dto4budgetus.SetOverrideRequest) (dto4budgetus.SetOverrideResponse, error) {
		called = true
		return dto4budgetus.SetOverrideResponse{}, nil
	}

	w := httptest.NewRecorder()
	httpPostSetOverride(w, newPostRequest("/v0/budgetus/overrides_set", validSetJSON))

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
	if called {
		t.Error("the facade ran for an unauthenticated request")
	}
}

func TestHttpPostSetOverride_rejectsAMalformedBody(t *testing.T) {
	authAsUser(t)
	old := setOverride
	t.Cleanup(func() { setOverride = old })
	called := false
	setOverride = func(facade.ContextWithUser, dto4budgetus.SetOverrideRequest) (dto4budgetus.SetOverrideResponse, error) {
		called = true
		return dto4budgetus.SetOverrideResponse{}, nil
	}

	w := httptest.NewRecorder()
	httpPostSetOverride(w, newPostRequest("/v0/budgetus/overrides_set", `{"spaceID":`))

	if w.Code == http.StatusOK {
		t.Fatalf("status = 200 for a malformed body; body=%s", w.Body.String())
	}
	if called {
		t.Error("the facade ran for a body that did not decode")
	}
}

func TestHttpPostSetOverride_surfacesAFacadeFailure(t *testing.T) {
	authAsUser(t)
	old := setOverride
	t.Cleanup(func() { setOverride = old })
	setOverride = func(facade.ContextWithUser, dto4budgetus.SetOverrideRequest) (dto4budgetus.SetOverrideResponse, error) {
		return dto4budgetus.SetOverrideResponse{}, errBoom
	}

	w := httptest.NewRecorder()
	httpPostSetOverride(w, newPostRequest("/v0/budgetus/overrides_set", validSetJSON))

	if w.Code == http.StatusOK {
		t.Fatalf("status = 200 despite a facade failure; body=%s", w.Body.String())
	}
}

func TestHttpPostSetOverride_returns401ForARefusedWrite(t *testing.T) {
	// A non-member's write is refused by the facade. apicore maps
	// facade.ErrUnauthorized to 401, and the exact code is what a client
	// branches on — asserting merely "not 200" would pass for a 500, which is
	// what a refusal must never be reported as.
	authAsUser(t)
	old := setOverride
	t.Cleanup(func() { setOverride = old })
	setOverride = func(facade.ContextWithUser, dto4budgetus.SetOverrideRequest) (dto4budgetus.SetOverrideResponse, error) {
		return dto4budgetus.SetOverrideResponse{}, facade.ErrUnauthorized
	}

	w := httptest.NewRecorder()
	httpPostSetOverride(w, newPostRequest("/v0/budgetus/overrides_set", validSetJSON))

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 for a refused write; body=%s", w.Code, w.Body.String())
	}
}

func TestHttpPostDeleteOverride_returns401ForARefusedDelete(t *testing.T) {
	authAsUser(t)
	old := deleteOverride
	t.Cleanup(func() { deleteOverride = old })
	deleteOverride = func(facade.ContextWithUser, dto4budgetus.DeleteOverrideRequest) error {
		return facade.ErrUnauthorized
	}

	w := httptest.NewRecorder()
	httpPostDeleteOverride(w, newPostRequest("/v0/budgetus/overrides_delete", validDeleteJSON))

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 for a refused delete; body=%s", w.Code, w.Body.String())
	}
}

// --- overrides_delete --------------------------------------------------------

func TestHttpPostDeleteOverride_returns204OnSuccess(t *testing.T) {
	authAsUser(t)
	old := deleteOverride
	t.Cleanup(func() { deleteOverride = old })
	deleteOverride = func(facade.ContextWithUser, dto4budgetus.DeleteOverrideRequest) error { return nil }

	w := httptest.NewRecorder()
	httpPostDeleteOverride(w, newPostRequest("/v0/budgetus/overrides_delete", validDeleteJSON))

	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204; body=%s", w.Code, w.Body.String())
	}
}

func TestHttpPostDeleteOverride_passesTheDecodedBodyToTheFacade(t *testing.T) {
	authAsUser(t)
	old := deleteOverride
	t.Cleanup(func() { deleteOverride = old })
	var got dto4budgetus.DeleteOverrideRequest
	deleteOverride = func(_ facade.ContextWithUser, request dto4budgetus.DeleteOverrideRequest) error {
		got = request
		return nil
	}

	httpPostDeleteOverride(httptest.NewRecorder(), newPostRequest("/v0/budgetus/overrides_delete", validDeleteJSON))

	if got.SpaceID != "space1" {
		t.Errorf("SpaceID = %q", got.SpaceID)
	}
	if got.OverrideID != "happening:hap1:single1" {
		t.Errorf("OverrideID = %q", got.OverrideID)
	}
}

func TestHttpPostDeleteOverride_requiresAuthenticationAndNeverCallsTheFacade(t *testing.T) {
	authRejected(t)
	old := deleteOverride
	t.Cleanup(func() { deleteOverride = old })
	called := false
	deleteOverride = func(facade.ContextWithUser, dto4budgetus.DeleteOverrideRequest) error {
		called = true
		return nil
	}

	w := httptest.NewRecorder()
	httpPostDeleteOverride(w, newPostRequest("/v0/budgetus/overrides_delete", validDeleteJSON))

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
	if called {
		t.Error("the facade ran for an unauthenticated request")
	}
}

func TestHttpPostDeleteOverride_rejectsAMalformedBody(t *testing.T) {
	authAsUser(t)
	old := deleteOverride
	t.Cleanup(func() { deleteOverride = old })
	called := false
	deleteOverride = func(facade.ContextWithUser, dto4budgetus.DeleteOverrideRequest) error {
		called = true
		return nil
	}

	w := httptest.NewRecorder()
	httpPostDeleteOverride(w, newPostRequest("/v0/budgetus/overrides_delete", `not json`))

	if w.Code == http.StatusNoContent {
		t.Fatal("status = 204 for a malformed body")
	}
	if called {
		t.Error("the facade ran for a body that did not decode")
	}
}

func TestHttpPostDeleteOverride_surfacesAFacadeFailure(t *testing.T) {
	authAsUser(t)
	old := deleteOverride
	t.Cleanup(func() { deleteOverride = old })
	deleteOverride = func(facade.ContextWithUser, dto4budgetus.DeleteOverrideRequest) error { return errBoom }

	w := httptest.NewRecorder()
	httpPostDeleteOverride(w, newPostRequest("/v0/budgetus/overrides_delete", validDeleteJSON))

	if w.Code == http.StatusNoContent {
		t.Fatal("status = 204 despite a facade failure")
	}
}
