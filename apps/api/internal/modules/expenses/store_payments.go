package expenses

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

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

// openEntrySiteArgs maps a SiteScopeFilter onto the flat parameters of
// ListOpenEntriesForCounterparty. Own-visibility fields apply only when the
// caller has an owner subject, mirroring applyExpenseSiteScope.
func openEntrySiteArgs(sites SiteScopeFilter) (ownerSubject string, ownAllSites bool, ownSitesCSV string) {
	if !sites.Restrict || sites.OwnerSubject == "" {
		return "", false, ""
	}
	return sites.OwnerSubject, sites.OwnAllSites, uuidListCSV(sites.OwnSiteIDs)
}

func (s *PostgresStore) ListOpenEntriesForCounterparty(
	ctx context.Context,
	direction string,
	counterpartyPartyID uuid.UUID,
	sites SiteScopeFilter,
) ([]OpenEntry, error) {
	ownerSubject, ownAllSites, ownSitesCSV := openEntrySiteArgs(sites)
	rows, err := s.queries.ListOpenEntriesForCounterparty(ctx, sqlcgen.ListOpenEntriesForCounterpartyParams{
		OrgID:               tenancy.MustOrg(ctx),
		Direction:           direction,
		CounterpartyPartyID: counterpartyPartyID,
		RestrictSites:       sites.Restrict,
		AllowedSitesCsv:     uuidListCSV(sites.SiteIDs),
		OwnAllSites:         ownAllSites,
		OwnSitesCsv:         ownSitesCSV,
		OwnerSubject:        ownerSubject,
	})
	if err != nil {
		return nil, err
	}

	items := make([]OpenEntry, 0, len(rows))
	for _, row := range rows {
		item := OpenEntry{
			ID:             row.ID,
			Title:          nullStrPtr(row.Title),
			CategoryNameFA: nullStrPtr(row.CategoryNameFa),
			CategoryNameEN: nullStrPtr(row.CategoryNameEn),
			OccurredAt:     row.OccurredAt.Time.UTC(),
			TotalMinor:     row.TotalMinor,
			RemainingMinor: row.RemainingMinor,
		}
		if row.DueOn.Valid {
			d := row.DueOn.Time.UTC()
			item.DueOn = &d
		}
		items = append(items, item)
	}
	return items, nil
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
	if err := postLedgerPaymentTx(ctx, tx, orgID, insertedID); err != nil {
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
	if s.discrepancies != nil && input.ChequeID == nil && len(input.Allocations) > 0 {
		if err := s.closeSettledBouncedChequesTx(ctx, tx, orgID, input.Allocations, insertedID, input.ActorSubject); err != nil {
			return uuid.Nil, err
		}
	}
	return insertedID, nil
}

// closeSettledBouncedChequesTx auto-closes open cheque_bounced discrepancies for any
// bounced cheque linked to an expense that is now fully settled by a non-cheque payment
// (#1443 Q9A).
func (s *PostgresStore) closeSettledBouncedChequesTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, allocations []Allocation, paymentID uuid.UUID, actor string) error {
	seen := make(map[uuid.UUID]struct{}, len(allocations))
	for _, alloc := range allocations {
		if alloc.EntryID == uuid.Nil {
			continue
		}
		if _, dup := seen[alloc.EntryID]; dup {
			continue
		}
		seen[alloc.EntryID] = struct{}{}

		var remaining int64
		if err := tx.QueryRowContext(ctx, `
			SELECT (e.amount_minor_units - e.payable_reduction_minor_units
			     - COALESCE((SELECT SUM(pa.amount_minor_units)
			                   FROM expenses.payment_allocations pa
			                   JOIN expenses.payments p ON p.org_id = pa.org_id AND p.id = pa.payment_id
			                  WHERE pa.org_id = e.org_id AND pa.entry_id = e.id AND p.voided_at IS NULL), 0)
			     - COALESCE((SELECT SUM(ca.amount_minor_units)
			                   FROM expenses.credit_allocations ca
			                  WHERE ca.org_id = e.org_id AND ca.target_entry_id = e.id), 0))::bigint
			FROM expenses.expenses e
			WHERE e.org_id = $1 AND e.id = $2`, orgID, alloc.EntryID).Scan(&remaining); err != nil {
			return err
		}
		if remaining > 0 {
			continue
		}
		rows, err := tx.QueryContext(ctx, `
			SELECT DISTINCT c.id, c.version
			FROM expenses.cheques c
			JOIN expenses.payments p ON p.org_id = c.org_id AND p.cheque_id = c.id
			JOIN expenses.payment_allocations pa ON pa.org_id = p.org_id AND pa.payment_id = p.id
			WHERE c.org_id = $1 AND pa.entry_id = $2 AND c.status = 'bounced'`, orgID, alloc.EntryID)
		if err != nil {
			return err
		}
		type chqRef struct {
			id      uuid.UUID
			version int64
		}
		var bounced []chqRef
		for rows.Next() {
			var cr chqRef
			if scanErr := rows.Scan(&cr.id, &cr.version); scanErr != nil {
				_ = rows.Close()
				return scanErr
			}
			bounced = append(bounced, cr)
		}
		_ = rows.Close()
		for _, cr := range bounced {
			if _, err := s.discrepancies.CloseBySourceTx(
				ctx, tx,
				refs.Ref{Module: "finance", Type: "cheque", ID: cr.id, Version: cr.version},
				refs.Ref{Module: "finance", Type: "payment", ID: paymentID, Version: 1},
				actor,
				"settled by payment",
			); err != nil {
				return err
			}
		}
	}
	return nil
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
	if s.discrepancies != nil && !chequeID.Valid && len(allocations) > 0 {
		if err := s.closeSettledBouncedChequesTx(ctx, tx, orgID, allocations, paymentID, actor); err != nil {
			return FinancePayment{}, err
		}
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
	// Non-bill entries of the payment are read before the void (ledger payment void rule).
	paymentEntries, err := loadLedgerPaymentEntriesBeforeTx(ctx, tx, orgID, paymentID)
	if err != nil {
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
	if err := postLedgerPaymentReversalTx(ctx, tx, orgID, paymentID); err != nil {
		return err
	}
	if err := resyncLedgerPaymentEntriesTx(ctx, tx, orgID, paymentEntries); err != nil {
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
	total, err := s.queries.CountFinancePayments(ctx, financePaymentFilterParams(tenancy.MustOrg(ctx), filter))
	if err != nil {
		return 0, err
	}
	return int(total), nil
}

func (s *PostgresStore) ListFinancePayments(ctx context.Context, filter FinancePaymentListFilter) ([]FinancePayment, error) {
	orgID := tenancy.MustOrg(ctx)
	f := financePaymentFilterParams(orgID, filter)
	rows, err := s.queries.ListFinancePayments(ctx, sqlcgen.ListFinancePaymentsParams{
		OrgID:               f.OrgID,
		ExcludePayroll:      f.ExcludePayroll,
		IncludeVoided:       f.IncludeVoided,
		Direction:           f.Direction,
		CounterpartyPartyID: f.CounterpartyPartyID,
		MoneyAccountID:      f.MoneyAccountID,
		EntryID:             f.EntryID,
		Method:              f.Method,
		PaidFrom:            f.PaidFrom,
		PaidTo:              f.PaidTo,
		UnallocatedOnly:     f.UnallocatedOnly,
		RestrictSites:       f.RestrictSites,
		AllowedSitesCsv:     f.AllowedSitesCsv,
		PageOffset:          int32(filter.Offset),
		PageLimit:           int32(filter.PageSize),
	})
	if err != nil {
		return nil, err
	}

	items := make([]FinancePayment, 0, len(rows))
	for _, row := range rows {
		items = append(items, financePaymentFromRow(sqlcgen.GetFinancePaymentByIDRow(row)))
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
	items := []FinancePayment{financePaymentFromRow(row)}
	if err := s.hydrateFinancePayments(ctx, items); err != nil {
		return FinancePayment{}, err
	}
	return items[0], nil
}

// financePaymentFromRow maps a finance payment row to a FinancePayment. The list
// query returns the same columns as the by-id query, so both use this mapping.
func financePaymentFromRow(row sqlcgen.GetFinancePaymentByIDRow) FinancePayment {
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
	attsMap, err := loadAttachmentsMapByOwnerType(ctx, s.db, orgID, AttachmentOwnerPayment, paymentIDs)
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
		if atts := attsMap[items[i].ID]; len(atts) > 0 {
			items[i].Attachments = atts
		}
	}
	return nil
}

// financePaymentFilterParams maps the list filter onto the parameters that the
// count and list queries share. An unset filter is nil or false, which leaves its
// clause open in the query.
func financePaymentFilterParams(orgID uuid.UUID, filter FinancePaymentListFilter) sqlcgen.CountFinancePaymentsParams {
	restrict, allowedCSV := siteScopeQueryArgs(filter.SiteScope)
	return sqlcgen.CountFinancePaymentsParams{
		OrgID:               orgID,
		ExcludePayroll:      filter.ExcludePayroll,
		IncludeVoided:       filter.IncludeVoided,
		Direction:           nullString(filter.Direction),
		CounterpartyPartyID: nullUUIDFromPtr(filter.CounterpartyPartyID),
		MoneyAccountID:      nullUUIDFromPtr(filter.MoneyAccountID),
		EntryID:             nullUUIDFromPtr(filter.EntryID),
		Method:              nullString(filter.Method),
		PaidFrom:            nullTimeFromPtr(filter.From),
		PaidTo:              nullTimeFromPtr(filter.To),
		UnallocatedOnly:     filter.UnallocatedOnly,
		RestrictSites:       restrict,
		AllowedSitesCsv:     allowedCSV,
	}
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
