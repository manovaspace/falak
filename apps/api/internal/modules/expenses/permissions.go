package expenses

import (
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

var permissionSpecs = []identity.PermissionSpec{
	{
		Key:           identity.PermFinanceEntriesRead,
		Module:        "finance",
		TitleFA:       "مشاهده خریدها",
		TitleEN:       "View entries",
		DescriptionFA: "مشاهدهٔ خریدها",
		DescriptionEN: "Read finance entries",
		Risk:          identity.RiskLow,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
		Implies:       []authorization.Permission{identity.PermFinanceEntriesReadOwn},
	},
	{
		Key:           identity.PermFinanceEntriesReadOwn,
		Module:        "finance",
		TitleFA:       "مشاهده ثبت‌های مالی خود",
		TitleEN:       "View own entries",
		DescriptionFA: "مشاهدهٔ ثبت‌های مالی ایجادشده توسط کاربر",
		DescriptionEN: "Read finance entries recorded by the current user",
		Risk:          identity.RiskLow,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
	},
	{
		Key:           identity.PermFinanceEntriesWrite,
		Module:        "finance",
		TitleFA:       "ثبت و ویرایش خرید",
		TitleEN:       "Create and edit entries",
		DescriptionFA: "ساخت و ویرایش خریدها",
		DescriptionEN: "Create and edit finance entries",
		Risk:          identity.RiskMedium,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
		Implies: []authorization.Permission{
			identity.PermFinanceEntriesRead,
			identity.PermFinanceEntriesWriteOwn,
		},
	},
	{
		Key:           identity.PermFinanceEntriesWriteOwn,
		Module:        "finance",
		TitleFA:       "ثبت و ویرایش ثبت‌های مالی خود",
		TitleEN:       "Create and edit own entries",
		DescriptionFA: "ساخت و ویرایش ثبت‌های مالی ایجادشده توسط کاربر",
		DescriptionEN: "Create and edit finance entries recorded by the current user",
		Risk:          identity.RiskMedium,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
		Implies:       []authorization.Permission{identity.PermFinanceEntriesReadOwn},
	},
	{
		Key:           identity.PermFinanceEntriesVoid,
		Module:        "finance",
		TitleFA:       "ابطال ثبت‌های مالی",
		TitleEN:       "Void entries",
		DescriptionFA: "ابطال ثبت‌های مالی و هزینه‌ها",
		DescriptionEN: "Void finance entries and expenses",
		Risk:          identity.RiskHigh,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
	},
	{
		Key:           identity.PermFinanceTransfersRecord,
		Module:        "finance",
		TitleFA:       "ثبت انتقال بین حساب‌ها",
		TitleEN:       "Record transfers",
		DescriptionFA: "ثبت، ویرایش و ابطال انتقال بین حساب‌های مالی",
		DescriptionEN: "Record, edit, and void transfers between money accounts",
		Risk:          identity.RiskHigh,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
	},
	{
		Key:           identity.PermFinanceEntriesExport,
		Module:        "finance",
		TitleFA:       "خروجی خریدها",
		TitleEN:       "Export entries",
		DescriptionFA: "خروجی گرفتن از خریدها",
		DescriptionEN: "Export finance entries",
		Risk:          identity.RiskMedium,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
	},
	{
		Key:           identity.PermFinancePaymentsRecord,
		Module:        "finance",
		TitleFA:       "ثبت پرداخت",
		TitleEN:       "Record payments",
		DescriptionFA: "ثبت و تخصیص پرداخت‌های مالی",
		DescriptionEN: "Record and allocate payments",
		Risk:          identity.RiskHigh,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
	},
	{
		Key:           identity.PermFinancePaymentsVoid,
		Module:        "finance",
		TitleFA:       "ابطال پرداخت",
		TitleEN:       "Void payments",
		DescriptionFA: "ابطال پرداخت‌های ثبت‌شده",
		DescriptionEN: "Void recorded payments",
		Risk:          identity.RiskHigh,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
	},
	{
		Key:           identity.PermFinanceRatesOverride,
		Module:        "finance",
		TitleFA:       "تغییر دستی نرخ ارزیابی",
		TitleEN:       "Override valuation rate",
		DescriptionFA: "ثبت دستی نرخ ارز و طلا برای ارزیابی ثبت‌های مالی",
		DescriptionEN: "Override reference-unit valuation rate on finance entries",
		Risk:          identity.RiskHigh,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
	},
	{
		Key:           identity.PermFinanceCategoriesManage,
		Module:        "finance",
		TitleFA:       "مدیریت دسته‌بندی خرید",
		TitleEN:       "Manage finance categories",
		DescriptionFA: "ساخت و مدیریت دسته‌بندی‌های خرید",
		DescriptionEN: "Create and manage finance categories",
		Risk:          identity.RiskMedium,
		Scopes:        []identity.ScopeType{identity.ScopeOrg},
	},
	{
		Key:           identity.PermFinanceHistoryRead,
		Module:        "finance",
		TitleFA:       "مشاهده تاریخچه خرید",
		TitleEN:       "View entry history",
		DescriptionFA: "مشاهدهٔ تاریخچهٔ نسخه‌های خرید",
		DescriptionEN: "Read entry version history",
		Risk:          identity.RiskLow,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
	},
	{
		Key:           identity.PermFinanceHistoryRestore,
		Module:        "finance",
		TitleFA:       "بازگردانی نسخه خرید",
		TitleEN:       "Restore entry version",
		DescriptionFA: "بازگرداندن یک نسخهٔ قبلی خرید",
		DescriptionEN: "Restore an earlier entry version",
		Risk:          identity.RiskHigh,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
		Implies:       []authorization.Permission{identity.PermFinanceHistoryRead},
	},
	{
		Key:           identity.PermFinanceAccountsRead,
		Module:        "finance",
		TitleFA:       "مشاهده حساب‌های مالی",
		TitleEN:       "View money accounts",
		DescriptionFA: "مشاهدهٔ فهرست و جزئیات حساب‌های مالی",
		DescriptionEN: "Read money accounts",
		Risk:          identity.RiskLow,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
	},
	{
		Key:           identity.PermFinanceAccountsManage,
		Module:        "finance",
		TitleFA:       "مدیریت حساب‌های مالی",
		TitleEN:       "Manage money accounts",
		DescriptionFA: "ساخت و ویرایش حساب‌های مالی",
		DescriptionEN: "Create and edit money accounts",
		Risk:          identity.RiskMedium,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
		Implies:       []authorization.Permission{identity.PermFinanceAccountsRead},
	},
	{
		Key:           identity.PermFinanceAccountsReconcile,
		Module:        "finance",
		TitleFA:       "مغایرت‌گیری حساب مالی",
		TitleEN:       "Reconcile money accounts",
		DescriptionFA: "تطبیق و مغایرت‌گیری موجودی حساب‌های مالی",
		DescriptionEN: "Reconcile money account balances",
		Risk:          identity.RiskHigh,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
		Implies:       []authorization.Permission{identity.PermFinanceAccountsRead},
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
