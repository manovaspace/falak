package discrepancies

import (
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

var permissionSpecs = []identity.PermissionSpec{
	{
		Key:           identity.PermDiscrepanciesRead,
		Module:        "discrepancies",
		TitleFA:       "مشاهده مغایرت‌ها",
		TitleEN:       "View discrepancies",
		DescriptionFA: "مشاهدهٔ فهرست، خلاصه و جزئیات مغایرت‌ها در محدودهٔ دسترسی",
		DescriptionEN: "Read discrepancy records and needs-attention summary",
		Risk:          identity.RiskLow,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
	},
	{
		Key:           identity.PermDiscrepanciesResolve,
		Module:        "discrepancies",
		TitleFA:       "رسیدگی به مغایرت‌ها",
		TitleEN:       "Resolve discrepancies",
		DescriptionFA: "حل یا رد کردن مغایرت‌ها در محدودهٔ دسترسی",
		DescriptionEN: "Resolve or dismiss discrepancy records",
		Risk:          identity.RiskMedium,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
		Implies:       []authorization.Permission{identity.PermDiscrepanciesRead},
	},
}

func init() {
	identity.RegisterPermissions(permissionSpecs...)
}

// Permissions returns the discrepancies module's declared permission specs.
func Permissions() []identity.PermissionSpec {
	result := make([]identity.PermissionSpec, len(permissionSpecs))
	copy(result, permissionSpecs)
	return result
}
