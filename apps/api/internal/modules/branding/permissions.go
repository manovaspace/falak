package branding

import "github.com/manovaspace/falak/apps/api/internal/modules/identity"

var permissionSpecs = []identity.PermissionSpec{
	{
		Key:           identity.PermSettingsBrandingManage,
		Module:        "settings",
		TitleFA:       "مدیریت برند سازمان",
		TitleEN:       "Manage organization branding",
		DescriptionFA: "تغییر برند سازمان",
		DescriptionEN: "Change the organization's branding",
		Risk:          identity.RiskMedium,
		Scopes:        []identity.ScopeType{identity.ScopeOrg},
	},
}

func init() {
	identity.RegisterPermissions(permissionSpecs...)
}

// Permissions returns the branding module's declared permission specs.
func Permissions() []identity.PermissionSpec {
	result := make([]identity.PermissionSpec, len(permissionSpecs))
	copy(result, permissionSpecs)
	return result
}
