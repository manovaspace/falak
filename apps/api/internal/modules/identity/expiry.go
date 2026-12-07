package identity

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// AssignmentExpirer marks newly expired assignments as audited across
// organizations.
type AssignmentExpirer interface {
	ExpireAssignments(ctx context.Context, asOf time.Time) (int, error)
}

// ExpireAssignments finds every role assignment across all organizations whose
// expires_at <= asOf and expired_audited_at IS NULL, stamps expired_audited_at,
// and writes exactly one assignment.expired audit row per newly expired
// assignment. Re-running with the same or later asOf is idempotent.
func (s *PostgresAccessStore) ExpireAssignments(ctx context.Context, asOf time.Time) (int, error) {
	orgs, err := identityOrganizations(ctx, s.db)
	if err != nil {
		return 0, err
	}
	asOf = asOf.UTC()
	total := 0
	for _, org := range orgs {
		count, err := s.expireOrgAssignments(ctx, org, asOf)
		if err != nil {
			return total, err
		}
		total += count
	}
	return total, nil
}

func (s *PostgresAccessStore) expireOrgAssignments(ctx context.Context, org uuid.UUID, asOf time.Time) (int, error) {
	orgCtx := tenancy.WithOrg(ctx, org)
	tx, err := database.BeginTx(orgCtx, s.db, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockIAMTx(orgCtx, tx, org); err != nil {
		return 0, err
	}

	rows, err := tx.QueryContext(orgCtx, `
		UPDATE identity.role_assignments
		SET expired_audited_at = $3
		WHERE org_id = $1
		  AND expires_at IS NOT NULL
		  AND expires_at <= $2
		  AND expired_audited_at IS NULL
		RETURNING id, subject, role_key, scope_type, scope_id, expires_at, max_amount_minor_units, max_amount_source`,
		org, asOf, asOf,
	)
	if err != nil {
		return 0, err
	}
	var expired []AssignmentEntry
	for rows.Next() {
		var entry AssignmentEntry
		var exp sql.NullTime
		var maxAmt sql.NullString
		if err := rows.Scan(&entry.ID, &entry.Subject, &entry.Role, &entry.ScopeType, &entry.ScopeID, &exp, &maxAmt, &entry.MaxAmountSource); err != nil {
			_ = rows.Close()
			return 0, err
		}
		entry.ExpiresAt = ptrFromNullTime(exp)
		entry.MaxAmountMinorUnits = ptrFromNullInt64String(maxAmt)
		expired = append(expired, entry)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return 0, err
	}
	_ = rows.Close()

	for _, entry := range expired {
		if err := InsertAuditTx(orgCtx, tx, org, AuditEntry{
			ActorSubject: AuditActorSystemExpiry,
			Action:       AuditActionAssignmentExpired,
			TargetType:   "assignment",
			TargetID:     entry.ID.String(),
			Before:       entry,
			Reason:       "expired",
		}); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(expired), nil
}

// ExpiryRunner executes ExpireAssignments immediately at startup and then on a
// fixed interval until its context is canceled (mirroring platform/rates.Runner).
type ExpiryRunner struct {
	expirer  AssignmentExpirer
	interval time.Duration
	now      func() time.Time
	logger   *slog.Logger
}

// NewExpiryRunner builds a daily assignment expiry runner. Non-positive
// intervals default to 24 hours.
func NewExpiryRunner(expirer AssignmentExpirer, interval time.Duration, logger *slog.Logger) *ExpiryRunner {
	if interval <= 0 {
		interval = 24 * time.Hour
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &ExpiryRunner{
		expirer:  expirer,
		interval: interval,
		now:      time.Now,
		logger:   logger,
	}
}

// RunOnce runs one expiry sweep at the runner's current clock time.
func (r *ExpiryRunner) RunOnce(ctx context.Context) (int, error) {
	if r.expirer == nil {
		return 0, nil
	}
	clock := time.Now
	if r.now != nil {
		clock = r.now
	}
	return r.expirer.ExpireAssignments(ctx, clock().UTC())
}

// Run executes one initial sweep and then ticks every interval until ctx ends.
func (r *ExpiryRunner) Run(ctx context.Context) {
	r.tick(ctx)
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.tick(ctx)
		}
	}
}

func (r *ExpiryRunner) tick(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	expired, err := r.RunOnce(ctx)
	if err != nil {
		r.logger.Warn("assignment expiry sweep failed", "error", err.Error())
		return
	}
	if expired > 0 {
		r.logger.Info("assignment expiry sweep audited expired assignments", "count", expired)
	}
}
