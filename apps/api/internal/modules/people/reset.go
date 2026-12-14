package people

import (
	"context"
	"database/sql"

	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ResetOrgData deletes all people state, work logs, rates, and payslips for the organization in ctx.
func ResetOrgData(ctx context.Context, tx *sql.Tx) error {
	return database.DeleteOrgRows(ctx, tx, tenancy.MustOrg(ctx),
		"people.payslip_advance_settlements",
		"people.payslip_revisions",
		"people.payslip_lines",
		"people.payslips",
		"people.work_logs",
		"people.engagement_rates",
		"people.employee_parties",
		"people.org_state",
	)
}
