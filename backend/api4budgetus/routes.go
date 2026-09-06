// Package api4budgetus registers the budgetus HTTP routes.
//
// Authoritative business operations go over HTTP. Clients may read individual
// Firestore read models for display, but previews, calculations and writes are
// owned by this backend.
package api4budgetus

import (
	"net/http"

	"github.com/sneat-co/sneat-go-core/extension"
)

// RegisterHttpRoutes registers budgetus HTTP routes.
func RegisterHttpRoutes(handle extension.HTTPHandleFunc) {
	handle(http.MethodPost, "/v0/budgetus/entries_save", httpPostSaveEntry)
	handle(http.MethodPost, "/v0/budgetus/entries_allocations_preview", httpPostPreviewEntryAllocations)
	handle(http.MethodPost, "/v0/budgetus/overrides_set", httpPostSetOverride)
	handle(http.MethodPost, "/v0/budgetus/overrides_delete", httpPostDeleteOverride)
}
