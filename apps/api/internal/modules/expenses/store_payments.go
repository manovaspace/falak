package expenses

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/orbit-auth/tenancy"
)

const settledPaymentChequeCondition = `(
	p.cheque_id IS NULL
	OR EXISTS (
		SELECT 1 FROM expenses.cheques ch
		WHERE ch.org_id = p.org_id AND ch.id = p.cheque_id
		  AND (
			(p.direction = 'out' AND ((ch.direction = 'issued' AND ch.status IN ('delivered', 'cleared')) OR (ch.direction = 'received' AND ch.status = 'transferred')))
			OR (p.direction = 'in' AND ch.direction = 'received' AND ch.status IN ('received', 'confirmed', 'deposited', 'cleared', 'transferred'))
		  )
	)
)`

const committedPaymentChequeCondition = `(
	p.cheque_id IS NULL
	OR EXISTS (
		SELECT 1 FROM expenses.cheques ch
		WHERE ch.org_id = p.org_id AND ch.id = p.cheque_id
		  AND (
			(p.direction = 'out' AND ((ch.direction = 'issued' AND ch.status IN ('drafted', 'registered', 'delivered', 'cleared')) OR (ch.direction = 'received' AND ch.status = 'transferred')))
			OR (p.direction = 'in' AND ch.direction = 'received' AND ch.status IN ('received', 'confirmed', 'deposited', 'cleared', 'transferred'))
		  )
	)
)`

func isChequePaymentUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "payments_org_cheque_direction_active_uq"
}

func validateAndLockChequeForPaymentTx(
	ctx context.Context,
	tx *sql.Tx,
	orgID uuid.UUID,
	chequeID uuid.UUID,
	direction string,
	moneyAccountID *uuid.UUID,
	amountMinor int64,
) (effectiveAccountID *uuid.UUID, siteID *uuid.UUID, isCleared bool, err error) {
	var (
		chDirection string
		chPurpose   string
		chAccID     uuid.NullUUID
		chSiteID    uuid.NullUUID
		chAmount    int64
		chStatus    string
	)
	err = tx.QueryRowContext(ctx, `SELECT
		ch.direction, ch.purpose, ch.money_account_id, ma.site_id, ch.amount_minor_units, ch.status
		FROM expenses.cheques ch
		LEFT JOIN expenses.accounts ma ON ma.org_id = ch.org_id AND ma.id = ch.money_account_id
		WHERE ch.org_id = $1 AND ch.id = $2
		FOR UPDATE OF ch`, orgID, chequeID).Scan(
		&chDirection, &chPurpose, &chAccID, &chSiteID, &chAmount, &chStatus,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, false, ErrChequeNotFound
	}
	if err != nil {
		return nil, nil, false, err
	}
	if chPurpose != string(ChequePurposePayment) {
		return nil, nil, false, ErrChequeInvalidPurpose
	}
	switch ChequeStatus(chStatus) {
	case ChequeStatusCancelled, ChequeStatusBounced, ChequeStatusReturned:
		return nil, nil, false, ErrChequePaymentNotAllowed
	}
	if chDirection == string(ChequeDirectionIssued) {
		if direction != EntryTypeOut {
			return nil, nil, false, ErrChequePaymentDirectionMismatch
		}
	} else {
		if chStatus == string(ChequeStatusTransferred) {
			if direction != EntryTypeOut {
				return nil, nil, false, ErrChequePaymentDirectionMismatch
			}
		} else if direction != EntryTypeIn {
			return nil, nil, false, ErrChequePaymentDirectionMismatch
		}
	}
	if chAmount <= 0 || chAmount != amountMinor {
		return nil, nil, false, ErrChequePaymentAmountMismatch
	}

	effectiveAccountID = moneyAccountID
	if chDirection != string(ChequeDirectionReceived) || chStatus != string(ChequeStatusTransferred) {
		if chAccID.Valid {
			if moneyAccountID != nil && *moneyAccountID != chAccID.UUID {
				return nil, nil, false, ErrChequePaymentAccountMismatch
			}
			id := chAccID.UUID
			effectiveAccountID = &id
			if chSiteID.Valid {
				s := chSiteID.UUID
				siteID = &s
			}
		}
	}

	var alreadyLinked bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(
		SELECT 1 FROM expenses.payments
		WHERE org_id = $1 AND cheque_id = $2 AND direction = $3 AND voided_at IS NULL
	)`, orgID, chequeID, direction).Scan(&alreadyLinked); err != nil {
		return nil, nil, false, err
	}
	if alreadyLinked {
		return nil, nil, false, ErrChequeAlreadyLinkedToPayment
	}

	return effectiveAccountID, siteID, chStatus == string(ChequeStatusCleared), nil
}

func (s *PostgresStore) ListOpenEntriesForCounterparty(
	ctx context.Context,
	direction string,
	counterpartyPartyID uuid.UUID,
	sites SiteScopeFilter,
) ([]OpenEntry, error) {
	orgID := tenancy.MustOrg(ctx)
	where := " WHERE r.org_id=$1 AND r.record_status='posted' AND r.type=$2 AND r.counterparty_party_id=$3 AND " + sqlNonPayrollRowPredicate("r") + " AND (r.amount_minor_units - r.payable_reduction_minor_units - COALESCE(pay.paid,0)) > 0"
	args := []any{orgID, direction, counterpartyPartyID}
	where, args = applyExpenseSiteScope(where, args, sites)

	rows, err := s.db.QueryContext(ctx, `SELECT
		r.id, r.title, c.name_fa, c.name_en, r.due_on, r.purchase_at,
		r.amount_minor_units::bigint, (r.amount_minor_units - r.payable_reduction_minor_units - COALESCE(pay.paid,0))::bigint
		FROM expenses.expenses r
		LEFT JOIN expenses.expense_categories c ON c.org_id=r.org_id AND c.id=r.category_id
		LEFT JOIN LATERAL (
			SELECT COALESCE(SUM(pa.amount_minor_units),0) AS paid
			FROM expenses.payment_allocations pa
			JOIN expenses.payments p ON p.org_id=pa.org_id AND p.id=pa.payment_id
			WHERE pa.org_id=r.org_id AND pa.entry_id=r.id AND p.voided_at IS NULL AND `+settledPaymentChequeCondition+`
		) pay ON TRUE`+where+`
		ORDER BY COALESCE(r.due_on, (r.purchase_at AT TIME ZONE 'Asia/Tehran')::date) ASC, r.purchase_at ASC, r.id ASC`, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]OpenEntry, 0)
	for rows.Next() {
		var (
			item     OpenEntry
			title    sql.NullString
			catFA    sql.NullString
			catEN    sql.NullString
			dueOn    sql.NullTime
			occurred time.Time
		)
		if err := rows.Scan(
			&item.ID, &title, &catFA, &catEN, &dueOn, &occurred,
			&item.TotalMinor, &item.RemainingMinor,
		); err != nil {
			return nil, err
		}
		item.Title = nullStrPtr(title)
		item.CategoryNameFA = nullStrPtr(catFA)
		item.CategoryNameEN = nullStrPtr(catEN)
		if dueOn.Valid {
			d := dueOn.Time.UTC()
			item.DueOn = &d
		}
		item.OccurredAt = occurred.UTC()
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *PostgresStore) EntrySiteIDs(ctx context.Context, entryIDs []uuid.UUID) (map[uuid.UUID]*uuid.UUID, error) {
	result := make(map[uuid.UUID]*uuid.UUID, len(entryIDs))
	if len(entryIDs) == 0 {
		return result, nil
	}
	orgID := tenancy.MustOrg(ctx)
	rows, err := s.db.QueryContext(ctx, `SELECT id, site_id FROM expenses.expenses WHERE org_id=$1 AND id = ANY($2::uuid[])`, orgID, entryIDs)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var (
			id     uuid.UUID
			siteID uuid.NullUUID
		)
		if err := rows.Scan(&id, &siteID); err != nil {
			return nil, err
		}
		if siteID.Valid {
			v := siteID.UUID
			result[id] = &v
		} else {
			result[id] = nil
		}
	}
	return result, rows.Err()
}

func (s *PostgresStore) FinancePaymentByIdempotencyKey(ctx context.Context, key string) (FinancePayment, bool, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return FinancePayment{}, false, nil
	}
	orgID := tenancy.MustOrg(ctx)
	var id uuid.UUID
	err := s.db.QueryRowContext(ctx, `SELECT id FROM expenses.payments WHERE org_id=$1 AND idempotency_key=$2`, orgID, key).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return FinancePayment{}, false, nil
	}
	if err != nil {
		return FinancePayment{}, false, err
	}
	payment, err := s.GetFinancePayment(ctx, id)
	if err != nil {
		return FinancePayment{}, false, err
	}
	return payment, true, nil
}

func (s *PostgresStore) CreateFinancePayment(ctx context.Context, input FinancePaymentCreateInput) (FinancePayment, error) {
	if existing, found, err := s.FinancePaymentByIdempotencyKey(ctx, input.IdempotencyKey); err != nil {
		return FinancePayment{}, err
	} else if found {
		if existing.RequestHash != "" && existing.RequestHash != input.RequestHash {
			return FinancePayment{}, ErrIdempotencyKeyConflict
		}
		return existing, nil
	}

	orgID := tenancy.MustOrg(ctx)
	amountMinor, err := strconv.ParseInt(strings.TrimSpace(input.AmountMinorUnits), 10, 64)
	if err != nil || amountMinor <= 0 {
		return FinancePayment{}, errPaymentAmount
	}

	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return FinancePayment{}, err
	}
	defer func() { _ = tx.Rollback() }()
	paymentID, err := s.createFinancePaymentTx(ctx, tx, orgID, input, false)
	if err != nil {
		return FinancePayment{}, err
	}
	if err := tx.Commit(); err != nil {
		return FinancePayment{}, err
	}
	return s.GetFinancePayment(ctx, paymentID)
}

// createFinancePaymentTx records a payment and its allocations inside the
// caller's transaction, so the People payslip port can write a payment and the
// payslip state together. allowPayroll is true only for that port: a finance
// route may not allocate a payment to an entry that People posted.
func (s *PostgresStore) createFinancePaymentTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, input FinancePaymentCreateInput, allowPayroll bool) (uuid.UUID, error) {
	amountMinor, err := strconv.ParseInt(strings.TrimSpace(input.AmountMinorUnits), 10, 64)
	if err != nil || amountMinor <= 0 {
		return uuid.Nil, errPaymentAmount
	}
	if err := s.isPeriodClosed(ctx, orgID, input.PaidAt); err != nil {
		return uuid.Nil, err
	}
	if input.ChequeID != nil && input.Method != PaymentMethodCheque {
		return uuid.Nil, ErrChequePaymentRequiresChequeMethod
	}

	effectiveAccountID := input.MoneyAccountID
	effectiveSiteID := input.SiteID
	chequeCleared := false
	if input.ChequeID != nil {
		var chequeSiteID *uuid.UUID
		effectiveAccountID, chequeSiteID, chequeCleared, err = validateAndLockChequeForPaymentTx(
			ctx, tx, orgID, *input.ChequeID, input.Direction, input.MoneyAccountID, amountMinor,
		)
		if err != nil {
			return uuid.Nil, err
		}
		if effectiveSiteID == nil && chequeSiteID != nil {
			effectiveSiteID = chequeSiteID
		}
	}
	if effectiveAccountID != nil {
		var isActive bool
		err = tx.QueryRowContext(ctx, `SELECT is_active FROM expenses.accounts WHERE org_id=$1 AND id=$2`, orgID, *effectiveAccountID).Scan(&isActive)
		if errors.Is(err, sql.ErrNoRows) {
			return uuid.Nil, ErrMoneyAccountNotFound
		}
		if err != nil {
			return uuid.Nil, err
		}
		if !isActive {
			return uuid.Nil, ErrMoneyAccountInactive
		}
	}

	entries, err := loadAndLockAllocationEntriesTx(ctx, tx, orgID, allocationEntryIDs(input.Allocations))
	if err != nil {
		return uuid.Nil, err
	}
	if !allowPayroll {
		if err := refusePayrollAllocationsTx(ctx, tx, orgID, allocationEntryIDs(input.Allocations)); err != nil {
			return uuid.Nil, err
		}
	}
	if err := ValidateAllocations(PaymentRuleTarget{
		Direction:           input.Direction,
		CounterpartyPartyID: input.CounterpartyPartyID,
		UnallocatedMinor:    amountMinor,
	}, input.Allocations, entries); err != nil {
		return uuid.Nil, err
	}

	paymentID := input.ID
	if paymentID == uuid.Nil {
		paymentID = uuid.New()
	}
	var insertedID uuid.UUID
	err = tx.QueryRowContext(ctx, `INSERT INTO expenses.payments(
		id, org_id, direction, money_account_id, cheque_id, entered_amount, amount_minor_units,
		paid_at, method, counterparty_party_id, payment_detail_id, site_id,
		reference, note, recorded_by_subject, idempotency_key, request_hash
	) VALUES (
		$1, $2, $3, $4, $5, $6, $7,
		$8, $9, $10, $11, $12,
		$13, $14, $15, $16, $17
	) ON CONFLICT (org_id, idempotency_key) DO NOTHING RETURNING id`,
		paymentID, orgID, input.Direction, optionalUUIDArg(effectiveAccountID), optionalUUIDArg(input.ChequeID), input.EnteredAmount, input.AmountMinorUnits,
		input.PaidAt.UTC(), input.Method, optionalUUIDArg(input.CounterpartyPartyID), optionalUUIDArg(input.PaymentDetailID), optionalUUIDArg(effectiveSiteID),
		nullString(input.Reference), nullString(input.Note), input.ActorSubject, nullableKey(input.IdempotencyKey), input.RequestHash,
	).Scan(&insertedID)
	if errors.Is(err, sql.ErrNoRows) && strings.TrimSpace(input.IdempotencyKey) != "" {
		var winnerID uuid.UUID
		var winnerHash sql.NullString
		findErr := tx.QueryRowContext(ctx, `SELECT id, request_hash FROM expenses.payments WHERE org_id=$1 AND idempotency_key=$2`, orgID, strings.TrimSpace(input.IdempotencyKey)).Scan(&winnerID, &winnerHash)
		if findErr != nil {
			return uuid.Nil, findErr
		}
		if winnerHash.Valid && winnerHash.String != "" && winnerHash.String != input.RequestHash {
			return uuid.Nil, ErrIdempotencyKeyConflict
		}
		return winnerID, nil
	}
	if err != nil {
		if isChequePaymentUniqueViolation(err) {
			return uuid.Nil, ErrChequeAlreadyLinkedToPayment
		}
		return uuid.Nil, err
	}

	if err := insertPaymentAllocationsTx(ctx, tx, orgID, insertedID, input.ActorSubject, input.Allocations); err != nil {
		return uuid.Nil, err
	}
	if _, err := s.snapshotRecordValuationsTx(ctx, tx, orgID, "payment", insertedID, input.AmountMinorUnits, input.PaidAt.UTC(), 1); err != nil {
		return uuid.Nil, err
	}
	if err := emitPaymentCreatedOutboxTx(ctx, tx, orgID, Payment{
		ID:                insertedID.String(),
		EnteredAmount:     input.EnteredAmount,
		AmountMinorUnits:  input.AmountMinorUnits,
		PaidAt:            input.PaidAt.UTC(),
		Method:            input.Method,
		Reference:         input.Reference,
		RecordedBySubject: input.ActorSubject,
	}); err != nil {
		return uuid.Nil, err
	}
	if effectiveAccountID != nil && (input.ChequeID == nil || chequeCleared) {
		if err := s.trySelfCloseReconciliationsTx(ctx, tx, orgID, *effectiveAccountID, input.PaidAt.UTC(), refs.Ref{
			Module: "finance", Type: "payment", ID: insertedID, Version: 1,
		}, input.ActorSubject); err != nil {
			return uuid.Nil, err
		}
	}
	return insertedID, nil
}

func (s *PostgresStore) AllocateFinancePayment(ctx context.Context, paymentID uuid.UUID, actor string, allocations []Allocation) (FinancePayment, error) {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return FinancePayment{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		direction   string
		cpID        uuid.NullUUID
		chequeID    uuid.NullUUID
		amountMinor int64
		voidedAt    sql.NullTime
	)
	err = tx.QueryRowContext(ctx, `SELECT direction, counterparty_party_id, cheque_id, amount_minor_units::bigint, voided_at
		FROM expenses.payments WHERE org_id=$1 AND id=$2 FOR UPDATE`, orgID, paymentID).Scan(
		&direction, &cpID, &chequeID, &amountMinor, &voidedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return FinancePayment{}, ErrPaymentNotFound
	}
	if err != nil {
		return FinancePayment{}, err
	}
	if voidedAt.Valid {
		return FinancePayment{}, ErrPaymentAlreadyVoided
	}
	if chequeID.Valid {
		var chStatus string
		if err := tx.QueryRowContext(ctx, `SELECT status FROM expenses.cheques WHERE org_id=$1 AND id=$2`, orgID, chequeID.UUID).Scan(&chStatus); err != nil {
			return FinancePayment{}, err
		}
		switch ChequeStatus(chStatus) {
		case ChequeStatusCancelled, ChequeStatusBounced, ChequeStatusReturned:
			return FinancePayment{}, ErrChequePaymentNotAllowed
		}
	}
	var counterpartyPtr *uuid.UUID
	if cpID.Valid {
		v := cpID.UUID
		counterpartyPtr = &v
	}

	existingEntryIDs, allocatedMinor, err := loadExistingPaymentAllocationsTx(ctx, tx, orgID, paymentID)
	if err != nil {
		return FinancePayment{}, err
	}
	unallocated := amountMinor - allocatedMinor

	if err := refusePayrollAllocationsTx(ctx, tx, orgID, allocationEntryIDs(allocations)); err != nil {
		return FinancePayment{}, err
	}
	entries, err := loadAndLockAllocationEntriesTx(ctx, tx, orgID, allocationEntryIDs(allocations))
	if err != nil {
		return FinancePayment{}, err
	}
	if err := ValidateAllocations(PaymentRuleTarget{
		Direction:           direction,
		CounterpartyPartyID: counterpartyPtr,
		UnallocatedMinor:    unallocated,
		ExistingEntryIDs:    existingEntryIDs,
	}, allocations, entries); err != nil {
		return FinancePayment{}, err
	}

	if err := insertPaymentAllocationsTx(ctx, tx, orgID, paymentID, actor, allocations); err != nil {
		return FinancePayment{}, err
	}
	if err := tx.Commit(); err != nil {
		return FinancePayment{}, err
	}
	return s.GetFinancePayment(ctx, paymentID)
}

func (s *PostgresStore) VoidFinancePayment(ctx context.Context, paymentID uuid.UUID, actor, reason string) (FinancePayment, error) {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return FinancePayment{}, err
	}
	defer func() { _ = tx.Rollback() }()
	// A payroll payment is refused here: only the payslip reverses it.
	if err := s.voidFinancePaymentTx(ctx, tx, orgID, paymentID, actor, reason, false); err != nil {
		return FinancePayment{}, err
	}
	if err := tx.Commit(); err != nil {
		return FinancePayment{}, err
	}
	return s.GetFinancePayment(ctx, paymentID)
}

// voidFinancePaymentTx voids one payment inside the caller's transaction: the
// payment row, the refund event and the reconciliation self-close, the same steps
// for every void. A payroll payment is refused unless allowPayroll is set, which only
// the payslip reversal does.
func (s *PostgresStore) voidFinancePaymentTx(ctx context.Context, tx *sql.Tx, orgID, paymentID uuid.UUID, actor, reason string, allowPayroll bool) error {
	var (
		paidAt         time.Time
		amountMinor    string
		voidedAt       sql.NullTime
		moneyAccountID uuid.NullUUID
	)
	err := tx.QueryRowContext(ctx, `SELECT paid_at, amount_minor_units::text, voided_at, money_account_id
		FROM expenses.payments WHERE org_id=$1 AND id=$2 FOR UPDATE`, orgID, paymentID).Scan(
		&paidAt, &amountMinor, &voidedAt, &moneyAccountID,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrPaymentNotFound
	}
	if err != nil {
		return err
	}
	if voidedAt.Valid {
		return ErrPaymentAlreadyVoided
	}
	if !allowPayroll {
		var payrollAllocations int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM expenses.payment_allocations pa
			JOIN expenses.expenses e ON e.org_id=pa.org_id AND e.id=pa.entry_id
			WHERE pa.org_id=$1 AND pa.payment_id=$2 AND e.source_module='people'`, orgID, paymentID).Scan(&payrollAllocations); err != nil {
			return err
		}
		if payrollAllocations > 0 {
			return ErrPayrollEntryManaged
		}
	}
	if err := s.isPeriodClosed(ctx, orgID, paidAt); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE expenses.payments
		SET voided_at=now(), voided_by_subject=$3, void_reason=$4
		WHERE org_id=$1 AND id=$2 AND voided_at IS NULL`,
		orgID, paymentID, actor, reason); err != nil {
		return err
	}
	refunded, err := paymentRefundedEvent(orgID, paymentID.String(), paymentID.String(), amountMinor)
	if err != nil {
		return err
	}
	if err := outbox.Insert(ctx, tx, PaymentRefundedSubject, refunded); err != nil {
		return err
	}
	if moneyAccountID.Valid {
		if err := s.trySelfCloseReconciliationsTx(ctx, tx, orgID, moneyAccountID.UUID, paidAt.UTC(), refs.Ref{
			Module: "finance", Type: "payment", ID: paymentID, Version: 1,
		}, actor); err != nil {
			return err
		}
	}
	return nil
}

// markPayrollPayments flags the payments that settle a payslip's entry, so a
// reader without payroll read gets them masked.
func (s *PostgresStore) markPayrollPayments(ctx context.Context, orgID uuid.UUID, items []FinancePayment) error {
	ids := make([]uuid.UUID, 0, len(items))
	index := make(map[uuid.UUID]int, len(items))
	for i, item := range items {
		id, err := uuid.Parse(item.ID)
		if err != nil {
			continue
		}
		ids = append(ids, id)
		index[id] = i
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT pa.payment_id
		FROM expenses.payment_allocations pa
		JOIN expenses.expenses e ON e.org_id=pa.org_id AND e.id=pa.entry_id
		WHERE pa.org_id=$1 AND pa.payment_id = ANY($2::uuid[]) AND `+sqlPayrollRowPredicate("e"), orgID, ids)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return err
		}
		if i, ok := index[id]; ok {
			items[i].PayrollSourced = true
		}
	}
	return rows.Err()
}

func (s *PostgresStore) CountFinancePayments(ctx context.Context, filter FinancePaymentListFilter) (int, error) {
	where, args := financePaymentWhere(tenancy.MustOrg(ctx), filter)
	var total int
	err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM expenses.payments p`+where, args...).Scan(&total)
	return total, err
}

func (s *PostgresStore) ListFinancePayments(ctx context.Context, filter FinancePaymentListFilter) ([]FinancePayment, error) {
	where, args := financePaymentWhere(tenancy.MustOrg(ctx), filter)
	args = append(args, filter.PageSize, filter.Offset)
	limitPos := len(args) - 1
	offsetPos := len(args)

	rows, err := s.db.QueryContext(ctx, financePaymentSelect+where+
		fmt.Sprintf(` ORDER BY p.paid_at DESC, p.recorded_at DESC, p.id DESC LIMIT $%d OFFSET $%d`, limitPos, offsetPos), args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]FinancePayment, 0)
	for rows.Next() {
		item, err := scanFinancePayment(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.hydrateFinancePayments(ctx, items); err != nil {
		return nil, err
	}
	return items, nil
}

func (s *PostgresStore) GetFinancePayment(ctx context.Context, paymentID uuid.UUID) (FinancePayment, error) {
	orgID := tenancy.MustOrg(ctx)
	item, err := scanFinancePayment(s.db.QueryRowContext(ctx, financePaymentSelect+` WHERE p.org_id=$1 AND p.id=$2`, orgID, paymentID))
	if errors.Is(err, sql.ErrNoRows) {
		return FinancePayment{}, ErrPaymentNotFound
	}
	if err != nil {
		return FinancePayment{}, err
	}
	items := []FinancePayment{item}
	if err := s.hydrateFinancePayments(ctx, items); err != nil {
		return FinancePayment{}, err
	}
	return items[0], nil
}

const financePaymentSelect = `SELECT
	p.id::text, p.direction, p.money_account_id::text, ` + moneyAccountDisplayExpr + `,
	p.cheque_id::text, p.site_id::text, p.counterparty_party_id::text, p.payment_detail_id::text,
	p.entered_amount::text, p.amount_minor_units::text,
	p.paid_at, p.recorded_at, p.method, p.reference, p.note,
	p.recorded_by_subject, p.voided_at, p.voided_by_subject, p.void_reason,
	COALESCE(p.request_hash,'')::text
	FROM expenses.payments p
	LEFT JOIN expenses.accounts ma ON ma.org_id=p.org_id AND ma.id=p.money_account_id`

func scanFinancePayment(scanner interface{ Scan(...any) error }) (FinancePayment, error) {
	var (
		item       FinancePayment
		accID      sql.NullString
		accLabel   sql.NullString
		chequeID   sql.NullString
		siteID     sql.NullString
		cpID       sql.NullString
		detailID   sql.NullString
		ref        sql.NullString
		note       sql.NullString
		voidedAt   sql.NullTime
		voidBy     sql.NullString
		voidReason sql.NullString
	)
	if err := scanner.Scan(
		&item.ID, &item.Direction, &accID, &accLabel,
		&chequeID, &siteID, &cpID, &detailID,
		&item.EnteredAmount, &item.AmountMinorUnits,
		&item.PaidAt, &item.RecordedAt, &item.Method, &ref, &note,
		&item.RecordedBySubject, &voidedAt, &voidBy, &voidReason,
		&item.RequestHash,
	); err != nil {
		return FinancePayment{}, err
	}
	item.PaidAt = item.PaidAt.UTC()
	item.RecordedAt = item.RecordedAt.UTC()
	item.MoneyAccountID = nullStrPtr(accID)
	item.MoneyAccountLabel = nullStrPtr(accLabel)
	item.ChequeID = nullStrPtr(chequeID)
	item.SiteID = nullStrPtr(siteID)
	item.CounterpartyPartyID = nullStrPtr(cpID)
	item.PaymentDetailID = nullStrPtr(detailID)
	item.Reference = nullStrPtr(ref)
	item.Note = nullStrPtr(note)
	if voidedAt.Valid {
		t := voidedAt.Time.UTC()
		item.VoidedAt = &t
	}
	item.VoidedBySubject = nullStrPtr(voidBy)
	item.VoidReason = nullStrPtr(voidReason)
	item.Allocations = []PaymentAllocationDetail{}
	return item, nil
}

func (s *PostgresStore) hydrateFinancePayments(ctx context.Context, items []FinancePayment) error {
	if len(items) == 0 {
		return nil
	}
	orgID := tenancy.MustOrg(ctx)
	if err := s.markPayrollPayments(ctx, orgID, items); err != nil {
		return err
	}
	paymentIDs := make([]uuid.UUID, 0, len(items))
	subjects := make([]string, 0, len(items))
	partyIDs := make([]uuid.UUID, 0, len(items))
	for _, item := range items {
		if id, err := uuid.Parse(item.ID); err == nil {
			paymentIDs = append(paymentIDs, id)
		}
		subjects = append(subjects, item.RecordedBySubject)
		if item.CounterpartyPartyID != nil {
			if id, err := uuid.Parse(*item.CounterpartyPartyID); err == nil {
				partyIDs = append(partyIDs, id)
			}
		}
	}

	rows, err := s.db.QueryContext(ctx, `SELECT
		pa.payment_id::text, pa.id::text, pa.entry_id::text, e.type, e.title, e.site_id::text,
		COALESCE(e.category_id::text,''), COALESCE(c.name_fa,''), COALESCE(c.name_en,''),
		e.amount_minor_units::text, pa.amount_minor_units::text, pa.created_at, e.uploader_subject
		FROM expenses.payment_allocations pa
		JOIN expenses.expenses e ON e.org_id=pa.org_id AND e.id=pa.entry_id
		LEFT JOIN expenses.expense_categories c ON c.org_id=e.org_id AND c.id=e.category_id
		WHERE pa.org_id=$1 AND pa.payment_id = ANY($2::uuid[])
		ORDER BY pa.created_at ASC, pa.id ASC`, orgID, paymentIDs)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	allocsByPayment := make(map[string][]PaymentAllocationDetail, len(items))
	for rows.Next() {
		var (
			pid        string
			det        PaymentAllocationDetail
			title      sql.NullString
			entrySite  sql.NullString
			categoryID string
			categoryFA string
			categoryEN string
		)
		if err := rows.Scan(
			&pid, &det.ID, &det.EntryID, &det.EntryType, &title, &entrySite,
			&categoryID, &categoryFA, &categoryEN,
			&det.EntryTotalMinorUnits, &det.AmountMinorUnits, &det.CreatedAt, &det.entryOwnerSubject,
		); err != nil {
			return err
		}
		det.CreatedAt = det.CreatedAt.UTC()
		det.EntryTitle = nullStrPtr(title)
		det.CategoryID = &categoryID
		det.CategoryNameFA = &categoryFA
		det.CategoryNameEN = &categoryEN
		det.entrySiteLoaded = true
		det.entrySiteID = nullStrPtr(entrySite)
		allocsByPayment[pid] = append(allocsByPayment[pid], det)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	names, err := s.displayNames(ctx, subjects)
	if err != nil {
		return err
	}
	partyNames := map[uuid.UUID]string{}
	if s.partyReader != nil && len(partyIDs) > 0 {
		partyNames, err = s.partyReader.PartyNames(ctx, partyIDs)
		if err != nil {
			return err
		}
	}
	valsMap, err := s.loadCurrentValuationsMap(ctx, s.db, orgID, "payment", paymentIDs)
	if err != nil {
		return err
	}

	for i := range items {
		items[i].RecordedByName = names[items[i].RecordedBySubject]
		if items[i].CounterpartyPartyID != nil {
			if id, err := uuid.Parse(*items[i].CounterpartyPartyID); err == nil {
				if name, ok := partyNames[id]; ok {
					items[i].CounterpartyName = &name
				}
			}
		}
		allocs := allocsByPayment[items[i].ID]
		if allocs != nil {
			items[i].Allocations = allocs
		}
		totalMinor, _ := strconv.ParseInt(items[i].AmountMinorUnits, 10, 64)
		var allocated int64
		for _, a := range items[i].Allocations {
			v, _ := strconv.ParseInt(a.AmountMinorUnits, 10, 64)
			allocated += v
		}
		items[i].AllocatedMinorUnits = strconv.FormatInt(allocated, 10)
		unallocated := totalMinor - allocated
		if unallocated < 0 {
			unallocated = 0
		}
		items[i].UnallocatedMinorUnits = strconv.FormatInt(unallocated, 10)
		vals := valsMap[items[i].ID]
		if vals == nil {
			vals = []Valuation{}
		}
		items[i].Valuations = vals
	}
	return nil
}

func financePaymentWhere(orgID uuid.UUID, filter FinancePaymentListFilter) (string, []any) {
	clauses := []string{"p.org_id=$1"}
	if filter.ExcludePayroll {
		clauses = append(clauses, `NOT EXISTS (SELECT 1 FROM expenses.payment_allocations pa
			JOIN expenses.expenses e ON e.org_id=pa.org_id AND e.id=pa.entry_id
			WHERE pa.org_id=p.org_id AND pa.payment_id=p.id AND `+sqlPayrollRowPredicate("e")+`)`)
	}
	args := []any{orgID}
	add := func(cond func(pos int) string, val any) {
		args = append(args, val)
		clauses = append(clauses, cond(len(args)))
	}
	if !filter.IncludeVoided {
		clauses = append(clauses, "p.voided_at IS NULL")
	}
	if filter.Direction != nil {
		add(func(pos int) string { return fmt.Sprintf("p.direction=$%d", pos) }, *filter.Direction)
	}
	if filter.CounterpartyPartyID != nil {
		add(func(pos int) string { return fmt.Sprintf("p.counterparty_party_id=$%d", pos) }, *filter.CounterpartyPartyID)
	}
	if filter.MoneyAccountID != nil {
		add(func(pos int) string { return fmt.Sprintf("p.money_account_id=$%d", pos) }, *filter.MoneyAccountID)
	}
	if filter.EntryID != nil {
		add(func(pos int) string {
			return fmt.Sprintf("EXISTS(SELECT 1 FROM expenses.payment_allocations pa2 WHERE pa2.org_id=p.org_id AND pa2.payment_id=p.id AND pa2.entry_id=$%d)", pos)
		}, *filter.EntryID)
	}
	if filter.Method != nil {
		add(func(pos int) string { return fmt.Sprintf("p.method=$%d", pos) }, *filter.Method)
	}
	if filter.From != nil {
		add(func(pos int) string { return fmt.Sprintf("p.paid_at >= $%d", pos) }, filter.From.UTC())
	}
	if filter.To != nil {
		add(func(pos int) string { return fmt.Sprintf("p.paid_at < $%d", pos) }, filter.To.UTC())
	}
	if filter.UnallocatedOnly {
		clauses = append(clauses, "(p.amount_minor_units - COALESCE((SELECT SUM(pa2.amount_minor_units) FROM expenses.payment_allocations pa2 WHERE pa2.org_id=p.org_id AND pa2.payment_id=p.id), 0)) > 0")
	}
	if filter.SiteScope.Restrict {
		siteIDs := filter.SiteScope.SiteIDs
		if siteIDs == nil {
			siteIDs = []uuid.UUID{}
		}
		add(func(pos int) string { return fmt.Sprintf("p.site_id = ANY($%d::uuid[])", pos) }, siteIDs)
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

func allocationEntryIDs(allocs []Allocation) []uuid.UUID {
	seen := make(map[uuid.UUID]struct{}, len(allocs))
	ids := make([]uuid.UUID, 0, len(allocs))
	for _, a := range allocs {
		if _, ok := seen[a.EntryID]; ok {
			continue
		}
		seen[a.EntryID] = struct{}{}
		ids = append(ids, a.EntryID)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i].String() < ids[j].String() })
	return ids
}

func loadAndLockAllocationEntriesTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, entryIDs []uuid.UUID) (map[uuid.UUID]AllocationEntryTarget, error) {
	result := make(map[uuid.UUID]AllocationEntryTarget, len(entryIDs))
	if len(entryIDs) == 0 {
		return result, nil
	}
	rows, err := tx.QueryContext(ctx, `SELECT id, type, record_status, counterparty_party_id, (amount_minor_units - payable_reduction_minor_units)::bigint
		FROM expenses.expenses WHERE org_id=$1 AND id = ANY($2::uuid[]) ORDER BY id ASC FOR UPDATE`, orgID, entryIDs)
	if err != nil {
		return nil, err
	}
	totals := make(map[uuid.UUID]int64, len(entryIDs))
	for rows.Next() {
		var (
			id           uuid.UUID
			entryType    string
			recordStatus string
			cpID         uuid.NullUUID
			payableMinor int64
		)
		if err := rows.Scan(&id, &entryType, &recordStatus, &cpID, &payableMinor); err != nil {
			_ = rows.Close()
			return nil, err
		}
		var cpPtr *uuid.UUID
		if cpID.Valid {
			v := cpID.UUID
			cpPtr = &v
		}
		totals[id] = payableMinor
		result[id] = AllocationEntryTarget{
			ID:                  id,
			Type:                entryType,
			RecordStatus:        recordStatus,
			CounterpartyPartyID: cpPtr,
			RemainingMinor:      payableMinor,
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	_ = rows.Close()

	paidRows, err := tx.QueryContext(ctx, `SELECT pa.entry_id, COALESCE(SUM(pa.amount_minor_units),0)::bigint
		FROM expenses.payment_allocations pa
		JOIN expenses.payments p ON p.org_id=pa.org_id AND p.id=pa.payment_id
		WHERE pa.org_id=$1 AND pa.entry_id = ANY($2::uuid[]) AND p.voided_at IS NULL AND `+committedPaymentChequeCondition+`
		GROUP BY pa.entry_id`, orgID, entryIDs)
	if err != nil {
		return nil, err
	}
	defer func() { _ = paidRows.Close() }()
	for paidRows.Next() {
		var (
			entryID   uuid.UUID
			paidMinor int64
		)
		if err := paidRows.Scan(&entryID, &paidMinor); err != nil {
			return nil, err
		}
		if target, ok := result[entryID]; ok {
			rem := totals[entryID] - paidMinor
			if rem < 0 {
				rem = 0
			}
			target.RemainingMinor = rem
			result[entryID] = target
		}
	}
	return result, paidRows.Err()
}

func loadExistingPaymentAllocationsTx(ctx context.Context, tx *sql.Tx, orgID, paymentID uuid.UUID) (map[uuid.UUID]struct{}, int64, error) {
	rows, err := tx.QueryContext(ctx, `SELECT entry_id, amount_minor_units::bigint
		FROM expenses.payment_allocations WHERE org_id=$1 AND payment_id=$2`, orgID, paymentID)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()
	ids := make(map[uuid.UUID]struct{})
	var total int64
	for rows.Next() {
		var (
			entryID uuid.UUID
			amount  int64
		)
		if err := rows.Scan(&entryID, &amount); err != nil {
			return nil, 0, err
		}
		ids[entryID] = struct{}{}
		total += amount
	}
	return ids, total, rows.Err()
}

func insertPaymentAllocationsTx(ctx context.Context, tx *sql.Tx, orgID, paymentID uuid.UUID, actor string, allocations []Allocation) error {
	for _, a := range allocations {
		if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.payment_allocations(
			id, org_id, payment_id, entry_id, amount_minor_units, recorded_by_subject
		) VALUES ($1, $2, $3, $4, $5, $6)`,
			uuid.New(), orgID, paymentID, a.EntryID, strconv.FormatInt(a.AmountMinor, 10), actor,
		); err != nil {
			return err
		}
	}
	return nil
}
