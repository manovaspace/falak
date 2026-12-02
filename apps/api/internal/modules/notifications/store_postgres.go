package notifications

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// PostgresStore persists per-organization, per-subject notifications in PostgreSQL.
type PostgresStore struct {
	db *sql.DB
}

// NewPostgresStore constructs a PostgresStore backed by db.
func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

// Notify inserts one notification per unique non-empty recipient subject.
// If ctx already carries a transaction via database.WithTx, Notify reuses it;
// otherwise it opens and commits its own transaction.
func (s *PostgresStore) Notify(ctx context.Context, input CreateInput) (int, error) {
	if tx, ok := database.TxFrom(ctx); ok {
		return s.NotifyTx(ctx, tx, input)
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	inserted, err := s.NotifyTx(ctx, tx, input)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return inserted, nil
}

// NotifyTx inserts notifications inside an existing tenant-bound transaction.
func (s *PostgresStore) NotifyTx(ctx context.Context, tx *sql.Tx, input CreateInput) (int, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return 0, tenancy.ErrOrgRequired
	}
	if tx == nil {
		return 0, fmt.Errorf("%w: transaction is required", ErrInvalid)
	}
	kind := strings.TrimSpace(input.Kind)
	if kind == "" || len(kind) > 64 {
		return 0, fmt.Errorf("%w: kind must be 1 to 64 characters", ErrInvalid)
	}
	titleKey := strings.TrimSpace(input.TitleKey)
	if titleKey == "" || len(titleKey) > 128 {
		return 0, fmt.Errorf("%w: title_key must be 1 to 128 characters", ErrInvalid)
	}
	if input.Link != nil {
		if err := input.Link.Validate(); err != nil {
			return 0, fmt.Errorf("%w: link: %v", ErrInvalid, err)
		}
	}

	recipients := uniqueSubjects(input.RecipientSubjects)
	if len(recipients) == 0 {
		return 0, nil
	}

	paramsRaw := json.RawMessage(`{}`)
	if input.Params != nil {
		encoded, err := json.Marshal(input.Params)
		if err != nil {
			return 0, fmt.Errorf("%w: marshal params: %v", ErrInvalid, err)
		}
		paramsRaw = encoded
	}

	var linkModule, linkType sql.NullString
	var linkID uuid.NullUUID
	if input.Link != nil {
		linkModule = sql.NullString{String: input.Link.Module, Valid: true}
		linkType = sql.NullString{String: input.Link.Type, Valid: true}
		linkID = uuid.NullUUID{UUID: input.Link.ID, Valid: true}
	}

	var dedupKey sql.NullString
	if input.DedupKey != nil {
		trimmed := strings.TrimSpace(*input.DedupKey)
		if trimmed != "" {
			dedupKey = sql.NullString{String: trimmed, Valid: true}
		}
	}

	q := sqlcgen.New(tx)
	inserted := 0
	for _, recipient := range recipients {
		affected, err := q.InsertNotificationIdempotent(ctx, sqlcgen.InsertNotificationIdempotentParams{
			ID:               uuid.New(),
			OrgID:            orgID,
			RecipientSubject: recipient,
			Kind:             kind,
			TitleKey:         titleKey,
			Params:           paramsRaw,
			LinkModule:       linkModule,
			LinkType:         linkType,
			LinkID:           linkID,
			DedupKey:         dedupKey,
		})
		if err != nil {
			return 0, err
		}
		inserted += int(affected)
	}
	return inserted, nil
}

// List returns paginated notifications for subject in the context's organization,
// ordered unread-first and newest-first, together with total unread_count.
func (s *PostgresStore) List(ctx context.Context, subject string, filter ListFilter) (ListResult, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return ListResult{}, tenancy.ErrOrgRequired
	}
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return ListResult{}, fmt.Errorf("%w: recipient subject is required", ErrInvalid)
	}
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 {
		pageSize = pagination.DefaultPageSize
	}
	if pageSize > pagination.MaxPageSize {
		pageSize = pagination.MaxPageSize
	}
	offset := (page - 1) * pageSize

	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return ListResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	q := sqlcgen.New(tx)
	counts, err := q.CountNotifications(ctx, sqlcgen.CountNotificationsParams{
		OrgID:            orgID,
		RecipientSubject: subject,
		UnreadOnly:       filter.UnreadOnly,
	})
	if err != nil {
		return ListResult{}, err
	}

	rows, err := q.ListNotifications(ctx, sqlcgen.ListNotificationsParams{
		OrgID:            orgID,
		RecipientSubject: subject,
		Limit:            int32(pageSize), //nolint:gosec // bounded by pagination.MaxPageSize (100)
		Offset:           int32(offset),   //nolint:gosec // bounded by page validation
		UnreadOnly:       filter.UnreadOnly,
	})
	if err != nil {
		return ListResult{}, err
	}

	items := make([]Notification, 0, len(rows))
	for _, r := range rows {
		items = append(items, notificationFromRow(r))
	}
	return ListResult{
		Items:       items,
		Page:        page,
		PageSize:    pageSize,
		Total:       int(counts.Total),
		UnreadCount: int(counts.UnreadCount),
	}, nil
}

// UnreadCount returns the number of unread notifications for subject in the context's organization.
func (s *PostgresStore) UnreadCount(ctx context.Context, subject string) (int, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return 0, tenancy.ErrOrgRequired
	}
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return 0, fmt.Errorf("%w: recipient subject is required", ErrInvalid)
	}
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	n, err := sqlcgen.New(tx).CountUnreadNotifications(ctx, sqlcgen.CountUnreadNotificationsParams{
		OrgID:            orgID,
		RecipientSubject: subject,
	})
	if err != nil {
		return 0, err
	}
	return int(n), nil
}

// MarkRead marks a single notification read only when it belongs to subject in the context's organization.
func (s *PostgresStore) MarkRead(ctx context.Context, subject string, id uuid.UUID) (Notification, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return Notification{}, tenancy.ErrOrgRequired
	}
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return Notification{}, fmt.Errorf("%w: recipient subject is required", ErrInvalid)
	}
	if id == uuid.Nil {
		return Notification{}, ErrNotFound
	}

	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Notification{}, err
	}
	defer func() { _ = tx.Rollback() }()

	row, err := sqlcgen.New(tx).MarkNotificationRead(ctx, sqlcgen.MarkNotificationReadParams{
		OrgID:            orgID,
		RecipientSubject: subject,
		ID:               id,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Notification{}, ErrNotFound
		}
		return Notification{}, err
	}
	if err := tx.Commit(); err != nil {
		return Notification{}, err
	}
	return notificationFromRow(row), nil
}

// MarkAllRead marks all unread notifications for subject in the context's organization as read.
func (s *PostgresStore) MarkAllRead(ctx context.Context, subject string) (int, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return 0, tenancy.ErrOrgRequired
	}
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return 0, fmt.Errorf("%w: recipient subject is required", ErrInvalid)
	}

	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	affected, err := sqlcgen.New(tx).MarkAllNotificationsRead(ctx, sqlcgen.MarkAllNotificationsReadParams{
		OrgID:            orgID,
		RecipientSubject: subject,
	})
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return int(affected), nil
}

func uniqueSubjects(raw []string) []string {
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, s := range raw {
		trimmed := strings.TrimSpace(s)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	return out
}

func notificationFromRow(r sqlcgen.NotificationsNotification) Notification {
	params := map[string]any{}
	if len(r.Params) > 0 {
		_ = json.Unmarshal(r.Params, &params)
	}
	out := Notification{
		ID:               r.ID,
		OrgID:            r.OrgID,
		RecipientSubject: r.RecipientSubject,
		Kind:             r.Kind,
		TitleKey:         r.TitleKey,
		Params:           params,
		CreatedAt:        r.CreatedAt.UTC(),
	}
	if r.LinkModule.Valid && r.LinkType.Valid && r.LinkID.Valid {
		out.Link = &refs.Ref{
			Module: r.LinkModule.String,
			Type:   r.LinkType.String,
			ID:     r.LinkID.UUID,
		}
	}
	if r.DedupKey.Valid {
		v := r.DedupKey.String
		out.DedupKey = &v
	}
	if r.ReadAt.Valid {
		t := r.ReadAt.Time.UTC()
		out.ReadAt = &t
	}
	return out
}
