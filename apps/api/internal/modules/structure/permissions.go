package structure

import (
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

var permissionSpecs = []identity.PermissionSpec{
	{
		Key:           identity.PermStructureSitesRead,
		Module:        "structure",
		TitleFA:       "مشاهده مراکز",
		TitleEN:       "View sites",
		DescriptionFA: "مشاهدهٔ فهرست و جزئیات مراکز سازمان",
		DescriptionEN: "Read the organization's sites",
		Risk:          identity.RiskLow,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
	},
	{
		Key:           identity.PermStructureSitesManage,
		Module:        "structure",
		TitleFA:       "مدیریت مراکز",
		TitleEN:       "Manage sites",
		DescriptionFA: "ساخت، ویرایش نام و غیرفعال‌سازی مراکز سازمان",
		DescriptionEN: "Create, rename and deactivate organization sites",
		Risk:          identity.RiskHigh,
		Scopes:        []identity.ScopeType{identity.ScopeOrg},
		Implies:       []authorization.Permission{identity.PermStructureSitesRead},
	},
}

func init() {
	identity.RegisterPermissions(permissionSpecs...)
}

// Permissions returns the structure module's declared permission specs.
func Permissions() []identity.PermissionSpec {
	result := make([]identity.PermissionSpec, len(permissionSpecs))
	copy(result, permissionSpecs)
	return result
}
