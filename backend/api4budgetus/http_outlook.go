package api4budgetus

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/sneat-co/budgetus/backend/dto4budgetus"
	"github.com/sneat-co/budgetus/backend/facade4budgetus"
	"github.com/sneat-co/sneat-go-core/apicore"
	"github.com/sneat-co/sneat-go-core/apicore/verify"
	"github.com/sneat-co/sneat-go-core/facade"
)

func httpPostOutlook(service OutlookGetter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request dto4budgetus.OutlookRequest
		ctx, err := apicore.VerifyAuthenticatedRequestAndDecodeBody(w, r, verify.DefaultJsonWithAuthRequired, &request)
		if err != nil {
			return
		}
		response, err := service.Get(ctx, request)
		if err != nil {
			status, code, message := http.StatusInternalServerError, "internal", "Budgetus could not calculate this outlook"
			switch {
			case errors.Is(err, facade4budgetus.ErrInvalidOutlookRequest):
				status, code, message = http.StatusBadRequest, "invalid_request", err.Error()
			case errors.Is(err, facade.ErrUnauthorized), errors.Is(err, facade.ErrUnauthenticated):
				status, code, message = http.StatusForbidden, "forbidden", "You do not have permission to view this Budgetus outlook"
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": code, "message": message}})
			return
		}
		apicore.ReturnJSON(ctx, w, r, http.StatusOK, nil, &response)
	}
}
