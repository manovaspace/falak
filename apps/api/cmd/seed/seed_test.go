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

	// Verify all pilot-plan entitlements are enabled.
	entStore := entitlements.NewPostgresStore(db)
	for _, mod := range []entitlements.Module{
		entitlements.ModuleInventory,
		entitlements.ModuleFinance,
		entitlements.ModulePeople,
		entitlements.ModuleSales,
		entitlements.ModuleAssets,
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
		{"expenses", `SELECT count(*) FROM expenses.expenses WHERE org_id=$1`, 133},
		{"expenses_posted", `SELECT count(*) FROM expenses.expenses WHERE org_id=$1 AND record_status='posted'`, 127},
		{"expense_categories", `SELECT count(*) FROM expenses.expense_categories WHERE org_id=$1`, 37},
		{"expense_providers", `SELECT count(*) FROM expenses.providers WHERE org_id=$1`, 5},
		{"expense_accounts", `SELECT count(*) FROM expenses.accounts WHERE org_id=$1`, 15},
		{"expense_payments", `SELECT count(*) FROM expenses.payments WHERE org_id=$1`, 96},
		{"expense_attachments", `SELECT count(*) FROM expenses.attachments WHERE org_id=$1`, 19},
		{"expense_lines", `SELECT count(*) FROM expenses.expense_lines WHERE org_id=$1`, 3},
		{"entry_allocations", `SELECT count(*) FROM expenses.entry_allocations WHERE org_id=$1`, 2},
		{"reconciliations", `SELECT count(*) FROM expenses.reconciliations WHERE org_id=$1`, 5},
		{"cheque_books", `SELECT count(*) FROM expenses.cheque_books WHERE org_id=$1`, 2},
		{"cheques", `SELECT count(*) FROM expenses.cheques WHERE org_id=$1`, 22},
		{"parties", `SELECT count(*) FROM parties.parties WHERE org_id=$1`, 18}, // emp-neda reuses staff-neda
		{"sales_channels", `SELECT count(*) FROM sales.channels WHERE org_id=$1`, 4},
		{"sales_day_closes", `SELECT count(*) FROM sales.day_closes WHERE org_id=$1`, 11},
		{"sales_tip_payouts", `SELECT count(*) FROM sales.tip_payouts WHERE org_id=$1`, 3},
		{"asset_classes", `SELECT count(*) FROM assets.asset_classes WHERE org_id=$1`, 3},
		{"assets", `SELECT count(*) FROM assets.assets WHERE org_id=$1`, 15},
		{"asset_counts", `SELECT count(*) FROM assets.asset_counts WHERE org_id=$1`, 2},
		{"people_employees", `SELECT count(*) FROM people.employee_parties WHERE org_id=$1`, 5},
		{"people_work_logs", `SELECT count(*) FROM people.work_logs WHERE org_id=$1`, 8},
		{"people_payslips", `SELECT count(*) FROM people.payslips WHERE org_id=$1`, 8},
		{"discrepancies", `SELECT count(*) FROM discrepancies.discrepancies WHERE org_id=$1`, 12},
		{"unit_conversions", `SELECT count(*) FROM discrepancies.supplier_unit_conversions WHERE org_id=$1`, 2},
		{"import_batches", `SELECT count(*) FROM imports.batches WHERE org_id=$1`, 1},
		{"notifications", `SELECT count(*) FROM notifications.notifications WHERE org_id=$1`, 6},
		{"ledger_journal", `SELECT count(*) FROM ledger.journal_entries WHERE org_id=$1`, 144},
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

	// Provider references mirror the supplier parties and supplier-linked entries.
	var providerPartyLinks, providerEntries, providerDrafts int
	for _, probe := range []struct {
		name  string
		query string
		dest  *int
	}{
		{"provider parties", `SELECT count(*) FROM expenses.providers p
			JOIN parties.parties pa ON pa.org_id=p.org_id AND pa.id=p.id WHERE p.org_id=$1`, &providerPartyLinks},
		{"provider entries", `SELECT count(*) FROM expenses.expenses
			WHERE org_id=$1 AND provider_id IS NOT NULL AND record_status IN ('posted','void')`, &providerEntries},
		{"provider drafts", `SELECT count(*) FROM expenses.expenses
			WHERE org_id=$1 AND provider_id IS NOT NULL AND record_status='draft'`, &providerDrafts},
	} {
		if err := db.QueryRowContext(ctx, probe.query, testutil.OrgID).Scan(probe.dest); err != nil {
			t.Fatalf("check %s: %v", probe.name, err)
		}
	}
	if providerPartyLinks != 5 {
		t.Errorf("providers linked to supplier parties = %d, want 5", providerPartyLinks)
	}
	if providerEntries == 0 || providerDrafts == 0 {
		t.Errorf("provider-linked entries/drafts = %d/%d, want both non-zero", providerEntries, providerDrafts)
	}

	// Visible seed labels are Persian: no blank account labels and no Latin
	// letters in item, location, provider, account, or discrepancy unit labels.
	persianChecks := []struct {
		name  string
		query string
	}{
		{"blank account labels", `SELECT count(*) FROM expenses.accounts WHERE org_id=$1 AND btrim(label)=''`},
		{"latin account labels", `SELECT count(*) FROM expenses.accounts WHERE org_id=$1 AND label ~ '[A-Za-z]'`},
		{"latin item names", `SELECT count(*) FROM inventory.items WHERE org_id=$1 AND name_fa ~ '[A-Za-z]'`},
		{"latin location names", `SELECT count(*) FROM inventory.locations WHERE org_id=$1 AND name_fa ~ '[A-Za-z]'`},
		{"latin provider names", `SELECT count(*) FROM expenses.providers WHERE org_id=$1 AND (name ~ '[A-Za-z]' OR COALESCE(description,'') ~ '[A-Za-z]')`},
		{"latin discrepancy units", `SELECT count(*) FROM discrepancies.discrepancies WHERE org_id=$1 AND unit ~ '[A-Za-z]'`},
	}
	for _, chk := range persianChecks {
		var n int
		if err := db.QueryRowContext(ctx, chk.query, testutil.OrgID).Scan(&n); err != nil {
			t.Fatalf("check %s: %v", chk.name, err)
		}
		if n != 0 {
			t.Errorf("%s = %d, want 0", chk.name, n)
		}
	}

	// The canonical restaurant template is seeded in place of the six legacy
	// migration categories, with no legacy utilities row left behind.
	var legacyUtilities int
	if err := db.QueryRowContext(ctx, `
		SELECT count(*) FROM expenses.expense_categories
		WHERE org_id=$1 AND (slug='utilities' OR id='c5555555-5555-5555-5555-555555555555')`, testutil.OrgID).
		Scan(&legacyUtilities); err != nil {
		t.Fatalf("check legacy utilities category: %v", err)
	}
	if legacyUtilities != 0 {
		t.Errorf("legacy utilities category rows = %d, want 0", legacyUtilities)
	}
	var payslipTitles int
	if err := db.QueryRowContext(ctx, `
		SELECT count(*) FROM expenses.expenses
		WHERE org_id=$1 AND title LIKE 'فیش حقوقی %'`, testutil.OrgID).
		Scan(&payslipTitles); err != nil {
		t.Fatalf("check Persian payslip titles: %v", err)
	}
	var englishPayslipTitles int
	if err := db.QueryRowContext(ctx, `
		SELECT count(*) FROM expenses.expenses
		WHERE org_id=$1 AND title LIKE 'Payslip %'`, testutil.OrgID).
		Scan(&englishPayslipTitles); err != nil {
		t.Fatalf("check English payslip titles: %v", err)
	}
	if englishPayslipTitles != 0 {
		t.Errorf("English payslip titles = %d, want 0", englishPayslipTitles)
	}
	if payslipTitles < 2 {
		t.Errorf("Persian payslip titles = %d, want >= 2", payslipTitles)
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
