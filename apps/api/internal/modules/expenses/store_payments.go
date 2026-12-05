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
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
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

func isChequePaymentUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "payments_org_cheque_direction_active_uq"
}

func validateAndLockChequeForPaymentTx(
	ctx context.Context,
	q *sqlcgen.Queries,
	orgID uuid.UUID,
	chequeID uuid.UUID,
	direction string,
	moneyAccountID *uuid.UUID,
	amountMinor int64,
) (effectiveAccountID *uuid.UUID, siteID *uuid.UUID, isCleared bool, err error) {
	cheque, err := q.LockChequeForPayment(ctx, sqlcgen.LockChequeForPaymentParams{OrgID: orgID, ID: chequeID})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, false, ErrChequeNotFound
	}
	if err != nil {
		return nil, nil, false, err
	}
	chDirection, chPurpose, chAccID, chSiteID, chAmount, chStatus :=
		cheque.Direction, cheque.Purpose, cheque.MoneyAccountID, cheque.SiteID, cheque.AmountMinorUnits, cheque.Status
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

	alreadyLinked, err := q.ChequePaymentExistsForDirection(ctx, sqlcgen.ChequePaymentExistsForDirectionParams{
		OrgID:     orgID,
		ChequeID:  uuid.NullUUID{UUID: chequeID, Valid: true},
		Direction: direction,
	})
	if err != nil {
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
	rows, err := s.queries.ListEntryAccessByIDs(ctx, sqlcgen.ListEntryAccessByIDsParams{OrgID: orgID, EntryIdsCsv: uuidsCSV(entryIDs)})
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row.SiteID.Valid {
			v := row.SiteID.UUID
			result[row.ID] = &v
		} else {
			result[row.ID] = nil
		}
	}
	return result, nil
}

func (s *PostgresStore) FinancePaymentByIdempotencyKey(ctx context.Context, key string) (FinancePayment, bool, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return FinancePayment{}, false, nil
	}
	orgID := tenancy.MustOrg(ctx)
	row, err := s.queries.FindPaymentByIdempotencyKey(ctx, sqlcgen.FindPaymentByIdempotencyKeyParams{
		OrgID:          orgID,
		IdempotencyKey: sql.NullString{String: key, Valid: true},
	})
	if errors.Is(err, sql.ErrNoRows) {
		return FinancePayment{}, false, nil
	}
	if err != nil {
		return FinancePayment{}, false, err
	}
	payment, err := s.GetFinancePayment(ctx, row.ID)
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

	q := s.queries.WithTx(tx)
	effectiveAccountID := input.MoneyAccountID
	effectiveSiteID := input.SiteID
	chequeCleared := false
	if input.ChequeID != nil {
		var chequeSiteID *uuid.UUID
		effectiveAccountID, chequeSiteID, chequeCleared, err = validateAndLockChequeForPaymentTx(
			ctx, q, orgID, *input.ChequeID, input.Direction, input.MoneyAccountID, amountMinor,
		)
		if err != nil {
			return uuid.Nil, err
		}
		if effectiveSiteID == nil && chequeSiteID != nil {
			effectiveSiteID = chequeSiteID
		}
	}
	if effectiveAccountID != nil {
		isActive, err := q.GetMoneyAccountIsActive(ctx, sqlcgen.GetMoneyAccountIsActiveParams{OrgID: orgID, ID: *effectiveAccountID})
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

	entries, err := loadAndLockAllocationEntriesTx(ctx, q, orgID, allocationEntryIDs(input.Allocations))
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
	insertedID, err := q.InsertFinancePaymentIfNew(ctx, sqlcgen.InsertFinancePaymentIfNewParams{
		ID:                  paymentID,
		OrgID:               orgID,
		Direction:           input.Direction,
		MoneyAccountID:      nullUUIDFromPtr(effectiveAccountID),
		ChequeID:            nullUUIDFromPtr(input.ChequeID),
		EnteredAmount:       input.EnteredAmount,
		AmountMinorUnits:    input.AmountMinorUnits,
		PaidAt:              input.PaidAt.UTC(),
		Method:              input.Method,
		CounterpartyPartyID: nullUUIDFromPtr(input.CounterpartyPartyID),
		PaymentDetailID:     nullUUIDFromPtr(input.PaymentDetailID),
		SiteID:              nullUUIDFromPtr(effectiveSiteID),
		Reference:           nullString(input.Reference),
		Note:                nullString(input.Note),
		RecordedBySubject:   input.ActorSubject,
		IdempotencyKey:      sql.NullString{String: input.IdempotencyKey, Valid: input.IdempotencyKey != ""},
		RequestHash:         sql.NullString{String: input.RequestHash, Valid: true},
	})
	if errors.Is(err, sql.ErrNoRows) && strings.TrimSpace(input.IdempotencyKey) != "" {
		winner, findErr := q.FindPaymentByIdempotencyKey(ctx, sqlcgen.FindPaymentByIdempotencyKeyParams{
			OrgID:          orgID,
			IdempotencyKey: sql.NullString{String: strings.TrimSpace(input.IdempotencyKey), Valid: true},
		})
		if findErr != nil {
			return uuid.Nil, findErr
		}
		if winner.RequestHash.Valid && winner.RequestHash.String != "" && winner.RequestHash.String != input.RequestHash {
			return uuid.Nil, ErrIdempotencyKeyConflict
		}
		return winner.ID, nil
	}
	if err != nil {
		if isChequePaymentUniqueViolation(err) {
			return uuid.Nil, ErrChequeAlreadyLinkedToPayment
		}
		return uuid.Nil, err
	}

	if err := insertPaymentAllocationsTx(ctx, q, orgID, insertedID, input.ActorSubject, input.Allocations); err != nil {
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

	q := s.queries.WithTx(tx)
	locked, err := q.LockPaymentForAllocation(ctx, sqlcgen.LockPaymentForAllocationParams{OrgID: orgID, ID: paymentID})
	if errors.Is(err, sql.ErrNoRows) {
		return FinancePayment{}, ErrPaymentNotFound
	}
	if err != nil {
		return FinancePayment{}, err
	}
	direction, cpID, chequeID, amountMinor, voidedAt := locked.Direction, locked.CounterpartyPartyID, locked.ChequeID, locked.AmountMinorUnits, locked.VoidedAt
	if voidedAt.Valid {
		return FinancePayment{}, ErrPaymentAlreadyVoided
	}
	if chequeID.Valid {
		chStatus, err := q.GetChequeStatus(ctx, sqlcgen.GetChequeStatusParams{OrgID: orgID, ID: chequeID.UUID})
		if err != nil {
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

	existingEntryIDs, allocatedMinor, err := loadExistingPaymentAllocationsTx(ctx, q, orgID, paymentID)
	if err != nil {
		return FinancePayment{}, err
	}
	unallocated := amountMinor - allocatedMinor

	if err := refusePayrollAllocationsTx(ctx, tx, orgID, allocationEntryIDs(allocations)); err != nil {
		return FinancePayment{}, err
	}
	entries, err := loadAndLockAllocationEntriesTx(ctx, q, orgID, allocationEntryIDs(allocations))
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

	if err := insertPaymentAllocationsTx(ctx, q, orgID, paymentID, actor, allocations); err != nil {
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
	q := s.queries.WithTx(tx)
	locked, err := q.LockPaymentForVoid(ctx, sqlcgen.LockPaymentForVoidParams{OrgID: orgID, ID: paymentID})
	if errors.Is(err, sql.ErrNoRows) {
		return ErrPaymentNotFound
	}
	if err != nil {
		return err
	}
	paidAt, amountMinor, voidedAt, moneyAccountID := locked.PaidAt, locked.AmountMinorUnits, locked.VoidedAt, locked.MoneyAccountID
	if voidedAt.Valid {
		return ErrPaymentAlreadyVoided
	}
	if !allowPayroll {
		payrollAllocations, err := q.CountPayrollAllocationsForPayment(ctx, sqlcgen.CountPayrollAllocationsForPaymentParams{OrgID: orgID, PaymentID: paymentID})
		if err != nil {
			return err
		}
		if payrollAllocations > 0 {
			return ErrPayrollEntryManaged
		}
	}
	if err := s.isPeriodClosed(ctx, orgID, paidAt); err != nil {
		return err
	}
	if err := q.SetFinancePaymentVoided(ctx, sqlcgen.SetFinancePaymentVoidedParams{
		OrgID:           orgID,
		ID:              paymentID,
		VoidedBySubject: sql.NullString{String: actor, Valid: true},
		VoidReason:      sql.NullString{String: reason, Valid: true},
	}); err != nil {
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
	payrollIDs, err := s.queries.ListPayrollPaymentIDs(ctx, sqlcgen.ListPayrollPaymentIDsParams{OrgID: orgID, PaymentIdsCsv: uuidsCSV(ids)})
	if err != nil {
		return err
	}
	for _, id := range payrollIDs {
		if i, ok := index[id]; ok {
			items[i].PayrollSourced = true
		}
	}
	return nil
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
	row, err := s.queries.GetFinancePaymentByID(ctx, sqlcgen.GetFinancePaymentByIDParams{OrgID: orgID, ID: paymentID})
	if errors.Is(err, sql.ErrNoRows) {
		return FinancePayment{}, ErrPaymentNotFound
	}
	if err != nil {
		return FinancePayment{}, err
	}
	items := []FinancePayment{financePaymentFromByIDRow(row)}
	if err := s.hydrateFinancePayments(ctx, items); err != nil {
		return FinancePayment{}, err
	}
	return items[0], nil
}

// financePaymentFromByIDRow maps the sqlc by-id row to a FinancePayment. It
// mirrors scanFinancePayment, which the dynamic list still uses.
func financePaymentFromByIDRow(row sqlcgen.GetFinancePaymentByIDRow) FinancePayment {
	item := FinancePayment{
		ID:                  row.ID,
		Direction:           row.Direction,
		MoneyAccountID:      uuidStringPtr(row.MoneyAccountID),
		MoneyAccountLabel:   moneyAccountLabel(row.MoneyAccountLabel, row.MoneyAccountHolderName, row.MoneyAccountBankName),
		ChequeID:            uuidStringPtr(row.ChequeID),
		SiteID:              uuidStringPtr(row.SiteID),
		CounterpartyPartyID: uuidStringPtr(row.CounterpartyPartyID),
		PaymentDetailID:     uuidStringPtr(row.PaymentDetailID),
		EnteredAmount:       row.EnteredAmount,
		AmountMinorUnits:    row.AmountMinorUnits,
		PaidAt:              row.PaidAt.UTC(),
		RecordedAt:          row.RecordedAt.UTC(),
		Method:              row.Method,
		Reference:           nullStrPtr(row.Reference),
		Note:                nullStrPtr(row.Note),
		RecordedBySubject:   row.RecordedBySubject,
		VoidedBySubject:     nullStrPtr(row.VoidedBySubject),
		VoidReason:          nullStrPtr(row.VoidReason),
		Allocations:         []PaymentAllocationDetail{},
		RequestHash:         row.RequestHash,
	}
	if row.VoidedAt.Valid {
		t := row.VoidedAt.Time.UTC()
		item.VoidedAt = &t
	}
	return item
}

// financePaymentSelect is the static base for the dynamic list query in
// ListFinancePayments. The by-id lookup is generated by sqlc
// (GetFinancePaymentByID in queries/payment_store.sql).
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

	allocRows, err := s.queries.ListPaymentAllocationDetails(ctx, sqlcgen.ListPaymentAllocationDetailsParams{OrgID: orgID, PaymentIdsCsv: uuidsCSV(paymentIDs)})
	if err != nil {
		return err
	}

	allocsByPayment := make(map[string][]PaymentAllocationDetail, len(items))
	for _, row := range allocRows {
		det := PaymentAllocationDetail{
			ID:                   row.ID,
			EntryID:              row.EntryID,
			EntryType:            row.EntryType,
			EntryTotalMinorUnits: row.EntryTotalMinorUnits,
			AmountMinorUnits:     row.AmountMinorUnits,
			CreatedAt:            row.CreatedAt.UTC(),
			EntryTitle:           nullStrPtr(row.EntryTitle),
			entryOwnerSubject:    row.UploaderSubject,
			entrySiteLoaded:      true,
		}
		categoryID, categoryFA, categoryEN := row.CategoryID, row.CategoryNameFa, row.CategoryNameEn
		det.CategoryID = &categoryID
		det.CategoryNameFA = &categoryFA
		det.CategoryNameEN = &categoryEN
		if row.EntrySiteID.Valid {
			siteID := row.EntrySiteID.UUID.String()
			det.entrySiteID = &siteID
		}
		allocsByPayment[row.PaymentID] = append(allocsByPayment[row.PaymentID], det)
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

func loadAndLockAllocationEntriesTx(ctx context.Context, q *sqlcgen.Queries, orgID uuid.UUID, entryIDs []uuid.UUID) (map[uuid.UUID]AllocationEntryTarget, error) {
	result := make(map[uuid.UUID]AllocationEntryTarget, len(entryIDs))
	if len(entryIDs) == 0 {
		return result, nil
	}
	entryCSV := uuidsCSV(entryIDs)
	locked, err := q.LockAllocationEntries(ctx, sqlcgen.LockAllocationEntriesParams{OrgID: orgID, EntryIdsCsv: entryCSV})
	if err != nil {
		return nil, err
	}
	totals := make(map[uuid.UUID]int64, len(locked))
	for _, row := range locked {
		var cpPtr *uuid.UUID
		if row.CounterpartyPartyID.Valid {
			v := row.CounterpartyPartyID.UUID
			cpPtr = &v
		}
		totals[row.ID] = row.PayableMinor
		result[row.ID] = AllocationEntryTarget{
			ID:                  row.ID,
			Type:                row.Type,
			RecordStatus:        row.RecordStatus,
			CounterpartyPartyID: cpPtr,
			RemainingMinor:      row.PayableMinor,
		}
	}

	paidRows, err := q.CommittedPaidMinorForEntries(ctx, sqlcgen.CommittedPaidMinorForEntriesParams{OrgID: orgID, EntryIdsCsv: entryCSV})
	if err != nil {
		return nil, err
	}
	for _, row := range paidRows {
		if target, ok := result[row.EntryID]; ok {
			rem := totals[row.EntryID] - row.PaidMinor
			if rem < 0 {
				rem = 0
			}
			target.RemainingMinor = rem
			result[row.EntryID] = target
		}
	}
	return result, nil
}

func loadExistingPaymentAllocationsTx(ctx context.Context, q *sqlcgen.Queries, orgID, paymentID uuid.UUID) (map[uuid.UUID]struct{}, int64, error) {
	rows, err := q.ListPaymentAllocationAmounts(ctx, sqlcgen.ListPaymentAllocationAmountsParams{OrgID: orgID, PaymentID: paymentID})
	if err != nil {
		return nil, 0, err
	}
	ids := make(map[uuid.UUID]struct{}, len(rows))
	var total int64
	for _, row := range rows {
		ids[row.EntryID] = struct{}{}
		total += row.AmountMinorUnits
	}
	return ids, total, nil
}

func insertPaymentAllocationsTx(ctx context.Context, q *sqlcgen.Queries, orgID, paymentID uuid.UUID, actor string, allocations []Allocation) error {
	for _, a := range allocations {
		if err := q.InsertEntryPaymentAllocation(ctx, sqlcgen.InsertEntryPaymentAllocationParams{
			ID:                uuid.New(),
			OrgID:             orgID,
			PaymentID:         paymentID,
			EntryID:           a.EntryID,
			AmountMinorUnits:  strconv.FormatInt(a.AmountMinor, 10),
			RecordedBySubject: actor,
		}); err != nil {
			return err
		}
	}
	return nil
}
