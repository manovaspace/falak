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
}

var expensesTables = []string{
	"expenses.expenses",
	"expenses.expense_lines",
	"expenses.expense_categories",
	"expenses.expense_payments",
	"expenses.currencies",
	"expenses.currency_denominations",
	"expenses.exchange_rates",
	"expenses.org_field_configs",
}

// TestCrossModuleSQLBoundary is the ADR-052 enforcement point: expenses may not
// name an inventory table and inventory may not name an expenses table. Cross-
// module reads go through a Go port instead.
func TestCrossModuleSQLBoundary(t *testing.T) {
	for _, check := range []struct {
		dir       string
		forbidden []string
	}{
		{dir: "expenses", forbidden: inventoryTables},
		{dir: "inventory", forbidden: expensesTables},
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
		if strings.Contains(text, table) {
			return fmt.Errorf("cross-module SQL reference %q is not allowed (ADR-052)", table)
		}
	}
	return nil
}
