package api4budgetus

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sneat-co/budgetus/backend/dto4budgetus"
	"github.com/sneat-co/budgetus/backend/facade4budgetus"
	"github.com/sneat-co/sneat-go-core/facade"
)

const validAllocationPreviewJSON = `{"spaceID":"space1","entryID":"salary","expectedRevision":0,"amountMinor":121,"currency":"EUR","contactIDs":["a","b"],"intent":{"previousAmountMinor":100,"contacts":[{"id":"a","amountMinor":70},{"id":"b","amountMinor":30}]}}`

func TestHttpPostPreviewEntryAllocationsReturnsContractResponse(t *testing.T) {
	authAsUser(t)
	old := previewEntryAllocations
	t.Cleanup(func() { previewEntryAllocations = old })
	previewEntryAllocations = func(_ facade.ContextWithUser, request dto4budgetus.PreviewEntryAllocationsRequest) (dto4budgetus.PreviewEntryAllocationsResponse, error) {
		return dto4budgetus.PreviewEntryAllocationsResponse{EntryID: request.EntryID, AmountMinor: request.AmountMinor, Currency: request.Currency, Allocations: dto4budgetus.SaveEntryAllocations{Contacts: []dto4budgetus.SaveEntryAllocation{{ID: "a", AmountMinor: 85}, {ID: "b", AmountMinor: 36}}}}, nil
	}
	w := httptest.NewRecorder()
	httpPostPreviewEntryAllocations(w, newPostRequest("/v0/budgetus/entries_allocations_preview", validAllocationPreviewJSON))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"amountMinor":85`) {
		t.Fatalf("status/body = %d %s", w.Code, w.Body.String())
	}
}

func TestHttpPostPreviewEntryAllocationsMapsErrors(t *testing.T) {
	authAsUser(t)
	for _, tc := range []struct {
		name   string
		err    error
		status int
	}{
		{"invalid", facade4budgetus.ErrInvalidEntryRequest, 400}, {"missing reference", facade4budgetus.ErrEntryReferenceNotFound, 400}, {"conflict", facade4budgetus.ErrEntryConflict, 409}, {"forbidden", facade.ErrUnauthorized, 403}, {"unauthenticated", facade.ErrUnauthenticated, 403}, {"internal", errors.New("boom"), 500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			old := previewEntryAllocations
			defer func() { previewEntryAllocations = old }()
			previewEntryAllocations = func(facade.ContextWithUser, dto4budgetus.PreviewEntryAllocationsRequest) (dto4budgetus.PreviewEntryAllocationsResponse, error) {
				return dto4budgetus.PreviewEntryAllocationsResponse{}, tc.err
			}
			w := httptest.NewRecorder()
			httpPostPreviewEntryAllocations(w, newPostRequest("/v0/budgetus/entries_allocations_preview", validAllocationPreviewJSON))
			if w.Code != tc.status {
				t.Fatalf("status/body = %d %s", w.Code, w.Body.String())
			}
		})
	}
}

func TestHttpPostPreviewEntryAllocationsRejectsInvalidTransport(t *testing.T) {
	t.Run("unauthenticated", func(t *testing.T) {
		authRejected(t)
		called := false
		old := previewEntryAllocations
		t.Cleanup(func() { previewEntryAllocations = old })
		previewEntryAllocations = func(facade.ContextWithUser, dto4budgetus.PreviewEntryAllocationsRequest) (dto4budgetus.PreviewEntryAllocationsResponse, error) {
			called = true
			return dto4budgetus.PreviewEntryAllocationsResponse{}, nil
		}
		w := httptest.NewRecorder()
		httpPostPreviewEntryAllocations(w, newPostRequest("/v0/budgetus/entries_allocations_preview", validAllocationPreviewJSON))
		if w.Code != http.StatusUnauthorized || called {
			t.Fatalf("status = %d, facade called = %v", w.Code, called)
		}
	})
	t.Run("malformed JSON", func(t *testing.T) {
		authAsUser(t)
		w := httptest.NewRecorder()
		httpPostPreviewEntryAllocations(w, newPostRequest("/v0/budgetus/entries_allocations_preview", `{`))
		if w.Code == http.StatusOK {
			t.Fatalf("status/body = %d %s", w.Code, w.Body.String())
		}
	})
}
