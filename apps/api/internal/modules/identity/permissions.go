package identity

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// PermissionRisk classifies the impact of granting a permission. High and
// critical permissions are flagged in the role editor and audit log.
type PermissionRisk string

const (
	RiskLow      PermissionRisk = "low"
	RiskMedium   PermissionRisk = "medium"
	RiskHigh     PermissionRisk = "high"
	RiskCritical PermissionRisk = "critical"
)

// ScopeType identifies where a permission grant can apply.
type ScopeType string

const (
	ScopeOrg      ScopeType = "org"
	ScopeSite     ScopeType = "site"
	ScopeLocation ScopeType = "location"
)

// PermissionSpec declares one permission with its catalog metadata (IAM design
// §3.1). Each module defines its specs in its own permissions.go and registers
// them at startup.
type PermissionSpec struct {
	Key                 authorization.Permission
	Module              string
	TitleFA             string
	TitleEN             string
	DescriptionFA       string
	DescriptionEN       string
	Risk                PermissionRisk
	Scopes              []ScopeType
	Implies             []authorization.Permission
	RequiresModule      string
	SensitiveFields     []string
	Privileged          bool
	SupportsAmountLimit bool
}

// Validate verifies that a permission spec carries required catalog metadata.
func (s PermissionSpec) Validate() error {
	if s.Key == "" {
		return fmt.Errorf("permission key is required")
	}
	if s.Module == "" {
		return fmt.Errorf("permission %q module is required", s.Key)
	}
	if s.TitleFA == "" || s.TitleEN == "" {
		return fmt.Errorf("permission %q requires both fa and en titles", s.Key)
	}
	if s.DescriptionFA == "" || s.DescriptionEN == "" {
		return fmt.Errorf("permission %q requires both fa and en descriptions", s.Key)
	}
	switch s.Risk {
	case RiskLow, RiskMedium, RiskHigh, RiskCritical:
	default:
		return fmt.Errorf("permission %q has invalid risk %q", s.Key, s.Risk)
	}
	if len(s.Scopes) == 0 {
		return fmt.Errorf("permission %q requires at least one scope", s.Key)
	}
	for _, scope := range s.Scopes {
		switch scope {
		case ScopeOrg, ScopeSite, ScopeLocation:
		default:
			return fmt.Errorf("permission %q has invalid scope %q", s.Key, scope)
		}
	}
	return nil
}

// SupportsScope reports whether the permission may be granted at scopeType.
// Organization-wide grants ("") are always allowed when ScopeOrg is supported.
func (s PermissionSpec) SupportsScope(scopeType ScopeType) bool {
	if scopeType == "" {
		scopeType = ScopeOrg
	}
	for _, supported := range s.Scopes {
		if supported == scopeType {
			return true
		}
	}
	return false
}

func clonePermissionSpec(s PermissionSpec) PermissionSpec {
	if len(s.Scopes) > 0 {
		s.Scopes = append([]ScopeType(nil), s.Scopes...)
	}
	if len(s.Implies) > 0 {
		s.Implies = append([]authorization.Permission(nil), s.Implies...)
	}
	if len(s.SensitiveFields) > 0 {
		s.SensitiveFields = append([]string(nil), s.SensitiveFields...)
	}
	return s
}

var (
	registryMu    sync.RWMutex
	registrySpecs []PermissionSpec
)

// RegisterPermissions adds module permission specs to the process-wide
// catalog registry. Duplicate keys are caught when building the catalog.
func RegisterPermissions(specs ...PermissionSpec) {
	registryMu.Lock()
	defer registryMu.Unlock()
	for _, spec := range specs {
		registrySpecs = append(registrySpecs, clonePermissionSpec(spec))
	}
}

// RegisteredPermissions returns a deterministic, key-sorted copy of all
// registered permission specs.
func RegisteredPermissions() []PermissionSpec {
	registryMu.RLock()
	defer registryMu.RUnlock()
	result := make([]PermissionSpec, 0, len(registrySpecs))
	for _, spec := range registrySpecs {
		result = append(result, clonePermissionSpec(spec))
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Key < result[j].Key })
	return result
}

func init() {
	RegisterPermissions(identityPermissionSpecs...)
}

const (
	RoleDeveloper   = authorization.Role("developer")
	RoleSystemAdmin = RoleDeveloper
	// RoleOwner is Admin plus the ability to grant or revoke the Admin role.
	// It has no other privilege difference from Admin.
	RoleOwner       = authorization.Role("owner")
	RoleAdmin       = authorization.Role("admin")
	RoleSiteManager = authorization.Role("site_manager")
	RoleAccountant  = authorization.Role("accountant")
	RoleCashier     = authorization.Role("cashier")
	RoleSupervisor  = authorization.Role("supervisor")
	RoleStaff       = authorization.Role("staff")

	// Granular permissions
	PermInventoryCatalogManage = authorization.Permission("inventory.catalog.manage")
	PermInventoryCatalogRead   = authorization.Permission("inventory.catalog.read")
	PermInventoryCostRead      = authorization.Permission("inventory.cost.read")
	PermInventoryWrite         = authorization.Permission("inventory.write")
	// Receive is its own permission: a receive names a supplier, so the supplier
	// picker and the receive batch require it, and inventory.write does not imply it.
	PermInventoryReceive       = authorization.Permission("inventory.receive")
	PermInventoryBalanceRead   = authorization.Permission("inventory.balance.read")
	PermInventoryAdjust        = authorization.Permission("inventory.adjust")
	PermMovementsReadOwn       = authorization.Permission("movements.read.own")
	PermMovementsReadAll       = authorization.Permission("movements.read.all")
	PermFinanceEntriesRead     = authorization.Permission("finance.entries.read")
	PermFinanceEntriesReadOwn  = authorization.Permission("finance.entries.read.own")
	PermFinanceEntriesWrite    = authorization.Permission("finance.entries.write")
	PermFinanceEntriesWriteOwn = authorization.Permission("finance.entries.write.own")
	PermFinanceEntriesVoid     = authorization.Permission("finance.entries.void")
	PermFinanceEntriesExport   = authorization.Permission("finance.entries.export")
	PermFinanceTransfersRecord = authorization.Permission("finance.transfers.record")
	// Recording and voiding a payment move money; voiding is separated so roles
	// can grant recording without voiding.
	PermFinancePaymentsRecord   = authorization.Permission("finance.payments.record")
	PermFinancePaymentsVoid     = authorization.Permission("finance.payments.void")
	PermFinanceRatesOverride    = authorization.Permission("finance.rates.override")
	PermFinanceCategoriesRead   = authorization.Permission("finance.categories.read")
	PermFinanceCategoriesManage = authorization.Permission("finance.categories.manage")
	// Version history: reading shows every change to an entry; restoring
	// appends a new revision that copies an older one.
	PermFinanceHistoryRead    = authorization.Permission("finance.history.read")
	PermFinanceHistoryRestore = authorization.Permission("finance.history.restore")
	// Money accounts: cash boxes, tip boxes, petty cash, bank accounts/cards, POS, marketplace, personal.
	PermFinanceAccountsRead      = authorization.Permission("finance.accounts.read")
	PermFinanceAccountsManage    = authorization.Permission("finance.accounts.manage")
	PermFinanceAccountsReconcile = authorization.Permission("finance.accounts.reconcile")
	PermFinanceChequesRead       = authorization.Permission("finance.cheques.read")
	PermFinanceChequesWrite      = authorization.Permission("finance.cheques.write")
	PermFinanceChequesSettle     = authorization.Permission("finance.cheques.settle")
	PermFinanceChequesCancel     = authorization.Permission("finance.cheques.cancel")
	PermFinanceChequeBooksManage = authorization.Permission("finance.cheque_books.manage")
	PermFinanceGuaranteesManage  = authorization.Permission("finance.guarantees.manage")

	// Fiscal periods (ADR-088): closing a Jalali month refuses postings into it;
	// reopening it is a separate permission.
	PermFinancePeriodsClose  = authorization.Permission("finance.periods.close")
	PermFinancePeriodsReopen = authorization.Permission("finance.periods.reopen")

	PermUsersStaffManage  = authorization.Permission("users.staff.manage")
	PermUsersAdminsManage = authorization.Permission("users.admins.manage")
	PermSystemManage      = authorization.Permission("system.manage")
	PermReportsRead       = authorization.Permission("reports.read")
	// People holds payroll and KPI records, so reading and changing them are
	// separated: people.payroll.read reveals salary/payslip/payroll amounts and
	// persons, while people.manage covers editing only. Neither implies the other;
	// a role that edits payroll must also hold people.payroll.read to see it.
	PermPeopleManage      = authorization.Permission("people.manage")
	PermPeoplePayrollRead = authorization.Permission("people.payroll.read")
	// Work logs record the hours or shifts of hourly and daily staff at a site. The
	// holder records and reads logs only for the sites the grant names. Logs carry no money.
	PermPeopleWorkLogsRecord = authorization.Permission("people.work_logs.record")
	// Branding is tenant configuration: any member reads it, while changing
	// the display name, palette or images is an administrative setting.
	PermSettingsBrandingManage = authorization.Permission("settings.branding.manage")
	// Module switches decide which product areas an organization runs. A holder
	// turns on or off any module its plan allows, and asks for an upgrade for the
	// rest.
	PermSettingsModulesManage = authorization.Permission("settings.modules.manage")
	// Role administration is its own IAM surface: reading the catalog and
	// roles is separate from creating roles and from assigning them.
	PermIAMRolesRead         = authorization.Permission("iam.roles.read")
	PermIAMRolesManage       = authorization.Permission("iam.roles.manage")
	PermIAMAssignmentsManage = authorization.Permission("iam.assignments.manage")
	PermIAMAuditRead         = authorization.Permission("iam.audit.read")
	PermIAMReviewRead        = authorization.Permission("iam.review.read")
	PermIAMMembersInvite     = authorization.Permission("iam.members.invite")
	PermIAMMembersSuspend    = authorization.Permission("iam.members.suspend")
	// Core organization structure: reading and managing sites («مرکز»).
	PermStructureSitesRead   = authorization.Permission("structure.sites.read")
	PermStructureSitesManage = authorization.Permission("structure.sites.manage")
	// Core party directory: business contacts, staff, suppliers, payment details and engagements.
	PermPartiesRead                 = authorization.Permission("parties.read")
	PermPartiesWrite                = authorization.Permission("parties.write")
	PermPartiesMerge                = authorization.Permission("parties.merge")
	PermPartiesSensitiveRead        = authorization.Permission("parties.sensitive.read")
	PermPartiesPaymentDetailsManage = authorization.Permission("parties.payment_details.manage")
	// Sales channels, closed payment methods, and per-site day closes.
	PermSalesChannelsRead     = authorization.Permission("sales.channels.read")
	PermSalesChannelsManage   = authorization.Permission("sales.channels.manage")
	PermSalesDayCloseRead     = authorization.Permission("sales.day_close.read")
	PermSalesDayCloseWrite    = authorization.Permission("sales.day_close.write")
	PermSalesDayCloseFinalize = authorization.Permission("sales.day_close.finalize")
	PermSalesDayCloseReopen   = authorization.Permission("sales.day_close.reopen")
	PermSalesTipsPayout       = authorization.Permission("sales.tips.payout")
	// Assets (اموال و تجهیزات): classes, tagged assets, moves, disposal, counts
	// and cost. Cost is masked without assets.cost.read.
	PermAssetsRead          = authorization.Permission("assets.read")
	PermAssetsWrite         = authorization.Permission("assets.write")
	PermAssetsMove          = authorization.Permission("assets.move")
	PermAssetsDispose       = authorization.Permission("assets.dispose")
	PermAssetsCountsManage  = authorization.Permission("assets.counts.manage")
	PermAssetsCostRead      = authorization.Permission("assets.cost.read")
	PermAssetsClassesManage = authorization.Permission("assets.classes.manage")
	PermAssetsHistoryRead   = authorization.Permission("assets.history.read")
	// Imports (import batches, staged lines and review). Batches stage data; accepting
	// a line as a draft or matching it never posts money.
	PermImportsRead   = authorization.Permission("imports.read")
	PermImportsReview = authorization.Permission("imports.review")
	// Core cross-module discrepancies inbox.
	PermDiscrepanciesRead    = authorization.Permission("discrepancies.read")
	PermDiscrepanciesResolve = authorization.Permission("discrepancies.resolve")

	// Legacy aliases (one-release compatibility)
	PermissionCatalogManage          = PermInventoryCatalogManage
	PermissionInventoryRead          = PermInventoryCatalogRead
	PermissionInventoryWrite         = PermInventoryWrite
	PermExpensesRead                 = PermFinanceEntriesRead
	PermExpensesWrite                = PermFinanceEntriesWrite
	PermExpensesExport               = PermFinanceEntriesExport
	PermExpensesPaymentsRecord       = PermFinancePaymentsRecord
	PermExpensesCategoriesManage     = PermFinanceCategoriesManage
	PermExpensesHistoryRead          = PermFinanceHistoryRead
	PermExpensesHistoryRestore       = PermFinanceHistoryRestore
	PermissionExpensesRead           = PermFinanceEntriesRead
	PermissionExpensesWrite          = PermFinanceEntriesWrite
	PermissionExpensesExport         = PermFinanceEntriesExport
	PermissionRolesManage            = PermUsersStaffManage
	PermissionExpensesPaymentsRecord = PermFinancePaymentsRecord
)

// permissionAliases maps deprecated permission keys to their canonical keys
// for one release (IAM design §3.1 "Renames").
var permissionAliases = map[authorization.Permission]authorization.Permission{
	"expenses.read":              PermFinanceEntriesRead,
	"expenses.write":             PermFinanceEntriesWrite,
	"expenses.export":            PermFinanceEntriesExport,
	"expenses.payments.record":   PermFinancePaymentsRecord,
	"expenses.categories.manage": PermFinanceCategoriesManage,
	"expenses.history.read":      PermFinanceHistoryRead,
	"expenses.history.restore":   PermFinanceHistoryRestore,
	"sales.day_close.close":      PermSalesDayCloseFinalize,
}

// CanonicalPermission resolves a one-release permission alias to its canonical
// key, returning permission unchanged when it has no alias.
func CanonicalPermission(permission authorization.Permission) authorization.Permission {
	if canonical, ok := permissionAliases[permission]; ok {
		return canonical
	}
	return permission
}

// CanonicalPermissions normalizes each permission through CanonicalPermission
// and deduplicates while preserving first-seen order.
func CanonicalPermissions(permissions []authorization.Permission) []authorization.Permission {
	if len(permissions) == 0 {
		return nil
	}
	seen := make(map[authorization.Permission]struct{}, len(permissions))
	result := make([]authorization.Permission, 0, len(permissions))
	for _, permission := range permissions {
		canonical := CanonicalPermission(permission)
		if _, dup := seen[canonical]; dup {
			continue
		}
		seen[canonical] = struct{}{}
		result = append(result, canonical)
	}
	return result
}

// identityPermissionSpecs declares the identity, user-admin, system and
// legacy-reports permissions owned by the core identity module.
var identityPermissionSpecs = []PermissionSpec{
	{
		Key:           PermUsersStaffManage,
		Module:        "users",
		TitleFA:       "تخصیص نقش کارکنان",
		TitleEN:       "Assign staff roles",
		DescriptionFA: "تخصیص نقش‌های کارکنان",
		DescriptionEN: "Assign staff roles",
		Risk:          RiskHigh,
		Scopes:        []ScopeType{ScopeOrg},
		Privileged:    true,
	},
	{
		Key:           PermUsersAdminsManage,
		Module:        "users",
		TitleFA:       "تخصیص نقش مدیر",
		TitleEN:       "Assign admin roles",
		DescriptionFA: "تخصیص نقش‌های مدیر و توسعه‌دهنده",
		DescriptionEN: "Assign admin and developer roles",
		Risk:          RiskCritical,
		Scopes:        []ScopeType{ScopeOrg},
		Privileged:    true,
	},
	{
		Key:           PermSystemManage,
		Module:        "system",
		TitleFA:       "مدیریت تنظیمات سیستم",
		TitleEN:       "Manage system settings",
		DescriptionFA: "مدیریت تنظیمات سیستم",
		DescriptionEN: "Manage system settings",
		Risk:          RiskCritical,
		Scopes:        []ScopeType{ScopeOrg},
		Privileged:    true,
	},
	{
		Key:           PermReportsRead,
		Module:        "reports",
		TitleFA:       "مشاهده گزارش‌ها",
		TitleEN:       "View reports",
		DescriptionFA: "مشاهدهٔ گزارش‌ها",
		DescriptionEN: "Read reports",
		Risk:          RiskLow,
		Scopes:        []ScopeType{ScopeOrg, ScopeSite},
	},
	{
		Key:           PermIAMRolesRead,
		Module:        "iam",
		TitleFA:       "مشاهده نقش‌ها",
		TitleEN:       "View roles and catalog",
		DescriptionFA: "مشاهدهٔ فهرست دسترسی، نقش‌ها و انتساب‌ها",
		DescriptionEN: "Read the permission catalog, roles and assignments",
		Risk:          RiskLow,
		Scopes:        []ScopeType{ScopeOrg, ScopeSite},
	},
	{
		Key:           PermIAMRolesManage,
		Module:        "iam",
		TitleFA:       "مدیریت نقش‌ها",
		TitleEN:       "Manage custom roles",
		DescriptionFA: "ساخت، ویرایش و حذف نقش‌های سفارشی",
		DescriptionEN: "Create, edit and delete custom roles",
		Risk:          RiskCritical,
		Scopes:        []ScopeType{ScopeOrg},
		Implies:       []authorization.Permission{PermIAMRolesRead},
		Privileged:    true,
	},
	{
		Key:           PermIAMAssignmentsManage,
		Module:        "iam",
		TitleFA:       "تخصیص نقش",
		TitleEN:       "Manage role assignments",
		DescriptionFA: "تخصیص و لغو نقش‌ها",
		DescriptionEN: "Assign and revoke roles",
		Risk:          RiskCritical,
		Scopes:        []ScopeType{ScopeOrg, ScopeSite},
		Implies:       []authorization.Permission{PermIAMRolesRead},
		Privileged:    true,
	},
	{
		Key:           PermIAMAuditRead,
		Module:        "iam",
		TitleFA:       "مشاهده رویدادها",
		TitleEN:       "View access audit log",
		DescriptionFA: "مشاهدهٔ گزارش تغییرات دسترسی",
		DescriptionEN: "Read the access-change audit log",
		Risk:          RiskLow,
		Scopes:        []ScopeType{ScopeOrg},
	},
	{
		Key:           PermIAMReviewRead,
		Module:        "iam",
		TitleFA:       "مرور دسترسی‌ها",
		TitleEN:       "Review access",
		DescriptionFA: "بررسی دسترسی اعضا و مجوزها",
		DescriptionEN: "Review who holds a permission and what each member can do",
		Risk:          RiskLow,
		Scopes:        []ScopeType{ScopeOrg, ScopeSite},
	},
	{
		Key:           PermIAMMembersInvite,
		Module:        "iam",
		TitleFA:       "دعوت عضو",
		TitleEN:       "Invite members",
		DescriptionFA: "ارسال دعوت‌نامه برای اعضای جدید",
		DescriptionEN: "Invite new members to the organization or site",
		Risk:          RiskHigh,
		Scopes:        []ScopeType{ScopeOrg, ScopeSite},
		Privileged:    true,
	},
	{
		Key:           PermIAMMembersSuspend,
		Module:        "iam",
		TitleFA:       "تعلیق عضو",
		TitleEN:       "Suspend members",
		DescriptionFA: "تعلیق یا رفع تعلیق دسترسی اعضا",
		DescriptionEN: "Suspend and reactivate organization or site members",
		Risk:          RiskHigh,
		Scopes:        []ScopeType{ScopeOrg, ScopeSite},
		Privileged:    true,
	},
}

// adminRolePermissions is the shared grant set behind both Admin and Owner.
// Owner derives from this list instead of repeating it, so the two roles cannot
// drift apart.
var adminRolePermissions = []authorization.Permission{
	PermInventoryCatalogManage,
	PermInventoryCatalogRead,
	PermInventoryCostRead,
	PermInventoryBalanceRead,
	PermInventoryAdjust,
	PermInventoryWrite,
	PermInventoryReceive,
	PermMovementsReadAll,
	PermFinanceEntriesRead,
	PermFinanceEntriesWrite,
	PermFinanceEntriesVoid,
	PermFinanceEntriesExport,
	PermFinanceTransfersRecord,
	PermFinancePaymentsRecord,
	PermFinancePaymentsVoid,
	PermFinanceRatesOverride,
	PermFinanceCategoriesRead,
	PermFinanceCategoriesManage,
	PermFinanceHistoryRead,
	PermFinanceHistoryRestore,
	PermFinanceAccountsRead,
	PermFinanceAccountsManage,
	PermFinanceAccountsReconcile,
	PermFinanceChequesRead,
	PermFinanceChequesWrite,
	PermFinanceChequesSettle,
	PermFinanceChequesCancel,
	PermFinanceChequeBooksManage,
	PermFinanceGuaranteesManage,
	PermFinancePeriodsClose,
	PermFinancePeriodsReopen,
	PermUsersStaffManage,
	PermReportsRead,
	PermPeopleManage,
	PermPeoplePayrollRead,
	PermPeopleWorkLogsRecord,
	PermSettingsBrandingManage,
	PermIAMRolesRead,
	PermIAMRolesManage,
	PermIAMAssignmentsManage,
	PermIAMAuditRead,
	PermIAMReviewRead,
	PermIAMMembersInvite,
	PermIAMMembersSuspend,
	PermStructureSitesRead,
	PermStructureSitesManage,
	PermPartiesRead,
	PermPartiesWrite,
	PermPartiesMerge,
	PermPartiesSensitiveRead,
	PermPartiesPaymentDetailsManage,
	PermSalesChannelsRead,
	PermSalesChannelsManage,
	PermSalesDayCloseRead,
	PermSalesDayCloseWrite,
	PermSalesDayCloseFinalize,
	PermSalesDayCloseReopen,
	PermSalesTipsPayout,
	PermDiscrepanciesRead,
	PermDiscrepanciesResolve,
	PermAssetsRead,
	PermAssetsWrite,
	PermAssetsMove,
	PermAssetsDispose,
	PermAssetsCountsManage,
	PermAssetsCostRead,
	PermAssetsClassesManage,
	PermAssetsHistoryRead,
	PermImportsRead,
	PermImportsReview,
}

// systemRoleDefs are the eight system roles seeded from code (developer is
// Manova-only; the remaining seven are tenant restaurant templates). Changing
// one here changes what every organization receives at the next sync.
var systemRoleDefs = []authorization.RoleDef{
	{
		Key:    string(RoleDeveloper),
		System: true,
		Permissions: []authorization.Permission{
			PermInventoryCatalogManage,
			PermInventoryCatalogRead,
			PermInventoryCostRead,
			PermInventoryBalanceRead,
			PermInventoryAdjust,
			PermInventoryWrite,
			PermInventoryReceive,
			PermMovementsReadAll,
			PermMovementsReadOwn,
			PermFinanceEntriesRead,
			PermFinanceEntriesWrite,
			PermFinanceEntriesVoid,
			PermFinanceEntriesExport,
			PermFinanceTransfersRecord,
			PermFinancePaymentsRecord,
			PermFinancePaymentsVoid,
			PermFinanceRatesOverride,
			PermFinanceCategoriesRead,
			PermFinanceCategoriesManage,
			PermFinanceHistoryRead,
			PermFinanceHistoryRestore,
			PermFinanceAccountsRead,
			PermFinanceAccountsManage,
			PermFinanceAccountsReconcile,
			PermFinanceChequesRead,
			PermFinanceChequesWrite,
			PermFinanceChequesSettle,
			PermFinanceChequesCancel,
			PermFinanceChequeBooksManage,
			PermFinanceGuaranteesManage,
			PermFinancePeriodsClose,
			PermFinancePeriodsReopen,
			PermUsersStaffManage,
			PermUsersAdminsManage,
			PermSystemManage,
			PermReportsRead,
			PermPeopleManage,
			PermPeoplePayrollRead,
			PermSettingsBrandingManage,
			PermSettingsModulesManage,
			PermIAMRolesRead,
			PermIAMRolesManage,
			PermIAMAssignmentsManage,
			PermIAMAuditRead,
			PermIAMReviewRead,
			PermIAMMembersInvite,
			PermIAMMembersSuspend,
			PermStructureSitesRead,
			PermStructureSitesManage,
			PermPartiesRead,
			PermPartiesWrite,
			PermPartiesMerge,
			PermPartiesSensitiveRead,
			PermPartiesPaymentDetailsManage,
			PermSalesChannelsRead,
			PermSalesChannelsManage,
			PermSalesDayCloseRead,
			PermSalesDayCloseWrite,
			PermSalesDayCloseFinalize,
			PermSalesDayCloseReopen,
			PermDiscrepanciesRead,
			PermDiscrepanciesResolve,
			PermAssetsRead,
			PermAssetsWrite,
			PermAssetsMove,
			PermAssetsDispose,
			PermAssetsCountsManage,
			PermAssetsCostRead,
			PermAssetsClassesManage,
			PermAssetsHistoryRead,
			PermImportsRead,
			PermImportsReview,
			PermPeopleWorkLogsRecord,
			PermSalesTipsPayout,
		},
	},
	{
		Key:    string(RoleOwner),
		System: true,
		// Owner is Admin plus users.admins.manage, which grants and revokes the
		// Admin role, and settings.modules.manage, which changes the modules the
		// organization runs and pays for (ADR-061).
		Permissions: withPermission(withPermission(adminRolePermissions, PermUsersAdminsManage), PermSettingsModulesManage),
	},
	{
		Key:         string(RoleAdmin),
		System:      true,
		Permissions: adminRolePermissions,
	},
	{
		Key:    string(RoleSiteManager),
		System: true,
		Permissions: []authorization.Permission{
			PermFinanceEntriesRead,
			PermFinanceEntriesWrite,
			PermFinanceEntriesVoid,
			PermFinanceTransfersRecord,
			PermFinancePaymentsRecord,
			PermFinancePaymentsVoid,
			PermFinanceRatesOverride,
			PermFinanceCategoriesRead,
			PermFinanceHistoryRead,
			PermFinanceAccountsRead,
			PermFinanceAccountsReconcile,
			PermFinanceChequesRead,
			PermFinanceChequesWrite,
			PermFinanceChequesSettle,
			PermFinanceChequesCancel,
			PermFinanceChequeBooksManage,
			PermFinanceGuaranteesManage,
			PermInventoryCatalogRead,
			PermInventoryCostRead,
			PermInventoryBalanceRead,
			PermInventoryAdjust,
			PermInventoryWrite,
			PermInventoryReceive,
			PermMovementsReadAll,
			PermIAMAssignmentsManage,
			PermIAMRolesRead,
			PermIAMReviewRead,
			PermIAMMembersInvite,
			PermIAMMembersSuspend,
			PermStructureSitesRead,
			PermPartiesRead,
			PermPartiesWrite,
			PermSalesDayCloseRead,
			PermSalesDayCloseWrite,
			PermSalesDayCloseFinalize,
			PermSalesDayCloseReopen,
			PermDiscrepanciesRead,
			PermDiscrepanciesResolve,
			PermAssetsRead,
			PermAssetsWrite,
			PermAssetsMove,
			PermAssetsDispose,
			PermAssetsCountsManage,
			PermAssetsCostRead,
			PermAssetsHistoryRead,
			PermPeopleWorkLogsRecord,
		},
	},
	{
		Key:    string(RoleAccountant),
		System: true,
		Permissions: []authorization.Permission{
			PermFinanceEntriesRead,
			PermFinanceEntriesWrite,
			PermFinanceEntriesVoid,
			PermFinanceEntriesExport,
			PermFinanceTransfersRecord,
			PermFinancePaymentsRecord,
			PermFinancePaymentsVoid,
			PermFinanceRatesOverride,
			PermFinanceCategoriesRead,
			PermFinanceCategoriesManage,
			PermFinanceHistoryRead,
			PermFinanceHistoryRestore,
			PermFinanceAccountsRead,
			PermFinanceAccountsReconcile,
			PermFinanceChequesRead,
			PermFinanceChequesWrite,
			PermFinanceChequesSettle,
			PermFinanceChequesCancel,
			PermFinanceChequeBooksManage,
			PermFinanceGuaranteesManage,
			PermReportsRead,
			PermStructureSitesRead,
			PermSalesDayCloseRead,
			PermDiscrepanciesRead,
			PermAssetsRead,
			PermAssetsCostRead,
			PermAssetsHistoryRead,
		},
	},
	{
		Key:    string(RoleCashier),
		System: true,
		Permissions: []authorization.Permission{
			PermFinanceEntriesReadOwn,
			PermFinanceEntriesWriteOwn,
			PermStructureSitesRead,
			PermSalesDayCloseRead,
			PermSalesDayCloseWrite,
			PermSalesDayCloseFinalize,
		},
	},
	{
		Key:    string(RoleSupervisor),
		System: true,
		Permissions: []authorization.Permission{
			PermInventoryCatalogRead,
			PermInventoryBalanceRead,
			PermInventoryAdjust,
			PermInventoryWrite,
			PermInventoryReceive,
			PermMovementsReadAll,
			PermDiscrepanciesRead,
			PermAssetsRead,
			PermAssetsMove,
			PermAssetsHistoryRead,
		},
	},
	{
		Key:    string(RoleStaff),
		System: true,
		Permissions: []authorization.Permission{
			PermInventoryCatalogRead,
			PermInventoryWrite,
			PermInventoryReceive,
			PermMovementsReadOwn,
		},
	},
}

// withPermission returns a copy of permissions with extra appended once.
func withPermission(permissions []authorization.Permission, extra authorization.Permission) []authorization.Permission {
	result := append([]authorization.Permission(nil), permissions...)
	for _, permission := range result {
		if permission == extra {
			return result
		}
	}
	return append(result, extra)
}

// NewCatalog builds the immutable permission catalog from all registered
// module specs. It is the single source of truth for permissions a role may
// reference.
func NewCatalog() (*authorization.Catalog, error) {
	return NewCatalogFromSpecs(RegisteredPermissions())
}

// NewCatalogFromSpecs validates each spec's metadata and builds an
// authorization.Catalog, refusing duplicate keys, missing metadata, unknown
// implied keys, or implication cycles.
func NewCatalogFromSpecs(specs []PermissionSpec) (*authorization.Catalog, error) {
	authSpecs := make([]authorization.PermissionSpec, 0, len(specs))
	for _, spec := range specs {
		if err := spec.Validate(); err != nil {
			return nil, err
		}
		authSpecs = append(authSpecs, authorization.PermissionSpec{
			Key:         spec.Key,
			Description: spec.DescriptionEN,
			Implies:     spec.Implies,
		})
	}
	return authorization.NewCatalog(authSpecs...)
}

// ValidateStartup validates the permission catalog, every system role, and
// every permission key referenced by an HTTP route handler.
func ValidateStartup(specs []PermissionSpec, roles []authorization.RoleDef, handlerPermissions []authorization.Permission) (*authorization.Catalog, error) {
	catalog, err := NewCatalogFromSpecs(specs)
	if err != nil {
		return nil, err
	}
	if err := authorization.ValidateRoles(catalog, roles); err != nil {
		return nil, err
	}
	for _, permission := range handlerPermissions {
		if permission == "" {
			continue
		}
		if !catalog.Has(permission) {
			return nil, fmt.Errorf("handler references unknown permission %q", permission)
		}
	}
	return catalog, nil
}

// SystemRoles returns a copy of the eight system role definitions. Role
// definitions are seeded from code into every organization.
func SystemRoles() []authorization.RoleDef {
	roles := make([]authorization.RoleDef, len(systemRoleDefs))
	for i, role := range systemRoleDefs {
		roles[i] = authorization.RoleDef{
			Key:         role.Key,
			System:      role.System,
			Permissions: append([]authorization.Permission(nil), role.Permissions...),
		}
	}
	return roles
}

// systemRoleKeys returns the keys of the system roles, in SystemRoles order.
// Role reads restrict to these keys, so custom roles never appear as
// assignments of the access subject.
func systemRoleKeys() []string {
	roles := SystemRoles()
	keys := make([]string, 0, len(roles))
	for _, role := range roles {
		if role.System {
			keys = append(keys, role.Key)
		}
	}
	return keys
}

func registeredSpecsByKey() map[authorization.Permission]PermissionSpec {
	specs := RegisteredPermissions()
	byKey := make(map[authorization.Permission]PermissionSpec, len(specs))
	for _, spec := range specs {
		byKey[spec.Key] = spec
	}
	return byKey
}

// NewAuthorizer builds the scoped authorizer over a product-supplied store.
// The catalog and the system roles are validated before any request can use
// them. Stored grants and requested checks resolve one-release aliases via
// CanonicalPermission.
func NewAuthorizer(store authorization.Store) (authorization.Authorizer, error) {
	return NewAuthorizerWithScopes(store, nil)
}

// NewAuthorizerWithScopes builds the scoped authorizer with hierarchical scope
// containment (org ⊃ site ⊃ location) backed by lookup. A nil lookup disables
// site-to-location expansion and matches NewAuthorizer.
func NewAuthorizerWithScopes(store authorization.Store, lookup ScopeContainmentLookup) (authorization.Authorizer, error) {
	catalog, err := NewCatalog()
	if err != nil {
		return nil, err
	}
	if err := authorization.ValidateRoles(catalog, SystemRoles()); err != nil {
		return nil, err
	}
	detailStore, _ := store.(AssignmentDetailStore)
	if store != nil {
		store = aliasingAuthorizationStore{inner: store}
	}
	authorizer := authorization.NewRBAC(catalog, store)
	if lookup != nil {
		authorizer = containedAuthorizer{inner: authorizer, lookup: lookup}
	}
	return aliasingAuthorizer{
		inner:    authorizer,
		catalog:  catalog,
		store:    detailStore,
		rawStore: store,
		lookup:   lookup,
	}, nil
}

type aliasingAuthorizationStore struct {
	inner authorization.Store
}

func (s aliasingAuthorizationStore) Roles(ctx context.Context, orgID string) ([]authorization.RoleDef, error) {
	roles, err := s.inner.Roles(ctx, orgID)
	if err != nil {
		return nil, err
	}
	out := make([]authorization.RoleDef, len(roles))
	for i, role := range roles {
		out[i] = authorization.RoleDef{
			Key:         role.Key,
			System:      role.System,
			Permissions: CanonicalPermissions(role.Permissions),
		}
	}
	return out, nil
}

func (s aliasingAuthorizationStore) Assignments(ctx context.Context, orgID, subject string) ([]authorization.Assignment, error) {
	return s.inner.Assignments(ctx, orgID, subject)
}

type aliasingAuthorizer struct {
	inner    authorization.Authorizer
	catalog  *authorization.Catalog
	store    AssignmentDetailStore
	rawStore authorization.Store
	lookup   ScopeContainmentLookup
}

func (a aliasingAuthorizer) Check(ctx context.Context, p authorization.Principal, permission authorization.Permission, r authorization.Resource) (authorization.Decision, error) {
	return a.inner.Check(ctx, p, CanonicalPermission(permission), r)
}

func (a aliasingAuthorizer) AllowedScopes(ctx context.Context, p authorization.Principal, permission authorization.Permission, scopeType string) (bool, []string, error) {
	return a.inner.AllowedScopes(ctx, p, CanonicalPermission(permission), scopeType)
}

// PermissionsForRoles returns the sorted, deduplicated permissions granted by
// the system roles. It mirrors the legacy evaluator for the session response.
func PermissionsForRoles(roles []authorization.Role) []authorization.Permission {
	byRole := make(map[string]map[authorization.Permission]struct{}, len(systemRoleDefs))
	for _, role := range systemRoleDefs {
		permissions := make(map[authorization.Permission]struct{}, len(role.Permissions))
		for _, permission := range role.Permissions {
			permissions[permission] = struct{}{}
		}
		byRole[role.Key] = permissions
	}
	seen := make(map[authorization.Permission]struct{})
	for _, role := range roles {
		for permission := range byRole[string(role)] {
			seen[permission] = struct{}{}
		}
	}
	result := make([]authorization.Permission, 0, len(seen))
	for permission := range seen {
		result = append(result, permission)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

// ScopedPermission summarizes where the caller holds one permission in the
// active organization. All is true for organization-wide grants; otherwise
// Sites and Locations list the scoped grant IDs.
type ScopedPermission struct {
	Permission string   `json:"permission"`
	All        bool     `json:"all"`
	Sites      []string `json:"sites,omitempty"`
	Locations  []string `json:"locations,omitempty"`
}

// SessionAccess resolves the sorted, deduplicated role keys (system and custom,
// at any scope) and effective catalog permissions (including one-level implies,
// matching the authorizer) held by subject in the caller's organization.
func SessionAccess(ctx context.Context, store AccessStore, subject string) ([]string, []string, error) {
	roles, permissions, _, err := SessionScopedAccess(ctx, store, subject)
	return roles, permissions, err
}

// SessionScopedAccess resolves roles, flat effective permissions, and
// per-permission scope summaries for subject in the caller's organization.
func SessionScopedAccess(ctx context.Context, store AccessStore, subject string) ([]string, []string, []ScopedPermission, error) {
	assignments, err := store.ListRoleAssignmentEntries(ctx, subject)
	if err != nil {
		return nil, nil, nil, err
	}
	now := time.Now().UTC()
	if pg, ok := store.(*PostgresAccessStore); ok {
		now = pg.now()
	}
	active := make([]AssignmentEntry, 0, len(assignments))
	roleSet := make(map[string]struct{}, len(assignments))
	for _, entry := range assignments {
		if entry.ExpiresAt != nil && !entry.ExpiresAt.After(now) {
			continue
		}
		if entry.Role != "" {
			roleSet[entry.Role] = struct{}{}
			active = append(active, entry)
		}
	}
	roles := make([]string, 0, len(roleSet))
	for role := range roleSet {
		roles = append(roles, role)
	}
	sort.Strings(roles)
	if len(roles) == 0 {
		return roles, []string{}, []ScopedPermission{}, nil
	}

	stored, err := store.ListRoleDefinitions(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	byRole := make(map[string][]authorization.Permission, len(stored)+len(systemRoleDefs))
	for _, role := range stored {
		if !role.System {
			byRole[role.Key] = role.Permissions
		}
	}
	for _, role := range SystemRoles() {
		byRole[role.Key] = CanonicalPermissions(role.Permissions)
	}

	catalog, err := NewCatalog()
	if err != nil {
		return nil, nil, nil, err
	}
	impliesByKey := make(map[authorization.Permission][]authorization.Permission)
	for _, spec := range catalog.All() {
		if len(spec.Implies) > 0 {
			impliesByKey[spec.Key] = spec.Implies
		}
	}

	type scopeAcc struct {
		all       bool
		sites     map[string]struct{}
		locations map[string]struct{}
	}
	permAcc := make(map[authorization.Permission]*scopeAcc)
	record := func(perm authorization.Permission, scopeType, scopeID string) {
		acc := permAcc[perm]
		if acc == nil {
			acc = &scopeAcc{}
			permAcc[perm] = acc
		}
		if scopeType == "" {
			acc.all = true
			acc.sites = nil
			acc.locations = nil
			return
		}
		if acc.all || scopeID == "" {
			return
		}
		switch scopeType {
		case string(ScopeSite):
			if acc.sites == nil {
				acc.sites = make(map[string]struct{})
			}
			acc.sites[scopeID] = struct{}{}
		case string(ScopeLocation):
			if acc.locations == nil {
				acc.locations = make(map[string]struct{})
			}
			acc.locations[scopeID] = struct{}{}
		}
	}

	for _, entry := range active {
		for _, raw := range byRole[entry.Role] {
			perm := CanonicalPermission(raw)
			if !catalog.Has(perm) {
				continue
			}
			record(perm, entry.ScopeType, entry.ScopeID)
			for _, implied := range impliesByKey[perm] {
				if catalog.Has(implied) {
					record(implied, entry.ScopeType, entry.ScopeID)
				}
			}
		}
	}

	permissions := make([]string, 0, len(permAcc))
	for perm := range permAcc {
		permissions = append(permissions, string(perm))
	}
	sort.Strings(permissions)

	scoped := make([]ScopedPermission, 0, len(permissions))
	for _, key := range permissions {
		acc := permAcc[authorization.Permission(key)]
		item := ScopedPermission{Permission: key, All: acc.all}
		if !acc.all {
			if len(acc.sites) > 0 {
				item.Sites = make([]string, 0, len(acc.sites))
				for id := range acc.sites {
					item.Sites = append(item.Sites, id)
				}
				sort.Strings(item.Sites)
			}
			if len(acc.locations) > 0 {
				item.Locations = make([]string, 0, len(acc.locations))
				for id := range acc.locations {
					item.Locations = append(item.Locations, id)
				}
				sort.Strings(item.Locations)
			}
		}
		scoped = append(scoped, item)
	}
	return roles, permissions, scoped, nil
}

// NewEvaluator builds the legacy static evaluator. It remains as the reference
// implementation for the golden authorization test and as a fallback for
// callers that have not been wired to the scoped Authorizer yet.
//
//nolint:staticcheck // orbit-auth v0.3.0 deprecates Evaluator for compatibility.
func NewEvaluator() (*authorization.Evaluator, error) {
	policy := make(authorization.Policy, len(systemRoleDefs))
	for _, role := range systemRoleDefs {
		policy[authorization.Role(role.Key)] = role.Permissions
	}
	return authorization.NewEvaluator(policy) //nolint:staticcheck // Evaluator is the v1 reference implementation.
}
