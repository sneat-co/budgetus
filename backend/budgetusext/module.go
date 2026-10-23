package budgetusext

import (
	"github.com/sneat-co/budgetus/backend/api4budgetus"
	"github.com/sneat-co/budgetus/backend/const4budgetus"
	"github.com/sneat-co/sneat-go-core/extension"
)

// Extension returns the budgetus extension config (routes + module ID).

func Extension(outlook ...api4budgetus.OutlookGetter) extension.Config {
	return extension.NewExtension(const4budgetus.ExtensionID,
		extension.RegisterRoutes(func(handle extension.HTTPHandleFunc) { api4budgetus.RegisterHttpRoutes(handle, outlook...) }),
	)
}
