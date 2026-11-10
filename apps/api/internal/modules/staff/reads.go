package staff

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// AuditReader reads cross-tenant audit entries via the console SECURITY DEFINER function.
type AuditReader interface {
	ListAudit(ctx context.Context, targetOrg *uuid.UUID, filterAction string, cursorBefore *time.Time, limit int) ([]AuditItemDTO, error)
}

// PostgresAuditReader implements AuditReader over sql.DB.
type PostgresAuditReader struct {
	db *sql.DB
}

func NewPostgresAuditReader(db *sql.DB) *PostgresAuditReader {
	return &PostgresAuditReader{db: db}
}

func (r *PostgresAuditReader) ListAudit(ctx context.Context, targetOrg *uuid.UUID, filterAction string, cursorBefore *time.Time, limit int) ([]AuditItemDTO, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, org_id, actor_subject, action, target_type, target_id, before, after, reason, created_at
		FROM identity.list_iam_audit($1, $2, $3, $4)`,
		targetOrg, filterAction, cursorBefore, limit)
	if err != nil {
		return nil, fmt.Errorf("list iam audit: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var items []AuditItemDTO
	for rows.Next() {
		var (
			item       AuditItemDTO
			beforeJSON []byte
			afterJSON  []byte
		)
		if err := rows.Scan(
			&item.ID,
			&item.OrgID,
			&item.ActorSubject,
			&item.Action,
			&item.TargetType,
			&item.TargetID,
			&beforeJSON,
			&afterJSON,
			&item.Reason,
			&item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan audit item: %w", err)
		}
		if len(beforeJSON) > 0 {
			_ = json.Unmarshal(beforeJSON, &item.Before)
		}
		if len(afterJSON) > 0 {
			_ = json.Unmarshal(afterJSON, &item.After)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
