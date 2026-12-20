package identity

import (
	"context"
	"database/sql"

	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ActiveMemberName is a minimal identity row for cross-module assignee picking
// and display without requiring IAM permissions.
type ActiveMemberName struct {
	Subject     string
	DisplayName string
}

// ListActiveMemberNames returns active org members (subjects with role assignments)
// and their display names inside an RLS-scoped read transaction.
func ListActiveMemberNames(ctx context.Context, db *sql.DB) ([]ActiveMemberName, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return []ActiveMemberName{}, nil
	}
	tx, err := database.BeginTx(ctx, db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := tx.QueryContext(ctx, `
		SELECT DISTINCT ra.subject, COALESCE(NULLIF(btrim(a.display_name), ''), ra.subject) AS display_name
		FROM identity.role_assignments ra
		LEFT JOIN identity.access_subjects a
		  ON a.org_id = ra.org_id AND a.subject_id = ra.subject
		WHERE ra.org_id = $1
		ORDER BY display_name ASC`, orgID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make([]ActiveMemberName, 0)
	for rows.Next() {
		var item ActiveMemberName
		if err := rows.Scan(&item.Subject, &item.DisplayName); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
