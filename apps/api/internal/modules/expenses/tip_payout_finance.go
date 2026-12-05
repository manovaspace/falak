package expenses

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// This file posts a tip payout into Finance (manovaspace/falak#547, money design section 8).
// It runs inside the caller's transaction (database.WithTx), like the day-close posting.
//
// Per recipient line: one out entry in the tips category (nature held_for_others) paid out
// of the site's tip box, with the recipient as person_party_id. For a food payout: one in
// entry in the sales category at the menu value, into the tip box, so profit moves by the
// food's sale only and the tip box nets to zero for the food.

const (
	tipPayoutSourceTitle = "پرداخت انعام"
	tipPayoutFoodTitle   = "فروش غذا از انعام"
)

// ErrTipBoxNotFound means the site has no active tip box to pay tips from.
var ErrTipBoxNotFound = errors.New("no active tip box configured for site")

// TipPayoutPoster is the Finance port for tip payouts. The sales module reaches it through
// an adapter in the HTTP wiring, so sales and expenses never import each other.
type TipPayoutPoster interface {
	PostTipPayout(ctx context.Context, input TipPayoutPost) ([]uuid.UUID, error)
}

var _ TipPayoutPoster = (*PostgresStore)(nil)

// TipPayoutPost is one payout to post. Lines are the recipients' amounts in minor units.
type TipPayoutPost struct {
	PayoutID       uuid.UUID
	SiteID         uuid.UUID
	Kind           string
	TotalMinor     int64
	MenuValueMinor int64
	Lines          []TipPayoutPostLine
	OccurredAt     time.Time
	ActorSubject   string
}

// TipPayoutPostLine is one recipient's amount of a payout.
type TipPayoutPostLine struct {
	PersonPartyID uuid.UUID
	AmountMinor   int64
}

// PostTipPayout posts the payout's Finance entries through the transaction on ctx. It
// refuses to run outside a transaction, so the entries and the sales payout rows commit
// or roll back together.
func (s *PostgresStore) PostTipPayout(ctx context.Context, input TipPayoutPost) ([]uuid.UUID, error) {
	tx, ok := database.TxFrom(ctx)
	if !ok {
		return nil, errors.New("tip payout posting requires a transaction")
	}
	if tx == nil {
		return nil, errors.New("tx is required")
	}
	return s.postTipPayoutTx(ctx, tx, input)
}

func (s *PostgresStore) postTipPayoutTx(ctx context.Context, tx *sql.Tx, input TipPayoutPost) ([]uuid.UUID, error) {
	if input.PayoutID == uuid.Nil || input.SiteID == uuid.Nil {
		return nil, errors.New("payout_id and site_id are required")
	}
	actor := strings.TrimSpace(input.ActorSubject)
	if actor == "" {
		return nil, errors.New("actor subject is required")
	}
	occurredAt := input.OccurredAt.UTC()
	if occurredAt.IsZero() {
		return nil, errors.New("occurred_at is required")
	}
	if input.TotalMinor <= 0 {
		return nil, errors.New("tip payout total must be positive")
	}

	orgID := tenancy.MustOrg(ctx)
	if err := s.isPeriodClosed(ctx, orgID, occurredAt); err != nil {
		return nil, err
	}
	boxes, err := s.SiteCashBoxesSummary(ctx, SiteCashBoxesQuery{
		SiteID:      input.SiteID,
		WindowStart: occurredAt,
		WindowEnd:   occurredAt,
	})
	if err != nil {
		return nil, err
	}
	if boxes.TipBox == nil {
		return nil, ErrTipBoxNotFound
	}
	tipBoxID := boxes.TipBox.AccountID
	if err := ensureActiveAccountTx(ctx, tx, orgID, tipBoxID); err != nil {
		return nil, err
	}
	tipsCategoryID, err := ensureTipsCategoryTx(ctx, tx, orgID)
	if err != nil {
		return nil, err
	}

	created := make([]uuid.UUID, 0, len(input.Lines)+1)
	for _, line := range input.Lines {
		if line.AmountMinor <= 0 {
			continue
		}
		person := line.PersonPartyID
		entryID, err := s.postTipPayoutEntryTx(ctx, tx, orgID, tipPayoutEntryParams{
			PayoutID:       input.PayoutID,
			SiteID:         input.SiteID,
			Direction:      EntryTypeOut,
			Title:          tipPayoutSourceTitle,
			CategoryID:     tipsCategoryID,
			MoneyAccountID: tipBoxID,
			PersonPartyID:  &person,
			AmountMinor:    line.AmountMinor,
			OccurredAt:     occurredAt,
			Actor:          actor,
		})
		if err != nil {
			return nil, err
		}
		created = append(created, entryID)
	}

	if input.Kind == "food" && input.MenuValueMinor > 0 {
		salesCategoryID, err := ensureSalesCategoryTx(ctx, tx, orgID)
		if err != nil {
			return nil, err
		}
		entryID, err := s.postTipPayoutEntryTx(ctx, tx, orgID, tipPayoutEntryParams{
			PayoutID:       input.PayoutID,
			SiteID:         input.SiteID,
			Direction:      EntryTypeIn,
			Title:          tipPayoutFoodTitle,
			CategoryID:     salesCategoryID,
			MoneyAccountID: tipBoxID,
			AmountMinor:    input.MenuValueMinor,
			OccurredAt:     occurredAt,
			Actor:          actor,
		})
		if err != nil {
			return nil, err
		}
		created = append(created, entryID)
	}
	return created, nil
}

type tipPayoutEntryParams struct {
	PayoutID       uuid.UUID
	SiteID         uuid.UUID
	Direction      string
	Title          string
	CategoryID     uuid.UUID
	MoneyAccountID uuid.UUID
	PersonPartyID  *uuid.UUID
	AmountMinor    int64
	OccurredAt     time.Time
	Actor          string
}

// postTipPayoutEntryTx writes one posted entry (type Direction) and its cash payout in the
// same direction, allocated to it, with valuation snapshots, the revision record and the
// ledger repost. The insert statements are the tip-payout queries; the snapshot, revision,
// outbox and repost steps are shared with the day-close posting.
func (s *PostgresStore) postTipPayoutEntryTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, p tipPayoutEntryParams) (uuid.UUID, error) {
	if err := ensureActiveAccountTx(ctx, tx, orgID, p.MoneyAccountID); err != nil {
		return uuid.Nil, err
	}
	amountMinorStr := strconv.FormatInt(p.AmountMinor, 10)
	enteredAmount, err := fromMinorUnits(amountMinorStr)
	if err != nil {
		return uuid.Nil, err
	}
	var person uuid.NullUUID
	if p.PersonPartyID != nil && *p.PersonPartyID != uuid.Nil {
		person = validUUID(*p.PersonPartyID)
	}

	queries := sqlcgen.New(tx)
	entryID := uuid.New()
	if err := queries.InsertExpenseTipPayoutEntry(ctx, sqlcgen.InsertExpenseTipPayoutEntryParams{
		ID:               entryID,
		OrgID:            orgID,
		Type:             p.Direction,
		Title:            validText(p.Title),
		CategoryID:       validUUID(p.CategoryID),
		EnteredAmount:    validText(enteredAmount),
		AmountMinorUnits: validText(amountMinorStr),
		PurchaseAt:       validTime(p.OccurredAt),
		AccountID:        validUUID(p.MoneyAccountID),
		PersonPartyID:    person,
		SiteID:           validUUID(p.SiteID),
		SourceID:         validUUID(p.PayoutID),
		UploaderSubject:  p.Actor,
	}); err != nil {
		return uuid.Nil, err
	}
	if _, err := s.snapshotRecordValuationsTx(ctx, tx, orgID, "entry", entryID, amountMinorStr, p.OccurredAt, 1); err != nil {
		return uuid.Nil, err
	}
	snapshot, err := expenseSnapshotTx(ctx, tx, orgID, entryID)
	if err != nil {
		return uuid.Nil, err
	}
	if _, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           orgID,
		EntityID:        entryID,
		Action:          revisions.ActionCreated,
		Actor:           p.Actor,
		After:           snapshot,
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
		After:     snapshot,
	}); err != nil {
		return uuid.Nil, err
	}

	paymentID := uuid.New()
	reqHash := financePaymentRequestHash(
		p.Direction,
		p.MoneyAccountID.String(),
		amountMinorStr,
		PaymentMethodCash,
		"",
		"",
		entryID.String()+":"+amountMinorStr,
	)
	if err := queries.InsertExpenseTipPayoutPayment(ctx, sqlcgen.InsertExpenseTipPayoutPaymentParams{
		ID:                paymentID,
		OrgID:             orgID,
		Direction:         p.Direction,
		MoneyAccountID:    validUUID(p.MoneyAccountID),
		SiteID:            validUUID(p.SiteID),
		EnteredAmount:     enteredAmount,
		AmountMinorUnits:  amountMinorStr,
		PaidAt:            p.OccurredAt,
		Method:            PaymentMethodCash,
		Note:              validText(p.Title),
		RecordedBySubject: p.Actor,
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
		Method:            PaymentMethodCash,
		Note:              optionalTrim(p.Title),
		RecordedBySubject: p.Actor,
	}); err != nil {
		return uuid.Nil, err
	}
	// The payout entry is journaled with its cash payment (the money side) in this
	// transaction: a recipient line is held_for_others (E6), a food variant is sales (E9).
	if err := postLedgerEntryTx(ctx, tx, orgID, entryID); err != nil {
		return uuid.Nil, err
	}
	return entryID, nil
}
