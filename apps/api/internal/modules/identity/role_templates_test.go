package identity

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestRoleTemplateCloningAndAssignmentRules verifies ADR-089 role templates,
// migration permission stability for existing roles, cloning rules, system-role
// immutability, and atomic holder migration on custom role deletion.
func TestRoleTemplateCloningAndAssignmentRules(t *testing.T) {
	t.Run("system templates match exact permissions and validate startup", func(t *testing.T) {
		if _, err := ValidateStartup(RegisteredPermissions(), SystemRoles(), nil); err != nil {
			t.Fatalf("ValidateStartup() error = %v", err)
		}

		wantByKey := map[string][]authorization.Permission{
			string(RoleDeveloper): {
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
				PermUsersAdminsManage,
				PermSystemManage,
				PermTenantDataManage,
				PermReportsRead,
				PermPeopleManage,
				PermPeoplePayrollRead,
				PermSettingsBrandingManage,
				PermSettingsModulesManage,
				PermSettingsMCPUse,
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
				PermPartiesNamesRead,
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
			string(RoleOwner): {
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
				PermUsersAdminsManage,
				PermReportsRead,
				PermPeopleManage,
				PermPeoplePayrollRead,
				PermPeopleWorkLogsRecord,
				PermSettingsBrandingManage,
				PermSettingsModulesManage,
				PermSettingsMCPUse,
				PermTenantDataManage,
				PermIAMRolesRead,
				PermImportsRead,
				PermImportsReview,
				PermIAMRolesManage,
				PermIAMAssignmentsManage,
				PermIAMAuditRead,
				PermIAMReviewRead,
				PermIAMMembersInvite,
				PermIAMMembersSuspend,
				PermStructureSitesRead,
				PermStructureSitesManage,
				PermPartiesRead,
				PermPartiesNamesRead,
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
			},
			string(RoleAdmin): {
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
				PermReportsRead,
				PermPeopleManage,
				PermPeoplePayrollRead,
				PermPeopleWorkLogsRecord,
				PermSettingsBrandingManage,
				PermSettingsMCPUse,
				PermIAMRolesRead,
				PermImportsRead,
				PermImportsReview,
				PermIAMRolesManage,
				PermIAMAssignmentsManage,
				PermIAMAuditRead,
				PermIAMReviewRead,
				PermIAMMembersInvite,
				PermIAMMembersSuspend,
				PermStructureSitesRead,
				PermStructureSitesManage,
				PermPartiesRead,
				PermPartiesNamesRead,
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
			},
			string(RoleSiteManager): {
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
				PermSalesTipsPayout,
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
			string(RoleAccountant): {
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
				PermPartiesNamesRead,
			},
			string(RoleCashier): {
				PermFinanceEntriesReadOwn,
				PermFinanceEntriesWriteOwn,
				PermStructureSitesRead,
				PermSalesDayCloseRead,
				PermSalesDayCloseWrite,
				PermSalesDayCloseFinalize,
				PermPartiesNamesRead,
			},
			string(RoleSupervisor): {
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
			string(RoleStaff): {
				PermInventoryCatalogRead,
				PermInventoryWrite,
				PermInventoryReceive,
				PermMovementsReadOwn,
			},
			string(RoleMCPUser): {
				PermSettingsMCPUse,
			},
		}

		roles := SystemRoles()
		if len(roles) != len(wantByKey) {
			t.Fatalf("SystemRoles() count = %d, want %d", len(roles), len(wantByKey))
		}
		gotByKey := make(map[string]authorization.RoleDef, len(roles))
		for _, role := range roles {
			gotByKey[role.Key] = role
		}

		for key, wantPerms := range wantByKey {
			t.Run(key, func(t *testing.T) {
				got, ok := gotByKey[key]
				if !ok {
					t.Fatalf("missing system role %q", key)
				}
				if !got.System {
					t.Fatalf("role %q must have System=true", key)
				}
				gotSorted := permissionsToStrings(got.Permissions)
				wantSorted := permissionsToStrings(wantPerms)
				if !slices.Equal(gotSorted, wantSorted) {
					t.Fatalf("role %q permissions = %v, want %v", key, gotSorted, wantSorted)
				}
			})
		}

		// Snapshot check: existing pre-template roles keep exact permission sets.
		for _, legacyKey := range []authorization.Role{
			RoleDeveloper, RoleOwner, RoleAdmin, RoleSupervisor, RoleStaff,
		} {
			got := permissionsToStrings(PermissionsForRoles([]authorization.Role{legacyKey}))
			want := permissionsToStrings(wantByKey[string(legacyKey)])
			if !slices.Equal(got, want) {
				t.Fatalf("PermissionsForRoles(%q) drifted: got %v, want %v", legacyKey, got, want)
			}
		}

		// Site-scoped templates must pass validateRoleScopeSupport for site scope.
		roleDefs := make([]RoleDefinition, 0, len(roles))
		for _, role := range roles {
			roleDefs = append(roleDefs, RoleDefinition{Key: role.Key, System: role.System, Permissions: role.Permissions})
		}
		for _, siteRole := range []authorization.Role{RoleSiteManager, RoleCashier, RoleSupervisor} {
			if err := validateRoleScopeSupport(roleDefs, string(siteRole), string(ScopeSite)); err != nil {
				t.Fatalf("validateRoleScopeSupport(%q, site) error = %v", siteRole, err)
			}
		}
	})

	t.Run("system roles are immutable and cloning enforces permissions and auditing", func(t *testing.T) {
		h := newIAMHarness(t)
		ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
		if err := h.store.TouchSubject(ctx, "iam-owner"); err != nil {
			t.Fatal(err)
		}
		if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
			Subject: "iam-owner", Role: string(RoleOwner), ActorSubject: "fixture",
		}); err != nil {
			t.Fatal(err)
		}
		h.tokens["iam-owner"] = h.token(t, "iam-owner", testutil.OrgID)

		// developer is Manova-only, so every tenant write to it is refused as an
		// escalation before the system-role check.
		editDeveloper := h.request(t, http.MethodPatch, "/api/v1/iam/roles/"+string(RoleDeveloper), "iam-developer", rolePatch{
			Name: stringPointer("Mutated"),
		})
		iamCodeError(t, editDeveloper, http.StatusForbidden, "role_escalation")
		deleteDeveloper := h.request(t, http.MethodDelete, "/api/v1/iam/roles/"+string(RoleDeveloper), "iam-developer", nil)
		iamCodeError(t, deleteDeveloper, http.StatusForbidden, "role_escalation")

		for _, key := range []string{
			string(RoleOwner), string(RoleAdmin),
			string(RoleSiteManager), string(RoleAccountant), string(RoleCashier),
			string(RoleSupervisor), string(RoleStaff),
		} {
			editResp := h.request(t, http.MethodPatch, "/api/v1/iam/roles/"+key, "iam-developer", rolePatch{
				Name: stringPointer("Mutated"),
			})
			iamCodeError(t, editResp, http.StatusConflict, "system_role")

			deleteResp := h.request(t, http.MethodDelete, "/api/v1/iam/roles/"+key, "iam-developer", nil)
			iamCodeError(t, deleteResp, http.StatusConflict, "system_role")
		}

		// Admin can clone non-privileged templates such as cashier (requires reason for high-risk sales.day_close.finalize).
		clonedResp := h.request(t, http.MethodPost, "/api/v1/iam/roles/cashier/clone", "iam-admin", roleCloneInput{
			Key: "night_cashier", Name: "Night cashier", Reason: "clone cashier template",
		})
		iamStatus(t, clonedResp, http.StatusCreated)
		cloned := iamDecode[IAMRole](t, clonedResp)
		if cloned.Key != "night_cashier" || cloned.Name != "Night cashier" || cloned.System {
			t.Fatalf("cloned role = %+v, want custom night_cashier", cloned)
		}
		wantCashier := []string{
			string(PermFinanceEntriesReadOwn),
			string(PermFinanceEntriesWriteOwn),
			string(PermPartiesNamesRead),
			string(PermSalesDayCloseFinalize),
			string(PermSalesDayCloseRead),
			string(PermSalesDayCloseWrite),
			string(PermStructureSitesRead),
		}
		if !slices.Equal(cloned.Permissions, wantCashier) {
			t.Fatalf("cloned permissions = %v, want %v", cloned.Permissions, wantCashier)
		}

		createdAudit := mustOneAuditRow(t, auditRows(t, h, AuditActionRoleCreated, "night_cashier"))
		var cloneAfter struct {
			Key         string   `json:"key"`
			Name        string   `json:"name"`
			System      bool     `json:"system"`
			Permissions []string `json:"permissions"`
			ClonedFrom  string   `json:"cloned_from"`
		}
		if err := json.Unmarshal(createdAudit.after, &cloneAfter); err != nil {
			t.Fatal(err)
		}
		if cloneAfter.ClonedFrom != "cashier" || cloneAfter.System || !slices.Equal(cloneAfter.Permissions, wantCashier) {
			t.Fatalf("clone audit after = %+v", cloneAfter)
		}

		// Cloned custom role is editable and writes before/after audit snapshots.
		editedResp := h.request(t, http.MethodPatch, "/api/v1/iam/roles/night_cashier", "iam-admin", rolePatch{
			Name:        stringPointer("Shift cashier"),
			Permissions: stringSlicePointer([]string{string(PermFinanceEntriesReadOwn), string(PermStructureSitesRead)}),
			Reason:      "narrow shift cashier permissions",
		})
		iamStatus(t, editedResp, http.StatusOK)
		edited := iamDecode[IAMRole](t, editedResp)
		if edited.Name != "Shift cashier" || len(edited.Permissions) != 2 {
			t.Fatalf("edited clone = %+v", edited)
		}
		updatedAudit := mustOneAuditRow(t, auditRows(t, h, AuditActionRoleUpdated, "night_cashier"))
		var beforeRole, afterRole RoleDefinition
		if err := json.Unmarshal(updatedAudit.before, &beforeRole); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(updatedAudit.after, &afterRole); err != nil {
			t.Fatal(err)
		}
		if beforeRole.Name != "Night cashier" || len(beforeRole.Permissions) != len(wantCashier) ||
			afterRole.Name != "Shift cashier" || len(afterRole.Permissions) != 2 {
			t.Fatalf("clone update audit before/after = %+v / %+v", beforeRole, afterRole)
		}

		// Admin cannot clone privileged templates (owner, developer, site_manager).
		for _, priv := range []string{string(RoleOwner), string(RoleDeveloper), string(RoleSiteManager)} {
			denied := h.request(t, http.MethodPost, "/api/v1/iam/roles/"+priv+"/clone", "iam-admin", roleCloneInput{
				Key: "copy_" + priv, Name: "Copy " + priv,
			})
			iamCodeError(t, denied, http.StatusForbidden, "role_escalation")
		}

		// Owner can clone site_manager, but not developer (lacks system.manage).
		ownerCloneSiteMgr := h.request(t, http.MethodPost, "/api/v1/iam/roles/site_manager/clone", "iam-owner", roleCloneInput{
			Key: "branch_lead", Name: "Branch lead", Reason: "delegation template",
		})
		iamStatus(t, ownerCloneSiteMgr, http.StatusCreated)
		_ = ownerCloneSiteMgr.Body.Close()

		ownerCloneDev := h.request(t, http.MethodPost, "/api/v1/iam/roles/developer/clone", "iam-owner", roleCloneInput{
			Key: "dev_copy", Name: "Dev copy",
		})
		iamCodeError(t, ownerCloneDev, http.StatusForbidden, "role_escalation")

		// Validation & conflict checks on clone.
		dup := h.request(t, http.MethodPost, "/api/v1/iam/roles/cashier/clone", "iam-admin", roleCloneInput{
			Key: "night_cashier", Name: "Duplicate",
		})
		iamCodeError(t, dup, http.StatusConflict, "role_exists")

		missing := h.request(t, http.MethodPost, "/api/v1/iam/roles/no_such_role/clone", "iam-admin", roleCloneInput{
			Key: "from_missing", Name: "From missing",
		})
		iamCodeError(t, missing, http.StatusNotFound, "role_not_found")

		badKey := h.request(t, http.MethodPost, "/api/v1/iam/roles/cashier/clone", "iam-admin", roleCloneInput{
			Key: "Bad Key", Name: "Bad",
		})
		iamCodeError(t, badKey, http.StatusBadRequest, "invalid_role")
	})

	t.Run("delete with move_to atomically migrates holders, deduplicates conflicts, and audits", func(t *testing.T) {
		h := newIAMHarness(t)
		ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
		for _, subject := range []string{"holder-dup", "holder-site", "holder-loc", "iam-owner"} {
			if err := h.store.TouchSubject(ctx, subject); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
			Subject: "iam-owner", Role: string(RoleOwner), ActorSubject: "fixture",
		}); err != nil {
			t.Fatal(err)
		}
		h.tokens["iam-owner"] = h.token(t, "iam-owner", testutil.OrgID)

		// Create custom role assignable at site/org scope.
		created := h.request(t, http.MethodPost, "/api/v1/iam/roles", "iam-admin", roleInput{
			Key:         "branch_cashier",
			Name:        "Branch cashier",
			Permissions: []string{string(PermFinanceEntriesRead), string(PermStructureSitesRead)},
		})
		iamStatus(t, created, http.StatusCreated)
		_ = created.Body.Close()

		siteID := uuid.New().String()
		// holder-dup has BOTH branch_cashier and cashier org-wide, so moving must deduplicate.
		for _, input := range []assignmentInput{
			{Subject: "holder-dup", Role: "branch_cashier"},
			{Subject: "holder-dup", Role: "cashier", Reason: "assign cashier"},
			{Subject: "holder-site", Role: "branch_cashier", Scope: &AssignmentScope{Type: string(ScopeSite), ID: siteID}},
		} {
			resp := h.request(t, http.MethodPost, "/api/v1/iam/assignments", "iam-admin", input)
			iamStatus(t, resp, http.StatusCreated)
			_ = resp.Body.Close()
		}

		// Plain delete refuses with role_in_use.
		inUse := h.request(t, http.MethodDelete, "/api/v1/iam/roles/branch_cashier", "iam-admin", nil)
		iamCodeError(t, inUse, http.StatusConflict, "role_in_use")

		// Invalid move_to targets are refused before mutating state.
		selfMove := h.request(t, http.MethodDelete, "/api/v1/iam/roles/branch_cashier?move_to=branch_cashier", "iam-admin", nil)
		iamCodeError(t, selfMove, http.StatusBadRequest, "invalid_role")

		missingTarget := h.request(t, http.MethodDelete, "/api/v1/iam/roles/branch_cashier?move_to=missing_role", "iam-admin", nil)
		iamCodeError(t, missingTarget, http.StatusNotFound, "role_not_found")

		privilegedTarget := h.request(t, http.MethodDelete, "/api/v1/iam/roles/branch_cashier?move_to=owner", "iam-admin", nil)
		iamCodeError(t, privilegedTarget, http.StatusForbidden, "role_escalation")

		// Moving a site-scoped holder into an org-only role (accountant includes
		// finance.categories.manage which is org-only) is refused with invalid_scope.
		badScopeTarget := h.request(t, http.MethodDelete, "/api/v1/iam/roles/branch_cashier?move_to=accountant&reason=test", "iam-admin", nil)
		iamCodeError(t, badScopeTarget, http.StatusBadRequest, "invalid_scope")

		// Moving into cashier succeeds atomically (reason required for high-risk sales.day_close.finalize).
		moved := h.request(t, http.MethodDelete, "/api/v1/iam/roles/branch_cashier?move_to=cashier&reason=migrate+to+cashier", "iam-admin", nil)
		iamStatus(t, moved, http.StatusNoContent)
		_ = moved.Body.Close()

		// branch_cashier role is gone.
		rolesResp := h.request(t, http.MethodGet, "/api/v1/iam/roles", "iam-admin", nil)
		iamStatus(t, rolesResp, http.StatusOK)
		for _, role := range iamDecode[[]IAMRole](t, rolesResp) {
			if role.Key == "branch_cashier" {
				t.Fatal("branch_cashier should have been deleted")
			}
		}

		// holder-dup keeps one org-wide cashier assignment; holder-site gets site-scoped cashier.
		dupAssignments, err := h.store.ListRoleAssignmentEntries(ctx, "holder-dup")
		if err != nil {
			t.Fatal(err)
		}
		if len(dupAssignments) != 1 || dupAssignments[0].Role != "cashier" || dupAssignments[0].ScopeType != "" {
			t.Fatalf("holder-dup assignments = %+v, want single org-wide cashier", dupAssignments)
		}
		siteAssignments, err := h.store.ListRoleAssignmentEntries(ctx, "holder-site")
		if err != nil {
			t.Fatal(err)
		}
		if len(siteAssignments) != 1 || siteAssignments[0].Role != "cashier" || siteAssignments[0].ScopeType != string(ScopeSite) || siteAssignments[0].ScopeID != siteID {
			t.Fatalf("holder-site assignments = %+v, want single site-scoped cashier", siteAssignments)
		}

		deletedAudit := mustOneAuditRow(t, auditRows(t, h, AuditActionRoleDeleted, "branch_cashier"))
		var before RoleDefinition
		if err := json.Unmarshal(deletedAudit.before, &before); err != nil {
			t.Fatal(err)
		}
		if before.Key != "branch_cashier" {
			t.Fatalf("deleted role audit before = %+v", before)
		}
	})
}
