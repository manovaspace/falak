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
	{
		Key:           identity.PermSalesDayCloseRead,
		Module:        "sales",
		TitleFA:       "مشاهده بستن روز",
		TitleEN:       "View day closes",
		DescriptionFA: "مشاهدهٔ فهرست، جزئیات و تاریخچهٔ بستن روز در محدودهٔ دسترسی",
		DescriptionEN: "Read day closes and revision history",
		Risk:          identity.RiskLow,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
	},
	{
		Key:           identity.PermSalesDayCloseWrite,
		Module:        "sales",
		TitleFA:       "ثبت و ویرایش بستن روز",
		TitleEN:       "Create and edit day closes",
		DescriptionFA: "ثبت و ویرایش گزارش فروش روزانه قبل از بستن روز",
		DescriptionEN: "Create and edit open day closes",
		Risk:          identity.RiskMedium,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
		Implies:       []authorization.Permission{identity.PermSalesDayCloseRead},
	},
	{
		Key:           identity.PermSalesDayCloseFinalize,
		Module:        "sales",
		TitleFA:       "بستن روز",
		TitleEN:       "Finalize business day",
		DescriptionFA: "تأیید نهایی و ثبت سند مالی بستن روز",
		DescriptionEN: "Finalize a day close and post finance entries",
		Risk:          identity.RiskHigh,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
		Implies:       []authorization.Permission{identity.PermSalesDayCloseRead},
	},
	{
		Key:           identity.PermSalesTipsPayout,
		Module:        "sales",
		TitleFA:       "پرداخت انعام",
		TitleEN:       "Pay out tips",
		DescriptionFA: "پرداخت انعام‌های نگه‌داشته‌شده از صندوق انعام به کارکنان یا پرداخت آن به صورت غذا",
		DescriptionEN: "Pay held tips from the tip box to staff, shared or per person, including tips paid as food",
		Risk:          identity.RiskHigh,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
		Implies:       []authorization.Permission{identity.PermSalesDayCloseRead},
	},
	{
		Key:           identity.PermSalesDayCloseReopen,
		Module:        "sales",
		TitleFA:       "بازگشایی روز بسته‌شده",
		TitleEN:       "Reopen closed business day",
		DescriptionFA: "بازگشایی روز بسته‌شده و برگشت اسناد مالی مرتبط",
		DescriptionEN: "Reopen a closed day close and reverse posted finance entries",
		Risk:          identity.RiskHigh,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
		Implies:       []authorization.Permission{identity.PermSalesDayCloseRead},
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
