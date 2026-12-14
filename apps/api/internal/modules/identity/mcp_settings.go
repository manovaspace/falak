package identity

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// MCPSettings configures organization-wide MCP write enablement and the
// organization monetary ceiling for delegated MCP write tools.
type MCPSettings struct {
	WritesEnabled            bool       `json:"writes_enabled"`
	MaxWriteAmountMinorUnits *int64     `json:"max_write_amount_minor_units"`
	UpdatedBy                string     `json:"updated_by,omitempty"`
	UpdatedAt                *time.Time `json:"updated_at,omitempty"`
}

// MCPSettingsReader reads organization-scoped MCP write settings.
type MCPSettingsReader interface {
	GetMCPSettings(ctx context.Context) (MCPSettings, error)
}

type mcpSettingsWriter interface {
	UpdateMCPSettings(ctx context.Context, writesEnabled bool, maxWriteAmountMinorUnits *int64, actor string) (MCPSettings, error)
}

type mcpSettingsBody struct {
	WritesEnabled            *bool           `json:"writes_enabled"`
	MaxWriteAmountMinorUnits json.RawMessage `json:"max_write_amount_minor_units"`
	Reason                   string          `json:"reason"`
}

// GetMCPSettings returns the caller organization's MCP write settings. When no
// row exists yet, it returns fail-closed defaults (writes_enabled = false).
func (s *PostgresAccessStore) GetMCPSettings(ctx context.Context) (MCPSettings, error) {
	org := orgID(ctx)
	if org == uuid.Nil {
		return MCPSettings{}, errors.New("organization context required")
	}
	tx, err := database.BeginTx(tenancy.WithOrg(ctx, org), s.db, nil)
	if err != nil {
		return MCPSettings{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var out MCPSettings
	var maxAmount sql.NullInt64
	var updatedBy string
	var updatedAt time.Time
	err = tx.QueryRowContext(ctx, `
		SELECT writes_enabled, max_write_amount_minor_units, updated_by, updated_at
		FROM identity.mcp_settings
		WHERE org_id = $1
	`, org).Scan(&out.WritesEnabled, &maxAmount, &updatedBy, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return MCPSettings{WritesEnabled: false}, nil
	}
	if err != nil {
		return MCPSettings{}, err
	}
	if maxAmount.Valid {
		v := maxAmount.Int64
		out.MaxWriteAmountMinorUnits = &v
	}
	out.UpdatedBy = updatedBy
	out.UpdatedAt = &updatedAt
	return out, nil
}

// UpdateMCPSettings upserts the organization's MCP write settings and records
// an iam_audit row in the same transaction.
func (s *PostgresAccessStore) UpdateMCPSettings(ctx context.Context, writesEnabled bool, maxWriteAmountMinorUnits *int64, actor string) (MCPSettings, error) {
	if maxWriteAmountMinorUnits != nil && *maxWriteAmountMinorUnits < 0 {
		return MCPSettings{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidAssignment, "max_write_amount_minor_units must be non-negative")
	}
	org := orgID(ctx)
	if org == uuid.Nil {
		return MCPSettings{}, errors.New("organization context required")
	}
	actor = strings.TrimSpace(actor)
	if actor == "" {
		actor = "system"
	}

	tx, err := database.BeginTx(tenancy.WithOrg(ctx, org), s.db, nil)
	if err != nil {
		return MCPSettings{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockIAMTx(ctx, tx, org); err != nil {
		return MCPSettings{}, err
	}

	var before MCPSettings
	var beforeMax sql.NullInt64
	err = tx.QueryRowContext(ctx, `
		SELECT writes_enabled, max_write_amount_minor_units
		FROM identity.mcp_settings
		WHERE org_id = $1
	`, org).Scan(&before.WritesEnabled, &beforeMax)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return MCPSettings{}, err
	}
	if beforeMax.Valid {
		v := beforeMax.Int64
		before.MaxWriteAmountMinorUnits = &v
	}

	var out MCPSettings
	var afterMax sql.NullInt64
	var updatedAt time.Time
	err = tx.QueryRowContext(ctx, `
		INSERT INTO identity.mcp_settings (org_id, writes_enabled, max_write_amount_minor_units, updated_by, updated_at)
		VALUES ($1, $2, $3, $4, now())
		ON CONFLICT (org_id) DO UPDATE SET
			writes_enabled = EXCLUDED.writes_enabled,
			max_write_amount_minor_units = EXCLUDED.max_write_amount_minor_units,
			updated_by = EXCLUDED.updated_by,
			updated_at = now()
		RETURNING writes_enabled, max_write_amount_minor_units, updated_by, updated_at
	`, org, writesEnabled, nullInt64FromPtr(maxWriteAmountMinorUnits), actor).Scan(
		&out.WritesEnabled,
		&afterMax,
		&out.UpdatedBy,
		&updatedAt,
	)
	if err != nil {
		return MCPSettings{}, err
	}
	if afterMax.Valid {
		v := afterMax.Int64
		out.MaxWriteAmountMinorUnits = &v
	}
	out.UpdatedAt = &updatedAt

	if err := InsertAuditTx(ctx, tx, org, AuditEntry{
		ActorSubject: actor,
		Action:       AuditActionMCPSettingsUpdated,
		TargetType:   "mcp_settings",
		TargetID:     org.String(),
		Before:       before,
		After: MCPSettings{
			WritesEnabled:            out.WritesEnabled,
			MaxWriteAmountMinorUnits: cloneInt64Ptr(out.MaxWriteAmountMinorUnits),
		},
	}); err != nil {
		return MCPSettings{}, err
	}
	if err := tx.Commit(); err != nil {
		return MCPSettings{}, err
	}
	return out, nil
}

// GetMCPSettings returns the caller organization's MCP write settings.
func (r Repository) GetMCPSettings(c fiber.Ctx) error {
	if reader, ok := r.Store.(MCPSettingsReader); ok {
		settings, err := reader.GetMCPSettings(c.Context())
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "Cannot load MCP settings.")
		}
		return c.JSON(settings)
	}
	return c.JSON(MCPSettings{WritesEnabled: false})
}

// UpdateMCPSettings updates the caller organization's MCP write settings.
func (r Repository) UpdateMCPSettings(c fiber.Ctx) error {
	raw := bytes.TrimSpace(c.Body())
	if len(raw) == 0 {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidAssignment, "The MCP settings body is invalid.")
	}
	var body mcpSettingsBody
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidAssignment, "The MCP settings body is invalid.")
	}
	if body.WritesEnabled == nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidAssignment, "writes_enabled is required")
	}

	var maxAmount *int64
	if len(bytes.TrimSpace(body.MaxWriteAmountMinorUnits)) > 0 {
		set, value, err := parseOneMaxAmount(body.MaxWriteAmountMinorUnits)
		if err != nil {
			return middleware.RespondFailure(c, err)
		}
		if set {
			maxAmount = value
		}
	}

	reason, err := normalizeAuditReason(body.Reason, false)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	writer, ok := r.Store.(mcpSettingsWriter)
	if !ok {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "Cannot update MCP settings.")
	}
	updated, err := writer.UpdateMCPSettings(withAuditReason(c.Context(), reason), *body.WritesEnabled, maxAmount, Subject(c))
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	return c.JSON(updated)
}
