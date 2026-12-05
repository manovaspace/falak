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

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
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
	now := time.Now().UTC()
	actor := normalizeAuditActor(input.ActorSubject)

	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return ChequeBook{}, err
	}
	defer func() { _ = tx.Rollback() }()

	q := sqlcgen.New(tx)
	account, err := q.GetChequeBookMoneyAccountForCreate(ctx, sqlcgen.GetChequeBookMoneyAccountForCreateParams{
		OrgID: orgID,
		ID:    input.MoneyAccountID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return ChequeBook{}, ErrMoneyAccountNotFound
	}
	if err != nil {
		return ChequeBook{}, err
	}
	if !account.IsActive {
		return ChequeBook{}, ErrMoneyAccountInactive
	}

	bankCode := strings.TrimSpace(input.BankCode)
	if bankCode == "" && account.BankCode.Valid {
		bankCode = strings.TrimSpace(account.BankCode.String)
	}
	if bankCode == "" {
		return ChequeBook{}, ErrChequeBookBankCodeRequired
	}

	lockKey := orgID.String() + "|" + strings.ToLower(bankCode) + "|" + strings.ToLower(series)
	if err := q.LockChequeBookSerialScope(ctx, lockKey); err != nil {
		return ChequeBook{}, err
	}

	overlaps, err := q.ChequeBookSerialOverlaps(ctx, sqlcgen.ChequeBookSerialOverlapsParams{
		OrgID:       orgID,
		BankCode:    bankCode,
		Series:      series,
		LastSerial:  lastSerial,
		FirstSerial: input.FirstSerial,
	})
	if err != nil {
		return ChequeBook{}, err
	}
	if overlaps {
		return ChequeBook{}, ErrChequeBookSerialOverlap
	}

	if err := q.InsertChequeBook(ctx, sqlcgen.InsertChequeBookParams{
		ID:               bookID,
		OrgID:            orgID,
		MoneyAccountID:   input.MoneyAccountID,
		BankCode:         bankCode,
		Series:           series,
		FirstSerial:      input.FirstSerial,
		LeafCount:        int32(input.LeafCount),
		ReceivedOn:       receivedOn,
		Status:           string(ChequeBookStatusActive),
		StatusAt:         now,
		Note:             nullableText(input.Note),
		CreatedBySubject: actor,
	}); err != nil {
		return ChequeBook{}, err
	}

	for _, serial := range serials {
		leafID := uuid.New()
		if err := q.InsertChequeBookLeaf(ctx, sqlcgen.InsertChequeBookLeafParams{
			ID:               leafID,
			OrgID:            orgID,
			Serial:           serial,
			BankCode:         bankCode,
			Branch:           nullableText(input.Branch),
			ChequeBookID:     uuid.NullUUID{UUID: bookID, Valid: true},
			MoneyAccountID:   uuid.NullUUID{UUID: input.MoneyAccountID, Valid: true},
			Currency:         account.Currency,
			IssueDate:        receivedOn,
			StatusAt:         now,
			CreatedBySubject: actor,
		}); err != nil {
			return ChequeBook{}, err
		}
		if err := q.InsertChequeBookLeafCreatedEvent(ctx, sqlcgen.InsertChequeBookLeafCreatedEventParams{
			OrgID:          orgID,
			ChequeID:       leafID,
			OccurredAt:     now,
			ActorSubject:   actor,
			MoneyAccountID: uuid.NullUUID{UUID: input.MoneyAccountID, Valid: true},
		}); err != nil {
			return ChequeBook{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return ChequeBook{}, err
	}
	return s.GetChequeBook(ctx, bookID)
}

func (s *PostgresStore) listChequeBookLeaves(ctx context.Context, orgID, bookID uuid.UUID) ([]Cheque, error) {
	rows, err := s.queries.ListChequeBookLeaves(ctx, sqlcgen.ListChequeBookLeavesParams{OrgID: orgID, ChequeBookID: bookID})
	if err != nil {
		return nil, err
	}

	leaves := make([]Cheque, 0, len(rows))
	for _, row := range rows {
		ch, err := chequeFromBookLeafRow(row)
		if err != nil {
			return nil, err
		}
		leaves = append(leaves, ch)
	}
	if err := s.enrichChequeParties(ctx, leaves); err != nil {
		return nil, err
	}
	return leaves, nil
}

// chequeFromBookLeafRow maps the sqlc leaf row to Cheque with the same field
// semantics as scanCheque: nullable columns become nil pointers, dates are
// calendar days and extras decode from JSON.
func chequeFromBookLeafRow(row sqlcgen.ListChequeBookLeavesRow) (Cheque, error) {
	// sqlc types the CASE expression as interface{}; scan it through sql.NullString.
	var accountLabel sql.NullString
	if err := accountLabel.Scan(row.MoneyAccountLabel); err != nil {
		return Cheque{}, err
	}
	c := Cheque{
		ID:                                row.ID.String(),
		Direction:                         ChequeDirection(row.Direction),
		Purpose:                           ChequePurpose(row.Purpose),
		SayadID:                           nullStrPtr(row.SayadID),
		Serial:                            row.Serial,
		BankCode:                          row.BankCode,
		Branch:                            nullStrPtr(row.Branch),
		ChequeBookID:                      uuidStringPtr(row.ChequeBookID),
		MoneyAccountID:                    uuidStringPtr(row.MoneyAccountID),
		MoneyAccountLabel:                 nullStrPtr(accountLabel),
		SiteID:                            uuidStringPtr(row.SiteID),
		DrawerPartyID:                     uuidStringPtr(row.DrawerPartyID),
		PayeePartyID:                      uuidStringPtr(row.PayeePartyID),
		AmountMinorUnits:                  row.AmountMinorUnits,
		Currency:                          row.Currency,
		IssueDate:                         row.IssueDate.Format(time.DateOnly),
		DueDate:                           row.DueDate.Format(time.DateOnly),
		Status:                            ChequeStatus(row.Status),
		StatusAt:                          row.StatusAt.UTC(),
		ReplacesChequeID:                  uuidStringPtr(row.ReplacesChequeID),
		BounceReason:                      nullStrPtr(row.BounceReason),
		BouncedOn:                         dateStringPtr(row.BouncedOn),
		NonPaymentCertificateAttachmentID: uuidStringPtr(row.NonPaymentCertificateAttachmentID),
		FollowUpNote:                      nullStrPtr(row.FollowUpNote),
		FollowUpOn:                        dateStringPtr(row.FollowUpOn),
		BankFeeEntryID:                    uuidStringPtr(row.BankFeeEntryID),
		DiscrepancyID:                     uuidStringPtr(row.DiscrepancyID),
		Note:                              nullStrPtr(row.Note),
		Extras:                            map[string]any{},
		Version:                           int(row.Version),
		CreatedBySubject:                  row.CreatedBySubject,
		CreatedAt:                         row.CreatedAt.UTC(),
		UpdatedAt:                         row.UpdatedAt.UTC(),
	}
	if row.SayadRegisteredAt.Valid {
		t := row.SayadRegisteredAt.Time.UTC()
		c.SayadRegisteredAt = &t
	}
	if row.SayadConfirmedAt.Valid {
		t := row.SayadConfirmedAt.Time.UTC()
		c.SayadConfirmedAt = &t
	}
	if len(row.Extras) > 0 {
		if err := json.Unmarshal(row.Extras, &c.Extras); err != nil {
			return Cheque{}, err
		}
		if c.Extras == nil {
			c.Extras = map[string]any{}
		}
	}
	return c, nil
}

func (s *PostgresStore) GetChequeBook(ctx context.Context, id uuid.UUID) (ChequeBook, error) {
	orgID := tenancy.MustOrg(ctx)
	row, err := s.queries.GetChequeBookDetail(ctx, sqlcgen.GetChequeBookDetailParams{OrgID: orgID, ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return ChequeBook{}, ErrChequeBookNotFound
	}
	if err != nil {
		return ChequeBook{}, err
	}
	book, err := chequeBookFromDetail(row)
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

// chequeBookFromDetail maps the sqlc detail row to ChequeBook. The account
// label is decoded through sql.NullString because sqlc types the CASE
// expression as interface{}.
func chequeBookFromDetail(row sqlcgen.GetChequeBookDetailRow) (ChequeBook, error) {
	var accountLabel sql.NullString
	if err := accountLabel.Scan(row.MoneyAccountLabel); err != nil {
		return ChequeBook{}, err
	}
	var siteID *string
	if row.SiteID.Valid {
		value := row.SiteID.UUID.String()
		siteID = &value
	}
	return ChequeBook{
		ID:                row.ID,
		MoneyAccountID:    row.MoneyAccountID,
		MoneyAccountLabel: nullStrPtr(accountLabel),
		SiteID:            siteID,
		BankCode:          row.BankCode,
		Series:            row.Series,
		FirstSerial:       row.FirstSerial,
		LastSerial:        row.LastSerial,
		LeafCount:         int(row.LeafCount),
		ReceivedOn:        normalizePostgresDate(row.ReceivedOn),
		Status:            ChequeBookStatus(row.Status),
		StatusAt:          row.StatusAt.UTC(),
		Note:              nullStrPtr(row.Note),
		Version:           int(row.Version),
		CreatedBySubject:  row.CreatedBySubject,
		CreatedAt:         row.CreatedAt.UTC(),
		UpdatedAt:         row.UpdatedAt.UTC(),
	}, nil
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

	q := sqlcgen.New(tx)
	locked, err := q.LockChequeBookForTransition(ctx, sqlcgen.LockChequeBookForTransitionParams{OrgID: orgID, ID: input.BookID})
	if errors.Is(err, sql.ErrNoRows) {
		return ChequeBook{}, ErrChequeBookNotFound
	}
	if err != nil {
		return ChequeBook{}, err
	}
	if input.ExpectedVersion != nil && *input.ExpectedVersion != int(locked.Version) {
		return ChequeBook{}, ErrChequeBookVersionConflict
	}

	nextStatus, err := ApplyChequeBookTransition(ChequeBookStatus(locked.Status), input.ToStatus)
	if err != nil {
		return ChequeBook{}, err
	}

	effectiveNote := nullStrPtr(locked.Note)
	if input.Note != nil {
		effectiveNote = input.Note
	}

	if err := q.UpdateChequeBookStatus(ctx, sqlcgen.UpdateChequeBookStatusParams{
		OrgID:  orgID,
		ID:     input.BookID,
		Status: string(nextStatus),
		Note:   nullableText(effectiveNote),
	}); err != nil {
		return ChequeBook{}, err
	}

	if err := tx.Commit(); err != nil {
		return ChequeBook{}, err
	}
	return s.GetChequeBook(ctx, input.BookID)
}
