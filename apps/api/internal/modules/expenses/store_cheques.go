package expenses

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

const chequeSelect = `SELECT
	ch.id::text, ch.direction, ch.purpose, ch.sayad_id, ch.serial, ch.bank_code, ch.branch,
	ch.cheque_book_id::text, ch.money_account_id::text,
	COALESCE(NULLIF(btrim(ma.label),''), CASE WHEN NULLIF(btrim(ma.holder_name),'') IS NOT NULL AND NULLIF(btrim(ma.bank_name),'') IS NOT NULL THEN ma.holder_name||' — '||ma.bank_name END),
	ma.site_id::text,
	ch.drawer_party_id::text, ch.payee_party_id::text,
	ch.amount_minor_units, ch.currency, ch.issue_date::text, ch.due_date::text,
	ch.sayad_registered_at, ch.sayad_confirmed_at,
	ch.status, ch.status_at, ch.replaces_cheque_id::text, ch.note, ch.extras, ch.version,
	ch.created_by_subject, ch.created_at, ch.updated_at
	FROM expenses.cheques ch
	LEFT JOIN expenses.accounts ma ON ma.org_id = ch.org_id AND ma.id = ch.money_account_id`

func nullTimeFromPtr(value *time.Time) sql.NullTime {
	if value == nil || value.IsZero() {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: value.UTC(), Valid: true}
}

func isChequeSayadUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "cheques_org_sayad_id_uq"
}

func scanCheque(scanner interface{ Scan(...any) error }) (Cheque, error) {
	var (
		c            Cheque
		direction    string
		purpose      string
		sayadID      sql.NullString
		branch       sql.NullString
		bookID       sql.NullString
		accountID    sql.NullString
		accountLabel sql.NullString
		siteID       sql.NullString
		drawerID     sql.NullString
		payeeID      sql.NullString
		issueDate    string
		dueDate      string
		sayadRegAt   sql.NullTime
		sayadConfAt  sql.NullTime
		status       string
		replacesID   sql.NullString
		note         sql.NullString
		extrasRaw    []byte
	)
	if err := scanner.Scan(
		&c.ID, &direction, &purpose, &sayadID, &c.Serial, &c.BankCode, &branch,
		&bookID, &accountID, &accountLabel, &siteID,
		&drawerID, &payeeID,
		&c.AmountMinorUnits, &c.Currency, &issueDate, &dueDate,
		&sayadRegAt, &sayadConfAt,
		&status, &c.StatusAt, &replacesID, &note, &extrasRaw, &c.Version,
		&c.CreatedBySubject, &c.CreatedAt, &c.UpdatedAt,
	); err != nil {
		return Cheque{}, err
	}
	c.Direction = ChequeDirection(direction)
	c.Purpose = ChequePurpose(purpose)
	c.Status = ChequeStatus(status)
	c.SayadID = nullStrPtr(sayadID)
	c.Branch = nullStrPtr(branch)
	c.ChequeBookID = nullStrPtr(bookID)
	c.MoneyAccountID = nullStrPtr(accountID)
	c.MoneyAccountLabel = nullStrPtr(accountLabel)
	c.SiteID = nullStrPtr(siteID)
	c.DrawerPartyID = nullStrPtr(drawerID)
	c.PayeePartyID = nullStrPtr(payeeID)
	c.IssueDate = normalizePostgresDate(issueDate)
	c.DueDate = normalizePostgresDate(dueDate)
	if sayadRegAt.Valid {
		t := sayadRegAt.Time.UTC()
		c.SayadRegisteredAt = &t
	}
	if sayadConfAt.Valid {
		t := sayadConfAt.Time.UTC()
		c.SayadConfirmedAt = &t
	}
	c.StatusAt = c.StatusAt.UTC()
	c.CreatedAt = c.CreatedAt.UTC()
	c.UpdatedAt = c.UpdatedAt.UTC()
	c.ReplacesChequeID = nullStrPtr(replacesID)
	c.Note = nullStrPtr(note)
	c.Extras = map[string]any{}
	if len(extrasRaw) > 0 {
		if err := json.Unmarshal(extrasRaw, &c.Extras); err != nil {
			return Cheque{}, err
		}
		if c.Extras == nil {
			c.Extras = map[string]any{}
		}
	}
	return c, nil
}

func normalizePostgresDate(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) >= 10 {
		return trimmed[:10]
	}
	return trimmed
}

func (s *PostgresStore) enrichChequeParties(ctx context.Context, items []Cheque) error {
	if s.partyReader == nil || len(items) == 0 {
		return nil
	}
	seen := make(map[uuid.UUID]struct{})
	ids := make([]uuid.UUID, 0, len(items)*2)
	addID := func(raw *string) {
		if raw == nil || strings.TrimSpace(*raw) == "" {
			return
		}
		id, err := uuid.Parse(strings.TrimSpace(*raw))
		if err != nil {
			return
		}
		if _, ok := seen[id]; ok {
			return
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	for _, it := range items {
		addID(it.DrawerPartyID)
		addID(it.PayeePartyID)
	}
	if len(ids) == 0 {
		return nil
	}
	names, err := s.partyReader.PartyNames(ctx, ids)
	if err != nil {
		return err
	}
	for i := range items {
		if items[i].DrawerPartyID != nil {
			if id, err := uuid.Parse(*items[i].DrawerPartyID); err == nil {
				if name, ok := names[id]; ok {
					n := name
					items[i].DrawerPartyName = &n
				}
			}
		}
		if items[i].PayeePartyID != nil {
			if id, err := uuid.Parse(*items[i].PayeePartyID); err == nil {
				if name, ok := names[id]; ok {
					n := name
					items[i].PayeePartyName = &n
				}
			}
		}
	}
	return nil
}

func (s *PostgresStore) CreateCheque(ctx context.Context, input ChequeCreateInput) (Cheque, error) {
	initialStatus, err := InitialChequeStatus(input.Direction)
	if err != nil {
		return Cheque{}, err
	}
	if input.Purpose == "" {
		input.Purpose = ChequePurposePayment
	}
	if input.Purpose != ChequePurposePayment {
		return Cheque{}, ErrChequeInvalidPurpose
	}
	sayad, err := ValidateSayadID(input.SayadID)
	if err != nil {
		return Cheque{}, err
	}
	if err := ValidateChequeDates(input.IssueDate, input.DueDate); err != nil {
		return Cheque{}, err
	}
	if input.AmountMinorUnits <= 0 {
		return Cheque{}, errPaymentAmount
	}
	currency := strings.ToUpper(strings.TrimSpace(input.Currency))
	if currency == "" {
		currency = "IRR"
	}
	if !ValidCurrency(currency) {
		return Cheque{}, ErrMoneyAccountInvalidCurrency
	}

	orgID := tenancy.MustOrg(ctx)
	chequeID := input.ID
	if chequeID == uuid.Nil {
		chequeID = uuid.New()
	}
	occurredAt := input.OccurredAt.UTC()
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}
	extras := input.Extras
	if extras == nil {
		extras = map[string]any{}
	}
	extrasJSON, err := json.Marshal(extras)
	if err != nil {
		return Cheque{}, err
	}

	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Cheque{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if input.ChequeBookID != nil {
		if input.Direction != ChequeDirectionIssued {
			return Cheque{}, ErrChequeBookDirectionMustBeIssued
		}
		var (
			bookStatus    string
			bookAccountID uuid.UUID
		)
		err := tx.QueryRowContext(ctx, `SELECT status, money_account_id FROM expenses.cheque_books WHERE org_id=$1 AND id=$2 FOR UPDATE`, orgID, *input.ChequeBookID).
			Scan(&bookStatus, &bookAccountID)
		if errors.Is(err, sql.ErrNoRows) {
			return Cheque{}, ErrChequeBookNotFound
		}
		if err != nil {
			return Cheque{}, err
		}
		if err := ValidateChequeBookAcceptsLeaf(ChequeBookStatus(bookStatus)); err != nil {
			return Cheque{}, err
		}
		if input.MoneyAccountID != nil && *input.MoneyAccountID != bookAccountID {
			return Cheque{}, ErrChequeBookAccountMismatch
		}
		if input.MoneyAccountID == nil {
			accID := bookAccountID
			input.MoneyAccountID = &accID
		}
	}
	if input.MoneyAccountID != nil {
		var isActive bool
		err := tx.QueryRowContext(ctx, `SELECT is_active FROM expenses.accounts WHERE org_id=$1 AND id=$2`, orgID, *input.MoneyAccountID).Scan(&isActive)
		if errors.Is(err, sql.ErrNoRows) {
			return Cheque{}, ErrMoneyAccountNotFound
		}
		if err != nil {
			return Cheque{}, err
		}
		if !isActive {
			return Cheque{}, ErrMoneyAccountInactive
		}
	}
	if input.ReplacesChequeID != nil {
		var exists bool
		err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM expenses.cheques WHERE org_id=$1 AND id=$2)`, orgID, *input.ReplacesChequeID).Scan(&exists)
		if err != nil {
			return Cheque{}, err
		}
		if !exists {
			return Cheque{}, ErrChequeNotFound
		}
	}

	issueDateStr := input.IssueDate.UTC().Format("2006-01-02")
	dueDateStr := input.DueDate.UTC().Format("2006-01-02")

	if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.cheques (
		id, org_id, direction, purpose, sayad_id, serial, bank_code, branch,
		cheque_book_id, money_account_id, drawer_party_id, payee_party_id,
		amount_minor_units, currency, issue_date, due_date,
		status, status_at, replaces_cheque_id, note, extras, created_by_subject
	) VALUES (
		$1, $2, $3, $4, $5, $6, $7, $8,
		$9, $10, $11, $12,
		$13, $14, $15::date, $16::date,
		$17, $18, $19, $20, $21::jsonb, $22
	)`,
		chequeID, orgID, string(input.Direction), string(input.Purpose), nullableText(sayad), strings.TrimSpace(input.Serial), strings.TrimSpace(input.BankCode), nullableText(input.Branch),
		optionalUUIDArg(input.ChequeBookID), optionalUUIDArg(input.MoneyAccountID), optionalUUIDArg(input.DrawerPartyID), optionalUUIDArg(input.PayeePartyID),
		input.AmountMinorUnits, currency, issueDateStr, dueDateStr,
		string(initialStatus), occurredAt, optionalUUIDArg(input.ReplacesChequeID), nullableText(input.Note), string(extrasJSON), normalizeAuditActor(input.ActorSubject),
	); err != nil {
		if isChequeSayadUniqueViolation(err) {
			return Cheque{}, ErrChequeDuplicateSayadID
		}
		return Cheque{}, err
	}

	var eventPartyID *uuid.UUID
	if input.Direction == ChequeDirectionIssued {
		eventPartyID = input.PayeePartyID
	} else {
		eventPartyID = input.DrawerPartyID
	}

	if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.cheque_events (
		org_id, cheque_id, kind, occurred_at, actor_subject, from_status, to_status,
		party_id, money_account_id, amount_minor_units, note
	) VALUES ($1, $2, $3, $4, $5, NULL, $6, $7, $8, $9, $10)`,
		orgID, chequeID, string(ChequeEventCreated), occurredAt, normalizeAuditActor(input.ActorSubject), string(initialStatus),
		optionalUUIDArg(eventPartyID), optionalUUIDArg(input.MoneyAccountID), input.AmountMinorUnits, nullableText(input.Note),
	); err != nil {
		return Cheque{}, err
	}

	if err := tx.Commit(); err != nil {
		return Cheque{}, err
	}
	return s.GetCheque(ctx, chequeID)
}

func (s *PostgresStore) GetCheque(ctx context.Context, id uuid.UUID) (Cheque, error) {
	orgID := tenancy.MustOrg(ctx)
	row := s.db.QueryRowContext(ctx, chequeSelect+` WHERE ch.org_id=$1 AND ch.id=$2`, orgID, id)
	ch, err := scanCheque(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Cheque{}, ErrChequeNotFound
	}
	if err != nil {
		return Cheque{}, err
	}
	items := []Cheque{ch}
	if err := s.enrichChequeParties(ctx, items); err != nil {
		return Cheque{}, err
	}
	return items[0], nil
}

func chequeListWhere(filter ChequeListFilter, orgID uuid.UUID) (string, []any) {
	args := []any{orgID}
	conditions := []string{"ch.org_id = $1"}
	add := func(format string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(format, len(args)))
	}
	if filter.Direction != nil {
		add("ch.direction = $%d", string(*filter.Direction))
	}
	if filter.Status != nil {
		add("ch.status = $%d", string(*filter.Status))
	}
	if filter.ChequeBookID != nil {
		add("ch.cheque_book_id = $%d", *filter.ChequeBookID)
	}
	if filter.MoneyAccountID != nil {
		add("ch.money_account_id = $%d", *filter.MoneyAccountID)
	}
	if filter.DueFrom != nil {
		add("ch.due_date >= $%d::date", filter.DueFrom.UTC().Format("2006-01-02"))
	}
	if filter.DueTo != nil {
		add("ch.due_date <= $%d::date", filter.DueTo.UTC().Format("2006-01-02"))
	}
	if filter.SiteScope.Restrict {
		siteIDs := filter.SiteScope.SiteIDs
		if siteIDs == nil {
			siteIDs = []uuid.UUID{}
		}
		args = append(args, siteIDs)
		conditions = append(conditions, "ma.site_id = ANY($"+strconv.Itoa(len(args))+"::uuid[])")
	}
	return " WHERE " + strings.Join(conditions, " AND "), args
}

func (s *PostgresStore) CountCheques(ctx context.Context, filter ChequeListFilter) (int, error) {
	where, args := chequeListWhere(filter, tenancy.MustOrg(ctx))
	var total int
	err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM expenses.cheques ch LEFT JOIN expenses.accounts ma ON ma.org_id = ch.org_id AND ma.id = ch.money_account_id`+where, args...).Scan(&total)
	if err != nil {
		return 0, err
	}
	return total, nil
}

func (s *PostgresStore) ListCheques(ctx context.Context, filter ChequeListFilter) ([]Cheque, error) {
	where, args := chequeListWhere(filter, tenancy.MustOrg(ctx))
	queryArgs := append(append([]any{}, args...), filter.PageSize, filter.Offset)
	rows, err := s.db.QueryContext(ctx, chequeSelect+where+` ORDER BY ch.due_date ASC, ch.created_at ASC, ch.id ASC`+fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2), queryArgs...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]Cheque, 0)
	for rows.Next() {
		ch, err := scanCheque(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, ch)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := s.enrichChequeParties(ctx, items); err != nil {
		return nil, err
	}
	return items, nil
}

func (s *PostgresStore) TransitionCheque(ctx context.Context, input ChequeTransitionInput) (Cheque, error) {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Cheque{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		direction         string
		currentSayad      sql.NullString
		currentAccountID  uuid.NullUUID
		amountMinorUnits  int64
		currentStatus     string
		existingSayadReg  sql.NullTime
		existingSayadConf sql.NullTime
		version           int
	)
	err = tx.QueryRowContext(ctx, `SELECT
		direction, sayad_id, money_account_id, amount_minor_units, status,
		sayad_registered_at, sayad_confirmed_at, version
		FROM expenses.cheques
		WHERE org_id=$1 AND id=$2
		FOR UPDATE`, orgID, input.ChequeID).Scan(
		&direction, &currentSayad, &currentAccountID, &amountMinorUnits, &currentStatus,
		&existingSayadReg, &existingSayadConf, &version,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Cheque{}, ErrChequeNotFound
	}
	if err != nil {
		return Cheque{}, err
	}
	if input.ExpectedVersion != nil && *input.ExpectedVersion != version {
		return Cheque{}, ErrChequeVersionConflict
	}

	occurredAt := input.OccurredAt.UTC()
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}
	var regPtr, confPtr *time.Time
	if existingSayadReg.Valid {
		t := existingSayadReg.Time.UTC()
		regPtr = &t
	}
	if existingSayadConf.Valid {
		t := existingSayadConf.Time.UTC()
		confPtr = &t
	}

	res, err := ApplyChequeTransition(ChequeTransitionSpecInput{
		Direction:         ChequeDirection(direction),
		FromStatus:        ChequeStatus(currentStatus),
		Kind:              input.Kind,
		CurrentSayadID:    nullStrPtr(currentSayad),
		NewSayadID:        input.SayadID,
		Reason:            input.Reason,
		OccurredAt:        occurredAt,
		ExistingSayadReg:  regPtr,
		ExistingSayadConf: confPtr,
	})
	if err != nil {
		return Cheque{}, err
	}

	var hasReplacement bool
	if res.ToStatus == ChequeStatusReturned {
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(
			SELECT 1 FROM expenses.cheques
			WHERE org_id = $1 AND replaces_cheque_id = $2
			  AND status NOT IN ('cancelled', 'returned', 'bounced')
		)`, orgID, input.ChequeID).Scan(&hasReplacement); err != nil {
			return Cheque{}, err
		}
	}
	fromStatusCopy := res.FromStatus
	effect, err := ChequeTransitionMoneyEffect(ChequeMoneyEffectInput{
		Direction:      ChequeDirection(direction),
		FromStatus:     &fromStatusCopy,
		ToStatus:       res.ToStatus,
		HasReplacement: hasReplacement,
	})
	if err != nil {
		return Cheque{}, err
	}

	effectiveAccountID := currentAccountID
	if input.MoneyAccountID != nil {
		var isActive bool
		err := tx.QueryRowContext(ctx, `SELECT is_active FROM expenses.accounts WHERE org_id=$1 AND id=$2`, orgID, *input.MoneyAccountID).Scan(&isActive)
		if errors.Is(err, sql.ErrNoRows) {
			return Cheque{}, ErrMoneyAccountNotFound
		}
		if err != nil {
			return Cheque{}, err
		}
		if !isActive {
			return Cheque{}, ErrMoneyAccountInactive
		}
		effectiveAccountID = uuid.NullUUID{UUID: *input.MoneyAccountID, Valid: true}
	}

	if _, err := tx.ExecContext(ctx, `UPDATE expenses.cheques
		SET status=$3,
			status_at=$4,
			sayad_id=$5,
			sayad_registered_at=$6,
			sayad_confirmed_at=$7,
			money_account_id=$8,
			version=version+1,
			updated_at=now()
		WHERE org_id=$1 AND id=$2`,
		orgID, input.ChequeID, string(res.ToStatus), occurredAt, nullableText(res.SayadID),
		nullTimeFromPtr(res.SayadRegisteredAt), nullTimeFromPtr(res.SayadConfirmedAt), effectiveAccountID,
	); err != nil {
		if isChequeSayadUniqueViolation(err) {
			return Cheque{}, ErrChequeDuplicateSayadID
		}
		return Cheque{}, err
	}

	var eventAccountArg uuid.NullUUID
	if input.MoneyAccountID != nil {
		eventAccountArg = uuid.NullUUID{UUID: *input.MoneyAccountID, Valid: true}
	} else {
		eventAccountArg = effectiveAccountID
	}

	actor := normalizeAuditActor(input.ActorSubject)
	eventAmountArg := sql.NullInt64{Int64: amountMinorUnits, Valid: amountMinorUnits > 0}
	fromStr := string(res.FromStatus)
	if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.cheque_events (
		org_id, cheque_id, kind, occurred_at, actor_subject, from_status, to_status,
		party_id, money_account_id, amount_minor_units, note
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		orgID, input.ChequeID, string(res.Kind), occurredAt, actor, fromStr, string(res.ToStatus),
		optionalUUIDArg(input.PartyID), eventAccountArg, eventAmountArg, nullableText(res.Reason),
	); err != nil {
		return Cheque{}, err
	}

	if err := s.applyChequeTransitionMoneyEffectTx(ctx, tx, orgID, input.ChequeID, effectiveAccountID, occurredAt, actor, res, effect, version+1); err != nil {
		return Cheque{}, err
	}
	if s.testBeforeChequeTransitionCommit != nil {
		if err := s.testBeforeChequeTransitionCommit(); err != nil {
			return Cheque{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return Cheque{}, err
	}
	return s.GetCheque(ctx, input.ChequeID)
}

func normalizeChequeVoidReason(reason *string) string {
	const defaultReason = "عودت چک"
	if reason == nil {
		return defaultReason
	}
	trimmed := strings.TrimSpace(*reason)
	if trimmed == "" {
		return defaultReason
	}
	if utf8.RuneCountInString(trimmed) < 3 {
		trimmed = defaultReason + ": " + trimmed
	}
	runes := []rune(trimmed)
	if len(runes) > 200 {
		trimmed = string(runes[:200])
	}
	return trimmed
}

func (s *PostgresStore) applyChequeTransitionMoneyEffectTx(
	ctx context.Context,
	tx *sql.Tx,
	orgID uuid.UUID,
	chequeID uuid.UUID,
	effectiveAccountID uuid.NullUUID,
	occurredAt time.Time,
	actor string,
	res ChequeTransitionSpecResult,
	effect ChequeMoneyEffect,
	newVersion int,
) error {
	if effect.VoidLinkedPayment || res.ToStatus == ChequeStatusCancelled {
		voidReason := normalizeChequeVoidReason(res.Reason)
		rows, err := tx.QueryContext(ctx, `SELECT id, amount_minor_units::text, money_account_id, paid_at
			FROM expenses.payments
			WHERE org_id = $1 AND cheque_id = $2 AND voided_at IS NULL
			FOR UPDATE`, orgID, chequeID)
		if err != nil {
			return err
		}
		type linkedPayment struct {
			id          uuid.UUID
			amountMinor string
			accountID   uuid.NullUUID
			paidAt      time.Time
		}
		var linked []linkedPayment
		for rows.Next() {
			var lp linkedPayment
			if scanErr := rows.Scan(&lp.id, &lp.amountMinor, &lp.accountID, &lp.paidAt); scanErr != nil {
				_ = rows.Close()
				return scanErr
			}
			linked = append(linked, lp)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return err
		}
		if err := rows.Close(); err != nil {
			return err
		}

		for _, lp := range linked {
			if _, err := tx.ExecContext(ctx, `UPDATE expenses.payments
				SET voided_at = now(), voided_by_subject = $3, void_reason = $4
				WHERE org_id = $1 AND id = $2 AND voided_at IS NULL`,
				orgID, lp.id, actor, voidReason); err != nil {
				return err
			}
			refunded, err := paymentRefundedEvent(orgID, lp.id.String(), lp.id.String(), lp.amountMinor)
			if err != nil {
				return err
			}
			if err := outbox.Insert(ctx, tx, PaymentRefundedSubject, refunded); err != nil {
				return err
			}
			if lp.accountID.Valid {
				if err := s.trySelfCloseReconciliationsTx(ctx, tx, orgID, lp.accountID.UUID, lp.paidAt.UTC(), refs.Ref{
					Module: "finance", Type: "payment", ID: lp.id, Version: 1,
				}, actor); err != nil {
					return err
				}
			}
		}
	}

	if effect.AccountDeltaSign != 0 && effectiveAccountID.Valid {
		if err := s.trySelfCloseReconciliationsTx(ctx, tx, orgID, effectiveAccountID.UUID, occurredAt.UTC(), refs.Ref{
			Module: "finance", Type: "cheque", ID: chequeID, Version: int64(newVersion),
		}, actor); err != nil {
			return err
		}
	}
	return nil
}

// ListIssuedDeliveredChequesForAccounts batch-loads issued payment cheques in
// status delivered for accountIDs so callers can compute balance_after_due_cheques_minor_units.
func (s *PostgresStore) ListIssuedDeliveredChequesForAccounts(ctx context.Context, accountIDs []uuid.UUID) (map[uuid.UUID][]DueChequeExposure, error) {
	result := make(map[uuid.UUID][]DueChequeExposure, len(accountIDs))
	if len(accountIDs) == 0 {
		return result, nil
	}
	csvIDs := make([]string, 0, len(accountIDs))
	for _, id := range accountIDs {
		csvIDs = append(csvIDs, id.String())
	}
	rows, err := s.queries.ListIssuedDeliveredChequesForAccounts(ctx, sqlcgen.ListIssuedDeliveredChequesForAccountsParams{
		OrgID:         tenancy.MustOrg(ctx),
		AccountIdsCsv: strings.Join(csvIDs, ","),
	})
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if !r.MoneyAccountID.Valid {
			continue
		}
		result[r.MoneyAccountID.UUID] = append(result[r.MoneyAccountID.UUID], DueChequeExposure{
			Direction:        ChequeDirection(r.Direction),
			Purpose:          ChequePurpose(r.Purpose),
			Status:           ChequeStatus(r.Status),
			DueDate:          normalizePostgresDate(r.DueDate),
			AmountMinorUnits: r.AmountMinorUnits,
		})
	}
	return result, nil
}

func (s *PostgresStore) ListChequeEvents(ctx context.Context, chequeID uuid.UUID) ([]ChequeEvent, error) {
	orgID := tenancy.MustOrg(ctx)
	var exists bool
	if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM expenses.cheques WHERE org_id=$1 AND id=$2)`, orgID, chequeID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrChequeNotFound
	}

	rows, err := s.db.QueryContext(ctx, `SELECT
		id::text, cheque_id::text, kind, occurred_at, actor_subject,
		from_status, to_status, party_id::text, money_account_id::text,
		amount_minor_units, note, created_at
		FROM expenses.cheque_events
		WHERE org_id=$1 AND cheque_id=$2
		ORDER BY occurred_at ASC, seq ASC`, orgID, chequeID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]ChequeEvent, 0)
	subjects := make([]string, 0)
	partyIDs := make([]uuid.UUID, 0)
	partySeen := make(map[uuid.UUID]struct{})

	for rows.Next() {
		var (
			ev         ChequeEvent
			kind       string
			fromStatus sql.NullString
			toStatus   string
			partyID    sql.NullString
			accountID  sql.NullString
			amt        sql.NullInt64
			note       sql.NullString
		)
		if err := rows.Scan(
			&ev.ID, &ev.ChequeID, &kind, &ev.OccurredAt, &ev.ActorSubject,
			&fromStatus, &toStatus, &partyID, &accountID,
			&amt, &note, &ev.CreatedAt,
		); err != nil {
			return nil, err
		}
		ev.Kind = ChequeEventKind(kind)
		ev.OccurredAt = ev.OccurredAt.UTC()
		ev.CreatedAt = ev.CreatedAt.UTC()
		if fromStatus.Valid {
			fs := ChequeStatus(fromStatus.String)
			ev.FromStatus = &fs
		}
		ev.ToStatus = ChequeStatus(toStatus)
		ev.PartyID = nullStrPtr(partyID)
		ev.MoneyAccountID = nullStrPtr(accountID)
		if amt.Valid {
			v := amt.Int64
			ev.AmountMinorUnits = &v
		}
		ev.Note = nullStrPtr(note)
		subjects = append(subjects, ev.ActorSubject)
		if ev.PartyID != nil {
			if pid, err := uuid.Parse(*ev.PartyID); err == nil {
				if _, ok := partySeen[pid]; !ok {
					partySeen[pid] = struct{}{}
					partyIDs = append(partyIDs, pid)
				}
			}
		}
		items = append(items, ev)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	if len(subjects) > 0 {
		names, err := s.displayNames(ctx, subjects)
		if err != nil {
			return nil, err
		}
		for i := range items {
			items[i].ActorName = names[items[i].ActorSubject]
		}
	}
	if s.partyReader != nil && len(partyIDs) > 0 {
		partyNames, err := s.partyReader.PartyNames(ctx, partyIDs)
		if err != nil {
			return nil, err
		}
		for i := range items {
			if items[i].PartyID != nil {
				if pid, err := uuid.Parse(*items[i].PartyID); err == nil {
					if name, ok := partyNames[pid]; ok {
						n := name
						items[i].PartyName = &n
					}
				}
			}
		}
	}

	return items, nil
}
