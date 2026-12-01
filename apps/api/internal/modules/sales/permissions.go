package sales

import (
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

var permissionSpecs = []identity.PermissionSpec{
	{
		Key:           identity.PermSalesChannelsRead,
		Module:        "sales",
		TitleFA:       "مشاهده کانال‌های فروش",
		TitleEN:       "View sales channels",
		DescriptionFA: "مشاهدهٔ فهرست و جزئیات کانال‌های فروش و روش‌های پرداخت",
		DescriptionEN: "Read sales channels and payment methods",
		Risk:          identity.RiskLow,
		Scopes:        []identity.ScopeType{identity.ScopeOrg},
	},
	{
		Key:           identity.PermSalesChannelsManage,
		Module:        "sales",
		TitleFA:       "مدیریت کانال‌های فروش",
		TitleEN:       "Manage sales channels",
		DescriptionFA: "ساخت، ویرایش و غیرفعال‌سازی کانال‌های فروش",
		DescriptionEN: "Create, edit and deactivate sales channels",
		Risk:          identity.RiskMedium,
		Scopes:        []identity.ScopeType{identity.ScopeOrg},
		Implies:       []authorization.Permission{identity.PermSalesChannelsRead},
	},
}

func init() {
	identity.RegisterPermissions(permissionSpecs...)
}

// Permissions returns the sales module's declared permission specs.
func Permissions() []identity.PermissionSpec {
	result := make([]identity.PermissionSpec, len(permissionSpecs))
	copy(result, permissionSpecs)
	return result
}
