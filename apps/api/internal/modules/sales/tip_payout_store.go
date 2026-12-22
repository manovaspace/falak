package sales

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

// TipPayout is one recorded payout from the tip box. Lines hold each recipient's amount.
type TipPayout struct {
	ID             uuid.UUID       `json:"id"`
	SiteID         uuid.UUID       `json:"site_id"`
	Pool           string          `json:"pool"`
	PersonPartyID  *uuid.UUID      `json:"person_party_id,omitempty"`
	Kind           string          `json:"kind"`
	SplitMode      string          `json:"split_mode"`
	Period         *string         `json:"period,omitempty"`
	TotalMinor     int64           `json:"total_minor"`
	IdempotencyKey string          `json:"idempotency_key"`
	ActorSubject   string          `json:"actor_subject"`
	CreatedAt      time.Time       `json:"created_at"`
	Lines          []TipPayoutLine `json:"lines"`
}

// TipPayoutLine is one recipient's amount. Minutes is set only for an hours split.
type TipPayoutLine struct {
	RecipientPartyID uuid.UUID `json:"recipient_party_id"`
	Minutes          *int64    `json:"minutes,omitempty"`
	AmountMinor      int64     `json:"amount_minor"`
}

// TipPayoutRequest is a validated payout the handler asks for. Recipients carry minutes
// for an hours split and are ignored otherwise.
type TipPayoutRequest struct {
	SiteID         uuid.UUID
	Pool           string
	PersonPartyID  *uuid.UUID
	Kind           string
	MenuValueMinor int64
	SplitMode      string
	Period         *string
	Recipients     []TipRecipient
	IdempotencyKey string
	ActorSubject   string
	OccurredAt     time.Time
}

// TipPayoutPostInput is what Finance receives inside the payout transaction: the out
// entries of nature held_for_others from the tip box, and for a food payout the sale at
// menu value. Finance posts it through the caller's transaction (database.WithTx).
type TipPayoutPostInput struct {
	PayoutID       uuid.UUID
	SiteID         uuid.UUID
	Pool           string
	Kind           string
	TotalMinor     int64
	MenuValueMinor int64
	Lines          []TipShare
	OccurredAt     time.Time
	ActorSubject   string
}

// TipPayoutFinance posts a payout into Finance inside the transaction on ctx. The HTTP
// wiring adapts expenses.PostTipPayout to it; a nil port refuses the payout before anything is written.
type TipPayoutFinance interface {
	PostTipPayout(ctx context.Context, input TipPayoutPostInput) ([]uuid.UUID, error)
}

// TipBalancesView is the balance of one site: the shared pool and each person's tips.
type TipBalancesView struct {
	SiteID      uuid.UUID
	SharedMinor int64
	Persons     map[uuid.UUID]int64
}

// TipHoursReader returns the minutes each party worked at a site in one YYYY-MM period.
// It is the only thing sales reads from people (manovaspace/falak#545 work logs).
type TipHoursReader interface {
	WorkMinutesByParty(ctx context.Context, siteID uuid.UUID, period string) (map[uuid.UUID]int64, error)
}

// TipPayoutStore reads tip balances, lists payout history, and records payouts for a site.
type TipPayoutStore interface {
	TipBalances(ctx context.Context, siteID uuid.UUID) (TipBalancesView, error)
	ListTipPayouts(ctx context.Context, siteID *uuid.UUID, limit int) ([]TipPayout, error)
	PayTips(ctx context.Context, req TipPayoutRequest, finance TipPayoutFinance) (TipPayout, bool, error)
}

var _ TipPayoutStore = (*PostgresStore)(nil)

// TipBalances derives the site's balances from closed day closes minus the payouts.
func (s *PostgresStore) TipBalances(ctx context.Context, siteID uuid.UUID) (TipBalancesView, error) {
	return tipBalancesWith(ctx, s.queries, orgID(ctx), siteID)
}

func tipBalancesWith(ctx context.Context, q *sqlcgen.Queries, org, siteID uuid.UUID) (TipBalancesView, error) {
	ledgerRows, err := q.TipLedgerTotalsBySite(ctx, sqlcgen.TipLedgerTotalsBySiteParams{OrgID: org, SiteID: siteID})
	if err != nil {
		return TipBalancesView{}, err
	}
	paidRows, err := q.TipPayoutTotalsBySite(ctx, sqlcgen.TipPayoutTotalsBySiteParams{OrgID: org, SiteID: siteID})
	if err != nil {
		return TipBalancesView{}, err
	}
	ledger := make([]TipLedgerRow, 0, len(ledgerRows))
	for _, r := range ledgerRows {
		row := TipLedgerRow{SplitMode: r.SplitMode, AmountMinor: r.AmountMinor}
		if r.PersonPartyID.Valid {
			id := r.PersonPartyID.UUID
			row.PersonPartyID = &id
		}
		ledger = append(ledger, row)
	}
	paid := make([]TipPaidRow, 0, len(paidRows))
	for _, r := range paidRows {
		paid = append(paid, TipPaidRow{Pool: r.Pool, RecipientPartyID: r.RecipientPartyID, AmountMinor: r.AmountMinor})
	}
	balances := ComputeTipBalances(ledger, paid)
	return TipBalancesView{SiteID: siteID, SharedMinor: balances.SharedMinor, Persons: balances.Persons}, nil
}

// ListTipPayouts returns recorded tip payouts for the org, optionally filtered by site,
// ordered newest first and bounded to at most 200 rows (default 50).
func (s *PostgresStore) ListTipPayouts(ctx context.Context, siteID *uuid.UUID, limit int) ([]TipPayout, error) {
	if limit <= 0 {
		limit = defaultTipPayoutLimit
	}
	if limit > maxTipPayoutLimit {
		limit = maxTipPayoutLimit
	}
	org := orgID(ctx)
	var site uuid.NullUUID
	if siteID != nil && *siteID != uuid.Nil {
		site = uuid.NullUUID{UUID: *siteID, Valid: true}
	}
	rows, err := s.queries.ListTipPayouts(ctx, sqlcgen.ListTipPayoutsParams{
		OrgID:    org,
		SiteID:   site,
		RowLimit: int32(limit),
	})
	if err != nil {
		return nil, err
	}
	out := make([]TipPayout, 0, len(rows))
	for _, header := range rows {
		payout, err := loadTipPayout(ctx, s.queries, org, header)
		if err != nil {
			return nil, err
		}
		out = append(out, payout)
	}
	return out, nil
}

// PayTips records one payout. It takes a per-site advisory lock, re-reads the balance
// inside the lock, plans the amounts, writes the payout rows and posts Finance in one
// transaction. A repeated idempotency key returns the payout already made (replayed=true).
// A key used for a different pool, person or kind is a conflict.
func (s *PostgresStore) PayTips(ctx context.Context, req TipPayoutRequest, finance TipPayoutFinance) (TipPayout, bool, error) {
	if finance == nil {
		return TipPayout{}, false, errTipPayoutFinanceUnavailable
	}
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return TipPayout{}, false, err
	}
	defer func() { _ = tx.Rollback() }()
	q := s.queries.WithTx(tx)

	if err := q.LockTipPool(ctx, org.String()+":"+req.SiteID.String()); err != nil {
		return TipPayout{}, false, err
	}

	existing, err := q.GetTipPayoutByIdempotencyKey(ctx, sqlcgen.GetTipPayoutByIdempotencyKeyParams{
		OrgID:          org,
		IdempotencyKey: req.IdempotencyKey,
	})
	switch {
	case err == nil:
		if !sameTipPayoutTarget(existing, req) {
			return TipPayout{}, false, conflictError(apierr.Conflict, "idempotency key was used for a different tip payout")
		}
		payout, err := loadTipPayout(ctx, q, org, existing)
		if err != nil {
			return TipPayout{}, false, err
		}
		return payout, true, nil
	case !errors.Is(err, sql.ErrNoRows):
		return TipPayout{}, false, err
	}

	balances, err := tipBalancesWith(ctx, q, org, req.SiteID)
	if err != nil {
		return TipPayout{}, false, err
	}
	plan, err := planTipPayout(req, balances)
	if err != nil {
		return TipPayout{}, false, err
	}

	payoutID := uuid.New()
	var person uuid.NullUUID
	if req.PersonPartyID != nil {
		person = uuid.NullUUID{UUID: *req.PersonPartyID, Valid: true}
	}
	var period sql.NullString
	if req.Period != nil {
		period = sql.NullString{String: *req.Period, Valid: true}
	}
	header, err := q.InsertTipPayout(ctx, sqlcgen.InsertTipPayoutParams{
		ID:             payoutID,
		OrgID:          org,
		SiteID:         req.SiteID,
		Pool:           req.Pool,
		PersonPartyID:  person,
		Kind:           req.Kind,
		SplitMode:      req.SplitMode,
		Period:         period,
		TotalMinor:     plan.TotalMinor,
		IdempotencyKey: req.IdempotencyKey,
		ActorSubject:   req.ActorSubject,
	})
	if err != nil {
		return TipPayout{}, false, err
	}
	lines := make([]TipPayoutLine, 0, len(plan.Lines))
	for i, share := range plan.Lines {
		line := TipPayoutLine{RecipientPartyID: share.PartyID, AmountMinor: share.AmountMinor}
		var minutes sql.NullInt64
		if req.SplitMode == TipSplitHours {
			m := share.Minutes
			line.Minutes = &m
			minutes = sql.NullInt64{Int64: m, Valid: true}
		}
		if err := q.InsertTipPayoutLine(ctx, sqlcgen.InsertTipPayoutLineParams{
			ID:               uuid.New(),
			OrgID:            org,
			PayoutID:         payoutID,
			RecipientPartyID: share.PartyID,
			Minutes:          minutes,
			AmountMinor:      share.AmountMinor,
			Position:         int32(i),
		}); err != nil {
			return TipPayout{}, false, err
		}
		lines = append(lines, line)
	}

	if _, err := finance.PostTipPayout(database.WithTx(ctx, tx), TipPayoutPostInput{
		PayoutID:       payoutID,
		SiteID:         req.SiteID,
		Pool:           req.Pool,
		Kind:           req.Kind,
		TotalMinor:     plan.TotalMinor,
		MenuValueMinor: plan.MenuValueMinor,
		Lines:          plan.Lines,
		OccurredAt:     req.OccurredAt,
		ActorSubject:   req.ActorSubject,
	}); err != nil {
		return TipPayout{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return TipPayout{}, false, err
	}
	return mapTipPayout(header, lines), false, nil
}

// errTipPayoutFinanceUnavailable is returned when no Finance poster is wired. Payouts are
// refused before anything is written.
var errTipPayoutFinanceUnavailable = errors.New("tip payout finance posting is not configured")

// tipPayoutPlan is what one payout pays: the total, the menu value of a food payout and
// the recipients' shares.
type tipPayoutPlan struct {
	TotalMinor     int64
	MenuValueMinor int64
	Lines          []TipShare
}

// planTipPayout computes the amounts from the balances. A person payout pays the whole
// balance in cash, or the menu value of the food in kind (never more than the balance). A
// shared payout pays the whole shared pool, split by the request's mode.
func planTipPayout(req TipPayoutRequest, balances TipBalancesView) (tipPayoutPlan, error) {
	switch req.Pool {
	case TipPoolPerson:
		if req.PersonPartyID == nil {
			return tipPayoutPlan{}, invalidError(apierr.InvalidID, "person_party_id is required for a person payout")
		}
		current := balances.Persons[*req.PersonPartyID]
		if current <= 0 {
			return tipPayoutPlan{}, invalidError(apierr.InvalidRequest, "no tip balance to pay for this person")
		}
		if req.Kind == TipPayoutKindFood {
			if req.MenuValueMinor <= 0 {
				return tipPayoutPlan{}, invalidError(apierr.InvalidAmount, "menu_value_minor must be positive for a food payout")
			}
			if req.MenuValueMinor%minorUnitsPerToman != 0 {
				return tipPayoutPlan{}, invalidError(apierr.FractionalToman, "menu_value_minor must be a whole Toman (a multiple of 10 Rial minor units)")
			}
			if req.MenuValueMinor > current {
				return tipPayoutPlan{}, invalidError(apierr.InvalidAmount, "food menu value exceeds the person's tip balance")
			}
			return tipPayoutPlan{
				TotalMinor:     req.MenuValueMinor,
				MenuValueMinor: req.MenuValueMinor,
				Lines:          []TipShare{{PartyID: *req.PersonPartyID, AmountMinor: req.MenuValueMinor}},
			}, nil
		}
		return tipPayoutPlan{
			TotalMinor: current,
			Lines:      []TipShare{{PartyID: *req.PersonPartyID, AmountMinor: current}},
		}, nil
	case TipPoolShared:
		if balances.SharedMinor <= 0 {
			return tipPayoutPlan{}, invalidError(apierr.InvalidRequest, "no shared tip balance to pay at this site")
		}
		lines, err := SplitSharedTip(balances.SharedMinor, req.Recipients, req.SplitMode)
		if err != nil {
			return tipPayoutPlan{}, err
		}
		return tipPayoutPlan{TotalMinor: balances.SharedMinor, Lines: lines}, nil
	default:
		return tipPayoutPlan{}, invalidError(apierr.InvalidRequest, "pool must be shared or person")
	}
}

// sameTipPayoutTarget reports whether a stored payout answers the same request.
func sameTipPayoutTarget(stored sqlcgen.SalesTipPayout, req TipPayoutRequest) bool {
	if stored.SiteID != req.SiteID || stored.Pool != req.Pool || stored.Kind != req.Kind || stored.SplitMode != req.SplitMode {
		return false
	}
	if (req.PersonPartyID == nil) != !stored.PersonPartyID.Valid {
		return false
	}
	if req.PersonPartyID != nil && stored.PersonPartyID.UUID != *req.PersonPartyID {
		return false
	}
	return true
}

func loadTipPayout(ctx context.Context, q *sqlcgen.Queries, org uuid.UUID, header sqlcgen.SalesTipPayout) (TipPayout, error) {
	rows, err := q.ListTipPayoutLines(ctx, sqlcgen.ListTipPayoutLinesParams{OrgID: org, PayoutID: header.ID})
	if err != nil {
		return TipPayout{}, err
	}
	lines := make([]TipPayoutLine, 0, len(rows))
	for _, r := range rows {
		line := TipPayoutLine{RecipientPartyID: r.RecipientPartyID, AmountMinor: r.AmountMinor}
		if r.Minutes.Valid {
			m := r.Minutes.Int64
			line.Minutes = &m
		}
		lines = append(lines, line)
	}
	return mapTipPayout(header, lines), nil
}

func mapTipPayout(header sqlcgen.SalesTipPayout, lines []TipPayoutLine) TipPayout {
	out := TipPayout{
		ID:             header.ID,
		SiteID:         header.SiteID,
		Pool:           header.Pool,
		Kind:           header.Kind,
		SplitMode:      header.SplitMode,
		TotalMinor:     header.TotalMinor,
		IdempotencyKey: header.IdempotencyKey,
		ActorSubject:   header.ActorSubject,
		CreatedAt:      header.CreatedAt,
		Lines:          lines,
	}
	if header.PersonPartyID.Valid {
		id := header.PersonPartyID.UUID
		out.PersonPartyID = &id
	}
	if header.Period.Valid {
		p := header.Period.String
		out.Period = &p
	}
	return out
}
