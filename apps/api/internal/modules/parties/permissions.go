package parties

import (
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

var permissionSpecs = []identity.PermissionSpec{
	{
		Key:           identity.PermPartiesRead,
		Module:        "parties",
		TitleFA:       "مشاهده طرف‌حساب‌ها",
		TitleEN:       "View parties",
		DescriptionFA: "مشاهدهٔ فهرست و جزئیات طرف‌حساب‌ها، کارکنان و تأمین‌کنندگان",
		DescriptionEN: "Read the organization's party directory",
		Risk:          identity.RiskLow,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
		// Reading the directory includes the names-only view, so a holder can grant roles that carry it.
		Implies: []authorization.Permission{identity.PermPartiesNamesRead},
	},
	{
		Key:           identity.PermPartiesNamesRead,
		Module:        "parties",
		TitleFA:       "مشاهده نام طرف‌حساب‌ها",
		TitleEN:       "See party names",
		DescriptionFA: "جست‌وجوی طرف‌حساب‌ها بر اساس نام، نوع و نقش، بدون اطلاعات تماس و پرداخت",
		DescriptionEN: "Find parties by name, type and role, without contact or payment details",
		Risk:          identity.RiskLow,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
	},
	{
		Key:           identity.PermPartiesWrite,
		Module:        "parties",
		TitleFA:       "ویرایش طرف‌حساب‌ها",
		TitleEN:       "Manage parties",
		DescriptionFA: "ساخت، ویرایش، غیرفعال‌سازی و اتصال طرف‌حساب‌ها، نقش‌ها و همکاری‌ها",
		DescriptionEN: "Create, update, deactivate and link parties, roles and engagements",
		Risk:          identity.RiskMedium,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
		Implies:       []authorization.Permission{identity.PermPartiesRead},
	},
	{
		Key:           identity.PermPartiesMerge,
		Module:        "parties",
		TitleFA:       "ادغام طرف‌حساب‌ها",
		TitleEN:       "Merge parties",
		DescriptionFA: "ادغام دو رکورد تکراری طرف‌حساب در یک رکورد",
		DescriptionEN: "Merge duplicate party records",
		Risk:          identity.RiskHigh,
		Scopes:        []identity.ScopeType{identity.ScopeOrg},
		Implies:       []authorization.Permission{identity.PermPartiesRead, identity.PermPartiesWrite},
	},
	{
		Key:             identity.PermPartiesSensitiveRead,
		Module:          "parties",
		TitleFA:         "مشاهده اطلاعات حساس طرف‌حساب‌ها",
		TitleEN:         "View sensitive party identifiers",
		DescriptionFA:   "مشاهدهٔ کامل کد ملی، شماره کارت و شماره شبا",
		DescriptionEN:   "Unmask national codes, card numbers and IBANs",
		Risk:            identity.RiskHigh,
		Scopes:          []identity.ScopeType{identity.ScopeOrg},
		SensitiveFields: []string{"national_code", "card", "iban"},
	},
	{
		Key:           identity.PermPartiesPaymentDetailsManage,
		Module:        "parties",
		TitleFA:       "مدیریت اطلاعات پرداخت طرف‌حساب‌ها",
		TitleEN:       "Manage party payment details",
		DescriptionFA: "ثبت، جایگزینی و غیرفعال‌سازی کارت، شبا و شماره حساب طرف‌حساب‌ها",
		DescriptionEN: "Add, replace and deactivate party payment details",
		Risk:          identity.RiskHigh,
		Scopes:        []identity.ScopeType{identity.ScopeOrg},
		Implies:       []authorization.Permission{identity.PermPartiesRead},
	},
}

func init() {
	identity.RegisterPermissions(permissionSpecs...)
}

// Permissions returns the parties module's declared permission specs.
func Permissions() []identity.PermissionSpec {
	result := make([]identity.PermissionSpec, len(permissionSpecs))
	copy(result, permissionSpecs)
	return result
}
