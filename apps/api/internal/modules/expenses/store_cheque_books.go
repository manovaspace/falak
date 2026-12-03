package expenses

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
)

const chequeBookSelect = `SELECT
	cb.id::text, cb.money_account_id::text,
	COALESCE(NULLIF(btrim(ma.label),''), CASE WHEN NULLIF(btrim(ma.holder_name),'') IS NOT NULL AND NULLIF(btrim(ma.bank_name),'') IS NOT NULL THEN ma.holder_name||' — '||ma.bank_name END),
	ma.site_id::text,
	cb.bank_code, cb.series, cb.first_serial, (cb.first_serial + cb.leaf_count - 1)::bigint, cb.leaf_count,
	cb.received_on::text, cb.status, cb.status_at, cb.note, cb.version,
	cb.created_by_subject, cb.created_at, cb.updated_at
	FROM expenses.cheque_books cb
	JOIN expenses.accounts ma ON ma.org_id = cb.org_id AND ma.id = cb.money_account_id`

func scanChequeBook(scanner interface{ Scan(...any) error }) (ChequeBook, error) {
	var (
		b            ChequeBook
		accountLabel sql.NullString
		siteID       sql.NullString
		receivedOn   string
		status       string
		note         sql.NullString
	)
	if err := scanner.Scan(
		&b.ID, &b.MoneyAccountID, &accountLabel, &siteID,
		&b.BankCode, &b.Series, &b.FirstSerial, &b.LastSerial, &b.LeafCount,
		&receivedOn, &status, &b.StatusAt, &note, &b.Version,
		&b.CreatedBySubject, &b.CreatedAt, &b.UpdatedAt,
	); err != nil {
		return ChequeBook{}, err
	}
	b.MoneyAccountLabel = nullStrPtr(accountLabel)
	b.SiteID = nullStrPtr(siteID)
	b.ReceivedOn = normalizePostgresDate(receivedOn)
	b.Status = ChequeBookStatus(status)
	b.StatusAt = b.StatusAt.UTC()
	b.Note = nullStrPtr(note)
	b.CreatedAt = b.CreatedAt.UTC()
	b.UpdatedAt = b.UpdatedAt.UTC()
	return b, nil
}

func (s *PostgresStore) CreateChequeBook(ctx context.Context, input ChequeBookCreateInput) (ChequeBook, error) {
	serials, lastSerial, err := ChequeBookSerials(input.FirstSerial, input.LeafCount)
	if err != nil {
		return ChequeBook{}, err
	}
	series := strings.TrimSpace(input.Series)
	if series == "" {
		return ChequeBook{}, errors.New("series is required")
	}

	orgID := tenancy.MustOrg(ctx)
	bookID := input.ID
	if bookID == uuid.Nil {
		bookID = uuid.New()
	}
	receivedOn := input.ReceivedOn.UTC()
	if receivedOn.IsZero() {
		receivedOn = time.Now().UTC()
	}
	receivedOnStr := receivedOn.Format("2006-01-02")
	now := time.Now().UTC()
	actor := normalizeAuditActor(input.ActorSubject)

	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return ChequeBook{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		isActive    bool
		currency    string
		accBankCode sql.NullString
	)
	err = tx.QueryRowContext(ctx,
		`SELECT is_active, currency, bank_code FROM expenses.accounts WHERE org_id=$1 AND id=$2`,
		orgID, input.MoneyAccountID,
	).Scan(&isActive, &currency, &accBankCode)
	if errors.Is(err, sql.ErrNoRows) {
		return ChequeBook{}, ErrMoneyAccountNotFound
	}
	if err != nil {
		return ChequeBook{}, err
	}
	if !isActive {
		return ChequeBook{}, ErrMoneyAccountInactive
	}

	bankCode := strings.TrimSpace(input.BankCode)
	if bankCode == "" && accBankCode.Valid {
		bankCode = strings.TrimSpace(accBankCode.String)
	}
	if bankCode == "" {
		return ChequeBook{}, ErrChequeBookBankCodeRequired
	}

	lockKey := orgID.String() + "|" + strings.ToLower(bankCode) + "|" + strings.ToLower(series)
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, lockKey); err != nil {
		return ChequeBook{}, err
	}

	var overlaps bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(
		SELECT 1 FROM expenses.cheque_books
		WHERE org_id = $1
		  AND lower(btrim(bank_code)) = lower(btrim($2))
		  AND lower(btrim(series)) = lower(btrim($3))
		  AND first_serial <= $4
		  AND (first_serial + leaf_count - 1) >= $5
	)`, orgID, bankCode, series, lastSerial, input.FirstSerial).Scan(&overlaps); err != nil {
		return ChequeBook{}, err
	}
	if overlaps {
		return ChequeBook{}, ErrChequeBookSerialOverlap
	}

	if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.cheque_books (
		id, org_id, money_account_id, bank_code, series, first_serial, leaf_count,
		received_on, status, status_at, note, created_by_subject
	) VALUES (
		$1, $2, $3, $4, $5, $6, $7,
		$8::date, $9, $10, $11, $12
	)`,
		bookID, orgID, input.MoneyAccountID, bankCode, series, input.FirstSerial, input.LeafCount,
		receivedOnStr, string(ChequeBookStatusActive), now, nullableText(input.Note), actor,
	); err != nil {
		return ChequeBook{}, err
	}

	chequeStmt, err := tx.PrepareContext(ctx, `INSERT INTO expenses.cheques (
		id, org_id, direction, purpose, sayad_id, serial, bank_code, branch,
		cheque_book_id, money_account_id, drawer_party_id, payee_party_id,
		amount_minor_units, currency, issue_date, due_date,
		status, status_at, replaces_cheque_id, note, extras, created_by_subject
	) VALUES (
		$1, $2, 'issued', 'payment', NULL, $3, $4, $5,
		$6, $7, NULL, NULL,
		0, $8, $9::date, $9::date,
		'drafted', $10, NULL, NULL, '{}'::jsonb, $11
	)`)
	if err != nil {
		return ChequeBook{}, err
	}
	defer func() { _ = chequeStmt.Close() }()

	eventStmt, err := tx.PrepareContext(ctx, `INSERT INTO expenses.cheque_events (
		org_id, cheque_id, kind, occurred_at, actor_subject, from_status, to_status,
		party_id, money_account_id, amount_minor_units, note
	) VALUES ($1, $2, 'created', $3, $4, NULL, 'drafted', NULL, $5, NULL, NULL)`)
	if err != nil {
		return ChequeBook{}, err
	}
	defer func() { _ = eventStmt.Close() }()

	for _, serial := range serials {
		leafID := uuid.New()
		if _, err := chequeStmt.ExecContext(ctx,
			leafID, orgID, serial, bankCode, nullableText(input.Branch),
			bookID, input.MoneyAccountID,
			currency, receivedOnStr,
			now, actor,
		); err != nil {
			return ChequeBook{}, err
		}
		if _, err := eventStmt.ExecContext(ctx,
			orgID, leafID, now, actor, input.MoneyAccountID,
		); err != nil {
			return ChequeBook{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return ChequeBook{}, err
	}
	return s.GetChequeBook(ctx, bookID)
}

func (s *PostgresStore) listChequeBookLeaves(ctx context.Context, orgID, bookID uuid.UUID) ([]Cheque, error) {
	rows, err := s.db.QueryContext(ctx, chequeSelect+` WHERE ch.org_id=$1 AND ch.cheque_book_id=$2 ORDER BY length(ch.serial) ASC, ch.serial ASC, ch.created_at ASC, ch.id ASC`, orgID, bookID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	leaves := make([]Cheque, 0)
	for rows.Next() {
		ch, err := scanCheque(rows)
		if err != nil {
			return nil, err
		}
		leaves = append(leaves, ch)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := s.enrichChequeParties(ctx, leaves); err != nil {
		return nil, err
	}
	return leaves, nil
}

func (s *PostgresStore) GetChequeBook(ctx context.Context, id uuid.UUID) (ChequeBook, error) {
	orgID := tenancy.MustOrg(ctx)
	row := s.db.QueryRowContext(ctx, chequeBookSelect+` WHERE cb.org_id=$1 AND cb.id=$2`, orgID, id)
	book, err := scanChequeBook(row)
	if errors.Is(err, sql.ErrNoRows) {
		return ChequeBook{}, ErrChequeBookNotFound
	}
	if err != nil {
		return ChequeBook{}, err
	}
	leaves, err := s.listChequeBookLeaves(ctx, orgID, id)
	if err != nil {
		return ChequeBook{}, err
	}
	book.Leaves = leaves
	return book, nil
}

func chequeBookListWhere(filter ChequeBookListFilter, orgID uuid.UUID) (string, []any) {
	args := []any{orgID}
	conditions := []string{"cb.org_id = $1"}
	add := func(format string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(format, len(args)))
	}
	if filter.MoneyAccountID != nil {
		add("cb.money_account_id = $%d", *filter.MoneyAccountID)
	}
	if filter.Status != nil {
		add("cb.status = $%d", string(*filter.Status))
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

func (s *PostgresStore) CountChequeBooks(ctx context.Context, filter ChequeBookListFilter) (int, error) {
	where, args := chequeBookListWhere(filter, tenancy.MustOrg(ctx))
	var total int
	err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM expenses.cheque_books cb JOIN expenses.accounts ma ON ma.org_id = cb.org_id AND ma.id = cb.money_account_id`+where, args...).Scan(&total)
	if err != nil {
		return 0, err
	}
	return total, nil
}

func (s *PostgresStore) ListChequeBooks(ctx context.Context, filter ChequeBookListFilter) ([]ChequeBook, error) {
	where, args := chequeBookListWhere(filter, tenancy.MustOrg(ctx))
	queryArgs := append(append([]any{}, args...), filter.PageSize, filter.Offset)
	rows, err := s.db.QueryContext(ctx, chequeBookSelect+where+` ORDER BY cb.received_on DESC, cb.created_at DESC, cb.id DESC`+fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2), queryArgs...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]ChequeBook, 0)
	for rows.Next() {
		book, err := scanChequeBook(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, book)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (s *PostgresStore) TransitionChequeBookStatus(ctx context.Context, input ChequeBookTransitionInput) (ChequeBook, error) {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return ChequeBook{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		currentStatus string
		version       int
		existingNote  sql.NullString
	)
	err = tx.QueryRowContext(ctx, `SELECT status, version, note FROM expenses.cheque_books WHERE org_id=$1 AND id=$2 FOR UPDATE`, orgID, input.BookID).
		Scan(&currentStatus, &version, &existingNote)
	if errors.Is(err, sql.ErrNoRows) {
		return ChequeBook{}, ErrChequeBookNotFound
	}
	if err != nil {
		return ChequeBook{}, err
	}
	if input.ExpectedVersion != nil && *input.ExpectedVersion != version {
		return ChequeBook{}, ErrChequeBookVersionConflict
	}

	nextStatus, err := ApplyChequeBookTransition(ChequeBookStatus(currentStatus), input.ToStatus)
	if err != nil {
		return ChequeBook{}, err
	}

	effectiveNote := nullStrPtr(existingNote)
	if input.Note != nil {
		effectiveNote = input.Note
	}

	if _, err := tx.ExecContext(ctx, `UPDATE expenses.cheque_books
		SET status = $3,
			status_at = now(),
			note = $4,
			version = version + 1,
			updated_at = now()
		WHERE org_id = $1 AND id = $2`,
		orgID, input.BookID, string(nextStatus), nullableText(effectiveNote),
	); err != nil {
		return ChequeBook{}, err
	}

	if err := tx.Commit(); err != nil {
		return ChequeBook{}, err
	}
	return s.GetChequeBook(ctx, input.BookID)
}
