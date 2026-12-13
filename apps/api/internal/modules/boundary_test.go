package modules_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// inventoryTables and expensesTables are the cross-module table names ADR-052
// forbids each package from naming. The lists are explicit so a new ledger
// table must be added here deliberately.
var inventoryTables = []string{
	"inventory.items",
	"inventory.locations",
	"inventory.categories",
	"inventory.stock_movements",
	"inventory.reasons",
	"inventory.item_location_settings",
	"inventory.inventory_movement_batches",
	"inventory.org_field_configs",
	"inventory.links",
	"inventory.processed_events",
}

var expensesTables = []string{
	"expenses.expenses",
	"expenses.expense_lines",
	"expenses.expense_categories",
	"expenses.expense_payments",
	"expenses.payments",
	"expenses.payment_allocations",
	"expenses.accounts",
	"expenses.entry_allocations",
	"expenses.currencies",
	"expenses.currency_denominations",
	"expenses.org_field_configs",
	"expenses.org_valuation_units",
	"expenses.valuations",
	"expenses.reconciliations",
	"expenses.cheques",
	"expenses.cheque_events",
	"expenses.cheque_books",
	"expenses.links",
	"expenses.processed_events",
}

var ratesTables = []string{
	"rates.reference_units",
	"rates.rate_quotes",
}

var structureTables = []string{
	"structure.sites",
	"structure.org_settings",
}

var partiesTables = []string{
	"parties.parties",
	"parties.party_roles",
	"parties.party_payment_details",
	"parties.engagements",
	"parties.party_revisions",
}

var salesTables = []string{
	"sales.channels",
	"sales.payment_method_accounts",
	"sales.day_closes",
	"sales.day_close_lines",
	"sales.day_close_tips",
	"sales.day_close_revisions",
	"sales.tip_payouts",
	"sales.tip_payout_lines",
}

var discrepanciesTables = []string{
	"discrepancies.discrepancies",
	"discrepancies.discrepancy_refs",
	"discrepancies.discrepancy_history",
	"discrepancies.tolerances",
}

var notificationsTables = []string{
	"notifications.notifications",
}

// sharedForbiddenTables forbids a shared cross-module links table (ADR-082):
// each module owns its own <schema>.links table instead of public.links.
var sharedForbiddenTables = []string{
	"public.links",
}

// TestCrossModuleSQLBoundary is the ADR-052 enforcement point: bounded modules
// do not name another module's tables (expenses vs inventory vs structure) and
// no module or migration creates a shared cross-module links table (ADR-082).
// Cross-module reads go through a Go port instead.
func TestCrossModuleSQLBoundary(t *testing.T) {
	allModuleTables := append(append([]string(nil), inventoryTables...), expensesTables...)
	for _, check := range []struct {
		dir       string
		forbidden []string
	}{
		{dir: "expenses", forbidden: append(append(append(append(append(append(append(append([]string(nil), inventoryTables...), structureTables...), partiesTables...), ratesTables...), salesTables...), discrepanciesTables...), notificationsTables...), sharedForbiddenTables...)},
		{dir: "inventory", forbidden: append(append(append(append(append(append(append([]string(nil), expensesTables...), structureTables...), partiesTables...), salesTables...), discrepanciesTables...), notificationsTables...), sharedForbiddenTables...)},
		{dir: "identity", forbidden: append(append(append(append(append([]string(nil), structureTables...), partiesTables...), salesTables...), discrepanciesTables...), notificationsTables...)},
		{dir: "provisioning", forbidden: append(append(append(append(append(append([]string(nil), structureTables...), partiesTables...), salesTables...), discrepanciesTables...), notificationsTables...), sharedForbiddenTables...)},
		{dir: "structure", forbidden: append(append(append(append(append(append([]string(nil), allModuleTables...), partiesTables...), salesTables...), discrepanciesTables...), notificationsTables...), sharedForbiddenTables...)},
		{dir: "parties", forbidden: append(append(append(append(append(append([]string(nil), allModuleTables...), structureTables...), salesTables...), discrepanciesTables...), notificationsTables...), sharedForbiddenTables...)},
		{dir: "sales", forbidden: append(append(append(append(append(append(append([]string(nil), allModuleTables...), structureTables...), partiesTables...), ratesTables...), discrepanciesTables...), notificationsTables...), sharedForbiddenTables...)},
		{dir: "discrepancies", forbidden: append(append(append(append(append(append([]string(nil), allModuleTables...), structureTables...), partiesTables...), salesTables...), notificationsTables...), sharedForbiddenTables...)},
		{dir: "notifications", forbidden: append(append(append(append(append(append([]string(nil), allModuleTables...), structureTables...), partiesTables...), salesTables...), discrepanciesTables...), sharedForbiddenTables...)},
		{dir: "people", forbidden: append(append(append(append(append([]string(nil), partiesTables...), salesTables...), discrepanciesTables...), notificationsTables...), sharedForbiddenTables...)},
		{dir: "metering", forbidden: append(append(append(append(append([]string(nil), partiesTables...), salesTables...), discrepanciesTables...), notificationsTables...), sharedForbiddenTables...)},
		{dir: "assets", forbidden: append(append(append(append(append(append(append(append([]string(nil), inventoryTables...), expensesTables...), ratesTables...), salesTables...), discrepanciesTables...), notificationsTables...), sharedForbiddenTables...), append(structureTables, partiesTables...)...)},
		{dir: "reports", forbidden: append(append(append(append(append(append(append(append([]string(nil), allModuleTables...), structureTables...), partiesTables...), ratesTables...), salesTables...), discrepanciesTables...), notificationsTables...), sharedForbiddenTables...)},
		{dir: "../platform/migrations", forbidden: sharedForbiddenTables},
		{dir: "storageobjects", forbidden: append(append(append([]string(nil), allModuleTables...), "branding.org_branding", "itemlogos.objects"), sharedForbiddenTables...)},
		{dir: "branding", forbidden: []string{"storageobjects.org_accounts", "storageobjects.objects", "itemlogos.objects"}},
		{dir: "itemlogos", forbidden: []string{"storageobjects.org_accounts", "storageobjects.objects", "inventory.items"}},
		{dir: "expenses", forbidden: []string{"storageobjects.org_accounts", "storageobjects.objects"}},
		{dir: "provisioning", forbidden: []string{"storageobjects.org_accounts", "storageobjects.objects"}},
	} {
		if err := checkDirectory(check.dir, check.forbidden); err != nil {
			t.Error(err)
		}
	}

	// Negative control: a deliberately cross-module query must be detected, so
	// the checker cannot pass by seeing nothing.
	if err := checkText("SELECT id FROM inventory.items WHERE org_id=$1", inventoryTables); err == nil {
		t.Fatal("cross-module boundary checker did not detect a dummy inventory reference")
	}
	if err := checkText("SELECT id FROM expenses.expense_lines WHERE org_id=$1", expensesTables); err == nil {
		t.Fatal("cross-module boundary checker did not detect a dummy receipts reference")
	}
	if err := checkText("SELECT id FROM structure.sites WHERE org_id=$1", structureTables); err == nil {
		t.Fatal("cross-module boundary checker did not detect a dummy structure reference")
	}
	if err := checkText("SELECT id FROM parties.parties WHERE org_id=$1", partiesTables); err == nil {
		t.Fatal("cross-module boundary checker did not detect a dummy parties reference")
	}
	if err := checkText("SELECT id FROM sales.channels WHERE org_id=$1", salesTables); err == nil {
		t.Fatal("cross-module boundary checker did not detect a dummy sales reference")
	}
	if err := checkText("SELECT id FROM discrepancies.discrepancies WHERE org_id=$1", discrepanciesTables); err == nil {
		t.Fatal("cross-module boundary checker did not detect a dummy discrepancies reference")
	}
	if err := checkText("SELECT id FROM notifications.notifications WHERE org_id=$1", notificationsTables); err == nil {
		t.Fatal("cross-module boundary checker did not detect a dummy notifications reference")
	}
	if err := checkText("SELECT id FROM public.links WHERE org_id=$1", sharedForbiddenTables); err == nil {
		t.Fatal("cross-module boundary checker did not detect a dummy shared public.links reference")
	}
}

func checkDirectory(dir string, forbidden []string) error {
	return filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		ext := filepath.Ext(path)
		if ext != ".go" && ext != ".sql" {
			return nil
		}
		contents, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := checkText(string(contents), forbidden); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		return nil
	})
}

func checkText(text string, forbidden []string) error {
	for _, table := range forbidden {
		if containsTableReference(text, table) {
			return fmt.Errorf("cross-module SQL reference %q is not allowed (ADR-052)", table)
		}
	}
	return nil
}

// containsTableReference detects schema.table SQL references while ignoring
// three-segment permission keys such as "structure.sites.read".
func containsTableReference(text, table string) bool {
	offset := 0
	for {
		idx := strings.Index(text[offset:], table)
		if idx < 0 {
			return false
		}
		after := offset + idx + len(table)
		if after >= len(text) || text[after] != '.' {
			return true
		}
		offset += idx + len(table)
	}
}
