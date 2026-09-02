package api4budgetus

import (
	"net/http"

	"github.com/sneat-co/budgetus/backend/dto4budgetus"
	"github.com/sneat-co/budgetus/backend/facade4budgetus"
	"github.com/sneat-co/sneat-go-core/apicore"
	"github.com/sneat-co/sneat-go-core/apicore/verify"
)

// Facade calls go through package-level vars so a handler test can substitute
// them without standing up a database. The facades themselves are tested
// against a real in-memory dalgo DB — an extension backend is never mocked.
var (
	setOverride    = facade4budgetus.SetOverride
	deleteOverride = facade4budgetus.DeleteOverride
)

// httpPostSetOverride handles POST /v0/budgetus/overrides_set.
//
// 200 rather than 201: the override id is chosen by the caller and the write is
// an upsert, so this request does not report whether a document came into
// existence, only what it now says.
func httpPostSetOverride(w http.ResponseWriter, r *http.Request) {
	var request dto4budgetus.SetOverrideRequest
	ctx, err := apicore.VerifyAuthenticatedRequestAndDecodeBody(w, r, verify.DefaultJsonWithAuthRequired, &request)
	if err != nil {
		return
	}
	response, err := setOverride(ctx, request)
	apicore.ReturnJSON(ctx, w, r, http.StatusOK, err, &response)
}

// httpPostDeleteOverride handles POST /v0/budgetus/overrides_delete.
func httpPostDeleteOverride(w http.ResponseWriter, r *http.Request) {
	var request dto4budgetus.DeleteOverrideRequest
	ctx, err := apicore.VerifyAuthenticatedRequestAndDecodeBody(w, r, verify.DefaultJsonWithAuthRequired, &request)
	if err != nil {
		return
	}
	err = deleteOverride(ctx, request)
	apicore.ReturnJSON(ctx, w, r, http.StatusNoContent, err, nil)
}
