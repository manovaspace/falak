// Package catalog registers every product module's permission specs into the
// identity catalog registry. Binaries and tests that call SyncSystemRoles or
// NewAuthorizer outside internal/app import this package so every module's
// permissions.go init runs once.
package catalog

import (
	_ "github.com/manovaspace/falak/apps/api/internal/modules/assets"
	_ "github.com/manovaspace/falak/apps/api/internal/modules/branding"
	_ "github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	_ "github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	_ "github.com/manovaspace/falak/apps/api/internal/modules/identity"
	_ "github.com/manovaspace/falak/apps/api/internal/modules/imports"
	_ "github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	_ "github.com/manovaspace/falak/apps/api/internal/modules/launcher"
	_ "github.com/manovaspace/falak/apps/api/internal/modules/parties"
	_ "github.com/manovaspace/falak/apps/api/internal/modules/people"
	_ "github.com/manovaspace/falak/apps/api/internal/modules/sales"
	_ "github.com/manovaspace/falak/apps/api/internal/modules/structure"
)
