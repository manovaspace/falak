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
	DayCloseID       uuid.UUID
	SiteID           uuid.UUID
	BusinessDate     string
	Version          int
	OccurredAt       time.Time
	ActorSubject     string
	AccountTotals    []DayCloseAccountTotal
	TipPostings      []DayCloseTipPosting
	CashAdjustment   *DayCloseCashAdjustment
	TipBoxAdjustment *DayCloseCashAdjustment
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

	queries := sqlcgen.New(dbtx)
	var out SiteCashBoxesSummary
	var boxIDs []uuid.UUID

	resolveCashBox := func() (*SiteBoxSummary, error) {
		if query.PreferredCashBoxID != nil && *query.PreferredCashBoxID != uuid.Nil {
			preferred, err := queries.ExpenseDayCloseCashBoxByID(ctx, sqlcgen.ExpenseDayCloseCashBoxByIDParams{
				OrgID:     orgID,
				AccountID: *query.PreferredCashBoxID,
				SiteID:    query.SiteID,
			})
			if err == nil {
				return &SiteBoxSummary{AccountID: preferred.ID, Currency: preferred.Currency}, nil
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return nil, err
			}
		}
		first, err := queries.ExpenseDayCloseFirstCashBox(ctx, sqlcgen.ExpenseDayCloseFirstCashBoxParams{
			OrgID:  orgID,
			SiteID: query.SiteID,
		})
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		return &SiteBoxSummary{AccountID: first.ID, Currency: first.Currency}, nil
	}

	cashBox, err := resolveCashBox()
	if err != nil {
		return SiteCashBoxesSummary{}, err
	}
	if cashBox != nil {
		out.CashBox = cashBox
		boxIDs = append(boxIDs, cashBox.AccountID)
	}

	tipBox, err := queries.ExpenseDayCloseTipBox(ctx, sqlcgen.ExpenseDayCloseTipBoxParams{
		OrgID:  orgID,
		SiteID: query.SiteID,
	})
	if err == nil {
		out.TipBox = &SiteBoxSummary{AccountID: tipBox.ID, Currency: tipBox.Currency}
		boxIDs = append(boxIDs, tipBox.ID)
	} else if !errors.Is(err, sql.ErrNoRows) {
		return SiteCashBoxesSummary{}, err
	}

	if len(boxIDs) == 0 {
		return out, nil
	}

	excludedEntries := make(map[uuid.UUID]struct{})
	excludedPayments := make(map[uuid.UUID]struct{})
	if query.ExcludeDayCloseID != nil && *query.ExcludeDayCloseID != uuid.Nil {
		excluded, err := queries.ExpenseDayCloseExcludedEntries(ctx, sqlcgen.ExpenseDayCloseExcludedEntriesParams{
			OrgID:      orgID,
			DayCloseID: *query.ExcludeDayCloseID,
		})
		if err != nil {
			return SiteCashBoxesSummary{}, err
		}
		for _, row := range excluded {
			excludedEntries[row.ID] = struct{}{}
			if row.PaymentID.Valid {
				excludedPayments[row.PaymentID.UUID] = struct{}{}
			}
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
	queries := sqlcgen.New(tx)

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
	hasTipAdjustment := input.TipBoxAdjustment != nil && input.TipBoxAdjustment.DeltaMinor != 0
	if len(activeTotals) == 0 && len(activeTips) == 0 && !hasAdjustment && !hasTipAdjustment {
		return nil, nil
	}

	createdIDs := make([]uuid.UUID, 0, len(activeTotals)+len(activeTips)+2)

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
		adjEntryID, err := s.postDayCloseAdjustmentTx(ctx, tx, queries, orgID, input, *input.CashAdjustment, occurredAt, actor, "تعدیل شمارش صندوق ")
		if err != nil {
			return nil, err
		}
		createdIDs = append(createdIDs, adjEntryID)
	}
	if hasTipAdjustment {
		adjEntryID, err := s.postDayCloseAdjustmentTx(ctx, tx, queries, orgID, input, *input.TipBoxAdjustment, occurredAt, actor, "تعدیل شمارش صندوق انعام ")
		if err != nil {
			return nil, err
		}
		createdIDs = append(createdIDs, adjEntryID)
	}

	return createdIDs, nil
}

func (s *PostgresStore) postDayCloseAdjustmentTx(
	ctx context.Context,
	tx *sql.Tx,
	queries *sqlcgen.Queries,
	orgID uuid.UUID,
	input DayClosePostInput,
	adjustment DayCloseCashAdjustment,
	occurredAt time.Time,
	actor string,
	titlePrefix string,
) (uuid.UUID, error) {
	if err := ensureActiveAccountTx(ctx, tx, orgID, adjustment.MoneyAccountID); err != nil {
		return uuid.Nil, err
	}
	adjDir := EntryTypeIn
	absMinor := adjustment.DeltaMinor
	if absMinor < 0 {
		adjDir = EntryTypeOut
		absMinor = -absMinor
	}
	amountMinorStr := strconv.FormatInt(absMinor, 10)
	enteredAmount, err := fromMinorUnits(amountMinorStr)
	if err != nil {
		return uuid.Nil, err
	}
	adjEntryID := uuid.New()
	adjTitle := titlePrefix + strings.TrimSpace(input.BusinessDate)
	if err := queries.InsertExpenseDayCloseAdjustment(ctx, sqlcgen.InsertExpenseDayCloseAdjustmentParams{
		ID:                  adjEntryID,
		OrgID:               orgID,
		AdjustmentDirection: validText(adjDir),
		Title:               validText(adjTitle),
		EnteredAmount:       validText(enteredAmount),
		AmountMinorUnits:    validText(amountMinorStr),
		PurchaseAt:          validTime(occurredAt),
		AccountID:           validUUID(adjustment.MoneyAccountID),
		SiteID:              validUUID(input.SiteID),
		SourceID:            validUUID(input.DayCloseID),
		SourceVersion:       validInt32(input.Version),
		UploaderSubject:     actor,
	}); err != nil {
		return uuid.Nil, err
	}
	if _, err := s.snapshotRecordValuationsTx(ctx, tx, orgID, "entry", adjEntryID, amountMinorStr, occurredAt, 1); err != nil {
		return uuid.Nil, err
	}
	created, err := expenseSnapshotTx(ctx, tx, orgID, adjEntryID)
	if err != nil {
		return uuid.Nil, err
	}
	if _, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           orgID,
		EntityID:        adjEntryID,
		Action:          revisions.ActionCreated,
		Actor:           actor,
		After:           created,
		RecordUnchanged: true,
	}); err != nil {
		return uuid.Nil, err
	}
	if err := s.repostTx(ctx, tx, LedgerRepostEvent{
		OrgID:     orgID,
		ExpenseID: adjEntryID,
		Action:    revisions.ActionCreated,
		Revision:  1,
		Actor:     actor,
		After:     created,
	}); err != nil {
		return uuid.Nil, err
	}
	// The cash/tip adjustment is an A1/A2 posting (the money side is the entry's own account).
	if err := postLedgerEntryTx(ctx, tx, orgID, adjEntryID); err != nil {
		return uuid.Nil, err
	}
	return adjEntryID, nil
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
	isActive, err := sqlcgen.New(tx).ExpenseDayCloseActiveAccount(ctx, sqlcgen.ExpenseDayCloseActiveAccountParams{
		OrgID:     orgID,
		AccountID: accountID,
	})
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

	var person uuid.NullUUID
	if p.PersonPartyID != nil && *p.PersonPartyID != uuid.Nil {
		person = validUUID(*p.PersonPartyID)
	}

	queries := sqlcgen.New(tx)
	entryID := uuid.New()
	if err := queries.InsertExpenseDayCloseEntry(ctx, sqlcgen.InsertExpenseDayCloseEntryParams{
		ID:               entryID,
		OrgID:            orgID,
		Title:            validText(p.Title),
		CategoryID:       validUUID(p.CategoryID),
		EnteredAmount:    validText(enteredAmount),
		AmountMinorUnits: validText(amountMinorStr),
		PurchaseAt:       validTime(p.OccurredAt),
		AccountID:        validUUID(p.MoneyAccountID),
		PersonPartyID:    person,
		SiteID:           validUUID(p.SiteID),
		SourceID:         validUUID(p.DayCloseID),
		SourceVersion:    validInt32(p.Version),
		UploaderSubject:  p.Actor,
	}); err != nil {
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
	var reference sql.NullString
	if trimmedDate := strings.TrimSpace(p.BusinessDate); trimmedDate != "" {
		reference = validText(trimmedDate)
	}
	if err := queries.InsertExpenseDayClosePayment(ctx, sqlcgen.InsertExpenseDayClosePaymentParams{
		ID:                paymentID,
		OrgID:             orgID,
		MoneyAccountID:    validUUID(p.MoneyAccountID),
		SiteID:            validUUID(p.SiteID),
		EnteredAmount:     enteredAmount,
		AmountMinorUnits:  amountMinorStr,
		PaidAt:            p.OccurredAt,
		Method:            method,
		Reference:         reference,
		Note:              validText(p.Title),
		RecordedBySubject: p.Actor,
		IdempotencyKey:    validText(p.IdempotencyKey),
		RequestHash:       validText(reqHash),
	}); err != nil {
		return uuid.Nil, err
	}

	if err := queries.InsertExpenseDayClosePaymentAllocation(ctx, sqlcgen.InsertExpenseDayClosePaymentAllocationParams{
		ID:                uuid.New(),
		OrgID:             orgID,
		PaymentID:         paymentID,
		EntryID:           entryID,
		AmountMinorUnits:  amountMinorStr,
		RecordedBySubject: p.Actor,
	}); err != nil {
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
	// The sales or tips entry is journaled with its payment (the money side) in this
	// transaction. The payment has no counterparty, so it is not a journal record of its own.
	if err := postLedgerEntryTx(ctx, tx, orgID, entryID); err != nil {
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
	queries := sqlcgen.New(tx)
	originals, err := queries.ListExpenseDayCloseOriginals(ctx, sqlcgen.ListExpenseDayCloseOriginalsParams{
		OrgID:         orgID,
		DayCloseID:    input.DayCloseID,
		SourceVersion: validInt32(input.ClosedVersion),
	})
	if err != nil {
		return err
	}
	if len(originals) == 0 {
		return nil
	}

	voidReason := formatDayCloseVoidReason(input.Reason)
	reopenReason := strings.TrimSpace(input.Reason)

	for _, orig := range originals {
		occurredAt := orig.PurchaseAt.Time.UTC()
		if err := s.isPeriodClosed(ctx, orgID, occurredAt); err != nil {
			return err
		}

		// The journal row is read before the change: after the void the stored state no
		// longer carries the money, and the reversal needs the original as it was.
		prevJournal, err := loadLedgerBefore(ctx, tx, orgID, orig.ID)
		if err != nil {
			return err
		}
		if orig.Type == EntryTypeAdjustment {
			before, err := expenseSnapshotTx(ctx, tx, orgID, orig.ID)
			if err != nil {
				return err
			}
			revRes, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
				OrgID:           orgID,
				EntityID:        orig.ID,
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
			if err := queries.VoidExpenseDayCloseAdjustment(ctx, sqlcgen.VoidExpenseDayCloseAdjustmentParams{
				OrgID:           orgID,
				ID:              orig.ID,
				VoidedBySubject: validText(actor),
				VoidReason:      validText(voidReason),
			}); err != nil {
				return err
			}
			if err := s.repostTx(ctx, tx, LedgerRepostEvent{
				OrgID:     orgID,
				ExpenseID: orig.ID,
				Action:    revisions.ActionVoided,
				Revision:  revRes.Version,
				Actor:     actor,
				Before:    before,
				After:     before,
			}); err != nil {
				return err
			}
			// The voided adjustment is reversed in the journal at its void.
			if err := resyncLedgerEntryTx(ctx, tx, orgID, orig.ID, prevJournal, time.Now().UTC()); err != nil {
				return err
			}
			continue
		}

		// Void active payments linked to this day close entry.
		payments, err := queries.ListActivePaymentsForExpenseDayClose(ctx, sqlcgen.ListActivePaymentsForExpenseDayCloseParams{
			OrgID:   orgID,
			EntryID: orig.ID,
		})
		if err != nil {
			return err
		}

		for _, pay := range payments {
			voidedID, err := queries.VoidExpenseDayClosePayment(ctx, sqlcgen.VoidExpenseDayClosePaymentParams{
				OrgID:           orgID,
				ID:              pay.ID,
				VoidedBySubject: validText(actor),
				VoidReason:      validText(voidReason),
			})
			if err != nil {
				return err
			}

			snapshot, err := expenseSnapshotTx(ctx, tx, orgID, orig.ID)
			if err != nil {
				return err
			}
			if _, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
				OrgID:           orgID,
				EntityID:        orig.ID,
				Action:          revisions.ActionPaymentVoided,
				Actor:           actor,
				Before:          snapshot,
				After:           snapshot,
				Details:         map[string]any{"payment_id": voidedID, "amount_minor_units": pay.AmountMinorUnits, "reason": voidReason},
				RecordUnchanged: true,
			}); err != nil {
				return mapRecorderError(err)
			}
			refunded, err := paymentRefundedEvent(orgID, voidedID, voidedID, pay.AmountMinorUnits)
			if err != nil {
				return err
			}
			if err := outbox.Insert(ctx, tx, PaymentRefundedSubject, refunded); err != nil {
				return err
			}
		}

		// The day-close payments are voided: the sales or tips entry is reversed in the
		// journal. The system reversal row below is a 'reversal' entry, which the ledger
		// does not journal on its own (its reversal is this one).
		if err := resyncLedgerEntryTx(ctx, tx, orgID, orig.ID, prevJournal, time.Now().UTC()); err != nil {
			return err
		}

		// Insert system reversal entry referencing the original entry.
		revEntryID := uuid.New()
		revTitle := "برگشت " + orig.Title
		if strings.TrimSpace(orig.Title) == "" {
			revTitle = "برگشت بستن روز"
		}
		extrasMap := map[string]any{
			"reversed_entry_id":       orig.ID.String(),
			"reversed_source_version": input.ClosedVersion,
			"reopen_reason":           reopenReason,
		}
		extrasJSON, err := encodeExpenseExtras(extrasMap)
		if err != nil {
			return err
		}

		if err := queries.InsertExpenseDayCloseReversal(ctx, sqlcgen.InsertExpenseDayCloseReversalParams{
			ID:               revEntryID,
			OrgID:            orgID,
			Title:            validText(revTitle),
			CategoryID:       orig.CategoryID,
			EnteredAmount:    validText(orig.EnteredAmount),
			AmountMinorUnits: validText(orig.AmountMinorUnits),
			PurchaseAt:       validTime(occurredAt),
			Extras:           extrasJSON,
			AccountID:        orig.AccountID,
			SiteID:           orig.SiteID,
			SourceID:         validUUID(input.DayCloseID),
			SourceVersion:    validInt32(input.ReopenVersion),
			UploaderSubject:  actor,
		}); err != nil {
			return err
		}

		if _, err := s.snapshotRecordValuationsTx(ctx, tx, orgID, "entry", revEntryID, orig.AmountMinorUnits, occurredAt, 1); err != nil {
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
	queries := sqlcgen.New(tx)
	catID, err := queries.ExpenseDaySalesCategoryID(ctx, orgID)
	if err == nil {
		return catID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, err
	}

	// Minimal test fixtures may not have seeded restaurant template categories yet;
	// insert a default sales category so posted 'in' entries always satisfy the
	// non-null category constraint and carry nature='sales'.
	catID, err = queries.InsertExpenseDaySalesCategory(ctx, sqlcgen.InsertExpenseDaySalesCategoryParams{
		ID:    uuid.New(),
		OrgID: orgID,
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("ensure sales category: %w", err)
	}
	return catID, nil
}

func ensureTipsCategoryTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID) (uuid.UUID, error) {
	queries := sqlcgen.New(tx)
	catID, err := queries.ExpenseDayTipsCategoryID(ctx, orgID)
	if err == nil {
		return catID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, err
	}

	catID, err = queries.InsertExpenseDayTipsCategory(ctx, sqlcgen.InsertExpenseDayTipsCategoryParams{
		ID:    uuid.New(),
		OrgID: orgID,
	})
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

// validText, validUUID, validTime and validInt32 wrap values that sqlc types as
// nullable columns. Every value bound by day close is set, so each is valid.
func validText(value string) sql.NullString {
	return sql.NullString{String: value, Valid: true}
}

func validUUID(id uuid.UUID) uuid.NullUUID {
	return uuid.NullUUID{UUID: id, Valid: true}
}

func validTime(value time.Time) sql.NullTime {
	return sql.NullTime{Time: value, Valid: true}
}

func validInt32(value int) sql.NullInt32 {
	return sql.NullInt32{Int32: int32(value), Valid: true}
}

func formatDayCloseVoidReason(reason string) string {
	trimmed := strings.TrimSpace(reason)
	full := "بازگشایی مجدد بست روز: " + trimmed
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

		artifactRows, qErr := sqlcgen.New(dbtx).ListExpenseDayCloseArtifactEntries(ctx, sqlcgen.ListExpenseDayCloseArtifactEntriesParams{
			OrgID:        orgID,
			SourceIdsCsv: strings.Join(idStrs, ","),
		})
		if qErr != nil {
			return qErr
		}
		for _, row := range artifactRows {
			dcID := row.SourceID.UUID
			if targetVersions[dcID] != int(row.SourceVersion.Int32) {
				continue
			}
			matched = append(matched, matchedEntry{
				id:          row.ID,
				dayCloseID:  dcID,
				entryType:   row.Type,
				nature:      row.Nature,
				amountMinor: row.AmountMinorUnits,
			})
			entryIDs = append(entryIDs, row.ID)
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
