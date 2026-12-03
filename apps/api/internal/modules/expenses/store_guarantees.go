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

func scanGuarantee(scanner interface{ Scan(...any) error }, now time.Time) (Guarantee, error) {
	var (
		g                Guarantee
		direction        string
		purpose          string
		reason           sql.NullString
		expectedReturnOn sql.NullString
		sayadID          sql.NullString
		branch           sql.NullString
		bookID           sql.NullString
		accountID        sql.NullString
		accountLabel     sql.NullString
		siteID           sql.NullString
		drawerID         sql.NullString
		payeeID          sql.NullString
		issueDate        string
		dueDate          string
		status           string
		note             sql.NullString
		extrasRaw        []byte
	)
	if err := scanner.Scan(
		&g.ID, &direction, &purpose, &reason, &expectedReturnOn,
		&sayadID, &g.Serial, &g.BankCode, &branch,
		&bookID, &accountID, &accountLabel, &siteID,
		&drawerID, &payeeID,
		&g.AmountMinorUnits, &g.Currency, &issueDate, &dueDate,
		&status, &g.StatusAt, &note, &extrasRaw, &g.Version,
		&g.CreatedBySubject, &g.CreatedAt, &g.UpdatedAt,
	); err != nil {
		return Guarantee{}, err
	}
	g.Direction = ChequeDirection(direction)
	g.Purpose = ChequePurpose(purpose)
	g.Reason = GuaranteeReason(reason.String)
	g.ExpectedReturnOn = normalizePostgresDate(expectedReturnOn.String)
	g.Status = ChequeStatus(status)
	g.IsOverdue = IsGuaranteeOverdue(g.Status, g.ExpectedReturnOn, now)
	g.SayadID = nullStrPtr(sayadID)
	g.Branch = nullStrPtr(branch)
	g.ChequeBookID = nullStrPtr(bookID)
	g.MoneyAccountID = nullStrPtr(accountID)
	g.MoneyAccountLabel = nullStrPtr(accountLabel)
	g.SiteID = nullStrPtr(siteID)
	g.DrawerPartyID = nullStrPtr(drawerID)
	g.PayeePartyID = nullStrPtr(payeeID)
	if g.Direction == ChequeDirectionIssued && g.PayeePartyID != nil {
		g.PartyID = *g.PayeePartyID
	} else if g.Direction == ChequeDirectionReceived && g.DrawerPartyID != nil {
		g.PartyID = *g.DrawerPartyID
	}
	g.IssueDate = normalizePostgresDate(issueDate)
	g.DueDate = normalizePostgresDate(dueDate)
	g.StatusAt = g.StatusAt.UTC()
	g.CreatedAt = g.CreatedAt.UTC()
	g.UpdatedAt = g.UpdatedAt.UTC()
	g.Note = nullStrPtr(note)
	g.Extras = map[string]any{}
	if len(extrasRaw) > 0 {
		if err := json.Unmarshal(extrasRaw, &g.Extras); err != nil {
			return Guarantee{}, err
		}
		if g.Extras == nil {
			g.Extras = map[string]any{}
		}
	}
	return g, nil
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

	if input.ChequeBookID != nil {
		if input.Direction != ChequeDirectionIssued {
			return Guarantee{}, ErrChequeBookDirectionMustBeIssued
		}
		var (
			bookStatus    string
			bookAccountID uuid.UUID
		)
		err := tx.QueryRowContext(ctx, `SELECT status, money_account_id FROM expenses.cheque_books WHERE org_id=$1 AND id=$2 FOR UPDATE`, orgID, *input.ChequeBookID).
			Scan(&bookStatus, &bookAccountID)
		if errors.Is(err, sql.ErrNoRows) {
			return Guarantee{}, ErrChequeBookNotFound
		}
		if err != nil {
			return Guarantee{}, err
		}
		if err := ValidateChequeBookAcceptsLeaf(ChequeBookStatus(bookStatus)); err != nil {
			return Guarantee{}, err
		}
		if input.MoneyAccountID != nil && *input.MoneyAccountID != bookAccountID {
			return Guarantee{}, ErrChequeBookAccountMismatch
		}
		if input.MoneyAccountID == nil {
			accID := bookAccountID
			input.MoneyAccountID = &accID
		}
	}

	effectiveSiteID := input.SiteID
	if input.MoneyAccountID != nil {
		var (
			isActive  bool
			accSiteID uuid.NullUUID
		)
		err := tx.QueryRowContext(ctx, `SELECT is_active, site_id FROM expenses.accounts WHERE org_id=$1 AND id=$2`, orgID, *input.MoneyAccountID).Scan(&isActive, &accSiteID)
		if errors.Is(err, sql.ErrNoRows) {
			return Guarantee{}, ErrMoneyAccountNotFound
		}
		if err != nil {
			return Guarantee{}, err
		}
		if !isActive {
			return Guarantee{}, ErrMoneyAccountInactive
		}
		if accSiteID.Valid {
			if effectiveSiteID != nil && *effectiveSiteID != accSiteID.UUID {
				return Guarantee{}, ErrGuaranteeSiteMismatch
			}
			if effectiveSiteID == nil {
				id := accSiteID.UUID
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

	if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.cheques (
		id, org_id, direction, purpose, guarantee_reason, expected_return_on, site_id,
		sayad_id, serial, bank_code, branch,
		cheque_book_id, money_account_id, drawer_party_id, payee_party_id,
		amount_minor_units, currency, issue_date, due_date,
		status, status_at, note, extras, created_by_subject
	) VALUES (
		$1, $2, $3, 'guarantee', $4, $5::date, $6,
		$7, $8, $9, $10,
		$11, $12, $13, $14,
		$15, $16, $17::date, $18::date,
		'held', $19, $20, $21::jsonb, $22
	)`,
		chequeID, orgID, string(input.Direction), string(input.Reason), expectedReturnStr, optionalUUIDArg(effectiveSiteID),
		nullableText(sayad), strings.TrimSpace(input.Serial), strings.TrimSpace(input.BankCode), nullableText(input.Branch),
		optionalUUIDArg(input.ChequeBookID), optionalUUIDArg(input.MoneyAccountID), optionalUUIDArg(drawerPartyID), optionalUUIDArg(payeePartyID),
		input.AmountMinorUnits, currency, issueDateStr, dueDateStr,
		occurredAt, nullableText(input.Note), string(extrasJSON), normalizeAuditActor(input.ActorSubject),
	); err != nil {
		if isChequeSayadUniqueViolation(err) {
			return Guarantee{}, ErrChequeDuplicateSayadID
		}
		return Guarantee{}, err
	}

	if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.cheque_events (
		org_id, cheque_id, kind, occurred_at, actor_subject, from_status, to_status,
		party_id, money_account_id, amount_minor_units, note
	) VALUES ($1, $2, $3, $4, $5, NULL, $6, $7, $8, $9, $10)`,
		orgID, chequeID, string(ChequeEventCreated), occurredAt, normalizeAuditActor(input.ActorSubject), string(ChequeStatusHeld),
		input.PartyID, optionalUUIDArg(input.MoneyAccountID), input.AmountMinorUnits, nullableText(input.Note),
	); err != nil {
		return Guarantee{}, err
	}

	if err := tx.Commit(); err != nil {
		return Guarantee{}, err
	}
	return s.GetGuarantee(ctx, chequeID)
}

func (s *PostgresStore) GetGuarantee(ctx context.Context, id uuid.UUID) (Guarantee, error) {
	orgID := tenancy.MustOrg(ctx)
	row := s.db.QueryRowContext(ctx, guaranteeSelect+` WHERE ch.org_id=$1 AND ch.id=$2 AND ch.purpose='guarantee'`, orgID, id)
	g, err := scanGuarantee(row, time.Now())
	if errors.Is(err, sql.ErrNoRows) {
		return Guarantee{}, ErrGuaranteeNotFound
	}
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
	if filter.SiteScope.Restrict {
		siteIDs := filter.SiteScope.SiteIDs
		if siteIDs == nil {
			siteIDs = []uuid.UUID{}
		}
		args = append(args, siteIDs)
		conditions = append(conditions, "COALESCE(ch.site_id, ma.site_id) = ANY($"+strconv.Itoa(len(args))+"::uuid[])")
	}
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
	queryArgs := append(append([]any{}, args...), filter.PageSize, filter.Offset)
	rows, err := s.db.QueryContext(ctx, guaranteeSelect+where+` ORDER BY ch.expected_return_on ASC, ch.created_at ASC, ch.id ASC`+fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2), queryArgs...)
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

	var (
		direction        string
		currentStatus    string
		moneyAccountID   uuid.NullUUID
		drawerPartyID    uuid.NullUUID
		payeePartyID     uuid.NullUUID
		amountMinorUnits int64
		version          int
	)
	err = tx.QueryRowContext(ctx, `SELECT
		direction, status, money_account_id, drawer_party_id, payee_party_id, amount_minor_units, version
		FROM expenses.cheques
		WHERE org_id=$1 AND id=$2 AND purpose='guarantee'
		FOR UPDATE`, orgID, input.GuaranteeID).Scan(
		&direction, &currentStatus, &moneyAccountID, &drawerPartyID, &payeePartyID, &amountMinorUnits, &version,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Guarantee{}, ErrGuaranteeNotFound
	}
	if err != nil {
		return Guarantee{}, err
	}
	if input.ExpectedVersion != nil && *input.ExpectedVersion != version {
		return Guarantee{}, ErrChequeVersionConflict
	}

	res, err := ApplyGuaranteeTransition(GuaranteeTransitionSpecInput{
		FromStatus: ChequeStatus(currentStatus),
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

	if _, err := tx.ExecContext(ctx, `UPDATE expenses.cheques
		SET status=$3,
			status_at=$4,
			version=version+1,
			updated_at=now()
		WHERE org_id=$1 AND id=$2 AND purpose='guarantee'`,
		orgID, input.GuaranteeID, string(res.ToStatus), occurredAt,
	); err != nil {
		return Guarantee{}, err
	}

	var eventPartyID uuid.NullUUID
	if ChequeDirection(direction) == ChequeDirectionIssued {
		eventPartyID = payeePartyID
	} else {
		eventPartyID = drawerPartyID
	}

	actor := normalizeAuditActor(input.ActorSubject)
	fromStr := string(res.FromStatus)
	eventAmountArg := sql.NullInt64{Int64: amountMinorUnits, Valid: amountMinorUnits > 0}
	if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.cheque_events (
		org_id, cheque_id, kind, occurred_at, actor_subject, from_status, to_status,
		party_id, money_account_id, amount_minor_units, note
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		orgID, input.GuaranteeID, string(res.Kind), occurredAt, actor, fromStr, string(res.ToStatus),
		eventPartyID, moneyAccountID, eventAmountArg, nullableText(res.Reason),
	); err != nil {
		return Guarantee{}, err
	}

	if err := tx.Commit(); err != nil {
		return Guarantee{}, err
	}
	return s.GetGuarantee(ctx, input.GuaranteeID)
}
