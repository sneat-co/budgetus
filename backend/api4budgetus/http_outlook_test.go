package api4budgetus

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sneat-co/budgetus/backend/dto4budgetus"
	"github.com/sneat-co/budgetus/backend/facade4budgetus"
	"github.com/sneat-co/sneat-go-core/facade"
)

type outlookGetterFunc func(facade.ContextWithUser, dto4budgetus.OutlookRequest) (dto4budgetus.OutlookResponse, error)

func (f outlookGetterFunc) Get(ctx facade.ContextWithUser, request dto4budgetus.OutlookRequest) (dto4budgetus.OutlookResponse, error) {
	return f(ctx, request)
}

func TestHttpPostOutlookReturnsServerProjection(t *testing.T) {
	authAsUser(t)
	service := outlookGetterFunc(func(_ facade.ContextWithUser, request dto4budgetus.OutlookRequest) (dto4budgetus.OutlookResponse, error) {
		return dto4budgetus.OutlookResponse{FromMonthISO: request.FromMonthISO, Months: request.Months}, nil
	})
	w := httptest.NewRecorder()
	httpPostOutlook(service)(w, newPostRequest("/v0/budgetus/outlook", `{"spaceID":"space1","fromMonthISO":"2026-09","months":2,"pageSize":1}`))
	if w.Code != http.StatusOK || w.Body.String() == "" {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestHttpPostOutlookMapsErrors(t *testing.T) {
	authAsUser(t)
	for _, test := range []struct {
		name   string
		err    error
		status int
	}{
		{name: "invalid", err: facade4budgetus.ErrInvalidOutlookRequest, status: http.StatusBadRequest},
		{name: "forbidden", err: facade.ErrUnauthorized, status: http.StatusForbidden},
		{name: "internal", err: errors.New("storage outage"), status: http.StatusInternalServerError},
	} {
		t.Run(test.name, func(t *testing.T) {
			service := outlookGetterFunc(func(facade.ContextWithUser, dto4budgetus.OutlookRequest) (dto4budgetus.OutlookResponse, error) {
				return dto4budgetus.OutlookResponse{}, test.err
			})
			w := httptest.NewRecorder()
			httpPostOutlook(service)(w, newPostRequest("/v0/budgetus/outlook", `{"spaceID":"space1","fromMonthISO":"2026-09","months":2,"pageSize":1}`))
			if w.Code != test.status {
				t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
			}
		})
	}
}

func TestHttpPostOutlookRejectsMalformedBody(t *testing.T) {
	authAsUser(t)
	w := httptest.NewRecorder()
	httpPostOutlook(outlookGetterFunc(func(facade.ContextWithUser, dto4budgetus.OutlookRequest) (dto4budgetus.OutlookResponse, error) {
		t.Fatal("service called for malformed body")
		return dto4budgetus.OutlookResponse{}, nil
	}))(w, newPostRequest("/v0/budgetus/outlook", `{`))
	if w.Code == http.StatusOK {
		t.Fatalf("malformed body status=%d", w.Code)
	}
}
