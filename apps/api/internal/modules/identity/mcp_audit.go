package identity

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/orbit-auth/tenancy"
)

const (
	MCPAuditDecisionAllowed = "allowed"
	MCPAuditDecisionDenied  = "denied"
)

// MCPAuditEntry records one delegated MCP tool invocation (allowed or denied)
// without persisting raw arguments, secrets, or PII.
type MCPAuditEntry struct {
	ID                 uuid.UUID `json:"id"`
	OrgID              uuid.UUID `json:"org_id"`
	Subject            string    `json:"subject"`
	ClientID           string    `json:"client_id"`
	ConnectionID       string    `json:"connection_id"`
	ToolName           string    `json:"tool_name"`
	ArgumentsDigest    string    `json:"arguments_digest"`
	Scopes             []string  `json:"scopes"`
	Decision           string    `json:"decision"`
	DenyReason         string    `json:"deny_reason,omitempty"`
	UnmaskedCategories []string  `json:"unmasked_categories"`
	RowCount           int       `json:"row_count"`
	DurationMS         int       `json:"duration_ms"`
	EntityType         string    `json:"entity_type,omitempty"`
	EntityID           string    `json:"entity_id,omitempty"`
	IdempotencyKey     string    `json:"idempotency_key,omitempty"`
	ConfirmationRef    string    `json:"confirmation_ref,omitempty"`
	AmountMinorUnits   *int64    `json:"amount_minor_units,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
}

// MCPAuditQuery filters and paginates GET /api/v1/iam/mcp-audit.
type MCPAuditQuery struct {
	Decision string
	Subject  string
	ToolName string
	Cursor   *AuditCursor
	PageSize int
	Offset   int
}

// MCPAuditPage matches the organization's paginated audit envelope.
type MCPAuditPage struct {
	Items      []MCPAuditEntry `json:"items"`
	Page       int             `json:"page"`
	PageSize   int             `json:"page_size"`
	Total      int             `json:"total"`
	NextCursor string          `json:"next_cursor,omitempty"`
}

// MCPAuditRecorder persists append-only identity.mcp_audit rows.
type MCPAuditRecorder interface {
	RecordMCPAudit(ctx context.Context, orgID uuid.UUID, entry MCPAuditEntry) error
}

// MCPAuditReader lists organization-scoped MCP audit entries.
type MCPAuditReader interface {
	ListMCPAuditEntries(ctx context.Context, query MCPAuditQuery) ([]MCPAuditEntry, int, error)
}

// CanonicalArgumentsDigest returns the SHA-256 hex digest of canonical JSON
// encoding of tool arguments so audit logs never contain raw arguments or PII.
func CanonicalArgumentsDigest(args any) string {
	raw, err := json.Marshal(args)
	if err != nil {
		raw = []byte("{}")
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// RecordMCPAudit writes one append-only MCP audit row inside an org RLS tx.
func (s *PostgresAccessStore) RecordMCPAudit(ctx context.Context, orgID uuid.UUID, entry MCPAuditEntry) error {
	if s == nil || s.db == nil {
		return nil
	}
	decision := entry.Decision
	if decision != MCPAuditDecisionAllowed && decision != MCPAuditDecisionDenied {
		decision = MCPAuditDecisionDenied
	}
	scopes := entry.Scopes
	if scopes == nil {
		scopes = []string{}
	}
	unmasked := entry.UnmaskedCategories
	if unmasked == nil {
		unmasked = []string{}
	}
	tx, err := database.BeginTx(tenancy.WithOrg(ctx, orgID), s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO identity.mcp_audit (
			org_id, subject, client_id, connection_id, tool_name,
			arguments_digest, scopes, decision, deny_reason,
			unmasked_categories, row_count, duration_ms,
			entity_type, entity_id, idempotency_key, confirmation_ref, amount_minor_units
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
	`,
		orgID,
		entry.Subject,
		entry.ClientID,
		entry.ConnectionID,
		entry.ToolName,
		entry.ArgumentsDigest,
		scopes,
		decision,
		entry.DenyReason,
		unmasked,
		entry.RowCount,
		entry.DurationMS,
		entry.EntityType,
		entry.EntityID,
		entry.IdempotencyKey,
		entry.ConfirmationRef,
		entry.AmountMinorUnits,
	)
	if err != nil {
		return err
	}
	return tx.Commit()
}

// ListMCPAuditEntries returns one page of identity.mcp_audit, newest first.
func (s *PostgresAccessStore) ListMCPAuditEntries(ctx context.Context, query MCPAuditQuery) ([]MCPAuditEntry, int, error) {
	if query.PageSize <= 0 {
		query.PageSize = 50
	}
	org := orgID(ctx)
	filters := []string{"org_id = $1"}
	args := []any{org}
	if query.Decision != "" {
		args = append(args, query.Decision)
		filters = append(filters, fmt.Sprintf("decision = $%d", len(args)))
	}
	if query.Subject != "" {
		args = append(args, query.Subject)
		filters = append(filters, fmt.Sprintf("subject = $%d", len(args)))
	}
	if query.ToolName != "" {
		args = append(args, query.ToolName)
		filters = append(filters, fmt.Sprintf("tool_name = $%d", len(args)))
	}
	where := strings.Join(filters, " AND ")

	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM identity.mcp_audit WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	if query.Cursor != nil {
		args = append(args, query.Cursor.CreatedAt, query.Cursor.ID)
		filters = append(filters, fmt.Sprintf("(created_at, id) < ($%d, $%d)", len(args)-1, len(args)))
		where = strings.Join(filters, " AND ")
	}
	args = append(args, query.PageSize+1)
	limitParam := len(args)
	listQuery := `SELECT id, org_id, subject, client_id, connection_id, tool_name,
		arguments_digest, scopes, decision, deny_reason, unmasked_categories,
		row_count, duration_ms, entity_type, entity_id, idempotency_key, confirmation_ref,
		amount_minor_units, created_at
		FROM identity.mcp_audit WHERE ` + where + `
		ORDER BY created_at DESC, id DESC LIMIT $` + fmt.Sprint(limitParam)
	if query.Cursor == nil && query.Offset > 0 {
		args = append(args, query.Offset)
		listQuery += ` OFFSET $` + fmt.Sprint(len(args))
	}

	rows, err := s.db.QueryContext(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	m := pgtype.NewMap()
	entries := make([]MCPAuditEntry, 0)
	for rows.Next() {
		var entry MCPAuditEntry
		var scopes, unmasked []string
		if err := rows.Scan(
			&entry.ID,
			&entry.OrgID,
			&entry.Subject,
			&entry.ClientID,
			&entry.ConnectionID,
			&entry.ToolName,
			&entry.ArgumentsDigest,
			m.SQLScanner(&scopes),
			&entry.Decision,
			&entry.DenyReason,
			m.SQLScanner(&unmasked),
			&entry.RowCount,
			&entry.DurationMS,
			&entry.EntityType,
			&entry.EntityID,
			&entry.IdempotencyKey,
			&entry.ConfirmationRef,
			&entry.AmountMinorUnits,
			&entry.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		if scopes == nil {
			scopes = []string{}
		}
		if unmasked == nil {
			unmasked = []string{}
		}
		entry.Scopes = scopes
		entry.UnmaskedCategories = unmasked
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return entries, total, nil
}

// ListMCPAudit returns one page of the caller organization's MCP tool call audit.
func (r Repository) ListMCPAudit(c fiber.Ctx) error {
	if r.MCPAudit == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "MCP audit store is unavailable")
	}
	cursor, err := ParseAuditCursor(c.Query("cursor"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidCursor, "cursor is invalid")
	}
	decision := strings.TrimSpace(c.Query("decision"))
	if decision != "" && decision != MCPAuditDecisionAllowed && decision != MCPAuditDecisionDenied {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidAction, "decision must be allowed or denied")
	}
	subject := strings.TrimSpace(c.Query("subject"))
	if len(subject) > 256 {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidSubject, "subject must be at most 256 characters")
	}
	toolName := strings.TrimSpace(c.Query("tool_name"))
	if len(toolName) > 64 {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidAction, "tool_name must be at most 64 characters")
	}
	page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidPagination, err.Error())
	}
	query := MCPAuditQuery{
		Decision: decision,
		Subject:  subject,
		ToolName: toolName,
		Cursor:   cursor,
		PageSize: page.PageSize,
	}
	if cursor == nil {
		query.Offset = page.Offset()
	}
	entries, total, err := r.MCPAudit.ListMCPAuditEntries(c.Context(), query)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list MCP audit")
	}
	hasMore := len(entries) > page.PageSize
	if hasMore {
		entries = entries[:page.PageSize]
	}
	if entries == nil {
		entries = []MCPAuditEntry{}
	}
	result := MCPAuditPage{Items: entries, Page: page.Page, PageSize: page.PageSize, Total: total}
	if hasMore {
		last := entries[len(entries)-1]
		result.NextCursor = EncodeAuditCursor(AuditCursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	return c.JSON(result)
}
