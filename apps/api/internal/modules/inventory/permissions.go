package inventory

import (
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

var permissionSpecs = []identity.PermissionSpec{
	{
		Key:           identity.PermInventoryCatalogManage,
		Module:        "inventory",
		TitleFA:       "مدیریت کاتالوگ کالا",
		TitleEN:       "Manage inventory catalog",
		DescriptionFA: "ساخت و ویرایش کاتالوگ کالاها",
		DescriptionEN: "Create and edit the inventory catalog",
		Risk:          identity.RiskMedium,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite, identity.ScopeLocation},
		Implies:       []authorization.Permission{identity.PermInventoryCatalogRead},
	},
	{
		Key:           identity.PermInventoryCatalogRead,
		Module:        "inventory",
		TitleFA:       "مشاهده کاتالوگ کالا",
		TitleEN:       "View inventory catalog",
		DescriptionFA: "مشاهدهٔ کاتالوگ کالاها",
		DescriptionEN: "Read the inventory catalog",
		Risk:          identity.RiskLow,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite, identity.ScopeLocation},
	},
	{
		Key:           identity.PermInventoryCostRead,
		Module:        "inventory",
		TitleFA:       "مشاهده قیمت خرید و بهای تمام‌شده کالا",
		TitleEN:       "View item costs and supplier prices",
		DescriptionFA: "مشاهدهٔ بهای تمام‌شده کالاها و قیمت خرید تامین‌کنندگان",
		DescriptionEN: "Read item unit costs and supplier prices",
		Risk:          identity.RiskHigh,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite, identity.ScopeLocation},
	},
	{
		Key:           identity.PermInventoryWrite,
		Module:        "inventory",
		TitleFA:       "ثبت گردش کالا",
		TitleEN:       "Record inventory movements",
		DescriptionFA: "ثبت مصرف، ضایعات و انتقال کالا",
		DescriptionEN: "Record consumption, waste and transfers of inventory",
		Risk:          identity.RiskMedium,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite, identity.ScopeLocation},
	},
	{
		Key:           identity.PermInventoryReceive,
		Module:        "inventory",
		TitleFA:       "ثبت ورود کالا",
		TitleEN:       "Receive inventory",
		DescriptionFA: "ثبت ورود کالا و انتخاب تامین‌کننده از فهرست نام‌ها",
		DescriptionEN: "Record stock received, naming a supplier from the names-only picker",
		Risk:          identity.RiskMedium,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite, identity.ScopeLocation},
	},
	{
		Key:           identity.PermInventoryBalanceRead,
		Module:        "inventory",
		TitleFA:       "مشاهده موجودی",
		TitleEN:       "View inventory balances",
		DescriptionFA: "مشاهدهٔ موجودی کالاها",
		DescriptionEN: "Read inventory balances",
		Risk:          identity.RiskLow,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite, identity.ScopeLocation},
	},
	{
		Key:           identity.PermInventoryAdjust,
		Module:        "inventory",
		TitleFA:       "اصلاح موجودی",
		TitleEN:       "Adjust inventory",
		DescriptionFA: "ثبت اصلاح موجودی کالاها",
		DescriptionEN: "Record inventory adjustments",
		Risk:          identity.RiskHigh,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite, identity.ScopeLocation},
	},
	{
		Key:           identity.PermMovementsReadOwn,
		Module:        "inventory",
		TitleFA:       "مشاهده گردش‌های خود",
		TitleEN:       "View own movements",
		DescriptionFA: "مشاهدهٔ گردش‌هایی که خودم ثبت کرده‌ام",
		DescriptionEN: "Read the caller's movements",
		Risk:          identity.RiskLow,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite, identity.ScopeLocation},
	},
	{
		Key:           identity.PermMovementsReadAll,
		Module:        "inventory",
		TitleFA:       "مشاهده همه گردش‌ها",
		TitleEN:       "View all movements",
		DescriptionFA: "مشاهدهٔ همهٔ گردش‌های کالا",
		DescriptionEN: "Read all movements",
		Risk:          identity.RiskLow,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite, identity.ScopeLocation},
		Implies:       []authorization.Permission{identity.PermMovementsReadOwn},
	},
}

func init() {
	identity.RegisterPermissions(permissionSpecs...)
}

// Permissions returns the inventory module's declared permission specs.
func Permissions() []identity.PermissionSpec {
	result := make([]identity.PermissionSpec, len(permissionSpecs))
	copy(result, permissionSpecs)
	return result
}
