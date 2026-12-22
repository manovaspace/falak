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
	rows, err := s.queries.ListActivePettyCashByHolder(ctx, sqlcgen.ListActivePettyCashByHolderParams{
		OrgID: orgID, Kind: string(KindPettyCash), HolderPartyID: uuid.NullUUID{UUID: partyID, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("list member petty cash accounts: %w", err)
	}

	items := make([]OffboardingPettyCashAccount, 0, len(rows))
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		item := OffboardingPettyCashAccount{
			ID:       row.ID,
			Label:    row.Label,
			Currency: row.Currency,
		}
		if row.SiteID.Valid {
			id := row.SiteID.UUID
			item.SiteID = &id
		}
		items = append(items, item)
		ids = append(ids, item.ID)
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

	queries := sqlcgen.New(tx)
	row, err := queries.GetAccountForOffboardingHandover(ctx, sqlcgen.GetAccountForOffboardingHandoverParams{
		OrgID: orgID, ID: accountID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return ErrOffboardingItemNotFound
	}
	if err != nil {
		return fmt.Errorf("lock petty cash account: %w", err)
	}
	if !row.IsActive || (row.Kind != string(KindPettyCash) && !row.IsPettyCash) || !row.HolderPartyID.Valid || row.HolderPartyID.UUID != fromPartyID {
		return ErrOffboardingItemNotFound
	}

	if err := queries.UpdateAccountHolderParty(ctx, sqlcgen.UpdateAccountHolderPartyParams{
		OrgID: orgID, ID: accountID, HolderPartyID: uuid.NullUUID{UUID: toPartyID, Valid: true},
	}); err != nil {
		return fmt.Errorf("update petty cash holder: %w", err)
	}

	beforeJSON, err := json.Marshal(map[string]any{
		"label":           row.Label,
		"kind":            row.Kind,
		"currency":        row.Currency,
		"site_id":         nullableUUIDPtr(row.SiteID),
		"holder_party_id": fromPartyID.String(),
	})
	if err != nil {
		return err
	}
	afterJSON, err := json.Marshal(map[string]any{
		"label":           row.Label,
		"kind":            row.Kind,
		"currency":        row.Currency,
		"site_id":         nullableUUIDPtr(row.SiteID),
		"holder_party_id": toPartyID.String(),
	})
	if err != nil {
		return err
	}
	if err := queries.InsertMoneyAccountAudit(ctx, sqlcgen.InsertMoneyAccountAuditParams{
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
	rows, err := s.queries.ListOpenOutDraftsByUploader(ctx, sqlcgen.ListOpenOutDraftsByUploaderParams{
		OrgID: orgID, UploaderSubject: subject,
	})
	if err != nil {
		return nil, fmt.Errorf("list member open drafts: %w", err)
	}

	items := make([]OffboardingDraft, 0, len(rows))
	for _, row := range rows {
		item := OffboardingDraft{ID: row.ID, UpdatedAt: row.UpdatedAt}
		if row.Title.Valid {
			v := row.Title.String
			item.Title = &v
		}
		if row.SiteID.Valid {
			v := row.SiteID.UUID
			item.SiteID = &v
		}
		if row.EnteredAmount != "" {
			v := row.EnteredAmount
			item.EnteredAmount = &v
		}
		items = append(items, item)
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

	queries := sqlcgen.New(tx)
	row, err := queries.GetDraftForOffboardingHandover(ctx, sqlcgen.GetDraftForOffboardingHandoverParams{
		OrgID: orgID, ID: draftID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return ErrOffboardingItemNotFound
	}
	if err != nil {
		return fmt.Errorf("lock draft: %w", err)
	}
	if row.RecordStatus != "draft" || row.Type != "out" || row.UploaderSubject != fromSubject {
		return ErrOffboardingItemNotFound
	}

	if err := queries.UpdateDraftUploaderSubject(ctx, sqlcgen.UpdateDraftUploaderSubjectParams{
		OrgID: orgID, ID: draftID, UploaderSubject: toSubject,
	}); err != nil {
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
