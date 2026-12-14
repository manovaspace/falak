package expenses

import (
	"context"
	"database/sql"

	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ResetOrgData deletes all expense entries, payments, cheques, accounts, and
// org-scoped categories for the organization in ctx.
func ResetOrgData(ctx context.Context, tx *sql.Tx) error {
	return database.DeleteOrgRows(ctx, tx, tenancy.MustOrg(ctx),
		"expenses.valuations",
		"expenses.attachments",
		"expenses.payment_allocations",
		"expenses.entry_allocations",
		"expenses.receive_allocations",
		"expenses.expense_payments",
		"expenses.payments",
		"expenses.expense_lines",
		"expenses.reconciliations",
		"expenses.cheque_events",
		"expenses.cheques",
		"expenses.cheque_books",
		"expenses.unbilled_receipt_lines",
		"expenses.unbilled_receipts",
		"expenses.voided_receipts",
		"expenses.receipt_links",
		"expenses.asset_disposal_tombstones",
		"expenses.credit_allocations",
		"expenses.entry_installments",
		"expenses.expense_revisions",
		"expenses.expense_audit",
		"expenses.wizard_operations",
		"expenses.processed_events",
		"expenses.expenses",
		"expenses.providers",
		"expenses.accounts",
		"expenses.org_valuation_units",
		"expenses.org_field_configs",
		"expenses.expense_categories",
	)
}
