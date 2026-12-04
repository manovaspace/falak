package assets

import (
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

var permissionSpecs = []identity.PermissionSpec{
	{
		Key:           identity.PermAssetsRead,
		Module:        "assets",
		TitleFA:       "مشاهده اموال",
		TitleEN:       "View assets",
		DescriptionFA: "مشاهدهٔ گروه‌ها و اموال مرکزهای در دسترس",
		DescriptionEN: "Read asset classes and assets in the scoped sites",
		Risk:          identity.RiskLow,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
	},
	{
		Key:           identity.PermAssetsWrite,
		Module:        "assets",
		TitleFA:       "ثبت و ویرایش اموال",
		TitleEN:       "Create and edit assets",
		DescriptionFA: "ثبت اموال و ویرایش مشخصات آن‌ها",
		DescriptionEN: "Create assets and edit their details and status",
		Risk:          identity.RiskMedium,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
		Implies:       []authorization.Permission{identity.PermAssetsRead},
	},
	{
		Key:           identity.PermAssetsMove,
		Module:        "assets",
		TitleFA:       "جابه‌جایی اموال",
		TitleEN:       "Move assets",
		DescriptionFA: "جابه‌جایی اموال میان مکان‌ها و تعیین تحویل‌گیرنده",
		DescriptionEN: "Move assets between locations and assign custodians (needs both sites for a site move)",
		Risk:          identity.RiskLow,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
		Implies:       []authorization.Permission{identity.PermAssetsRead},
	},
	{
		Key:           identity.PermAssetsDispose,
		Module:        "assets",
		TitleFA:       "واگذاری اموال",
		TitleEN:       "Dispose of assets",
		DescriptionFA: "فروش، اسقاط، اهدا یا لغو اموال",
		DescriptionEN: "Mark assets as disposed or written off",
		Risk:          identity.RiskHigh,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
		Implies:       []authorization.Permission{identity.PermAssetsRead},
	},
	{
		Key:           identity.PermAssetsCountsManage,
		Module:        "assets",
		TitleFA:       "اموال‌گردانی",
		TitleEN:       "Manage asset counts",
		DescriptionFA: "باز و بسته کردن اموال‌گردانی و تأیید مغایرت‌ها",
		DescriptionEN: "Open and close asset counts and resolve discrepancies",
		Risk:          identity.RiskMedium,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
		Implies:       []authorization.Permission{identity.PermAssetsRead},
	},
	{
		Key:           identity.PermAssetsCostRead,
		Module:        "assets",
		TitleFA:       "مشاهده بهای اموال",
		TitleEN:       "View asset cost",
		DescriptionFA: "مشاهدهٔ بها و ارزش‌گذاری اموال؛ بدون آن بها پنهان است",
		DescriptionEN: "See cost and valuation of assets; cost is hidden without it",
		Risk:          identity.RiskMedium,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
		Implies:       []authorization.Permission{identity.PermAssetsRead},
	},
	{
		Key:           identity.PermAssetsClassesManage,
		Module:        "assets",
		TitleFA:       "مدیریت گروه‌های اموال",
		TitleEN:       "Manage asset classes",
		DescriptionFA: "ساخت و ویرایش گروه‌های اموال، عمر مفید و فاصلهٔ سرویس",
		DescriptionEN: "Create and edit asset classes, useful life and service intervals",
		Risk:          identity.RiskMedium,
		Scopes:        []identity.ScopeType{identity.ScopeOrg},
		Implies:       []authorization.Permission{identity.PermAssetsRead},
	},
	{
		Key:           identity.PermAssetsHistoryRead,
		Module:        "assets",
		TitleFA:       "مشاهده تاریخچه اموال",
		TitleEN:       "View asset history",
		DescriptionFA: "مشاهدهٔ رویدادها و بازبینی‌های اموال",
		DescriptionEN: "Read asset events and revisions",
		Risk:          identity.RiskLow,
		Scopes:        []identity.ScopeType{identity.ScopeOrg, identity.ScopeSite},
		Implies:       []authorization.Permission{identity.PermAssetsRead},
	},
}

func init() {
	identity.RegisterPermissions(permissionSpecs...)
}

// Permissions returns the assets module's declared permission specs.
func Permissions() []identity.PermissionSpec {
	result := make([]identity.PermissionSpec, len(permissionSpecs))
	copy(result, permissionSpecs)
	return result
}
