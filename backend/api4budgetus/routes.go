// Package api4budgetus registers the budgetus HTTP routes.
//
// Writes go over HTTP; reads do not. Firestore security rules already grant a
// space member a recursive read under /spaces/{spaceID}, so the frontend reads
// the overrides collection directly and only comes here to change something.
// That is the platform convention, and it is why there is no list or get route
// on this API.
package api4budgetus

import (
	"net/http"

	"github.com/sneat-co/sneat-go-core/extension"
)

// RegisterHttpRoutes registers budgetus HTTP routes.
func RegisterHttpRoutes(handle extension.HTTPHandleFunc) {
	handle(http.MethodPost, "/v0/budgetus/entries_save", httpPostSaveEntry)
	handle(http.MethodPost, "/v0/budgetus/overrides_set", httpPostSetOverride)
	handle(http.MethodPost, "/v0/budgetus/overrides_delete", httpPostDeleteOverride)
}
