package people

import (
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
)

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
	{
		Key:           identity.PermPeoplePayrollRead,
		Module:        "people",
		TitleFA:       "مشاهده حقوق و دستمزد",
		TitleEN:       "View payroll amounts and persons",
		DescriptionFA: "مشاهدهٔ مبالغ حقوق، فیش و اسناد حقوق و دستمزد",
		DescriptionEN: "Read salaries, payslips, and payroll-sourced amounts and persons",
		Risk:          identity.RiskHigh,
		Scopes:        []identity.ScopeType{identity.ScopeOrg},
	},
	{
		Key:           identity.PermPeopleWorkLogsRecord,
		Module:        "people",
		TitleFA:       "ثبت ساعت و شیفت کارکنان",
		TitleEN:       "Record work logs",
		DescriptionFA: "ثبت و مشاهدهٔ ساعت کار و شیفت کارکنان ساعتی و روزمزد در مرکزهای مجاز",
		DescriptionEN: "Record and read hours and shifts of hourly and daily staff at the sites granted",
		Risk:          identity.RiskMedium,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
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
