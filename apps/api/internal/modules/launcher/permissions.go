package launcher

import "github.com/manovaspace/falak/apps/api/internal/modules/identity"

var permissionSpecs = []identity.PermissionSpec{
	{
		Key:           identity.PermSettingsModulesManage,
		Module:        "settings",
		TitleFA:       "مدیریت ماژول‌ها",
		TitleEN:       "Manage modules and plan",
		DescriptionFA: "روشن و خاموش کردن ماژول‌ها و درخواست ارتقای طرح",
		DescriptionEN: "Turn modules on or off and request plan upgrades",
		Risk:          identity.RiskCritical,
		Scopes:        []identity.ScopeType{identity.ScopeOrg},
	},
}

func init() {
	identity.RegisterPermissions(permissionSpecs...)
}

// Permissions returns the launcher module's declared permission specs.
func Permissions() []identity.PermissionSpec {
	result := make([]identity.PermissionSpec, len(permissionSpecs))
	copy(result, permissionSpecs)
	return result
}
