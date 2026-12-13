package main

import (
	"context"
	"testing"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/reports"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func TestFullSeedCoversAllModulesAndIsIdempotent(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	ref := time.Date(2026, 12, 13, 0, 0, 0, 0, tehranLoc())

	if err := runSeed(ctx, db, seedOptions{
		Mode:          "full",
		ReferenceDate: ref,
	}); err != nil {
		t.Fatalf("first full seed: %v", err)
	}

	// Re-running full seed on the same reference date must be idempotent.
	if err := runSeed(ctx, db, seedOptions{
		Mode:          "full",
		ReferenceDate: ref,
	}); err != nil {
		t.Fatalf("second full seed: %v", err)
	}

	// Verify all 6 entitlements are enabled.
	entStore := entitlements.NewPostgresStore(db)
	for _, mod := range []entitlements.Module{
		entitlements.ModuleInventory,
		entitlements.ModuleFinance,
		entitlements.ModulePeople,
		entitlements.ModuleSales,
		entitlements.ModuleAssets,
		entitlements.ModuleImports,
	} {
		ok, err := entStore.Enabled(ctx, testutil.OrgID, mod)
		if err != nil || !ok {
			t.Fatalf("module %s enabled = %v, err = %v; want true", mod, ok, err)
		}
	}

	// Verify core table coverage across all modules.
	checks := []struct {
		name  string
		query string
		min   int
	}{
		{"sites", `SELECT count(*) FROM structure.sites WHERE org_id=$1`, 2},
		{"items", `SELECT count(*) FROM inventory.items WHERE org_id=$1`, 197},
		{"items_with_en", `SELECT count(*) FROM inventory.items WHERE org_id=$1 AND name_en <> name_fa`, 197},
		{"movements", `SELECT count(*) FROM inventory.stock_movements WHERE org_id=$1`, 2000},
		{"expenses_posted", `SELECT count(*) FROM expenses.expenses WHERE org_id=$1 AND record_status='posted'`, 45},
		{"expense_lines", `SELECT count(*) FROM expenses.expense_lines WHERE org_id=$1`, 3},
		{"entry_allocations", `SELECT count(*) FROM expenses.entry_allocations WHERE org_id=$1`, 2},
		{"reconciliations", `SELECT count(*) FROM expenses.reconciliations WHERE org_id=$1`, 3},
		{"cheque_books", `SELECT count(*) FROM expenses.cheque_books WHERE org_id=$1`, 2},
		{"cheques", `SELECT count(*) FROM expenses.cheques WHERE org_id=$1`, 7},
		{"sales_channels", `SELECT count(*) FROM sales.channels WHERE org_id=$1`, 4},
		{"sales_day_closes", `SELECT count(*) FROM sales.day_closes WHERE org_id=$1`, 8},
		{"sales_tip_payouts", `SELECT count(*) FROM sales.tip_payouts WHERE org_id=$1`, 1},
		{"asset_classes", `SELECT count(*) FROM assets.classes WHERE org_id=$1`, 3},
		{"assets", `SELECT count(*) FROM assets.assets WHERE org_id=$1`, 6},
		{"asset_counts", `SELECT count(*) FROM assets.counts WHERE org_id=$1`, 1},
		{"people_employees", `SELECT count(*) FROM people.employee_parties WHERE org_id=$1`, 4},
		{"people_work_logs", `SELECT count(*) FROM people.work_logs WHERE org_id=$1`, 4},
		{"people_payslips", `SELECT count(*) FROM people.payslips WHERE org_id=$1`, 4},
		{"discrepancies", `SELECT count(*) FROM discrepancies.discrepancies WHERE org_id=$1`, 4},
		{"unit_conversions", `SELECT count(*) FROM discrepancies.supplier_unit_conversions WHERE org_id=$1`, 2},
		{"import_batches", `SELECT count(*) FROM imports.batches WHERE org_id=$1`, 1},
		{"ledger_journal", `SELECT count(*) FROM ledger.journal_entries WHERE org_id=$1`, 30},
		{"fiscal_periods", `SELECT count(*) FROM ledger.fiscal_periods WHERE org_id=$1 AND closed_at IS NOT NULL`, 1},
	}
	for _, chk := range checks {
		var n int
		if err := db.QueryRowContext(ctx, chk.query, testutil.OrgID).Scan(&n); err != nil {
			t.Fatalf("check %s: %v", chk.name, err)
		}
		if n < chk.min {
			t.Errorf("%s = %d, want >= %d", chk.name, n, chk.min)
		}
	}

	// Verify Cash Report total balance is positive (realistic working capital).
	expStore := expenses.NewPostgresStore(db, nil)
	balances, err := expStore.ListMoneyAccountBalances(ctx, nil)
	if err != nil {
		t.Fatalf("list balances: %v", err)
	}
	reportBalances := make([]reports.MoneyAccountBalance, 0, len(balances))
	for _, b := range balances {
		reportBalances = append(reportBalances, reports.MoneyAccountBalance{
			AccountID:         b.AccountID,
			Kind:              string(b.Kind),
			Label:             b.Label,
			SiteID:            b.SiteID,
			Currency:          b.Currency,
			IsTipBox:          b.IsTipBox,
			IsActive:          b.IsActive,
			BalanceMinorUnits: b.BalanceMinorUnits,
		})
	}
	cashReport := reports.ComputeCash(reportBalances, nil, reports.ReportFilter{})
	if len(cashReport.Accounts) == 0 || cashReport.TotalBalanceMinor[0] == '-' {
		t.Errorf("cash report total = %s, want positive non-zero balance", cashReport.TotalBalanceMinor)
	}
}
