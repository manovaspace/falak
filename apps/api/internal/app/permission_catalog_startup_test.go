package app

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

func TestStartupPermissionCatalogCoversAllRegisteredRoutes(t *testing.T) {
	recorder := &identity.PermissionRecorder{}
	deps := httpapi.RouteDependencies{
		Authenticator: identity.Authenticator{
			UsedPermissions: recorder,
		},
	}
	_ = NewRouter(ModeAll, RouterConfig{}, deps)
	if len(recorder.Permissions()) == 0 {
		t.Fatal("expected route registration to record handler permissions")
	}
	if _, err := identity.ValidateStartup(identity.RegisteredPermissions(), identity.SystemRoles(), recorder.Permissions()); err != nil {
		t.Fatalf("ValidateStartup() failed: %v", err)
	}
}

func TestAllModuleHandlerPermissionReferencesAreInCatalog(t *testing.T) {
	catalog, err := identity.NewCatalog()
	if err != nil {
		t.Fatalf("NewCatalog() error = %v", err)
	}

	known := map[string]authorization.Permission{
		"PermInventoryCatalogManage":       identity.PermInventoryCatalogManage,
		"PermissionCatalogManage":          identity.PermissionCatalogManage,
		"PermInventoryCatalogRead":         identity.PermInventoryCatalogRead,
		"PermInventoryCostRead":            identity.PermInventoryCostRead,
		"PermissionInventoryRead":          identity.PermissionInventoryRead,
		"PermInventoryWrite":               identity.PermInventoryWrite,
		"PermissionInventoryWrite":         identity.PermissionInventoryWrite,
		"PermInventoryBalanceRead":         identity.PermInventoryBalanceRead,
		"PermInventoryAdjust":              identity.PermInventoryAdjust,
		"PermMovementsReadOwn":             identity.PermMovementsReadOwn,
		"PermMovementsReadAll":             identity.PermMovementsReadAll,
		"PermFinanceEntriesRead":           identity.PermFinanceEntriesRead,
		"PermFinanceEntriesReadOwn":        identity.PermFinanceEntriesReadOwn,
		"PermExpensesRead":                 identity.PermExpensesRead,
		"PermissionExpensesRead":           identity.PermissionExpensesRead,
		"PermFinanceEntriesWrite":          identity.PermFinanceEntriesWrite,
		"PermFinanceEntriesWriteOwn":       identity.PermFinanceEntriesWriteOwn,
		"PermExpensesWrite":                identity.PermExpensesWrite,
		"PermissionExpensesWrite":          identity.PermissionExpensesWrite,
		"PermFinanceEntriesVoid":           identity.PermFinanceEntriesVoid,
		"PermFinanceTransfersRecord":       identity.PermFinanceTransfersRecord,
		"PermFinanceEntriesExport":         identity.PermFinanceEntriesExport,
		"PermExpensesExport":               identity.PermExpensesExport,
		"PermissionExpensesExport":         identity.PermissionExpensesExport,
		"PermFinancePaymentsRecord":        identity.PermFinancePaymentsRecord,
		"PermFinancePaymentsVoid":          identity.PermFinancePaymentsVoid,
		"PermFinanceRatesOverride":         identity.PermFinanceRatesOverride,
		"PermExpensesPaymentsRecord":       identity.PermExpensesPaymentsRecord,
		"PermissionExpensesPaymentsRecord": identity.PermissionExpensesPaymentsRecord,
		"PermFinanceCategoriesRead":        identity.PermFinanceCategoriesRead,
		"PermFinanceCategoriesManage":      identity.PermFinanceCategoriesManage,
		"PermExpensesCategoriesManage":     identity.PermExpensesCategoriesManage,
		"PermFinanceHistoryRead":           identity.PermFinanceHistoryRead,
		"PermExpensesHistoryRead":          identity.PermExpensesHistoryRead,
		"PermFinanceHistoryRestore":        identity.PermFinanceHistoryRestore,
		"PermExpensesHistoryRestore":       identity.PermExpensesHistoryRestore,
		"PermFinanceAccountsRead":          identity.PermFinanceAccountsRead,
		"PermFinanceAccountsManage":        identity.PermFinanceAccountsManage,
		"PermFinanceAccountsReconcile":     identity.PermFinanceAccountsReconcile,
		"PermFinanceChequesRead":           identity.PermFinanceChequesRead,
		"PermFinanceChequesWrite":          identity.PermFinanceChequesWrite,
		"PermFinanceChequesSettle":         identity.PermFinanceChequesSettle,
		"PermFinanceChequesCancel":         identity.PermFinanceChequesCancel,
		"PermFinanceChequeBooksManage":     identity.PermFinanceChequeBooksManage,
		"PermFinanceGuaranteesManage":      identity.PermFinanceGuaranteesManage,
		"PermUsersStaffManage":             identity.PermUsersStaffManage,
		"PermissionRolesManage":            identity.PermissionRolesManage,
		"PermUsersAdminsManage":            identity.PermUsersAdminsManage,
		"PermSystemManage":                 identity.PermSystemManage,
		"PermReportsRead":                  identity.PermReportsRead,
		"PermPeopleManage":                 identity.PermPeopleManage,
		"PermPeoplePayrollRead":            identity.PermPeoplePayrollRead,
		"PermSettingsBrandingManage":       identity.PermSettingsBrandingManage,
		"PermSettingsModulesManage":        identity.PermSettingsModulesManage,
		"PermSettingsMCPUse":               identity.PermSettingsMCPUse,
		"PermIAMRolesRead":                 identity.PermIAMRolesRead,
		"PermIAMRolesManage":               identity.PermIAMRolesManage,
		"PermIAMAssignmentsManage":         identity.PermIAMAssignmentsManage,
		"PermIAMAuditRead":                 identity.PermIAMAuditRead,
		"PermIAMReviewRead":                identity.PermIAMReviewRead,
		"PermIAMMembersInvite":             identity.PermIAMMembersInvite,
		"PermIAMMembersSuspend":            identity.PermIAMMembersSuspend,
		"PermStructureSitesRead":           identity.PermStructureSitesRead,
		"PermStructureSitesManage":         identity.PermStructureSitesManage,
		"PermPartiesRead":                  identity.PermPartiesRead,
		"PermPartiesWrite":                 identity.PermPartiesWrite,
		"PermPartiesMerge":                 identity.PermPartiesMerge,
		"PermPartiesSensitiveRead":         identity.PermPartiesSensitiveRead,
		"PermPartiesPaymentDetailsManage":  identity.PermPartiesPaymentDetailsManage,
		"PermSalesChannelsRead":            identity.PermSalesChannelsRead,
		"PermSalesChannelsManage":          identity.PermSalesChannelsManage,
		"PermSalesDayCloseRead":            identity.PermSalesDayCloseRead,
		"PermSalesDayCloseWrite":           identity.PermSalesDayCloseWrite,
		"PermSalesDayCloseFinalize":        identity.PermSalesDayCloseFinalize,
		"PermSalesDayCloseReopen":          identity.PermSalesDayCloseReopen,
		"PermDiscrepanciesRead":            identity.PermDiscrepanciesRead,
		"PermDiscrepanciesResolve":         identity.PermDiscrepanciesResolve,
	}

	fset := token.NewFileSet()
	modulesRoot := filepath.Join("..", "modules")
	err = filepath.WalkDir(modulesRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, parseErr := parser.ParseFile(fset, path, nil, 0)
		if parseErr != nil {
			return parseErr
		}
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			switch sel.Sel.Name {
			case "Middleware", "MiddlewareAny", "MiddlewareScoped", "MiddlewareAnyScoped", "MiddlewareAllScoped", "MiddlewareAnyScopedAcrossLocations", "MiddlewareAnyScopedAcrossSites", "HasPermission", "HasPermissionOn", "HasPermissionOnEvery", "AllowedLocations", "AllowedSites", "ContextHasPermission", "ContextMaxAmountLimit":
				for _, arg := range call.Args {
					if ident, ok := arg.(*ast.Ident); ok {
						if perm, exists := known[ident.Name]; exists && !catalog.Has(perm) {
							t.Errorf("%s: permission %s (%s) missing from catalog", path, ident.Name, perm)
						}
					}
					if expr, ok := arg.(*ast.SelectorExpr); ok {
						if perm, exists := known[expr.Sel.Name]; exists && !catalog.Has(perm) {
							t.Errorf("%s: permission %s (%s) missing from catalog", path, expr.Sel.Name, perm)
						}
					}
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("WalkDir(%s) error = %v", modulesRoot, err)
	}
}
