package expenses

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// DayCloseAccountTotal is the net sales amount for one money account on a day close.
type DayCloseAccountTotal struct {
	MoneyAccountID uuid.UUID
	AmountMinor    int64
	PaymentMethod  string
}

// DayCloseTipPosting is one tip inflow slice posted under nature='held_for_others'.
type DayCloseTipPosting struct {
	MoneyAccountID uuid.UUID
	AmountMinor    int64
	PaymentMethod  string
	PersonPartyID  *uuid.UUID
}

// DayCloseCashAdjustment is an over/short cash box adjustment posted on close.
type DayCloseCashAdjustment struct {
	MoneyAccountID uuid.UUID
	DeltaMinor     int64
}

// DayClosePostInput carries the day-close breakdown posted into Finance when a
// business day is closed.
type DayClosePostInput struct {
	DayCloseID     uuid.UUID
	SiteID         uuid.UUID
	BusinessDate   string
	Version        int
	OccurredAt     time.Time
	ActorSubject   string
	AccountTotals  []DayCloseAccountTotal
	TipPostings    []DayCloseTipPosting
	CashAdjustment *DayCloseCashAdjustment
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

// DayCloseArtifactKey identifies one closed day-close version whose Finance
// postings and valuation snapshots should be loaded.
type DayCloseArtifactKey struct {
	DayCloseID uuid.UUID
	Version    int
}

// DayCloseArtifacts holds the posted Finance entry IDs and valuation snapshots
// for one closed day-close version.
type DayCloseArtifacts struct {
	PostedEntryIDs []uuid.UUID
	Valuations     []Valuation
}

// DayClosePoster is the cross-module Finance port invoked inside a day-close
// transaction (via database.WithTx) on close and reopen (ADR-052).
type DayClosePoster interface {
	PostDayCloseEntries(ctx context.Context, input DayClosePostInput) ([]uuid.UUID, error)
	ReverseDayCloseEntries(ctx context.Context, input DayCloseReverseInput) error
	DayCloseArtifacts(ctx context.Context, keys []DayCloseArtifactKey) (map[uuid.UUID]DayCloseArtifacts, error)
}

// SiteBoxSummary holds the resolved box account and its movement totals for a
// business date window [WindowStart, WindowEnd).
type SiteBoxSummary struct {
	AccountID    uuid.UUID
	Currency     string
	OpeningMinor int64
	InMinor      int64
	OutMinor     int64
}

// SiteCashBoxesQuery specifies the site and business-date window for resolving
// the site's cash box and tip box balances.
type SiteCashBoxesQuery struct {
	SiteID             uuid.UUID
	PreferredCashBoxID *uuid.UUID
	WindowStart        time.Time
	WindowEnd          time.Time
	ExcludeDayCloseID  *uuid.UUID
}

// SiteCashBoxesSummary reports a site's resolved cash box and tip box summaries.
type SiteCashBoxesSummary struct {
	CashBox *SiteBoxSummary
	TipBox  *SiteBoxSummary
}

// SiteCashBoxReader resolves a site's active cash box and tip box balances
// across module boundaries without exposing expenses tables (ADR-052).
type SiteCashBoxReader interface {
	SiteCashBoxesSummary(ctx context.Context, query SiteCashBoxesQuery) (SiteCashBoxesSummary, error)
}

// SiteCashBoxesSummary resolves the site's active main cash box (preferring
// PreferredCashBoxID if it is an active non-tip cash_box) and active tip box,
// and partitions movements into < WindowStart (OpeningMinor) and
// [WindowStart, WindowEnd) (InMinor/OutMinor), excluding any entries/payments
// owned by ExcludeDayCloseID.
func (s *PostgresStore) SiteCashBoxesSummary(ctx context.Context, query SiteCashBoxesQuery) (SiteCashBoxesSummary, error) {
	if query.SiteID == uuid.Nil {
		return SiteCashBoxesSummary{}, errors.New("site_id is required")
	}
	orgID := tenancy.MustOrg(ctx)
	var dbtx sqlcgen.DBTX = s.db
	if tx, ok := database.TxFrom(ctx); ok {
		dbtx = tx
	}

	var out SiteCashBoxesSummary
	var boxIDs []uuid.UUID

	resolveCashBox := func() (*SiteBoxSummary, error) {
		var id uuid.UUID
		var currency string
		if query.PreferredCashBoxID != nil && *query.PreferredCashBoxID != uuid.Nil {
			err := dbtx.QueryRowContext(ctx, `
				SELECT id, currency
				FROM expenses.accounts
				WHERE org_id = $1
				  AND id = $2
				  AND is_active = TRUE
				  AND kind = 'cash_box'
				  AND is_tip_box = FALSE
				  AND (site_id IS NULL OR site_id = $3)`,
				orgID, *query.PreferredCashBoxID, query.SiteID,
			).Scan(&id, &currency)
			if err == nil {
				return &SiteBoxSummary{AccountID: id, Currency: currency}, nil
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return nil, err
			}
		}
		err := dbtx.QueryRowContext(ctx, `
			SELECT id, currency
			FROM expenses.accounts
			WHERE org_id = $1
			  AND site_id = $2
			  AND kind = 'cash_box'
			  AND is_tip_box = FALSE
			  AND is_active = TRUE
			ORDER BY created_at ASC, id ASC
			LIMIT 1`,
			orgID, query.SiteID,
		).Scan(&id, &currency)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		return &SiteBoxSummary{AccountID: id, Currency: currency}, nil
	}

	cashBox, err := resolveCashBox()
	if err != nil {
		return SiteCashBoxesSummary{}, err
	}
	if cashBox != nil {
		out.CashBox = cashBox
		boxIDs = append(boxIDs, cashBox.AccountID)
	}

	var tipID uuid.UUID
	var tipCurrency string
	err = dbtx.QueryRowContext(ctx, `
		SELECT id, currency
		FROM expenses.accounts
		WHERE org_id = $1
		  AND site_id = $2
		  AND kind = 'cash_box'
		  AND is_tip_box = TRUE
		  AND is_active = TRUE
		LIMIT 1`,
		orgID, query.SiteID,
	).Scan(&tipID, &tipCurrency)
	if err == nil {
		out.TipBox = &SiteBoxSummary{AccountID: tipID, Currency: tipCurrency}
		boxIDs = append(boxIDs, tipID)
	} else if !errors.Is(err, sql.ErrNoRows) {
		return SiteCashBoxesSummary{}, err
	}

	if len(boxIDs) == 0 {
		return out, nil
	}

	excludedEntries := make(map[uuid.UUID]struct{})
	excludedPayments := make(map[uuid.UUID]struct{})
	if query.ExcludeDayCloseID != nil && *query.ExcludeDayCloseID != uuid.Nil {
		rows, err := dbtx.QueryContext(ctx, `
			SELECT e.id, pa.payment_id
			FROM expenses.expenses e
			LEFT JOIN expenses.payment_allocations pa
			  ON pa.org_id = e.org_id AND pa.entry_id = e.id
			WHERE e.org_id = $1
			  AND e.source_module = 'sales'
			  AND e.source_type = 'day_close'
			  AND e.source_id = $2`,
			orgID, *query.ExcludeDayCloseID,
		)
		if err != nil {
			return SiteCashBoxesSummary{}, err
		}
		for rows.Next() {
			var eID uuid.UUID
			var pID uuid.NullUUID
			if scanErr := rows.Scan(&eID, &pID); scanErr != nil {
				_ = rows.Close()
				return SiteCashBoxesSummary{}, scanErr
			}
			excludedEntries[eID] = struct{}{}
			if pID.Valid {
				excludedPayments[pID.UUID] = struct{}{}
			}
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return SiteCashBoxesSummary{}, err
		}
		if err := rows.Close(); err != nil {
			return SiteCashBoxesSummary{}, err
		}
	}

	movementsByAcc, err := listAccountsMovementsTx(ctx, dbtx, orgID, boxIDs)
	if err != nil {
		return SiteCashBoxesSummary{}, err
	}

	accumulate := func(box *SiteBoxSummary) {
		if box == nil {
			return
		}
		for _, m := range movementsByAcc[box.AccountID] {
			if m.IsDraft || m.IsVoid || m.UnclearedCheque {
				continue
			}
			if m.EntryID != nil {
				if _, skip := excludedEntries[*m.EntryID]; skip {
					continue
				}
			}
			if m.PaymentID != nil {
				if _, skip := excludedPayments[*m.PaymentID]; skip {
					continue
				}
			}
			delta := AccountMovementDelta(m.Kind, m.AmountMinor)
			occurred := m.OccurredAt.UTC()
			switch {
			case occurred.Before(query.WindowStart.UTC()):
				box.OpeningMinor += delta
			case !query.WindowEnd.IsZero() && !occurred.Before(query.WindowEnd.UTC()):
				continue
			default:
				if delta > 0 {
					box.InMinor += delta
				} else if delta < 0 {
					box.OutMinor += -delta
				}
			}
		}
	}

	accumulate(out.CashBox)
	accumulate(out.TipBox)
	return out, nil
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
	var activeTips []DayCloseTipPosting
	for _, tip := range input.TipPostings {
		if tip.AmountMinor > 0 {
			activeTips = append(activeTips, tip)
		}
	}
	hasAdjustment := input.CashAdjustment != nil && input.CashAdjustment.DeltaMinor != 0
	if len(activeTotals) == 0 && len(activeTips) == 0 && !hasAdjustment {
		return nil, nil
	}

	createdIDs := make([]uuid.UUID, 0, len(activeTotals)+len(activeTips)+1)

	if len(activeTotals) > 0 {
		salesCategoryID, err := ensureSalesCategoryTx(ctx, tx, orgID)
		if err != nil {
			return nil, err
		}
		salesTitle := "فروش روز " + strings.TrimSpace(input.BusinessDate)
		for _, total := range activeTotals {
			idemKey := dayClosePaymentIdempotencyKey(input.DayCloseID, input.Version, total.MoneyAccountID)
			entryID, err := s.postDayCloseInEntryAndPaymentTx(ctx, tx, orgID, dayCloseInEntryParams{
				DayCloseID:     input.DayCloseID,
				SiteID:         input.SiteID,
				BusinessDate:   input.BusinessDate,
				Version:        input.Version,
				OccurredAt:     occurredAt,
				Actor:          actor,
				Title:          salesTitle,
				CategoryID:     salesCategoryID,
				MoneyAccountID: total.MoneyAccountID,
				AmountMinor:    total.AmountMinor,
				PaymentMethod:  total.PaymentMethod,
				IdempotencyKey: idemKey,
			})
			if err != nil {
				return nil, err
			}
			createdIDs = append(createdIDs, entryID)
		}
	}

	if len(activeTips) > 0 {
		tipsCategoryID, err := ensureTipsCategoryTx(ctx, tx, orgID)
		if err != nil {
			return nil, err
		}
		tipsTitle := "انعام روز " + strings.TrimSpace(input.BusinessDate)
		for idx, tip := range activeTips {
			idemKey := dayCloseTipPaymentIdempotencyKey(input.DayCloseID, input.Version, idx, tip)
			entryID, err := s.postDayCloseInEntryAndPaymentTx(ctx, tx, orgID, dayCloseInEntryParams{
				DayCloseID:     input.DayCloseID,
				SiteID:         input.SiteID,
				BusinessDate:   input.BusinessDate,
				Version:        input.Version,
				OccurredAt:     occurredAt,
				Actor:          actor,
				Title:          tipsTitle,
				CategoryID:     tipsCategoryID,
				MoneyAccountID: tip.MoneyAccountID,
				PersonPartyID:  tip.PersonPartyID,
				AmountMinor:    tip.AmountMinor,
				PaymentMethod:  tip.PaymentMethod,
				IdempotencyKey: idemKey,
			})
			if err != nil {
				return nil, err
			}
			createdIDs = append(createdIDs, entryID)
		}
	}

	if hasAdjustment {
		if err := ensureActiveAccountTx(ctx, tx, orgID, input.CashAdjustment.MoneyAccountID); err != nil {
			return nil, err
		}
		adjDir := EntryTypeIn
		absMinor := input.CashAdjustment.DeltaMinor
		if absMinor < 0 {
			adjDir = EntryTypeOut
			absMinor = -absMinor
		}
		amountMinorStr := strconv.FormatInt(absMinor, 10)
		enteredAmount, err := fromMinorUnits(amountMinorStr)
		if err != nil {
			return nil, err
		}
		adjEntryID := uuid.New()
		adjTitle := "تعدیل شمارش صندوق " + strings.TrimSpace(input.BusinessDate)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO expenses.expenses (
				id, org_id, type, adjustment_direction, record_status, posted_at, title,
				currency_code, denomination_code, entered_amount, amount_minor_units,
				purchase_at, account_id, site_id,
				source_module, source_type, source_id, source_version,
				uploader_subject
			) VALUES (
				$1, $2, 'adjustment', $3, 'posted', now(), $4,
				'IRR', 'toman', $5, $6,
				$7, $8, $9,
				'sales', 'day_close', $10, $11,
				$12
			)`,
			adjEntryID, orgID, adjDir, adjTitle,
			enteredAmount, amountMinorStr,
			occurredAt, input.CashAdjustment.MoneyAccountID, input.SiteID,
			input.DayCloseID, input.Version,
			actor,
		); err != nil {
			return nil, err
		}
		if _, err := s.snapshotRecordValuationsTx(ctx, tx, orgID, "entry", adjEntryID, amountMinorStr, occurredAt, 1); err != nil {
			return nil, err
		}
		created, err := expenseSnapshotTx(ctx, tx, orgID, adjEntryID)
		if err != nil {
			return nil, err
		}
		if _, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
			OrgID:           orgID,
			EntityID:        adjEntryID,
			Action:          revisions.ActionCreated,
			Actor:           actor,
			After:           created,
			RecordUnchanged: true,
		}); err != nil {
			return nil, err
		}
		if err := s.repostTx(ctx, tx, LedgerRepostEvent{
			OrgID:     orgID,
			ExpenseID: adjEntryID,
			Action:    revisions.ActionCreated,
			Revision:  1,
			Actor:     actor,
			After:     created,
		}); err != nil {
			return nil, err
		}
		createdIDs = append(createdIDs, adjEntryID)
	}

	return createdIDs, nil
}

type dayCloseInEntryParams struct {
	DayCloseID     uuid.UUID
	SiteID         uuid.UUID
	BusinessDate   string
	Version        int
	OccurredAt     time.Time
	Actor          string
	Title          string
	CategoryID     uuid.UUID
	MoneyAccountID uuid.UUID
	PersonPartyID  *uuid.UUID
	AmountMinor    int64
	PaymentMethod  string
	IdempotencyKey string
}

func ensureActiveAccountTx(ctx context.Context, tx *sql.Tx, orgID, accountID uuid.UUID) error {
	var isActive bool
	err := tx.QueryRowContext(ctx, `
		SELECT is_active
		FROM expenses.accounts
		WHERE org_id = $1 AND id = $2`,
		orgID, accountID,
	).Scan(&isActive)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrMoneyAccountNotFound
	}
	if err != nil {
		return err
	}
	if !isActive {
		return ErrMoneyAccountInactive
	}
	return nil
}

func (s *PostgresStore) postDayCloseInEntryAndPaymentTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, p dayCloseInEntryParams) (uuid.UUID, error) {
	if err := ensureActiveAccountTx(ctx, tx, orgID, p.MoneyAccountID); err != nil {
		return uuid.Nil, err
	}

	amountMinorStr := strconv.FormatInt(p.AmountMinor, 10)
	enteredAmount, err := fromMinorUnits(amountMinorStr)
	if err != nil {
		return uuid.Nil, err
	}
	method := strings.TrimSpace(p.PaymentMethod)
	if !ValidClosedPaymentMethod(method) {
		method = PaymentMethodOther
	}

	var personArg any
	if p.PersonPartyID != nil && *p.PersonPartyID != uuid.Nil {
		personArg = *p.PersonPartyID
	}

	entryID := uuid.New()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO expenses.expenses (
			id, org_id, type, record_status, posted_at, title, category_id,
			currency_code, denomination_code, entered_amount, amount_minor_units,
			purchase_at, account_id, person_party_id, site_id,
			source_module, source_type, source_id, source_version,
			uploader_subject
		) VALUES (
			$1, $2, 'in', 'posted', now(), $3, $4,
			'IRR', 'toman', $5, $6,
			$7, $8, $9, $10,
			'sales', 'day_close', $11, $12,
			$13
		)`,
		entryID, orgID, p.Title, p.CategoryID,
		enteredAmount, amountMinorStr,
		p.OccurredAt, p.MoneyAccountID, personArg, p.SiteID,
		p.DayCloseID, p.Version,
		p.Actor,
	); err != nil {
		return uuid.Nil, err
	}

	if _, err := s.snapshotRecordValuationsTx(ctx, tx, orgID, "entry", entryID, amountMinorStr, p.OccurredAt, 1); err != nil {
		return uuid.Nil, err
	}
	created, err := expenseSnapshotTx(ctx, tx, orgID, entryID)
	if err != nil {
		return uuid.Nil, err
	}
	if _, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           orgID,
		EntityID:        entryID,
		Action:          revisions.ActionCreated,
		Actor:           p.Actor,
		After:           created,
		RecordUnchanged: true,
	}); err != nil {
		return uuid.Nil, err
	}
	if err := s.repostTx(ctx, tx, LedgerRepostEvent{
		OrgID:     orgID,
		ExpenseID: entryID,
		Action:    revisions.ActionCreated,
		Revision:  1,
		Actor:     p.Actor,
		After:     created,
	}); err != nil {
		return uuid.Nil, err
	}

	paymentID := uuid.New()
	reqHash := financePaymentRequestHash(
		EntryTypeIn,
		p.MoneyAccountID.String(),
		amountMinorStr,
		method,
		"",
		"",
		entryID.String()+":"+amountMinorStr,
	)
	var refArg any
	if trimmedDate := strings.TrimSpace(p.BusinessDate); trimmedDate != "" {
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
		paymentID, orgID, p.MoneyAccountID, p.SiteID,
		enteredAmount, amountMinorStr, p.OccurredAt, method,
		refArg, p.Title, p.Actor, p.IdempotencyKey, reqHash,
	); err != nil {
		return uuid.Nil, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO expenses.payment_allocations (
			id, org_id, payment_id, entry_id, amount_minor_units, recorded_by_subject
		) VALUES ($1, $2, $3, $4, $5, $6)`,
		uuid.New(), orgID, paymentID, entryID, amountMinorStr, p.Actor,
	); err != nil {
		return uuid.Nil, err
	}

	if _, err := s.snapshotRecordValuationsTx(ctx, tx, orgID, "payment", paymentID, amountMinorStr, p.OccurredAt, 1); err != nil {
		return uuid.Nil, err
	}
	if err := emitPaymentCreatedOutboxTx(ctx, tx, orgID, Payment{
		ID:                paymentID.String(),
		ExpenseID:         entryID.String(),
		EnteredAmount:     enteredAmount,
		AmountMinorUnits:  amountMinorStr,
		PaidAt:            p.OccurredAt,
		Method:            method,
		Reference:         optionalTrim(p.BusinessDate),
		RecordedBySubject: p.Actor,
	}); err != nil {
		return uuid.Nil, err
	}
	return entryID, nil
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
		SELECT id, type, COALESCE(title, ''), category_id, entered_amount::text, amount_minor_units::text,
		       purchase_at, account_id, site_id
		FROM expenses.expenses
		WHERE org_id = $1
		  AND source_module = 'sales'
		  AND source_type = 'day_close'
		  AND source_id = $2
		  AND source_version = $3
		  AND type IN ('in', 'adjustment')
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
		entryType        string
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
			&o.id, &o.entryType, &o.title, &o.categoryID, &o.enteredAmount, &o.amountMinorUnits,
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

		if orig.entryType == EntryTypeAdjustment {
			before, err := expenseSnapshotTx(ctx, tx, orgID, orig.id)
			if err != nil {
				return err
			}
			revRes, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
				OrgID:           orgID,
				EntityID:        orig.id,
				Action:          revisions.ActionVoided,
				Actor:           actor,
				Details:         map[string]any{"reason": voidReason},
				Before:          before,
				After:           before,
				RecordUnchanged: true,
			})
			if err != nil {
				return mapRecorderError(err)
			}
			if _, err := tx.ExecContext(ctx, `
				UPDATE expenses.expenses
				SET record_status = 'void',
				    voided_at = now(),
				    voided_by_subject = $3,
				    void_reason = $4,
				    updated_at = now()
				WHERE org_id = $1 AND id = $2 AND record_status = 'posted'`,
				orgID, orig.id, actor, voidReason,
			); err != nil {
				return err
			}
			if err := s.repostTx(ctx, tx, LedgerRepostEvent{
				OrgID:     orgID,
				ExpenseID: orig.id,
				Action:    revisions.ActionVoided,
				Revision:  revRes.Version,
				Actor:     actor,
				Before:    before,
				After:     before,
			}); err != nil {
				return err
			}
			continue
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

func ensureTipsCategoryTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID) (uuid.UUID, error) {
	var catID uuid.UUID
	err := tx.QueryRowContext(ctx, `
		SELECT id
		FROM expenses.expense_categories
		WHERE org_id = $1 AND nature = 'held_for_others'
		ORDER BY is_active DESC,
		         CASE WHEN slug = 'tips' THEN 0 WHEN standard_category_code = 'tips' THEN 1 ELSE 2 END,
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

	err = tx.QueryRowContext(ctx, `
		INSERT INTO expenses.expense_categories (
			id, org_id, depth, nature, slug, name_fa, name_en, standard_category_code, sort_order
		) VALUES (
			$1, $2, 1, 'held_for_others', 'tips', 'انعام', 'Tips', 'tips', 110
		)
		ON CONFLICT (org_id, slug) DO UPDATE
		SET nature = expenses.expense_categories.nature
		RETURNING id`,
		uuid.New(), orgID,
	).Scan(&catID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("ensure tips category: %w", err)
	}
	return catID, nil
}

func dayClosePaymentIdempotencyKey(dayCloseID uuid.UUID, version int, moneyAccountID uuid.UUID) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("day_close:%s:v%d:%s", dayCloseID.String(), version, moneyAccountID.String())))
	return "dc:" + hex.EncodeToString(sum[:24])
}

func dayCloseTipPaymentIdempotencyKey(dayCloseID uuid.UUID, version, idx int, tip DayCloseTipPosting) string {
	person := "shared"
	if tip.PersonPartyID != nil && *tip.PersonPartyID != uuid.Nil {
		person = tip.PersonPartyID.String()
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("day_close_tip:%s:v%d:%d:%s:%s:%s",
		dayCloseID.String(), version, idx, tip.MoneyAccountID.String(), tip.PaymentMethod, person)))
	return "dct:" + hex.EncodeToString(sum[:24])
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

// DayCloseArtifacts loads posted Finance entry IDs and immutable closed
// valuation snapshots for the requested closed (day_close_id, version) pairs.
func (s *PostgresStore) DayCloseArtifacts(ctx context.Context, keys []DayCloseArtifactKey) (map[uuid.UUID]DayCloseArtifacts, error) {
	out := make(map[uuid.UUID]DayCloseArtifacts, len(keys))
	if len(keys) == 0 {
		return out, nil
	}
	orgID := tenancy.MustOrg(ctx)

	targetVersions := make(map[uuid.UUID]int, len(keys))
	idStrs := make([]string, 0, len(keys))
	for _, k := range keys {
		if k.DayCloseID == uuid.Nil || k.Version < 1 {
			continue
		}
		if _, dup := targetVersions[k.DayCloseID]; !dup {
			idStrs = append(idStrs, k.DayCloseID.String())
		}
		targetVersions[k.DayCloseID] = k.Version
		out[k.DayCloseID] = DayCloseArtifacts{
			PostedEntryIDs: []uuid.UUID{},
			Valuations:     []Valuation{},
		}
	}
	if len(idStrs) == 0 {
		return out, nil
	}

	decimalsByUnit, err := s.unitDecimalsMap(ctx)
	if err != nil {
		return nil, err
	}

	type matchedEntry struct {
		id          uuid.UUID
		dayCloseID  uuid.UUID
		entryType   string
		nature      string
		amountMinor string
	}
	var (
		matched    []matchedEntry
		entryIDs   []uuid.UUID
		rawVals    []rawValuationRow
		quoteIDSet map[uuid.UUID]struct{}
	)

	if err := func() error {
		var (
			dbtx sqlcgen.DBTX
			tx   *sql.Tx
		)
		if activeTx, ok := database.TxFrom(ctx); ok {
			dbtx = activeTx
		} else {
			var beginErr error
			tx, beginErr = database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
			if beginErr != nil {
				return beginErr
			}
			defer func() { _ = tx.Rollback() }()
			dbtx = tx
		}

		rows, qErr := dbtx.QueryContext(ctx, `
			SELECT e.id, e.source_id, e.source_version, e.type, COALESCE(c.nature, ''), e.amount_minor_units::text
			FROM expenses.expenses e
			LEFT JOIN expenses.expense_categories c
			  ON c.org_id = e.org_id AND c.id = e.category_id
			WHERE e.org_id = $1
			  AND e.source_module = 'sales'
			  AND e.source_type = 'day_close'
			  AND e.source_id = ANY(string_to_array(NULLIF($2::text, ''), ',')::uuid[])
			  AND e.record_status = 'posted'
			  AND e.type IN ('in', 'adjustment')
			ORDER BY e.created_at ASC, e.id ASC`,
			orgID, strings.Join(idStrs, ","),
		)
		if qErr != nil {
			return qErr
		}
		for rows.Next() {
			var (
				id, dcID          uuid.UUID
				ver               int
				entryType, nature string
				amountMinor       string
			)
			if scanErr := rows.Scan(&id, &dcID, &ver, &entryType, &nature, &amountMinor); scanErr != nil {
				_ = rows.Close()
				return scanErr
			}
			if targetVersions[dcID] != ver {
				continue
			}
			matched = append(matched, matchedEntry{
				id:          id,
				dayCloseID:  dcID,
				entryType:   entryType,
				nature:      nature,
				amountMinor: amountMinor,
			})
			entryIDs = append(entryIDs, id)
		}
		if rErr := rows.Err(); rErr != nil {
			_ = rows.Close()
			return rErr
		}
		if cErr := rows.Close(); cErr != nil {
			return cErr
		}
		if len(entryIDs) == 0 {
			return nil
		}
		rawVals, quoteIDSet, qErr = queryCurrentValuationRows(ctx, dbtx, orgID, "entry", entryIDs)
		return qErr
	}(); err != nil {
		return nil, err
	}

	if len(entryIDs) == 0 {
		return out, nil
	}

	quoteSources, err := s.resolveQuoteSources(ctx, quoteIDSet)
	if err != nil {
		return nil, err
	}
	valsByEntry := make(map[string][]Valuation, len(entryIDs))
	for _, r := range rawVals {
		val := buildValuationFromRow(r, quoteSources, decimalsByUnit)
		valsByEntry[r.recordID] = append(valsByEntry[r.recordID], val)
	}

	type acc struct {
		entryIDs      []uuid.UUID
		salesMinor    *big.Int
		salesTemplate []Valuation
		anyTemplate   []Valuation
	}
	grouped := make(map[uuid.UUID]*acc, len(keys))
	for _, m := range matched {
		g, exists := grouped[m.dayCloseID]
		if !exists {
			g = &acc{salesMinor: new(big.Int)}
			grouped[m.dayCloseID] = g
		}
		g.entryIDs = append(g.entryIDs, m.id)
		vals := valsByEntry[m.id.String()]
		if len(g.anyTemplate) == 0 && len(vals) > 0 {
			g.anyTemplate = vals
		}
		if m.entryType == EntryTypeIn && m.nature == string(NatureSales) {
			if amt, ok := new(big.Int).SetString(strings.TrimSpace(m.amountMinor), 10); ok && amt.Sign() > 0 {
				g.salesMinor.Add(g.salesMinor, amt)
			}
			if len(g.salesTemplate) == 0 && len(vals) > 0 {
				g.salesTemplate = vals
			}
		}
	}

	for dcID, g := range grouped {
		template := g.salesTemplate
		if len(template) == 0 {
			template = g.anyTemplate
		}
		aggregated := make([]Valuation, 0, len(template))
		for _, v := range template {
			item := v
			decimals, ok := decimalsByUnit[item.Unit]
			if !ok {
				decimals = 2
			}
			if item.Missing || item.RateInIRR == nil {
				item.EquivalentAmount = nil
			} else if g.salesMinor.Sign() > 0 {
				equiv, calcErr := ComputeEquivalent(g.salesMinor.String(), *item.RateInIRR, decimals)
				if calcErr != nil {
					return nil, calcErr
				}
				item.EquivalentAmount = &equiv
			} else {
				zero := FormatDecimalHalfAwayFromZero(new(big.Rat), decimals)
				item.EquivalentAmount = &zero
			}
			aggregated = append(aggregated, item)
		}
		out[dcID] = DayCloseArtifacts{
			PostedEntryIDs: g.entryIDs,
			Valuations:     aggregated,
		}
	}
	return out, nil
}
