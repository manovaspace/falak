package expenses

import (
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

var permissionSpecs = []identity.PermissionSpec{
	{
		Key:           identity.PermExpensesRead,
		Module:        "finance",
		TitleFA:       "مشاهده خریدها",
		TitleEN:       "View expenses",
		DescriptionFA: "مشاهدهٔ خریدها",
		DescriptionEN: "Read expenses",
		Risk:          identity.RiskLow,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
	},
	{
		Key:           identity.PermExpensesWrite,
		Module:        "finance",
		TitleFA:       "ثبت و ویرایش خرید",
		TitleEN:       "Create and edit expenses",
		DescriptionFA: "ساخت و ویرایش خریدها",
		DescriptionEN: "Create and edit expenses",
		Risk:          identity.RiskMedium,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
		Implies:       []authorization.Permission{identity.PermExpensesRead},
	},
	{
		Key:           identity.PermExpensesExport,
		Module:        "finance",
		TitleFA:       "خروجی خریدها",
		TitleEN:       "Export expenses",
		DescriptionFA: "خروجی گرفتن از خریدها",
		DescriptionEN: "Export expenses",
		Risk:          identity.RiskMedium,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
	},
	{
		Key:           identity.PermExpensesPaymentsRecord,
		Module:        "finance",
		TitleFA:       "ثبت و ابطال پرداخت",
		TitleEN:       "Record and void payments",
		DescriptionFA: "ثبت و ابطال پرداخت‌های خرید",
		DescriptionEN: "Record and void expense payments",
		Risk:          identity.RiskHigh,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
	},
	{
		Key:           identity.PermExpensesCategoriesManage,
		Module:        "finance",
		TitleFA:       "مدیریت دسته‌بندی خرید",
		TitleEN:       "Manage expense categories",
		DescriptionFA: "ساخت و مدیریت دسته‌بندی‌های خرید",
		DescriptionEN: "Create and manage expense categories",
		Risk:          identity.RiskMedium,
		Scopes:        []identity.ScopeType{identity.ScopeOrg},
	},
	{
		Key:           identity.PermExpensesHistoryRead,
		Module:        "finance",
		TitleFA:       "مشاهده تاریخچه خرید",
		TitleEN:       "View expense history",
		DescriptionFA: "مشاهدهٔ تاریخچهٔ نسخه‌های خرید",
		DescriptionEN: "Read expense version history",
		Risk:          identity.RiskLow,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
	},
	{
		Key:           identity.PermExpensesHistoryRestore,
		Module:        "finance",
		TitleFA:       "بازگردانی نسخه خرید",
		TitleEN:       "Restore expense version",
		DescriptionFA: "بازگرداندن یک نسخهٔ قبلی خرید",
		DescriptionEN: "Restore an earlier expense version",
		Risk:          identity.RiskHigh,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
		Implies:       []authorization.Permission{identity.PermExpensesHistoryRead},
	},
}

func init() {
	identity.RegisterPermissions(permissionSpecs...)
}

// Permissions returns the finance/expenses module's declared permission specs.
func Permissions() []identity.PermissionSpec {
	result := make([]identity.PermissionSpec, len(permissionSpecs))
	copy(result, permissionSpecs)
	return result
}
