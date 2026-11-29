package people

import "github.com/manovaspace/falak/apps/api/internal/modules/identity"

var permissionSpecs = []identity.PermissionSpec{
	{
		Key:           identity.PermPeopleManage,
		Module:        "people",
		TitleFA:       "مدیریت منابع انسانی",
		TitleEN:       "Manage people and payroll",
		DescriptionFA: "مشاهده و تغییر سوابق حقوق و KPI",
		DescriptionEN: "Read and change payroll and KPI records",
		Risk:          identity.RiskHigh,
		Scopes:        []identity.ScopeType{identity.ScopeOrg},
	},
}

func init() {
	identity.RegisterPermissions(permissionSpecs...)
}

// Permissions returns the people module's declared permission specs.
func Permissions() []identity.PermissionSpec {
	result := make([]identity.PermissionSpec, len(permissionSpecs))
	copy(result, permissionSpecs)
	return result
}
