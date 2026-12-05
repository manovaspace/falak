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

const guaranteeSelect = `SELECT
	ch.id::text, ch.direction, ch.purpose, ch.guarantee_reason, ch.expected_return_on::text,
	ch.sayad_id, ch.serial, ch.bank_code, ch.branch,
	ch.cheque_book_id::text, ch.money_account_id::text,
	COALESCE(NULLIF(btrim(ma.label),''), CASE WHEN NULLIF(btrim(ma.holder_name),'') IS NOT NULL AND NULLIF(btrim(ma.bank_name),'') IS NOT NULL THEN ma.holder_name||' — '||ma.bank_name END),
	COALESCE(ch.site_id, ma.site_id)::text,
	ch.drawer_party_id::text, ch.payee_party_id::text,
	ch.amount_minor_units, ch.currency, ch.issue_date::text, ch.due_date::text,
	ch.status, ch.status_at, ch.note, ch.extras, ch.version,
	ch.created_by_subject, ch.created_at, ch.updated_at
	FROM expenses.cheques ch
	LEFT JOIN expenses.accounts ma ON ma.org_id = ch.org_id AND ma.id = ch.money_account_id`

// guaranteeRow is the raw guarantee read shape. The dynamic list scans into it
// and the static single-row read converts its sqlc row into it, so both paths
// build the same Guarantee.
type guaranteeRow struct {
	ID               string
	Direction        string
	Purpose          string
	Reason           sql.NullString
	ExpectedReturnOn sql.NullString
	SayadID          sql.NullString
	Serial           string
	BankCode         string
	Branch           sql.NullString
	ChequeBookID     sql.NullString
	MoneyAccountID   sql.NullString
	AccountLabel     sql.NullString
	SiteID           sql.NullString
	DrawerPartyID    sql.NullString
	PayeePartyID     sql.NullString
	AmountMinorUnits int64
	Currency         string
	IssueDate        string
	DueDate          string
	Status           string
	StatusAt         time.Time
	Note             sql.NullString
	Extras           []byte
	Version          int
	CreatedBySubject string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func scanGuarantee(scanner interface{ Scan(...any) error }, now time.Time) (Guarantee, error) {
	var r guaranteeRow
	if err := scanner.Scan(
		&r.ID, &r.Direction, &r.Purpose, &r.Reason, &r.ExpectedReturnOn,
		&r.SayadID, &r.Serial, &r.BankCode, &r.Branch,
		&r.ChequeBookID, &r.MoneyAccountID, &r.AccountLabel, &r.SiteID,
		&r.DrawerPartyID, &r.PayeePartyID,
		&r.AmountMinorUnits, &r.Currency, &r.IssueDate, &r.DueDate,
		&r.Status, &r.StatusAt, &r.Note, &r.Extras, &r.Version,
		&r.CreatedBySubject, &r.CreatedAt, &r.UpdatedAt,
	); err != nil {
		return Guarantee{}, err
	}
	return r.guarantee(now)
}

// guaranteeRowFromGet maps the sqlc single-row read onto guaranteeRow. Nullable
// uuid columns become NULL-aware strings, and the empty-string COALESCE on the
// date and label columns maps back to NULL.
func guaranteeRowFromGet(row sqlcgen.GetGuaranteeRow) guaranteeRow {
	return guaranteeRow{
		ID:               row.ID,
		Direction:        row.Direction,
		Purpose:          row.Purpose,
		Reason:           row.GuaranteeReason,
		ExpectedReturnOn: nonEmptyNullString(row.ExpectedReturnOn),
		SayadID:          row.SayadID,
		Serial:           row.Serial,
		BankCode:         row.BankCode,
		Branch:           row.Branch,
		ChequeBookID:     uuidNullString(row.ChequeBookID),
		MoneyAccountID:   uuidNullString(row.MoneyAccountID),
		AccountLabel:     nonEmptyNullString(row.MoneyAccountLabel),
		SiteID:           uuidNullString(row.SiteID),
		DrawerPartyID:    uuidNullString(row.DrawerPartyID),
		PayeePartyID:     uuidNullString(row.PayeePartyID),
		AmountMinorUnits: row.AmountMinorUnits,
		Currency:         row.Currency,
		IssueDate:        row.IssueDate,
		DueDate:          row.DueDate,
		Status:           row.Status,
		StatusAt:         row.StatusAt,
		Note:             row.Note,
		Extras:           row.Extras,
		Version:          int(row.Version),
		CreatedBySubject: row.CreatedBySubject,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}
}

func (r guaranteeRow) guarantee(now time.Time) (Guarantee, error) {
	var g Guarantee
	g.ID = r.ID
	g.Direction = ChequeDirection(r.Direction)
	g.Purpose = ChequePurpose(r.Purpose)
	g.Reason = GuaranteeReason(r.Reason.String)
	g.ExpectedReturnOn = normalizePostgresDate(r.ExpectedReturnOn.String)
	g.Status = ChequeStatus(r.Status)
	g.IsOverdue = IsGuaranteeOverdue(g.Status, g.ExpectedReturnOn, now)
	g.SayadID = nullStrPtr(r.SayadID)
	g.Serial = r.Serial
	g.BankCode = r.BankCode
	g.Branch = nullStrPtr(r.Branch)
	g.ChequeBookID = nullStrPtr(r.ChequeBookID)
	g.MoneyAccountID = nullStrPtr(r.MoneyAccountID)
	g.MoneyAccountLabel = nullStrPtr(r.AccountLabel)
	g.SiteID = nullStrPtr(r.SiteID)
	g.DrawerPartyID = nullStrPtr(r.DrawerPartyID)
	g.PayeePartyID = nullStrPtr(r.PayeePartyID)
	if g.Direction == ChequeDirectionIssued && g.PayeePartyID != nil {
		g.PartyID = *g.PayeePartyID
	} else if g.Direction == ChequeDirectionReceived && g.DrawerPartyID != nil {
		g.PartyID = *g.DrawerPartyID
	}
	g.IssueDate = normalizePostgresDate(r.IssueDate)
	g.DueDate = normalizePostgresDate(r.DueDate)
	g.StatusAt = r.StatusAt.UTC()
	g.CreatedAt = r.CreatedAt.UTC()
	g.UpdatedAt = r.UpdatedAt.UTC()
	g.Note = nullStrPtr(r.Note)
	g.Extras = map[string]any{}
	if len(r.Extras) > 0 {
		if err := json.Unmarshal(r.Extras, &g.Extras); err != nil {
			return Guarantee{}, err
		}
		if g.Extras == nil {
			g.Extras = map[string]any{}
		}
	}
	g.Currency = r.Currency
	g.AmountMinorUnits = r.AmountMinorUnits
	g.Version = r.Version
	g.CreatedBySubject = r.CreatedBySubject
	return g, nil
}

func uuidNullString(v uuid.NullUUID) sql.NullString {
	if !v.Valid {
		return sql.NullString{}
	}
	return sql.NullString{String: v.UUID.String(), Valid: true}
}

func nonEmptyNullString(v string) sql.NullString {
	return sql.NullString{String: v, Valid: v != ""}
}

func (s *PostgresStore) enrichGuaranteeParties(ctx context.Context, items []Guarantee) error {
	if s.partyReader == nil || len(items) == 0 {
		return nil
	}
	seen := make(map[uuid.UUID]struct{})
	ids := make([]uuid.UUID, 0, len(items)*2)
	addStr := func(raw string) {
		if strings.TrimSpace(raw) == "" {
			return
		}
		id, err := uuid.Parse(strings.TrimSpace(raw))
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
		addStr(it.PartyID)
		if it.DrawerPartyID != nil {
			addStr(*it.DrawerPartyID)
		}
		if it.PayeePartyID != nil {
			addStr(*it.PayeePartyID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	names, err := s.partyReader.PartyNames(ctx, ids)
	if err != nil {
		return err
	}
	for i := range items {
		if id, err := uuid.Parse(items[i].PartyID); err == nil {
			if name, ok := names[id]; ok {
				n := name
				items[i].PartyName = &n
			}
		}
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

func (s *PostgresStore) CreateGuarantee(ctx context.Context, input GuaranteeCreateInput) (Guarantee, error) {
	if !ValidChequeDirection(input.Direction) {
		return Guarantee{}, ErrChequeInvalidDirection
	}
	if input.PartyID == uuid.Nil {
		return Guarantee{}, ErrGuaranteePartyRequired
	}
	if !ValidGuaranteeReason(input.Reason) {
		return Guarantee{}, ErrGuaranteeInvalidReason
	}
	if input.ExpectedReturnOn.IsZero() {
		return Guarantee{}, ErrChequeInvalidDates
	}
	sayad, err := ValidateSayadID(input.SayadID)
	if err != nil {
		return Guarantee{}, err
	}
	if err := ValidateChequeDates(input.IssueDate, input.DueDate); err != nil {
		return Guarantee{}, err
	}
	if input.AmountMinorUnits <= 0 {
		return Guarantee{}, errPaymentAmount
	}
	currency := strings.ToUpper(strings.TrimSpace(input.Currency))
	if currency == "" {
		currency = "IRR"
	}
	if !ValidCurrency(currency) {
		return Guarantee{}, ErrMoneyAccountInvalidCurrency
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
		return Guarantee{}, err
	}

	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Guarantee{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := sqlcgen.New(tx)

	if input.ChequeBookID != nil {
		if input.Direction != ChequeDirectionIssued {
			return Guarantee{}, ErrChequeBookDirectionMustBeIssued
		}
		book, err := q.GetGuaranteeBookForIssue(ctx, sqlcgen.GetGuaranteeBookForIssueParams{OrgID: orgID, ID: *input.ChequeBookID})
		if errors.Is(err, sql.ErrNoRows) {
			return Guarantee{}, ErrChequeBookNotFound
		}
		if err != nil {
			return Guarantee{}, err
		}
		if err := ValidateChequeBookAcceptsLeaf(ChequeBookStatus(book.Status)); err != nil {
			return Guarantee{}, err
		}
		if input.MoneyAccountID != nil && *input.MoneyAccountID != book.MoneyAccountID {
			return Guarantee{}, ErrChequeBookAccountMismatch
		}
		if input.MoneyAccountID == nil {
			accID := book.MoneyAccountID
			input.MoneyAccountID = &accID
		}
	}

	effectiveSiteID := input.SiteID
	if input.MoneyAccountID != nil {
		account, err := q.GetGuaranteeMoneyAccount(ctx, sqlcgen.GetGuaranteeMoneyAccountParams{OrgID: orgID, ID: *input.MoneyAccountID})
		if errors.Is(err, sql.ErrNoRows) {
			return Guarantee{}, ErrMoneyAccountNotFound
		}
		if err != nil {
			return Guarantee{}, err
		}
		if !account.IsActive {
			return Guarantee{}, ErrMoneyAccountInactive
		}
		if account.SiteID.Valid {
			if effectiveSiteID != nil && *effectiveSiteID != account.SiteID.UUID {
				return Guarantee{}, ErrGuaranteeSiteMismatch
			}
			if effectiveSiteID == nil {
				id := account.SiteID.UUID
				effectiveSiteID = &id
			}
		}
	}

	var drawerPartyID, payeePartyID *uuid.UUID
	partyCopy := input.PartyID
	if input.Direction == ChequeDirectionIssued {
		payeePartyID = &partyCopy
	} else {
		drawerPartyID = &partyCopy
	}

	issueDateStr := input.IssueDate.UTC().Format("2006-01-02")
	dueDateStr := input.DueDate.UTC().Format("2006-01-02")
	expectedReturnStr := input.ExpectedReturnOn.UTC().Format("2006-01-02")

	if err := q.InsertGuaranteeCheque(ctx, sqlcgen.InsertGuaranteeChequeParams{
		ID:               chequeID,
		OrgID:            orgID,
		Direction:        string(input.Direction),
		GuaranteeReason:  sql.NullString{String: string(input.Reason), Valid: true},
		ExpectedReturnOn: expectedReturnStr,
		SiteID:           nullUUIDFromPtr(effectiveSiteID),
		SayadID:          nullableText(sayad),
		Serial:           strings.TrimSpace(input.Serial),
		BankCode:         strings.TrimSpace(input.BankCode),
		Branch:           nullableText(input.Branch),
		ChequeBookID:     nullUUIDFromPtr(input.ChequeBookID),
		MoneyAccountID:   nullUUIDFromPtr(input.MoneyAccountID),
		DrawerPartyID:    nullUUIDFromPtr(drawerPartyID),
		PayeePartyID:     nullUUIDFromPtr(payeePartyID),
		AmountMinorUnits: input.AmountMinorUnits,
		Currency:         currency,
		IssueDate:        issueDateStr,
		DueDate:          dueDateStr,
		StatusAt:         occurredAt,
		Note:             nullableText(input.Note),
		Extras:           extrasJSON,
		CreatedBySubject: normalizeAuditActor(input.ActorSubject),
	}); err != nil {
		if isChequeSayadUniqueViolation(err) {
			return Guarantee{}, ErrChequeDuplicateSayadID
		}
		return Guarantee{}, err
	}

	if err := q.InsertGuaranteeCreatedEvent(ctx, sqlcgen.InsertGuaranteeCreatedEventParams{
		OrgID:            orgID,
		ChequeID:         chequeID,
		Kind:             string(ChequeEventCreated),
		OccurredAt:       occurredAt,
		ActorSubject:     normalizeAuditActor(input.ActorSubject),
		ToStatus:         string(ChequeStatusHeld),
		PartyID:          uuid.NullUUID{UUID: input.PartyID, Valid: true},
		MoneyAccountID:   nullUUIDFromPtr(input.MoneyAccountID),
		AmountMinorUnits: sql.NullInt64{Int64: input.AmountMinorUnits, Valid: true},
		Note:             nullableText(input.Note),
	}); err != nil {
		return Guarantee{}, err
	}

	if err := tx.Commit(); err != nil {
		return Guarantee{}, err
	}
	return s.GetGuarantee(ctx, chequeID)
}

func (s *PostgresStore) GetGuarantee(ctx context.Context, id uuid.UUID) (Guarantee, error) {
	row, err := s.queries.GetGuarantee(ctx, sqlcgen.GetGuaranteeParams{OrgID: tenancy.MustOrg(ctx), ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return Guarantee{}, ErrGuaranteeNotFound
	}
	if err != nil {
		return Guarantee{}, err
	}
	g, err := guaranteeRowFromGet(row).guarantee(time.Now())
	if err != nil {
		return Guarantee{}, err
	}
	items := []Guarantee{g}
	if err := s.enrichGuaranteeParties(ctx, items); err != nil {
		return Guarantee{}, err
	}
	events, err := s.ListChequeEvents(ctx, id)
	if err != nil {
		return Guarantee{}, err
	}
	items[0].Events = events
	return items[0], nil
}

func guaranteeListWhere(filter GuaranteeListFilter, orgID uuid.UUID) (string, []any) {
	args := []any{orgID}
	conditions := []string{"ch.org_id = $1", "ch.purpose = 'guarantee'"}
	add := func(format string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(format, len(args)))
	}
	if filter.PartyID != nil {
		args = append(args, *filter.PartyID)
		p := strconv.Itoa(len(args))
		conditions = append(conditions, "((ch.direction = 'issued' AND ch.payee_party_id = $"+p+") OR (ch.direction = 'received' AND ch.drawer_party_id = $"+p+"))")
	}
	if filter.Reason != nil {
		add("ch.guarantee_reason = $%d", string(*filter.Reason))
	}
	if filter.Status != nil {
		add("ch.status = $%d", string(*filter.Status))
	}
	if filter.Direction != nil {
		add("ch.direction = $%d", string(*filter.Direction))
	}
	if filter.Overdue != nil {
		if *filter.Overdue {
			conditions = append(conditions, "ch.status = 'held' AND ch.expected_return_on < (now() AT TIME ZONE 'Asia/Tehran')::date")
		} else {
			conditions = append(conditions, "NOT (ch.status = 'held' AND ch.expected_return_on < (now() AT TIME ZONE 'Asia/Tehran')::date)")
		}
	}
	conditions, args = appendChequeSiteScope(conditions, args, filter.SiteID, filter.SiteScope)
	return " WHERE " + strings.Join(conditions, " AND "), args
}

func (s *PostgresStore) CountGuarantees(ctx context.Context, filter GuaranteeListFilter) (int, error) {
	where, args := guaranteeListWhere(filter, tenancy.MustOrg(ctx))
	var total int
	err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM expenses.cheques ch LEFT JOIN expenses.accounts ma ON ma.org_id = ch.org_id AND ma.id = ch.money_account_id`+where, args...).Scan(&total)
	if err != nil {
		return 0, err
	}
	return total, nil
}

func (s *PostgresStore) ListGuarantees(ctx context.Context, filter GuaranteeListFilter) ([]Guarantee, error) {
	where, args := guaranteeListWhere(filter, tenancy.MustOrg(ctx))
	query := guaranteeSelect + where + ` ORDER BY ch.expected_return_on ASC, ch.created_at ASC, ch.id ASC`
	queryArgs := append([]any{}, args...)
	if filter.PageSize > 0 {
		query += fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)
		queryArgs = append(queryArgs, filter.PageSize, filter.Offset)
	}
	rows, err := s.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	now := time.Now()
	items := make([]Guarantee, 0)
	for rows.Next() {
		g, err := scanGuarantee(rows, now)
		if err != nil {
			return nil, err
		}
		items = append(items, g)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := s.enrichGuaranteeParties(ctx, items); err != nil {
		return nil, err
	}
	return items, nil
}

func (s *PostgresStore) TransitionGuarantee(ctx context.Context, input GuaranteeTransitionInput) (Guarantee, error) {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Guarantee{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := sqlcgen.New(tx)

	current, err := q.GetGuaranteeForTransition(ctx, sqlcgen.GetGuaranteeForTransitionParams{OrgID: orgID, ID: input.GuaranteeID})
	if errors.Is(err, sql.ErrNoRows) {
		return Guarantee{}, ErrGuaranteeNotFound
	}
	if err != nil {
		return Guarantee{}, err
	}
	version := int(current.Version)
	if input.ExpectedVersion != nil && *input.ExpectedVersion != version {
		return Guarantee{}, ErrChequeVersionConflict
	}

	res, err := ApplyGuaranteeTransition(GuaranteeTransitionSpecInput{
		FromStatus: ChequeStatus(current.Status),
		Kind:       input.Kind,
		Reason:     input.Reason,
	})
	if err != nil {
		return Guarantee{}, err
	}

	occurredAt := input.OccurredAt.UTC()
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}

	if err := q.UpdateGuaranteeStatus(ctx, sqlcgen.UpdateGuaranteeStatusParams{
		OrgID:    orgID,
		ID:       input.GuaranteeID,
		Status:   string(res.ToStatus),
		StatusAt: occurredAt,
	}); err != nil {
		return Guarantee{}, err
	}

	var eventPartyID uuid.NullUUID
	if ChequeDirection(current.Direction) == ChequeDirectionIssued {
		eventPartyID = current.PayeePartyID
	} else {
		eventPartyID = current.DrawerPartyID
	}

	amountMinorUnits := current.AmountMinorUnits
	if err := q.InsertGuaranteeTransitionEvent(ctx, sqlcgen.InsertGuaranteeTransitionEventParams{
		OrgID:            orgID,
		ChequeID:         input.GuaranteeID,
		Kind:             string(res.Kind),
		OccurredAt:       occurredAt,
		ActorSubject:     normalizeAuditActor(input.ActorSubject),
		FromStatus:       sql.NullString{String: string(res.FromStatus), Valid: true},
		ToStatus:         string(res.ToStatus),
		PartyID:          eventPartyID,
		MoneyAccountID:   current.MoneyAccountID,
		AmountMinorUnits: sql.NullInt64{Int64: amountMinorUnits, Valid: amountMinorUnits > 0},
		Note:             nullableText(res.Reason),
	}); err != nil {
		return Guarantee{}, err
	}

	if err := tx.Commit(); err != nil {
		return Guarantee{}, err
	}
	return s.GetGuarantee(ctx, input.GuaranteeID)
}
