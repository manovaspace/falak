package expenses

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// guaranteeRow is the raw guarantee read shape. The single-row read and the
// list both convert their sqlc rows into it, so both paths build the same
// Guarantee.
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

// guaranteeRowFromGet maps a sqlc guarantee row onto guaranteeRow. The get and
// list queries select the same columns, so the list converts its rows here too.
// Nullable uuid columns become NULL-aware strings, and the empty-string COALESCE
// on the date and label columns maps back to NULL.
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

// guaranteeFilterText maps an optional enum filter to its nullable SQL value.
func guaranteeFilterText[T ~string](value *T) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: string(*value), Valid: true}
}

// guaranteeOverdueParam maps the tri-state overdue filter: nil matches every
// guarantee, true only overdue ones and false only the rest.
func guaranteeOverdueParam(overdue *bool) sql.NullBool {
	if overdue == nil {
		return sql.NullBool{}
	}
	return sql.NullBool{Bool: *overdue, Valid: true}
}

func (s *PostgresStore) CountGuarantees(ctx context.Context, filter GuaranteeListFilter) (int, error) {
	restrictSites, allowedSitesCSV := siteScopeQueryArgs(filter.SiteScope)
	total, err := s.queries.CountGuarantees(ctx, sqlcgen.CountGuaranteesParams{
		OrgID:           tenancy.MustOrg(ctx),
		PartyID:         nullUUIDFromPtr(filter.PartyID),
		Reason:          guaranteeFilterText(filter.Reason),
		Status:          guaranteeFilterText(filter.Status),
		Direction:       guaranteeFilterText(filter.Direction),
		Overdue:         guaranteeOverdueParam(filter.Overdue),
		SiteID:          nullUUIDFromPtr(filter.SiteID),
		RestrictSites:   restrictSites,
		AllowedSitesCsv: allowedSitesCSV,
	})
	if err != nil {
		return 0, err
	}
	return int(total), nil
}

func (s *PostgresStore) ListGuarantees(ctx context.Context, filter GuaranteeListFilter) ([]Guarantee, error) {
	// Without a page size the reminder path reads every matching guarantee, so
	// the limit is NULL and the offset stays zero.
	var pageSize sql.NullInt32
	var pageOffset int32
	if filter.PageSize > 0 {
		pageSize = sql.NullInt32{Int32: int32(filter.PageSize), Valid: true}
		pageOffset = int32(filter.Offset)
	}
	restrictSites, allowedSitesCSV := siteScopeQueryArgs(filter.SiteScope)
	rows, err := s.queries.ListGuarantees(ctx, sqlcgen.ListGuaranteesParams{
		OrgID:           tenancy.MustOrg(ctx),
		PartyID:         nullUUIDFromPtr(filter.PartyID),
		Reason:          guaranteeFilterText(filter.Reason),
		Status:          guaranteeFilterText(filter.Status),
		Direction:       guaranteeFilterText(filter.Direction),
		Overdue:         guaranteeOverdueParam(filter.Overdue),
		SiteID:          nullUUIDFromPtr(filter.SiteID),
		RestrictSites:   restrictSites,
		AllowedSitesCsv: allowedSitesCSV,
		PageSize:        pageSize,
		PageOffset:      pageOffset,
	})
	if err != nil {
		return nil, err
	}

	now := time.Now()
	items := make([]Guarantee, 0, len(rows))
	for _, row := range rows {
		g, err := guaranteeRowFromGet(sqlcgen.GetGuaranteeRow(row)).guarantee(now)
		if err != nil {
			return nil, err
		}
		items = append(items, g)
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
