package api4budgetus

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sneat-co/budgetus/backend/dto4budgetus"
	"github.com/sneat-co/budgetus/backend/facade4budgetus"
	"github.com/sneat-co/sneat-go-core/facade"
)

const validEntryJSON = `{"spaceID":"space1","entryID":"salary","operationID":"op-1","expectedRevision":0,"title":"Salary","direction":"income","state":"expected","amountMinor":300000,"currency":"EUR","frequency":"monthly","startDate":"2026-09-01"}`

func TestHttpPostSaveEntryReturnsContractResponse(t *testing.T) {
	authAsUser(t)
	old := saveEntry
	t.Cleanup(func() { saveEntry = old })
	when := time.Date(2026, 9, 6, 9, 0, 0, 0, time.UTC)
	saveEntry = func(_ facade.ContextWithUser, request dto4budgetus.SaveEntryRequest) (dto4budgetus.SaveEntryResponse, error) {
		if request.AmountMinor != 300000 {
			t.Fatalf("amount = %d", request.AmountMinor)
		}
		return dto4budgetus.SaveEntryResponse{EntryID: request.EntryID, Revision: 1, UpdatedAt: when}, nil
	}
	w := httptest.NewRecorder()
	httpPostSaveEntry(w, newPostRequest("/v0/budgetus/entries_save", validEntryJSON))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"revision":1`) {
		t.Fatalf("status/body = %d %s", w.Code, w.Body.String())
	}
}

func TestHttpPostSaveEntryRejectsMalformedBody(t *testing.T) {
	authAsUser(t)
	w := httptest.NewRecorder()
	httpPostSaveEntry(w, newPostRequest("/v0/budgetus/entries_save", `{`))
	if w.Code == http.StatusOK {
		t.Fatalf("malformed body status = %d", w.Code)
	}
}

func TestHttpPostSaveEntryMapsTypedErrors(t *testing.T) {
	authAsUser(t)
	for _, tc := range []struct {
		name   string
		err    error
		status int
		code   string
	}{{"invalid", facade4budgetus.ErrInvalidEntryRequest, 400, "invalid_request"}, {"conflict", facade4budgetus.ErrEntryConflict, 409, "conflict"}, {"forbidden", facade.ErrUnauthorized, 403, "forbidden"}, {"internal", errors.New("boom"), 500, "internal"}} {
		t.Run(tc.name, func(t *testing.T) {
			old := saveEntry
			defer func() { saveEntry = old }()
			saveEntry = func(facade.ContextWithUser, dto4budgetus.SaveEntryRequest) (dto4budgetus.SaveEntryResponse, error) {
				return dto4budgetus.SaveEntryResponse{}, tc.err
			}
			w := httptest.NewRecorder()
			httpPostSaveEntry(w, newPostRequest("/v0/budgetus/entries_save", validEntryJSON))
			if w.Code != tc.status || !strings.Contains(w.Body.String(), `"code":"`+tc.code+`"`) {
				t.Fatalf("status/body = %d %s", w.Code, w.Body.String())
			}
		})
	}
}
