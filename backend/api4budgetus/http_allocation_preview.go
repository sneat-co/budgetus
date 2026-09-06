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

var previewEntryAllocations = facade4budgetus.PreviewEntryAllocations

func httpPostPreviewEntryAllocations(w http.ResponseWriter, r *http.Request) {
	var request dto4budgetus.PreviewEntryAllocationsRequest
	ctx, err := apicore.VerifyAuthenticatedRequestAndDecodeBody(w, r, verify.DefaultJsonWithAuthRequired, &request)
	if err != nil {
		return
	}
	response, err := previewEntryAllocations(ctx, request)
	if err != nil {
		status, code, message := http.StatusInternalServerError, "internal", "Budgetus could not preview these allocations"
		switch {
		case errors.Is(err, facade4budgetus.ErrInvalidEntryRequest), errors.Is(err, facade4budgetus.ErrEntryReferenceNotFound):
			status, code, message = http.StatusBadRequest, "invalid_request", err.Error()
		case errors.Is(err, facade4budgetus.ErrEntryConflict):
			status, code, message = http.StatusConflict, "conflict", err.Error()
		case errors.Is(err, facade.ErrUnauthorized), errors.Is(err, facade.ErrUnauthenticated):
			status, code, message = http.StatusForbidden, "forbidden", "You do not have permission to preview Budgetus entry allocations for this space"
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": code, "message": message}})
		return
	}
	apicore.ReturnJSON(ctx, w, r, http.StatusOK, nil, &response)
}
