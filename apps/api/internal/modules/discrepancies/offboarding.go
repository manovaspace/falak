package discrepancies

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ErrOffboardingItemNotFound reports that a discrepancy does not exist as an
// open offboarding item assigned to the source member.
var ErrOffboardingItemNotFound = errors.New("offboarding discrepancy not found")

// OffboardingDiscrepancy summarizes an open discrepancy assigned to a member.
type OffboardingDiscrepancy struct {
	ID           uuid.UUID  `json:"id"`
	Kind         Kind       `json:"kind"`
	SiteID       *uuid.UUID `json:"site_id,omitempty"`
	AssignedRole string     `json:"assigned_role"`
	Difference   string     `json:"difference"`
	Unit         string     `json:"unit"`
	DetectedAt   time.Time  `json:"detected_at"`
}

// ListMemberOpenDiscrepancies returns all open discrepancies assigned directly
// to subject inside the active organization.
func (s *PostgresStore) ListMemberOpenDiscrepancies(ctx context.Context, subject string) ([]OffboardingDiscrepancy, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("postgres discrepancy store not initialized")
	}
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return nil, tenancy.ErrOrgRequired
	}
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return []OffboardingDiscrepancy{}, nil
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, kind, site_id, assigned_role, difference::text, unit, detected_at
		FROM discrepancies.discrepancies
		WHERE org_id = $1
		  AND status = 'open'
		  AND assignee_subject = $2
		ORDER BY detected_at DESC, id
	`, orgID, subject)
	if err != nil {
		return nil, fmt.Errorf("list member open discrepancies: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]OffboardingDiscrepancy, 0)
	for rows.Next() {
		var (
			item   OffboardingDiscrepancy
			kind   string
			siteID uuid.NullUUID
		)
		if err := rows.Scan(&item.ID, &kind, &siteID, &item.AssignedRole, &item.Difference, &item.Unit, &item.DetectedAt); err != nil {
			return nil, fmt.Errorf("scan member open discrepancy: %w", err)
		}
		item.Kind = Kind(kind)
		if siteID.Valid {
			v := siteID.UUID
			item.SiteID = &v
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate member open discrepancies: %w", err)
	}
	return items, nil
}

// HandoverDiscrepancy reassigns an open discrepancy from fromSubject to toSubject
// and emits the standard discrepancy_assigned notification to the new assignee.
func (s *PostgresStore) HandoverDiscrepancy(ctx context.Context, id uuid.UUID, fromSubject, toSubject string) error {
	if s == nil || s.db == nil {
		return errors.New("postgres discrepancy store not initialized")
	}
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return tenancy.ErrOrgRequired
	}
	fromSubject = strings.TrimSpace(fromSubject)
	toSubject = strings.TrimSpace(toSubject)
	if id == uuid.Nil || fromSubject == "" || toSubject == "" {
		return ErrOffboardingItemNotFound
	}

	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return fmt.Errorf("begin discrepancy handover tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	q := sqlcgen.New(tx)
	current, err := q.GetDiscrepancyForUpdate(ctx, sqlcgen.GetDiscrepancyForUpdateParams{
		OrgID: orgID,
		ID:    id,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return ErrOffboardingItemNotFound
	}
	if err != nil {
		return fmt.Errorf("lock discrepancy: %w", err)
	}
	if current.Status != string(StatusOpen) || !current.AssigneeSubject.Valid || current.AssigneeSubject.String != fromSubject {
		return ErrOffboardingItemNotFound
	}

	updated, err := q.ReassignDiscrepancy(ctx, sqlcgen.ReassignDiscrepancyParams{
		OrgID:           orgID,
		ID:              id,
		AssigneeSubject: sql.NullString{String: toSubject, Valid: true},
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrOffboardingItemNotFound
		}
		return fmt.Errorf("reassign discrepancy: %w", err)
	}

	if _, err := q.InsertDiscrepancyHistory(ctx, sqlcgen.InsertDiscrepancyHistoryParams{
		ID:                      uuid.New(),
		OrgID:                   orgID,
		DiscrepancyID:           id,
		EventKind:               string(HistoryEventReassigned),
		ActorSubject:            sql.NullString{String: fromSubject, Valid: true},
		PreviousAssignedRole:    sql.NullString{String: current.AssignedRole, Valid: true},
		NewAssignedRole:         sql.NullString{String: updated.AssignedRole, Valid: true},
		PreviousAssigneeSubject: current.AssigneeSubject,
		NewAssigneeSubject:      updated.AssigneeSubject,
	}); err != nil {
		return fmt.Errorf("record discrepancy handover history: %w", err)
	}

	out := discrepancyFromRow(
		updated.ID, updated.OrgID, updated.SiteID, updated.Kind, updated.Status,
		updated.Expected, updated.Actual, updated.Difference, updated.Unit,
		updated.DetectedAt, updated.AssignedRole, updated.AssigneeSubject, updated.DueOn,
		updated.ResolutionKind, updated.ResolutionNote, updated.ResolvedBySubject, updated.ResolvedAt,
		updated.CreatedAt, updated.UpdatedAt,
	)
	items := []Discrepancy{out}
	if err := hydrateRefsTx(ctx, q, orgID, items); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if _, err := s.notifyDiscrepancy(ctx, items[0], "discrepancy_assigned", "notifications.discrepancy.assigned", true, nil); err != nil {
		return err
	}
	return nil
}
