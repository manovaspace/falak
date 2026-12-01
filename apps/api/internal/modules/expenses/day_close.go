package expenses

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// DayCloseAccountTotal is the net sales amount for one money account on a day close.
type DayCloseAccountTotal struct {
	MoneyAccountID uuid.UUID
	AmountMinor    int64
	PaymentMethod  string
}

// DayClosePostInput carries the day-close breakdown posted into Finance when a
// business day is closed.
type DayClosePostInput struct {
	DayCloseID    uuid.UUID
	SiteID        uuid.UUID
	BusinessDate  string
	Version       int
	OccurredAt    time.Time
	ActorSubject  string
	AccountTotals []DayCloseAccountTotal
}

// DayCloseReverseInput carries the metadata needed to reverse the Finance
// entries of a previously closed day close when it is reopened.
type DayCloseReverseInput struct {
	DayCloseID    uuid.UUID
	ClosedVersion int
	ReopenVersion int
	ActorSubject  string
	Reason        string
}

// DayClosePoster is the cross-module Finance port invoked inside a day-close
// transaction (via database.WithTx) on close and reopen (ADR-052).
type DayClosePoster interface {
	PostDayCloseEntries(ctx context.Context, input DayClosePostInput) ([]uuid.UUID, error)
	ReverseDayCloseEntries(ctx context.Context, input DayCloseReverseInput) error
}

// PostDayCloseEntries posts day-close Finance entries using the active
// transaction on ctx (via database.WithTx), or starts and commits one if absent.
func (s *PostgresStore) PostDayCloseEntries(ctx context.Context, input DayClosePostInput) ([]uuid.UUID, error) {
	if tx, ok := database.TxFrom(ctx); ok {
		return s.PostDayCloseEntriesTx(ctx, tx, input)
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	ids, err := s.PostDayCloseEntriesTx(ctx, tx, input)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return ids, nil
}

// ReverseDayCloseEntries reverses day-close Finance entries using the active
// transaction on ctx (via database.WithTx), or starts and commits one if absent.
func (s *PostgresStore) ReverseDayCloseEntries(ctx context.Context, input DayCloseReverseInput) error {
	if tx, ok := database.TxFrom(ctx); ok {
		return s.ReverseDayCloseEntriesTx(ctx, tx, input)
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.ReverseDayCloseEntriesTx(ctx, tx, input); err != nil {
		return err
	}
	return tx.Commit()
}

// PostDayCloseEntriesTx creates one posted 'in' finance entry (nature='sales'),
// one 'in' payment + allocation, and valuation snapshots per money account with
// AmountMinor > 0 inside tx.
func (s *PostgresStore) PostDayCloseEntriesTx(ctx context.Context, tx *sql.Tx, input DayClosePostInput) ([]uuid.UUID, error) {
	if tx == nil {
		return nil, errors.New("tx is required")
	}
	if input.DayCloseID == uuid.Nil || input.SiteID == uuid.Nil {
		return nil, errors.New("day_close_id and site_id are required")
	}
	actor := strings.TrimSpace(input.ActorSubject)
	if actor == "" {
		return nil, errors.New("actor subject is required")
	}
	if input.Version < 1 {
		return nil, errors.New("day close version must be >= 1")
	}
	occurredAt := input.OccurredAt.UTC()
	if occurredAt.IsZero() {
		return nil, errors.New("occurred_at is required")
	}

	orgID := tenancy.MustOrg(ctx)
	if err := s.isPeriodClosed(ctx, orgID, occurredAt); err != nil {
		return nil, err
	}

	var activeTotals []DayCloseAccountTotal
	for _, total := range input.AccountTotals {
		if total.AmountMinor > 0 {
			activeTotals = append(activeTotals, total)
		}
	}
	if len(activeTotals) == 0 {
		return nil, nil
	}

	salesCategoryID, err := ensureSalesCategoryTx(ctx, tx, orgID)
	if err != nil {
		return nil, err
	}

	title := "فروش روز " + strings.TrimSpace(input.BusinessDate)
	createdIDs := make([]uuid.UUID, 0, len(activeTotals))

	for _, total := range activeTotals {
		var isActive bool
		err := tx.QueryRowContext(ctx, `
			SELECT is_active
			FROM expenses.accounts
			WHERE org_id = $1 AND id = $2`,
			orgID, total.MoneyAccountID,
		).Scan(&isActive)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrMoneyAccountNotFound
		}
		if err != nil {
			return nil, err
		}
		if !isActive {
			return nil, ErrMoneyAccountInactive
		}

		amountMinorStr := strconv.FormatInt(total.AmountMinor, 10)
		enteredAmount, err := fromMinorUnits(amountMinorStr)
		if err != nil {
			return nil, err
		}
		method := strings.TrimSpace(total.PaymentMethod)
		if !ValidClosedPaymentMethod(method) {
			method = PaymentMethodOther
		}

		entryID := uuid.New()
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO expenses.expenses (
				id, org_id, type, record_status, posted_at, title, category_id,
				currency_code, denomination_code, entered_amount, amount_minor_units,
				purchase_at, account_id, site_id,
				source_module, source_type, source_id, source_version,
				uploader_subject
			) VALUES (
				$1, $2, 'in', 'posted', now(), $3, $4,
				'IRR', 'toman', $5, $6,
				$7, $8, $9,
				'sales', 'day_close', $10, $11,
				$12
			)`,
			entryID, orgID, title, salesCategoryID,
			enteredAmount, amountMinorStr,
			occurredAt, total.MoneyAccountID, input.SiteID,
			input.DayCloseID, input.Version,
			actor,
		); err != nil {
			return nil, err
		}

		if _, err := s.snapshotRecordValuationsTx(ctx, tx, orgID, "entry", entryID, amountMinorStr, occurredAt, 1); err != nil {
			return nil, err
		}
		created, err := expenseSnapshotTx(ctx, tx, orgID, entryID)
		if err != nil {
			return nil, err
		}
		if _, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
			OrgID:           orgID,
			EntityID:        entryID,
			Action:          revisions.ActionCreated,
			Actor:           actor,
			After:           created,
			RecordUnchanged: true,
		}); err != nil {
			return nil, err
		}
		if err := s.repostTx(ctx, tx, LedgerRepostEvent{
			OrgID:     orgID,
			ExpenseID: entryID,
			Action:    revisions.ActionCreated,
			Revision:  1,
			Actor:     actor,
			After:     created,
		}); err != nil {
			return nil, err
		}

		paymentID := uuid.New()
		idemKey := dayClosePaymentIdempotencyKey(input.DayCloseID, input.Version, total.MoneyAccountID)
		reqHash := financePaymentRequestHash(
			EntryTypeIn,
			total.MoneyAccountID.String(),
			amountMinorStr,
			method,
			"",
			"",
			entryID.String()+":"+amountMinorStr,
		)
		var refArg any
		if trimmedDate := strings.TrimSpace(input.BusinessDate); trimmedDate != "" {
			refArg = trimmedDate
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO expenses.payments (
				id, org_id, direction, money_account_id, site_id,
				entered_amount, amount_minor_units, paid_at, method,
				reference, note, recorded_by_subject, idempotency_key, request_hash
			) VALUES (
				$1, $2, 'in', $3, $4,
				$5, $6, $7, $8,
				$9, $10, $11, $12, $13
			)`,
			paymentID, orgID, total.MoneyAccountID, input.SiteID,
			enteredAmount, amountMinorStr, occurredAt, method,
			refArg, title, actor, idemKey, reqHash,
		); err != nil {
			return nil, err
		}

		if _, err := tx.ExecContext(ctx, `
			INSERT INTO expenses.payment_allocations (
				id, org_id, payment_id, entry_id, amount_minor_units, recorded_by_subject
			) VALUES ($1, $2, $3, $4, $5, $6)`,
			uuid.New(), orgID, paymentID, entryID, amountMinorStr, actor,
		); err != nil {
			return nil, err
		}

		if _, err := s.snapshotRecordValuationsTx(ctx, tx, orgID, "payment", paymentID, amountMinorStr, occurredAt, 1); err != nil {
			return nil, err
		}
		if err := emitPaymentCreatedOutboxTx(ctx, tx, orgID, Payment{
			ID:                paymentID.String(),
			ExpenseID:         entryID.String(),
			EnteredAmount:     enteredAmount,
			AmountMinorUnits:  amountMinorStr,
			PaidAt:            occurredAt,
			Method:            method,
			Reference:         optionalTrim(input.BusinessDate),
			RecordedBySubject: actor,
		}); err != nil {
			return nil, err
		}

		createdIDs = append(createdIDs, entryID)
	}

	return createdIDs, nil
}

// ReverseDayCloseEntriesTx voids active 'in' payments allocated to the closed
// version's entries and inserts posted 'reversal' entries referencing them.
func (s *PostgresStore) ReverseDayCloseEntriesTx(ctx context.Context, tx *sql.Tx, input DayCloseReverseInput) error {
	if tx == nil {
		return errors.New("tx is required")
	}
	if input.DayCloseID == uuid.Nil {
		return errors.New("day_close_id is required")
	}
	actor := strings.TrimSpace(input.ActorSubject)
	if actor == "" {
		return errors.New("actor subject is required")
	}
	if input.ClosedVersion < 1 || input.ReopenVersion <= input.ClosedVersion {
		return errors.New("invalid closed/reopen version")
	}

	orgID := tenancy.MustOrg(ctx)
	rows, err := tx.QueryContext(ctx, `
		SELECT id, COALESCE(title, ''), category_id, entered_amount::text, amount_minor_units::text,
		       purchase_at, account_id, site_id
		FROM expenses.expenses
		WHERE org_id = $1
		  AND source_module = 'sales'
		  AND source_type = 'day_close'
		  AND source_id = $2
		  AND source_version = $3
		  AND type = 'in'
		  AND record_status = 'posted'
		ORDER BY account_id ASC, id ASC
		FOR UPDATE`,
		orgID, input.DayCloseID, input.ClosedVersion,
	)
	if err != nil {
		return err
	}

	type origEntry struct {
		id               uuid.UUID
		title            string
		categoryID       uuid.NullUUID
		enteredAmount    string
		amountMinorUnits string
		occurredAt       time.Time
		accountID        uuid.NullUUID
		siteID           uuid.NullUUID
	}
	var originals []origEntry
	for rows.Next() {
		var o origEntry
		if scanErr := rows.Scan(
			&o.id, &o.title, &o.categoryID, &o.enteredAmount, &o.amountMinorUnits,
			&o.occurredAt, &o.accountID, &o.siteID,
		); scanErr != nil {
			_ = rows.Close()
			return scanErr
		}
		originals = append(originals, o)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if len(originals) == 0 {
		return nil
	}

	voidReason := formatDayCloseVoidReason(input.Reason)
	reopenReason := strings.TrimSpace(input.Reason)

	for _, orig := range originals {
		occurredAt := orig.occurredAt.UTC()
		if err := s.isPeriodClosed(ctx, orgID, occurredAt); err != nil {
			return err
		}

		// Void active payments linked to this day close entry.
		payRows, err := tx.QueryContext(ctx, `
			SELECT p.id, p.amount_minor_units::text
			FROM expenses.payment_allocations pa
			JOIN expenses.payments p ON p.org_id = pa.org_id AND p.id = pa.payment_id
			WHERE pa.org_id = $1 AND pa.entry_id = $2 AND p.voided_at IS NULL
			ORDER BY p.id ASC`,
			orgID, orig.id,
		)
		if err != nil {
			return err
		}
		type activePay struct {
			id          uuid.UUID
			amountMinor string
		}
		var payments []activePay
		for payRows.Next() {
			var p activePay
			if scanErr := payRows.Scan(&p.id, &p.amountMinor); scanErr != nil {
				_ = payRows.Close()
				return scanErr
			}
			payments = append(payments, p)
		}
		if err := payRows.Err(); err != nil {
			_ = payRows.Close()
			return err
		}
		if err := payRows.Close(); err != nil {
			return err
		}

		for _, pay := range payments {
			var voidedID string
			if err := tx.QueryRowContext(ctx, `
				UPDATE expenses.payments
				SET voided_at = now(), voided_by_subject = $3, void_reason = $4
				WHERE org_id = $1 AND id = $2 AND voided_at IS NULL
				RETURNING id::text`,
				orgID, pay.id, actor, voidReason,
			).Scan(&voidedID); err != nil {
				return err
			}

			snapshot, err := expenseSnapshotTx(ctx, tx, orgID, orig.id)
			if err != nil {
				return err
			}
			if _, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
				OrgID:           orgID,
				EntityID:        orig.id,
				Action:          revisions.ActionPaymentVoided,
				Actor:           actor,
				Before:          snapshot,
				After:           snapshot,
				Details:         map[string]any{"payment_id": voidedID, "amount_minor_units": pay.amountMinor, "reason": voidReason},
				RecordUnchanged: true,
			}); err != nil {
				return mapRecorderError(err)
			}
			refunded, err := paymentRefundedEvent(orgID, voidedID, voidedID, pay.amountMinor)
			if err != nil {
				return err
			}
			if err := outbox.Insert(ctx, tx, PaymentRefundedSubject, refunded); err != nil {
				return err
			}
		}

		// Insert system reversal entry referencing the original entry.
		revEntryID := uuid.New()
		revTitle := "برگشت " + orig.title
		if strings.TrimSpace(orig.title) == "" {
			revTitle = "برگشت بستن روز"
		}
		extrasMap := map[string]any{
			"reversed_entry_id":       orig.id.String(),
			"reversed_source_version": input.ClosedVersion,
			"reopen_reason":           reopenReason,
		}
		extrasJSON, err := encodeExpenseExtras(extrasMap)
		if err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx, `
			INSERT INTO expenses.expenses (
				id, org_id, type, record_status, posted_at, title, category_id,
				currency_code, denomination_code, entered_amount, amount_minor_units,
				purchase_at, extras, account_id, site_id,
				source_module, source_type, source_id, source_version,
				uploader_subject
			) VALUES (
				$1, $2, 'reversal', 'posted', now(), $3, $4,
				'IRR', 'toman', $5, $6,
				$7, $8, $9, $10,
				'sales', 'day_close', $11, $12,
				$13
			)`,
			revEntryID, orgID, revTitle, orig.categoryID,
			orig.enteredAmount, orig.amountMinorUnits,
			occurredAt, extrasJSON, orig.accountID, orig.siteID,
			input.DayCloseID, input.ReopenVersion,
			actor,
		); err != nil {
			return err
		}

		if _, err := s.snapshotRecordValuationsTx(ctx, tx, orgID, "entry", revEntryID, orig.amountMinorUnits, occurredAt, 1); err != nil {
			return err
		}
		revCreated, err := expenseSnapshotTx(ctx, tx, orgID, revEntryID)
		if err != nil {
			return err
		}
		if _, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
			OrgID:           orgID,
			EntityID:        revEntryID,
			Action:          revisions.ActionCreated,
			Actor:           actor,
			After:           revCreated,
			RecordUnchanged: true,
		}); err != nil {
			return err
		}
		if err := s.repostTx(ctx, tx, LedgerRepostEvent{
			OrgID:     orgID,
			ExpenseID: revEntryID,
			Action:    revisions.ActionCreated,
			Revision:  1,
			Actor:     actor,
			After:     revCreated,
		}); err != nil {
			return err
		}
	}

	return nil
}

func ensureSalesCategoryTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID) (uuid.UUID, error) {
	var catID uuid.UUID
	err := tx.QueryRowContext(ctx, `
		SELECT id
		FROM expenses.expense_categories
		WHERE org_id = $1 AND nature = 'sales'
		ORDER BY is_active DESC,
		         CASE WHEN slug = 'sales' THEN 0 WHEN standard_category_code = 'sales_correction' THEN 1 ELSE 2 END,
		         sort_order ASC,
		         id ASC
		LIMIT 1`,
		orgID,
	).Scan(&catID)
	if err == nil {
		return catID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, err
	}

	// Minimal test fixtures may not have seeded restaurant template categories yet;
	// insert a default sales category so posted 'in' entries always satisfy the
	// non-null category constraint and carry nature='sales'.
	err = tx.QueryRowContext(ctx, `
		INSERT INTO expenses.expense_categories (
			id, org_id, depth, nature, slug, name_fa, name_en, sort_order
		) VALUES (
			$1, $2, 1, 'sales', 'sales', 'فروش', 'Sales', 1
		)
		ON CONFLICT (org_id, slug) DO UPDATE
		SET nature = expenses.expense_categories.nature
		RETURNING id`,
		uuid.New(), orgID,
	).Scan(&catID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("ensure sales category: %w", err)
	}
	return catID, nil
}

func dayClosePaymentIdempotencyKey(dayCloseID uuid.UUID, version int, moneyAccountID uuid.UUID) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("day_close:%s:v%d:%s", dayCloseID.String(), version, moneyAccountID.String())))
	return "dc:" + hex.EncodeToString(sum[:24])
}

func formatDayCloseVoidReason(reason string) string {
	trimmed := strings.TrimSpace(reason)
	full := "day_close reopen: " + trimmed
	if utf8.RuneCountInString(full) <= 200 {
		return full
	}
	runes := []rune(full)
	return string(runes[:200])
}
