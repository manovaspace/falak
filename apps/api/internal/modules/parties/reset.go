package parties

import (
	"context"
	"database/sql"

	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ResetOrgData deletes all parties, roles, payment details, and engagements for the organization in ctx.
func ResetOrgData(ctx context.Context, tx *sql.Tx) error {
	return database.DeleteOrgRows(ctx, tx, tenancy.MustOrg(ctx),
		"parties.party_revisions",
		"parties.engagements",
		"parties.party_payment_details",
		"parties.party_roles",
		"parties.parties",
	)
}
