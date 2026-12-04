package expenses

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ErrOffboardingItemNotFound reports that a petty-cash account or draft does not
// exist as an open offboarding item for the source member.
var ErrOffboardingItemNotFound = errors.New("offboarding item not found")

// OffboardingPettyCashAccount describes an active petty-cash account held by a member.
type OffboardingPettyCashAccount struct {
	ID                uuid.UUID  `json:"id"`
	Label             string     `json:"label"`
	Currency          string     `json:"currency"`
	SiteID            *uuid.UUID `json:"site_id,omitempty"`
	BalanceMinorUnits int64      `json:"balance_minor_units"`
}

// OffboardingDraft describes an open expense draft owned by a member.
type OffboardingDraft struct {
	ID            uuid.UUID  `json:"id"`
	Title         *string    `json:"title,omitempty"`
	SiteID        *uuid.UUID `json:"site_id,omitempty"`
	EnteredAmount *string    `json:"entered_amount,omitempty"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// ListMemberPettyCashAccounts returns all active petty-cash accounts whose
// holder_party_id matches partyID, hydrated with derived balances.
func (s *PostgresStore) ListMemberPettyCashAccounts(ctx context.Context, partyID uuid.UUID) ([]OffboardingPettyCashAccount, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("postgres expenses store not initialized")
	}
	if partyID == uuid.Nil {
		return []OffboardingPettyCashAccount{}, nil
	}
	orgID := tenancy.MustOrg(ctx)
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, label, currency, site_id
		FROM expenses.accounts
		WHERE org_id = $1
		  AND kind = $2
		  AND is_active = true
		  AND holder_party_id = $3
		ORDER BY label, id
	`, orgID, string(KindPettyCash), partyID)
	if err != nil {
		return nil, fmt.Errorf("list member petty cash accounts: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]OffboardingPettyCashAccount, 0)
	ids := make([]uuid.UUID, 0)
	for rows.Next() {
		var (
			item   OffboardingPettyCashAccount
			siteID uuid.NullUUID
		)
		if err := rows.Scan(&item.ID, &item.Label, &item.Currency, &siteID); err != nil {
			return nil, fmt.Errorf("scan member petty cash account: %w", err)
		}
		if siteID.Valid {
			id := siteID.UUID
			item.SiteID = &id
		}
		items = append(items, item)
		ids = append(ids, item.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate member petty cash accounts: %w", err)
	}
	if len(ids) == 0 {
		return items, nil
	}
	movementsByID, err := s.ListAccountsMovements(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("load petty cash movements: %w", err)
	}
	for i := range items {
		items[i].BalanceMinorUnits = DeriveBalance(0, movementsByID[items[i].ID])
	}
	return items, nil
}

// HandoverPettyCashAccount reassigns an active petty-cash account from
// fromPartyID to toPartyID and records an account.updated entry in expense_audit.
func (s *PostgresStore) HandoverPettyCashAccount(ctx context.Context, accountID, fromPartyID, toPartyID uuid.UUID, actor string) error {
	if s == nil || s.db == nil {
		return errors.New("postgres expenses store not initialized")
	}
	if accountID == uuid.Nil || fromPartyID == uuid.Nil || toPartyID == uuid.Nil {
		return ErrOffboardingItemNotFound
	}
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return fmt.Errorf("begin petty cash handover tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var (
		label         string
		kind          string
		currency      string
		isActive      bool
		holderPartyID uuid.NullUUID
		siteID        uuid.NullUUID
	)
	err = tx.QueryRowContext(ctx, `
		SELECT label, kind, currency, is_active, holder_party_id, site_id
		FROM expenses.accounts
		WHERE org_id = $1 AND id = $2
		FOR UPDATE
	`, orgID, accountID).Scan(&label, &kind, &currency, &isActive, &holderPartyID, &siteID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrOffboardingItemNotFound
	}
	if err != nil {
		return fmt.Errorf("lock petty cash account: %w", err)
	}
	if !isActive || kind != string(KindPettyCash) || !holderPartyID.Valid || holderPartyID.UUID != fromPartyID {
		return ErrOffboardingItemNotFound
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE expenses.accounts
		SET holder_party_id = $3, updated_at = now()
		WHERE org_id = $1 AND id = $2
	`, orgID, accountID, toPartyID); err != nil {
		return fmt.Errorf("update petty cash holder: %w", err)
	}

	beforeJSON, err := json.Marshal(map[string]any{
		"label":           label,
		"kind":            kind,
		"currency":        currency,
		"site_id":         nullableUUIDPtr(siteID),
		"holder_party_id": fromPartyID.String(),
	})
	if err != nil {
		return err
	}
	afterJSON, err := json.Marshal(map[string]any{
		"label":           label,
		"kind":            kind,
		"currency":        currency,
		"site_id":         nullableUUIDPtr(siteID),
		"holder_party_id": toPartyID.String(),
	})
	if err != nil {
		return err
	}
	if err := s.queries.WithTx(tx).InsertMoneyAccountAudit(ctx, sqlcgen.InsertMoneyAccountAuditParams{
		OrgID:        orgID,
		ActorSubject: normalizeAuditActor(actor),
		Action:       "account.updated",
		TargetID:     accountID,
		Before:       sql.NullString{String: string(beforeJSON), Valid: true},
		After:        sql.NullString{String: string(afterJSON), Valid: true},
	}); err != nil {
		return fmt.Errorf("audit petty cash handover: %w", err)
	}
	return tx.Commit()
}

// ListMemberOpenDrafts returns all unposted bill drafts owned by subject. Asset
// disposal drafts (type 'in') are not bill drafts and are not listed.
func (s *PostgresStore) ListMemberOpenDrafts(ctx context.Context, subject string) ([]OffboardingDraft, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("postgres expenses store not initialized")
	}
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return []OffboardingDraft{}, nil
	}
	orgID := tenancy.MustOrg(ctx)
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, title, site_id, entered_amount::text, updated_at
		FROM expenses.expenses
		WHERE org_id = $1
		  AND record_status = 'draft'
		  AND type = 'out'
		  AND uploader_subject = $2
		ORDER BY updated_at DESC, id
	`, orgID, subject)
	if err != nil {
		return nil, fmt.Errorf("list member open drafts: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]OffboardingDraft, 0)
	for rows.Next() {
		var (
			item          OffboardingDraft
			title         sql.NullString
			siteID        uuid.NullUUID
			enteredAmount sql.NullString
		)
		if err := rows.Scan(&item.ID, &title, &siteID, &enteredAmount, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan member open draft: %w", err)
		}
		if title.Valid {
			v := title.String
			item.Title = &v
		}
		if siteID.Valid {
			v := siteID.UUID
			item.SiteID = &v
		}
		if enteredAmount.Valid {
			v := enteredAmount.String
			item.EnteredAmount = &v
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate member open drafts: %w", err)
	}
	return items, nil
}

// HandoverDraft transfers ownership (uploader_subject) of an open bill draft to
// toSubject. Asset disposal drafts (type 'in') are refused with
// ErrOffboardingItemNotFound, the same as any item that is not an open offboarding item.
func (s *PostgresStore) HandoverDraft(ctx context.Context, draftID uuid.UUID, fromSubject, toSubject, _ string) error {
	if s == nil || s.db == nil {
		return errors.New("postgres expenses store not initialized")
	}
	fromSubject = strings.TrimSpace(fromSubject)
	toSubject = strings.TrimSpace(toSubject)
	if draftID == uuid.Nil || fromSubject == "" || toSubject == "" {
		return ErrOffboardingItemNotFound
	}
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return fmt.Errorf("begin draft handover tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var (
		recordStatus string
		draftType    string
		uploader     sql.NullString
	)
	err = tx.QueryRowContext(ctx, `
		SELECT record_status, type, uploader_subject
		FROM expenses.expenses
		WHERE org_id = $1 AND id = $2
		FOR UPDATE
	`, orgID, draftID).Scan(&recordStatus, &draftType, &uploader)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrOffboardingItemNotFound
	}
	if err != nil {
		return fmt.Errorf("lock draft: %w", err)
	}
	if recordStatus != "draft" || draftType != "out" || !uploader.Valid || uploader.String != fromSubject {
		return ErrOffboardingItemNotFound
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE expenses.expenses
		SET uploader_subject = $3, updated_at = now()
		WHERE org_id = $1 AND id = $2
	`, orgID, draftID, toSubject); err != nil {
		return fmt.Errorf("update draft owner: %w", err)
	}
	return tx.Commit()
}

func nullableUUIDPtr(id uuid.NullUUID) *string {
	if !id.Valid {
		return nil
	}
	v := id.UUID.String()
	return &v
}
