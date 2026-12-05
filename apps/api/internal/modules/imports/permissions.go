package imports

import (
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

var permissionSpecs = []identity.PermissionSpec{
	{
		Key:           identity.PermImportsRead,
		Module:        "imports",
		TitleFA:       "مشاهده درون‌ریزی‌ها",
		TitleEN:       "View imports",
		DescriptionFA: "مشاهدهٔ دسته‌های درون‌ریزی و ردیف‌های آن‌ها",
		DescriptionEN: "Read import batches and their staged lines in the scoped sites",
		Risk:          identity.RiskLow,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
	},
	{
		Key:           identity.PermImportsReview,
		Module:        "imports",
		TitleFA:       "ثبت و بازبینی درون‌ریزی‌ها",
		TitleEN:       "Stage and review imports",
		DescriptionFA: "ثبت دسته‌های درون‌ریزی و پذیرش، تطبیق یا رد ردیف‌ها",
		DescriptionEN: "Create import batches and accept, match or skip staged lines. Never posts money.",
		Risk:          identity.RiskMedium,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
		Implies:       []authorization.Permission{identity.PermImportsRead},
	},
}

func init() {
	identity.RegisterPermissions(permissionSpecs...)
}

// Permissions returns the imports module's declared permission specs.
func Permissions() []identity.PermissionSpec {
	result := make([]identity.PermissionSpec, len(permissionSpecs))
	copy(result, permissionSpecs)
	return result
}
