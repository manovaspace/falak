package expenses

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func nullTimeFromPtr(value *time.Time) sql.NullTime {
	if value == nil || value.IsZero() {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: value.UTC(), Valid: true}
}

// chequeNullUUID maps an optional id to a nullable uuid argument; nil binds NULL.
func chequeNullUUID(value *uuid.UUID) uuid.NullUUID {
	if value == nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: *value, Valid: true}
}

func isChequeSayadUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "cheques_org_sayad_id_uq"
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
		book, err := sqlcgen.New(tx).LockChequeBookForUpdate(ctx, sqlcgen.LockChequeBookForUpdateParams{OrgID: orgID, ID: *input.ChequeBookID})
		if errors.Is(err, sql.ErrNoRows) {
			return Cheque{}, ErrChequeBookNotFound
		}
		if err != nil {
			return Cheque{}, err
		}
		if err := ValidateChequeBookAcceptsLeaf(ChequeBookStatus(book.Status)); err != nil {
			return Cheque{}, err
		}
		if input.MoneyAccountID != nil && *input.MoneyAccountID != book.MoneyAccountID {
			return Cheque{}, ErrChequeBookAccountMismatch
		}
		if input.MoneyAccountID == nil {
			accID := book.MoneyAccountID
			input.MoneyAccountID = &accID
		}
	}
	if input.MoneyAccountID != nil {
		isActive, err := sqlcgen.New(tx).MoneyAccountIsActive(ctx, sqlcgen.MoneyAccountIsActiveParams{OrgID: orgID, ID: *input.MoneyAccountID})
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
	type replacedChequeState struct {
		direction  ChequeDirection
		fromStatus ChequeStatus
		accountID  uuid.NullUUID
		amount     int64
		version    int
		res        ChequeTransitionSpecResult
		effect     ChequeMoneyEffect
	}
	var oldCheque *replacedChequeState
	if input.ReplacesChequeID != nil {
		locked, err := sqlcgen.New(tx).LockReplacedChequeForUpdate(ctx, sqlcgen.LockReplacedChequeForUpdateParams{OrgID: orgID, ID: *input.ReplacesChequeID})
		if errors.Is(err, sql.ErrNoRows) || locked.Purpose != string(ChequePurposePayment) {
			return Cheque{}, ErrChequeNotFound
		}
		if err != nil {
			return Cheque{}, err
		}
		oldDir := locked.Direction
		oldStatus := locked.Status
		if ChequeDirection(oldDir) != input.Direction {
			return Cheque{}, ErrChequeInvalidTransition
		}
		replaceReason := "تعویض با چک جایگزین"
		if input.ReplaceReason != nil && strings.TrimSpace(*input.ReplaceReason) != "" {
			replaceReason = strings.TrimSpace(*input.ReplaceReason)
		}
		retRes, err := ApplyChequeTransition(ChequeTransitionSpecInput{
			Direction:  ChequeDirection(oldDir),
			FromStatus: ChequeStatus(oldStatus),
			Kind:       ChequeEventReturn,
			Reason:     &replaceReason,
			OccurredAt: occurredAt,
		})
		if err != nil {
			return Cheque{}, err
		}
		fromCopy := retRes.FromStatus
		retEffect, err := ChequeTransitionMoneyEffect(ChequeMoneyEffectInput{
			Direction:      ChequeDirection(oldDir),
			FromStatus:     &fromCopy,
			ToStatus:       retRes.ToStatus,
			HasReplacement: true,
		})
		if err != nil {
			return Cheque{}, err
		}
		oldCheque = &replacedChequeState{
			direction:  ChequeDirection(oldDir),
			fromStatus: ChequeStatus(oldStatus),
			accountID:  locked.MoneyAccountID,
			amount:     locked.AmountMinorUnits,
			version:    int(locked.Version),
			res:        retRes,
			effect:     retEffect,
		}
	}

	issueDateStr := input.IssueDate.UTC().Format("2006-01-02")
	dueDateStr := input.DueDate.UTC().Format("2006-01-02")

	q := sqlcgen.New(tx)
	if err := q.InsertChequeRecord(ctx, sqlcgen.InsertChequeRecordParams{
		ID:               chequeID,
		OrgID:            orgID,
		Direction:        string(input.Direction),
		Purpose:          string(input.Purpose),
		SayadID:          nullableText(sayad),
		Serial:           strings.TrimSpace(input.Serial),
		BankCode:         strings.TrimSpace(input.BankCode),
		Branch:           nullableText(input.Branch),
		ChequeBookID:     chequeNullUUID(input.ChequeBookID),
		MoneyAccountID:   chequeNullUUID(input.MoneyAccountID),
		DrawerPartyID:    chequeNullUUID(input.DrawerPartyID),
		PayeePartyID:     chequeNullUUID(input.PayeePartyID),
		AmountMinorUnits: input.AmountMinorUnits,
		Currency:         currency,
		IssueDate:        issueDateStr,
		DueDate:          dueDateStr,
		Status:           string(initialStatus),
		StatusAt:         occurredAt,
		ReplacesChequeID: chequeNullUUID(input.ReplacesChequeID),
		Note:             nullableText(input.Note),
		Extras:           string(extrasJSON),
		CreatedBySubject: normalizeAuditActor(input.ActorSubject),
	}); err != nil {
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

	actor := normalizeAuditActor(input.ActorSubject)
	if err := q.InsertChequeEvent(ctx, sqlcgen.InsertChequeEventParams{
		OrgID:            orgID,
		ChequeID:         chequeID,
		Kind:             string(ChequeEventCreated),
		OccurredAt:       occurredAt,
		ActorSubject:     actor,
		ToStatus:         string(initialStatus),
		PartyID:          chequeNullUUID(eventPartyID),
		MoneyAccountID:   chequeNullUUID(input.MoneyAccountID),
		AmountMinorUnits: sql.NullInt64{Int64: input.AmountMinorUnits, Valid: true},
		Note:             nullableText(input.Note),
	}); err != nil {
		return Cheque{}, err
	}

	if oldCheque != nil {
		if err := q.UpdateChequeStatus(ctx, sqlcgen.UpdateChequeStatusParams{
			Status:   string(ChequeStatusReturned),
			StatusAt: occurredAt,
			OrgID:    orgID,
			ID:       *input.ReplacesChequeID,
		}); err != nil {
			return Cheque{}, err
		}
		oldAmt := sql.NullInt64{Int64: oldCheque.amount, Valid: oldCheque.amount > 0}
		fromStr := string(oldCheque.fromStatus)
		if err := q.InsertChequeEvent(ctx, sqlcgen.InsertChequeEventParams{
			OrgID:            orgID,
			ChequeID:         *input.ReplacesChequeID,
			Kind:             string(ChequeEventReturn),
			OccurredAt:       occurredAt,
			ActorSubject:     actor,
			FromStatus:       sql.NullString{String: fromStr, Valid: true},
			ToStatus:         string(ChequeStatusReturned),
			MoneyAccountID:   oldCheque.accountID,
			AmountMinorUnits: oldAmt,
			Note:             nullableText(oldCheque.res.Reason),
		}); err != nil {
			return Cheque{}, err
		}
		if err := s.applyChequeTransitionMoneyEffectTx(ctx, tx, orgID, *input.ReplacesChequeID, oldCheque.accountID, occurredAt, actor, oldCheque.res, oldCheque.effect, oldCheque.version+1); err != nil {
			return Cheque{}, err
		}
		if s.discrepancies != nil {
			closeNote := ""
			if oldCheque.res.Reason != nil {
				closeNote = *oldCheque.res.Reason
			}
			if _, err := s.discrepancies.CloseBySourceTx(
				ctx, tx,
				refs.Ref{Module: "finance", Type: "cheque", ID: *input.ReplacesChequeID, Version: int64(oldCheque.version)},
				refs.Ref{Module: "finance", Type: "cheque", ID: chequeID, Version: 1},
				actor,
				closeNote,
			); err != nil {
				return Cheque{}, err
			}
		}
	}
	if s.testBeforeChequeCreateCommit != nil {
		if err := s.testBeforeChequeCreateCommit(); err != nil {
			return Cheque{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return Cheque{}, err
	}
	return s.GetCheque(ctx, chequeID)
}

func (s *PostgresStore) enrichChequeAttachments(ctx context.Context, items []Cheque) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, 0, len(items))
	for _, it := range items {
		if id, err := uuid.Parse(it.ID); err == nil {
			ids = append(ids, id)
		}
	}
	attMap, err := loadAttachmentsMapByOwnerType(ctx, s.db, tenancy.MustOrg(ctx), AttachmentOwnerCheque, ids)
	if err != nil {
		return err
	}
	for i := range items {
		if atts := attMap[items[i].ID]; len(atts) > 0 {
			items[i].Attachments = atts
		}
	}
	return nil
}

// chequeFromByIDRow maps the sqlc GetChequeByID row onto Cheque. ListPaymentCheques
// selects the same columns, so its rows convert to this row type. The calendar and
// reminder queries share this row type too.
func chequeFromByIDRow(r sqlcgen.GetChequeByIDRow) (Cheque, error) {
	c := Cheque{
		ID:                                r.ID.String(),
		Direction:                         ChequeDirection(r.Direction),
		Purpose:                           ChequePurpose(r.Purpose),
		SayadID:                           nullStrPtr(r.SayadID),
		Serial:                            r.Serial,
		BankCode:                          r.BankCode,
		Branch:                            nullStrPtr(r.Branch),
		ChequeBookID:                      nullableUUIDPtr(r.ChequeBookID),
		MoneyAccountID:                    nullableUUIDPtr(r.MoneyAccountID),
		MoneyAccountLabel:                 anyStrPtr(r.MoneyAccountLabel),
		SiteID:                            nullableUUIDPtr(r.SiteID),
		DrawerPartyID:                     nullableUUIDPtr(r.DrawerPartyID),
		PayeePartyID:                      nullableUUIDPtr(r.PayeePartyID),
		AmountMinorUnits:                  r.AmountMinorUnits,
		Currency:                          r.Currency,
		IssueDate:                         r.IssueDate.Format(time.DateOnly),
		DueDate:                           r.DueDate.Format(time.DateOnly),
		Status:                            ChequeStatus(r.Status),
		StatusAt:                          r.StatusAt.UTC(),
		ReplacesChequeID:                  nullableUUIDPtr(r.ReplacesChequeID),
		BounceReason:                      nullStrPtr(r.BounceReason),
		BouncedOn:                         dateStringPtr(r.BouncedOn),
		NonPaymentCertificateAttachmentID: nullableUUIDPtr(r.NonPaymentCertificateAttachmentID),
		FollowUpNote:                      nullStrPtr(r.FollowUpNote),
		FollowUpOn:                        dateStringPtr(r.FollowUpOn),
		BankFeeEntryID:                    nullableUUIDPtr(r.BankFeeEntryID),
		DiscrepancyID:                     nullableUUIDPtr(r.DiscrepancyID),
		Note:                              nullStrPtr(r.Note),
		Extras:                            map[string]any{},
		Version:                           int(r.Version),
		CreatedBySubject:                  r.CreatedBySubject,
		CreatedAt:                         r.CreatedAt.UTC(),
		UpdatedAt:                         r.UpdatedAt.UTC(),
	}
	if r.SayadRegisteredAt.Valid {
		t := r.SayadRegisteredAt.Time.UTC()
		c.SayadRegisteredAt = &t
	}
	if r.SayadConfirmedAt.Valid {
		t := r.SayadConfirmedAt.Time.UTC()
		c.SayadConfirmedAt = &t
	}
	if len(r.Extras) > 0 {
		if err := json.Unmarshal(r.Extras, &c.Extras); err != nil {
			return Cheque{}, err
		}
		if c.Extras == nil {
			c.Extras = map[string]any{}
		}
	}
	return c, nil
}

// anyStrPtr maps a nullable text value returned by sqlc as interface{}.
func anyStrPtr(v any) *string {
	switch value := v.(type) {
	case string:
		return &value
	case []byte:
		str := string(value)
		return &str
	default:
		return nil
	}
}

func (s *PostgresStore) GetCheque(ctx context.Context, id uuid.UUID) (Cheque, error) {
	orgID := tenancy.MustOrg(ctx)
	row, err := sqlcgen.New(s.db).GetChequeByID(ctx, sqlcgen.GetChequeByIDParams{OrgID: orgID, ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return Cheque{}, ErrChequeNotFound
	}
	if err != nil {
		return Cheque{}, err
	}
	ch, err := chequeFromByIDRow(row)
	if err != nil {
		return Cheque{}, err
	}
	items := []Cheque{ch}
	if err := s.enrichChequeParties(ctx, items); err != nil {
		return Cheque{}, err
	}
	if err := s.enrichChequeAttachments(ctx, items); err != nil {
		return Cheque{}, err
	}
	return items[0], nil
}

// optionalTextArg maps an optional text-like filter to a nullable argument; nil
// binds NULL, which the list and count queries read as no restriction.
func optionalTextArg[T ~string](value *T) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: string(*value), Valid: true}
}

// optionalDueDateArg formats an optional due-date bound as the UTC calendar day
// the list and count queries cast to date.
func optionalDueDateArg(value *time.Time) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: value.UTC().Format(time.DateOnly), Valid: true}
}

// chequeStatusesCSV merges Status and Statuses into a comma-separated string
// for sqlc; an unrestricted filter returns an invalid sql.NullString (NULL).
func chequeStatusesCSV(status *ChequeStatus, statuses []ChequeStatus) sql.NullString {
	if status == nil && len(statuses) == 0 {
		return sql.NullString{}
	}
	seen := make(map[ChequeStatus]struct{}, len(statuses)+1)
	parts := make([]string, 0, len(statuses)+1)
	add := func(st ChequeStatus) {
		if st == "" {
			return
		}
		if _, ok := seen[st]; ok {
			return
		}
		seen[st] = struct{}{}
		parts = append(parts, string(st))
	}
	if status != nil {
		add(*status)
	}
	for _, st := range statuses {
		add(st)
	}
	if len(parts) == 0 {
		return sql.NullString{}
	}
	return sql.NullString{String: strings.Join(parts, ","), Valid: true}
}

// optionalEscapedChequeSearch trims and LIKE-escapes the free-text search term
// so literal % and _ match themselves inside search_norm LIKE predicates.
func optionalEscapedChequeSearch(value *string) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: likeEscaped(trimmed), Valid: true}
}

func (s *PostgresStore) resolveChequeSearchPartyIDs(ctx context.Context, filter ChequeListFilter) ([]uuid.UUID, error) {
	if filter.Search == nil || strings.TrimSpace(*filter.Search) == "" {
		return nil, nil
	}
	if filter.PartySearchResolved {
		return filter.MatchingPartyIDs, nil
	}
	if s.partyReader == nil {
		return nil, nil
	}
	return s.partyReader.SearchPartyIDs(ctx, *filter.Search)
}

func (s *PostgresStore) CountCheques(ctx context.Context, filter ChequeListFilter) (int, error) {
	partyIDs, err := s.resolveChequeSearchPartyIDs(ctx, filter)
	if err != nil {
		return 0, err
	}
	total, err := sqlcgen.New(s.db).CountPaymentCheques(ctx, sqlcgen.CountPaymentChequesParams{
		OrgID:               tenancy.MustOrg(ctx),
		Direction:           optionalTextArg(filter.Direction),
		StatusesCsv:         chequeStatusesCSV(filter.Status, filter.Statuses),
		ExcludeBlank:        filter.ExcludeBlank,
		ChequeBookID:        nullUUIDFromPtr(filter.ChequeBookID),
		MoneyAccountID:      nullUUIDFromPtr(filter.MoneyAccountID),
		SiteID:              nullUUIDFromPtr(filter.SiteID),
		DueFrom:             optionalDueDateArg(filter.DueFrom),
		DueTo:               optionalDueDateArg(filter.DueTo),
		Search:              optionalEscapedChequeSearch(filter.Search),
		MatchingPartyIdsCsv: uuidsCSV(partyIDs),
		RestrictSites:       filter.SiteScope.Restrict,
		SiteIdsCsv:          uuidsCSV(filter.SiteScope.SiteIDs),
	})
	if err != nil {
		return 0, err
	}
	return int(total), nil
}

func (s *PostgresStore) ListCheques(ctx context.Context, filter ChequeListFilter) ([]Cheque, error) {
	partyIDs, err := s.resolveChequeSearchPartyIDs(ctx, filter)
	if err != nil {
		return nil, err
	}
	sortKey := filter.Sort
	if sortKey == "" {
		sortKey = ChequeSortDueAsc
	}
	rows, err := sqlcgen.New(s.db).ListPaymentCheques(ctx, sqlcgen.ListPaymentChequesParams{
		OrgID:               tenancy.MustOrg(ctx),
		Direction:           optionalTextArg(filter.Direction),
		StatusesCsv:         chequeStatusesCSV(filter.Status, filter.Statuses),
		ExcludeBlank:        filter.ExcludeBlank,
		ChequeBookID:        nullUUIDFromPtr(filter.ChequeBookID),
		MoneyAccountID:      nullUUIDFromPtr(filter.MoneyAccountID),
		SiteID:              nullUUIDFromPtr(filter.SiteID),
		DueFrom:             optionalDueDateArg(filter.DueFrom),
		DueTo:               optionalDueDateArg(filter.DueTo),
		Search:              optionalEscapedChequeSearch(filter.Search),
		MatchingPartyIdsCsv: uuidsCSV(partyIDs),
		RestrictSites:       filter.SiteScope.Restrict,
		SiteIdsCsv:          uuidsCSV(filter.SiteScope.SiteIDs),
		Ranked:              filter.Ranked,
		SortKey:             sortKey,
		PageOffset:          int64(filter.Offset),
		PageSize:            int64(filter.PageSize),
	})
	if err != nil {
		return nil, err
	}

	items := make([]Cheque, 0, len(rows))
	for _, row := range rows {
		ch, err := chequeFromByIDRow(sqlcgen.GetChequeByIDRow(row))
		if err != nil {
			return nil, err
		}
		items = append(items, ch)
	}
	if err := s.enrichChequeParties(ctx, items); err != nil {
		return nil, err
	}
	if err := s.enrichChequeAttachments(ctx, items); err != nil {
		return nil, err
	}
	return items, nil
}

func prepareTransferSupplierPayment(input ChequeTransitionInput, chequeAmountMinor int64, occurredAt time.Time) (*ChequeTransferSupplierPaymentInput, *uuid.UUID, error) {
	if input.SupplierPayment == nil {
		return nil, input.PartyID, nil
	}
	if input.Kind != ChequeEventTransfer {
		return nil, nil, ErrChequeInvalidTransitionKind
	}
	sp := *input.SupplierPayment
	partyID := input.PartyID
	if partyID != nil && sp.CounterpartyPartyID != nil && *partyID != *sp.CounterpartyPartyID {
		return nil, nil, ErrChequeTransferPartyMismatch
	}
	if sp.CounterpartyPartyID == nil {
		sp.CounterpartyPartyID = partyID
	}
	if partyID == nil {
		partyID = sp.CounterpartyPartyID
	}

	chequeMinorStr := strconv.FormatInt(chequeAmountMinor, 10)
	if strings.TrimSpace(sp.AmountMinorUnits) == "" {
		sp.AmountMinorUnits = chequeMinorStr
	} else {
		parsedMinor, err := strconv.ParseInt(strings.TrimSpace(sp.AmountMinorUnits), 10, 64)
		if err != nil || parsedMinor <= 0 {
			return nil, nil, errPaymentAmount
		}
		if parsedMinor != chequeAmountMinor {
			return nil, nil, ErrChequePaymentAmountMismatch
		}
	}
	if strings.TrimSpace(sp.EnteredAmount) == "" {
		entered, err := fromMinorUnits(sp.AmountMinorUnits)
		if err != nil {
			return nil, nil, errPaymentAmount
		}
		sp.EnteredAmount = entered
	}
	if sp.PaidAt.IsZero() {
		sp.PaidAt = occurredAt
	} else {
		sp.PaidAt = sp.PaidAt.UTC()
	}
	sp.IdempotencyKey = strings.TrimSpace(sp.IdempotencyKey)
	if sp.RequestHash == "" {
		allocJSON, err := canonicalJSON(sp.Allocations)
		if err != nil {
			return nil, nil, err
		}
		sp.RequestHash = financePaymentRequestHashWithCheque(
			EntryTypeOut, "", sp.AmountMinorUnits, PaymentMethodCheque,
			derefUUIDString(sp.CounterpartyPartyID), derefUUIDString(sp.PaymentDetailID),
			allocJSON, input.ChequeID.String(),
		)
	}
	return &sp, partyID, nil
}

func (s *PostgresStore) findTransferReplayPaymentTx(
	ctx context.Context,
	tx *sql.Tx,
	orgID uuid.UUID,
	input ChequeTransitionInput,
	sp *ChequeTransferSupplierPaymentInput,
	currentStatus string,
	version int,
) (uuid.UUID, bool, error) {
	if currentStatus != string(ChequeStatusTransferred) || sp == nil || sp.IdempotencyKey == "" {
		return uuid.Nil, false, nil
	}
	if input.ExpectedVersion != nil && *input.ExpectedVersion != version && *input.ExpectedVersion != version-1 {
		return uuid.Nil, false, ErrChequeVersionConflict
	}
	q := sqlcgen.New(tx)
	winner, err := q.FindPaymentByIdempotencyKey(ctx, sqlcgen.FindPaymentByIdempotencyKeyParams{
		OrgID:          orgID,
		IdempotencyKey: sql.NullString{String: sp.IdempotencyKey, Valid: true},
	})
	if errors.Is(err, sql.ErrNoRows) {
		if input.ExpectedVersion != nil && *input.ExpectedVersion != version {
			return uuid.Nil, false, ErrChequeVersionConflict
		}
		return uuid.Nil, false, nil
	}
	if err != nil {
		return uuid.Nil, false, err
	}
	p, err := q.GetFinancePaymentByID(ctx, sqlcgen.GetFinancePaymentByIDParams{OrgID: orgID, ID: winner.ID})
	if err != nil {
		return uuid.Nil, false, err
	}
	if !p.ChequeID.Valid || p.ChequeID.UUID != input.ChequeID || p.Direction != EntryTypeOut {
		if input.ExpectedVersion != nil && *input.ExpectedVersion != version {
			return uuid.Nil, false, ErrChequeVersionConflict
		}
		return uuid.Nil, false, ErrIdempotencyKeyConflict
	}
	if winner.RequestHash.Valid && winner.RequestHash.String != "" && winner.RequestHash.String != sp.RequestHash {
		return uuid.Nil, false, ErrIdempotencyKeyConflict
	}
	return winner.ID, true, nil
}

func (s *PostgresStore) TransitionCheque(ctx context.Context, input ChequeTransitionInput) (Cheque, error) {
	if input.SupplierPayment != nil && input.Kind != ChequeEventTransfer {
		return Cheque{}, ErrChequeInvalidTransitionKind
	}
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Cheque{}, err
	}
	defer func() { _ = tx.Rollback() }()

	locked, err := sqlcgen.New(tx).LockChequeForTransition(ctx, sqlcgen.LockChequeForTransitionParams{OrgID: orgID, ID: input.ChequeID})
	if errors.Is(err, sql.ErrNoRows) || locked.Purpose != string(ChequePurposePayment) {
		return Cheque{}, ErrChequeNotFound
	}
	if err != nil {
		return Cheque{}, err
	}
	direction := locked.Direction
	serial := locked.Serial
	currency := locked.Currency
	currentSayad := locked.SayadID
	currentAccountID := locked.MoneyAccountID
	currentSiteID := locked.SiteID
	amountMinorUnits := locked.AmountMinorUnits
	currentStatus := locked.Status
	existingSayadReg := locked.SayadRegisteredAt
	existingSayadConf := locked.SayadConfirmedAt
	version := int(locked.Version)

	occurredAt := input.OccurredAt.UTC()
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}
	sp, effectivePartyID, err := prepareTransferSupplierPayment(input, amountMinorUnits, occurredAt)
	if err != nil {
		return Cheque{}, err
	}
	if replayPaymentID, isReplay, replayErr := s.findTransferReplayPaymentTx(ctx, tx, orgID, input, sp, currentStatus, version); replayErr != nil {
		return Cheque{}, replayErr
	} else if isReplay {
		_ = tx.Rollback()
		ch, getErr := s.GetCheque(ctx, input.ChequeID)
		if getErr != nil {
			return Cheque{}, getErr
		}
		fp, fpErr := s.GetFinancePayment(ctx, replayPaymentID)
		if fpErr != nil {
			return Cheque{}, fpErr
		}
		ch.SupplierPayment = &fp
		return ch, nil
	}
	if input.ExpectedVersion != nil && *input.ExpectedVersion != version {
		return Cheque{}, ErrChequeVersionConflict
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
		hasReplacement, err = sqlcgen.New(tx).ChequeHasActiveReplacement(ctx, sqlcgen.ChequeHasActiveReplacementParams{
			OrgID:            orgID,
			ReplacesChequeID: uuid.NullUUID{UUID: input.ChequeID, Valid: true},
		})
		if err != nil {
			return Cheque{}, err
		}
	}
	if sp != nil && sp.IdempotencyKey != "" {
		_, findErr := sqlcgen.New(tx).FindPaymentByIdempotencyKey(ctx, sqlcgen.FindPaymentByIdempotencyKeyParams{
			OrgID:          orgID,
			IdempotencyKey: sql.NullString{String: sp.IdempotencyKey, Valid: true},
		})
		if findErr == nil {
			return Cheque{}, ErrIdempotencyKeyConflict
		}
		if !errors.Is(findErr, sql.ErrNoRows) {
			return Cheque{}, findErr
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
	effectiveSiteID := currentSiteID
	if input.MoneyAccountID != nil {
		acc, err := sqlcgen.New(tx).MoneyAccountActiveSite(ctx, sqlcgen.MoneyAccountActiveSiteParams{OrgID: orgID, ID: *input.MoneyAccountID})
		if errors.Is(err, sql.ErrNoRows) {
			return Cheque{}, ErrMoneyAccountNotFound
		}
		if err != nil {
			return Cheque{}, err
		}
		if !acc.IsActive {
			return Cheque{}, ErrMoneyAccountInactive
		}
		effectiveAccountID = uuid.NullUUID{UUID: *input.MoneyAccountID, Valid: true}
		effectiveSiteID = acc.SiteID
	}

	q := sqlcgen.New(tx)
	if err := q.UpdateChequeTransitionFields(ctx, sqlcgen.UpdateChequeTransitionFieldsParams{
		Status:            string(res.ToStatus),
		StatusAt:          occurredAt,
		SayadID:           nullableText(res.SayadID),
		SayadRegisteredAt: nullTimeFromPtr(res.SayadRegisteredAt),
		SayadConfirmedAt:  nullTimeFromPtr(res.SayadConfirmedAt),
		MoneyAccountID:    effectiveAccountID,
		OrgID:             orgID,
		ID:                input.ChequeID,
	}); err != nil {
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
	if err := q.InsertChequeEvent(ctx, sqlcgen.InsertChequeEventParams{
		OrgID:            orgID,
		ChequeID:         input.ChequeID,
		Kind:             string(res.Kind),
		OccurredAt:       occurredAt,
		ActorSubject:     actor,
		FromStatus:       sql.NullString{String: fromStr, Valid: true},
		ToStatus:         string(res.ToStatus),
		PartyID:          chequeNullUUID(effectivePartyID),
		MoneyAccountID:   eventAccountArg,
		AmountMinorUnits: eventAmountArg,
		Note:             nullableText(res.Reason),
	}); err != nil {
		return Cheque{}, err
	}

	if err := s.applyChequeTransitionMoneyEffectTx(ctx, tx, orgID, input.ChequeID, effectiveAccountID, occurredAt, actor, res, effect, version+1); err != nil {
		return Cheque{}, err
	}
	var createdPaymentID uuid.UUID
	if sp != nil {
		createdPaymentID, err = s.createFinancePaymentTx(ctx, tx, orgID, FinancePaymentCreateInput{
			ID:                  uuid.New(),
			Direction:           EntryTypeOut,
			MoneyAccountID:      nil,
			ChequeID:            &input.ChequeID,
			SiteID:              nullUUIDPtr(effectiveSiteID),
			CounterpartyPartyID: sp.CounterpartyPartyID,
			PaymentDetailID:     sp.PaymentDetailID,
			EnteredAmount:       sp.EnteredAmount,
			AmountMinorUnits:    sp.AmountMinorUnits,
			PaidAt:              sp.PaidAt,
			Method:              PaymentMethodCheque,
			Reference:           sp.Reference,
			Note:                sp.Note,
			IdempotencyKey:      sp.IdempotencyKey,
			RequestHash:         sp.RequestHash,
			ActorSubject:        actor,
			Allocations:         sp.Allocations,
		}, false)
		if err != nil {
			return Cheque{}, err
		}
	}
	if res.ToStatus == ChequeStatusBounced {
		if err := s.applyChequeBounceSideEffectsTx(ctx, tx, chequeBounceSideEffectParams{
			orgID:                   orgID,
			chequeID:                input.ChequeID,
			serial:                  serial,
			currency:                currency,
			amountMinorUnits:        amountMinorUnits,
			newVersion:              version + 1,
			effectiveAccountID:      effectiveAccountID,
			effectiveSiteID:         effectiveSiteID,
			occurredAt:              occurredAt,
			bounceDate:              input.BounceDate,
			reason:                  res.Reason,
			certificateAttachmentID: input.NonPaymentCertificateAttachmentID,
			followUpNote:            input.FollowUpNote,
			followUpOn:              input.FollowUpOn,
			bankFeeMinorUnits:       input.BankFeeMinorUnits,
			bankFeeCategoryID:       input.BankFeeCategoryID,
			bankFeeMoneyAccountID:   input.BankFeeMoneyAccountID,
			actor:                   actor,
		}); err != nil {
			return Cheque{}, err
		}
	}
	if s.testBeforeChequeTransitionCommit != nil {
		if err := s.testBeforeChequeTransitionCommit(); err != nil {
			return Cheque{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return Cheque{}, err
	}
	ch, err := s.GetCheque(ctx, input.ChequeID)
	if err != nil {
		return Cheque{}, err
	}
	if createdPaymentID != uuid.Nil {
		fp, err := s.GetFinancePayment(ctx, createdPaymentID)
		if err != nil {
			return Cheque{}, err
		}
		ch.SupplierPayment = &fp
	}
	return ch, nil
}

// ReverseBounceCheque executes the Money §18.7 owner-only reverse event (issued cleared -> bounced).
func (s *PostgresStore) ReverseBounceCheque(ctx context.Context, input ChequeReverseBounceInput) (Cheque, error) {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Cheque{}, err
	}
	defer func() { _ = tx.Rollback() }()

	locked, err := sqlcgen.New(tx).LockChequeForReverseBounce(ctx, sqlcgen.LockChequeForReverseBounceParams{OrgID: orgID, ID: input.ChequeID})
	if errors.Is(err, sql.ErrNoRows) || locked.Purpose != string(ChequePurposePayment) {
		return Cheque{}, ErrChequeNotFound
	}
	if err != nil {
		return Cheque{}, err
	}
	direction := locked.Direction
	serial := locked.Serial
	currency := locked.Currency
	currentAccountID := locked.MoneyAccountID
	currentSiteID := locked.SiteID
	amountMinorUnits := locked.AmountMinorUnits
	currentStatus := locked.Status
	version := int(locked.Version)
	if input.ExpectedVersion != nil && *input.ExpectedVersion != version {
		return Cheque{}, ErrChequeVersionConflict
	}

	occurredAt := input.OccurredAt.UTC()
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}

	res, err := ReverseClearedCheque(ReverseChequeInput{
		Direction:  ChequeDirection(direction),
		FromStatus: ChequeStatus(currentStatus),
		Reason:     input.Reason,
		IsOwner:    input.IsOwner,
	})
	if err != nil {
		return Cheque{}, err
	}
	fromCopy := res.FromStatus
	effect, err := ChequeTransitionMoneyEffect(ChequeMoneyEffectInput{
		Direction:  ChequeDirection(direction),
		FromStatus: &fromCopy,
		ToStatus:   res.ToStatus,
	})
	if err != nil {
		return Cheque{}, err
	}

	q := sqlcgen.New(tx)
	if err := q.UpdateChequeStatus(ctx, sqlcgen.UpdateChequeStatusParams{
		Status:   string(res.ToStatus),
		StatusAt: occurredAt,
		OrgID:    orgID,
		ID:       input.ChequeID,
	}); err != nil {
		return Cheque{}, err
	}

	actor := normalizeAuditActor(input.ActorSubject)
	eventAmountArg := sql.NullInt64{Int64: amountMinorUnits, Valid: amountMinorUnits > 0}
	fromStr := string(res.FromStatus)
	if err := q.InsertChequeEvent(ctx, sqlcgen.InsertChequeEventParams{
		OrgID:            orgID,
		ChequeID:         input.ChequeID,
		Kind:             string(res.Kind),
		OccurredAt:       occurredAt,
		ActorSubject:     actor,
		FromStatus:       sql.NullString{String: fromStr, Valid: true},
		ToStatus:         string(res.ToStatus),
		MoneyAccountID:   currentAccountID,
		AmountMinorUnits: eventAmountArg,
		Note:             nullableText(res.Reason),
	}); err != nil {
		return Cheque{}, err
	}

	if err := s.applyChequeTransitionMoneyEffectTx(ctx, tx, orgID, input.ChequeID, currentAccountID, occurredAt, actor, res, effect, version+1); err != nil {
		return Cheque{}, err
	}
	if err := s.applyChequeBounceSideEffectsTx(ctx, tx, chequeBounceSideEffectParams{
		orgID:                   orgID,
		chequeID:                input.ChequeID,
		serial:                  serial,
		currency:                currency,
		amountMinorUnits:        amountMinorUnits,
		newVersion:              version + 1,
		effectiveAccountID:      currentAccountID,
		effectiveSiteID:         currentSiteID,
		occurredAt:              occurredAt,
		bounceDate:              input.BounceDate,
		reason:                  res.Reason,
		certificateAttachmentID: input.NonPaymentCertificateAttachmentID,
		followUpNote:            input.FollowUpNote,
		followUpOn:              input.FollowUpOn,
		bankFeeMinorUnits:       input.BankFeeMinorUnits,
		bankFeeCategoryID:       input.BankFeeCategoryID,
		bankFeeMoneyAccountID:   input.BankFeeMoneyAccountID,
		actor:                   actor,
	}); err != nil {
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

// UpdateChequeFollowUp updates bounce follow-up fields and/or the linked
// non-payment certificate attachment on a bounced cheque, appending a follow_up event.
func (s *PostgresStore) UpdateChequeFollowUp(ctx context.Context, input ChequeFollowUpInput) (Cheque, error) {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Cheque{}, err
	}
	defer func() { _ = tx.Rollback() }()

	locked, err := sqlcgen.New(tx).LockChequeForFollowUp(ctx, sqlcgen.LockChequeForFollowUpParams{OrgID: orgID, ID: input.ChequeID})
	if errors.Is(err, sql.ErrNoRows) || locked.Purpose != string(ChequePurposePayment) {
		return Cheque{}, ErrChequeNotFound
	}
	if err != nil {
		return Cheque{}, err
	}
	currentStatus := locked.Status
	bouncedOn := locked.BouncedOn
	currentAccountID := locked.MoneyAccountID
	amountMinor := locked.AmountMinorUnits
	followUpNote := locked.FollowUpNote
	followUpOn := locked.FollowUpOn
	certAttID := locked.NonPaymentCertificateAttachmentID
	version := int(locked.Version)
	if input.ExpectedVersion != nil && *input.ExpectedVersion != version {
		return Cheque{}, ErrChequeVersionConflict
	}
	if currentStatus != string(ChequeStatusBounced) && !bouncedOn.Valid {
		return Cheque{}, ErrChequeInvalidTransition
	}

	if input.SetFollowUpNote {
		followUpNote = nullString(input.FollowUpNote)
	}
	if input.SetFollowUpOn {
		followUpOn = nullTimeFromPtr(input.FollowUpOn)
	}
	if input.SetCertificateAttachmentID {
		if input.CertificateAttachmentID != nil {
			if err := ensureChequeAttachmentExistsTx(ctx, tx, orgID, input.ChequeID, *input.CertificateAttachmentID); err != nil {
				return Cheque{}, err
			}
			certAttID = uuid.NullUUID{UUID: *input.CertificateAttachmentID, Valid: true}
		} else {
			certAttID = uuid.NullUUID{}
		}
	}

	q := sqlcgen.New(tx)
	if err := q.SetChequeFollowUp(ctx, sqlcgen.SetChequeFollowUpParams{
		FollowUpNote:            followUpNote,
		FollowUpOn:              nullDateStringFromNullTime(followUpOn),
		CertificateAttachmentID: certAttID,
		OrgID:                   orgID,
		ID:                      input.ChequeID,
	}); err != nil {
		return Cheque{}, err
	}

	now := time.Now().UTC()
	actor := normalizeAuditActor(input.ActorSubject)
	eventAmountArg := sql.NullInt64{Int64: amountMinor, Valid: amountMinor > 0}
	if err := q.InsertChequeEvent(ctx, sqlcgen.InsertChequeEventParams{
		OrgID:            orgID,
		ChequeID:         input.ChequeID,
		Kind:             string(ChequeEventFollowUp),
		OccurredAt:       now,
		ActorSubject:     actor,
		FromStatus:       sql.NullString{String: currentStatus, Valid: true},
		ToStatus:         currentStatus,
		MoneyAccountID:   currentAccountID,
		AmountMinorUnits: eventAmountArg,
		Note:             followUpNote,
	}); err != nil {
		return Cheque{}, err
	}

	if err := tx.Commit(); err != nil {
		return Cheque{}, err
	}
	return s.GetCheque(ctx, input.ChequeID)
}

// UpdateChequeDraft edits mutable fields on a payment cheque while it is still
// in `drafted` (issued book leaf) or `received` status and not yet linked to a payment.
func (s *PostgresStore) UpdateChequeDraft(ctx context.Context, input ChequeDraftUpdateInput) (Cheque, error) {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Cheque{}, err
	}
	defer func() { _ = tx.Rollback() }()

	q := sqlcgen.New(tx)
	locked, err := q.LockChequeForDraftEdit(ctx, sqlcgen.LockChequeForDraftEditParams{
		OrgID: orgID,
		ID:    input.ChequeID,
	})
	if errors.Is(err, sql.ErrNoRows) || locked.Purpose != string(ChequePurposePayment) {
		return Cheque{}, ErrChequeNotFound
	}
	if err != nil {
		return Cheque{}, err
	}
	version := int(locked.Version)
	if input.ExpectedVersion != nil && *input.ExpectedVersion != version {
		return Cheque{}, ErrChequeVersionConflict
	}
	if locked.Status != string(ChequeStatusDrafted) && locked.Status != string(ChequeStatusReceived) {
		return Cheque{}, ErrChequeInvalidTransition
	}

	payDir := EntryTypeOut
	if locked.Direction == string(ChequeDirectionReceived) {
		payDir = EntryTypeIn
	}
	linked, err := q.ChequePaymentExistsForDirection(ctx, sqlcgen.ChequePaymentExistsForDirectionParams{
		OrgID:     orgID,
		ChequeID:  uuid.NullUUID{UUID: input.ChequeID, Valid: true},
		Direction: payDir,
	})
	if err != nil {
		return Cheque{}, err
	}
	if linked {
		return Cheque{}, ErrChequeAlreadyLinkedToPayment
	}

	amountMinor := locked.AmountMinorUnits
	if input.SetAmount {
		if input.AmountMinorUnits < 0 {
			return Cheque{}, errPaymentAmount
		}
		amountMinor = input.AmountMinorUnits
	}

	issueDate := locked.IssueDate.UTC()
	if input.SetIssueDate {
		issueDate = input.IssueDate.UTC()
	}
	dueDate := locked.DueDate.UTC()
	if input.SetDueDate {
		dueDate = input.DueDate.UTC()
	}
	if dueDate.Before(issueDate) {
		return Cheque{}, ErrChequeInvalidDates
	}

	payeePartyID := locked.PayeePartyID
	if input.SetPayeePartyID {
		payeePartyID = nullUUIDFromPtr(input.PayeePartyID)
	}
	sayadID := locked.SayadID
	if input.SetSayadID {
		sayadID = nullString(input.SayadID)
	}
	branch := locked.Branch
	if input.SetBranch {
		branch = nullString(input.Branch)
	}
	note := locked.Note
	if input.SetNote {
		note = nullString(input.Note)
	}

	if err := q.UpdateChequeDraft(ctx, sqlcgen.UpdateChequeDraftParams{
		AmountMinorUnits: amountMinor,
		IssueDate:        issueDate.Format("2006-01-02"),
		DueDate:          dueDate.Format("2006-01-02"),
		PayeePartyID:     payeePartyID,
		SayadID:          sayadID,
		Branch:           branch,
		Note:             note,
		OrgID:            orgID,
		ID:               input.ChequeID,
	}); err != nil {
		if isChequeSayadUniqueViolation(err) {
			return Cheque{}, ErrChequeDuplicateSayadID
		}
		return Cheque{}, err
	}

	if err := tx.Commit(); err != nil {
		return Cheque{}, err
	}
	return s.GetCheque(ctx, input.ChequeID)
}

type chequeBounceSideEffectParams struct {
	orgID                   uuid.UUID
	chequeID                uuid.UUID
	serial                  string
	currency                string
	amountMinorUnits        int64
	newVersion              int
	effectiveAccountID      uuid.NullUUID
	effectiveSiteID         uuid.NullUUID
	occurredAt              time.Time
	bounceDate              *time.Time
	reason                  *string
	certificateAttachmentID *uuid.UUID
	followUpNote            *string
	followUpOn              *time.Time
	bankFeeMinorUnits       *int64
	bankFeeCategoryID       *uuid.UUID
	bankFeeMoneyAccountID   *uuid.UUID
	actor                   string
}

func nullDateStringFromNullTime(t sql.NullTime) sql.NullString {
	if !t.Valid {
		return sql.NullString{}
	}
	return sql.NullString{String: t.Time.UTC().Format("2006-01-02"), Valid: true}
}

func nullDateStringFromPtr(t *time.Time) sql.NullString {
	if t == nil || t.IsZero() {
		return sql.NullString{}
	}
	return sql.NullString{String: t.UTC().Format("2006-01-02"), Valid: true}
}

func ensureChequeAttachmentExistsTx(ctx context.Context, tx *sql.Tx, orgID, chequeID, attID uuid.UUID) error {
	exists, err := sqlcgen.New(tx).ChequeAttachmentExists(ctx, sqlcgen.ChequeAttachmentExistsParams{
		OrgID:     orgID,
		OwnerType: AttachmentOwnerCheque,
		OwnerID:   chequeID,
		ID:        attID,
	})
	if err != nil {
		return err
	}
	if !exists {
		return ErrChequeCertificateAttachmentInvalid
	}
	return nil
}

func resolveBankFeeCategoryTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, explicitID *uuid.UUID) (uuid.UUID, error) {
	queries := sqlcgen.New(tx)
	if explicitID != nil {
		category, err := queries.ChequeFeeCategoryByID(ctx, sqlcgen.ChequeFeeCategoryByIDParams{OrgID: orgID, ID: *explicitID})
		if errors.Is(err, sql.ErrNoRows) {
			return uuid.Nil, ErrExpenseCategoryNotFound
		}
		if err != nil {
			return uuid.Nil, err
		}
		if !category.IsActive {
			return uuid.Nil, ErrExpenseCategoryUnavailable
		}
		if category.Nature != string(NatureOperating) {
			return uuid.Nil, ErrExpenseCategoryInvalidNature
		}
		return category.ID, nil
	}

	id, err := queries.DefaultChequeFeeCategoryID(ctx, orgID)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, ErrChequeBankFeeCategoryNotFound
	}
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func (s *PostgresStore) applyChequeBounceSideEffectsTx(ctx context.Context, tx *sql.Tx, p chequeBounceSideEffectParams) error {
	q := sqlcgen.New(tx)
	if p.certificateAttachmentID != nil {
		if err := ensureChequeAttachmentExistsTx(ctx, tx, p.orgID, p.chequeID, *p.certificateAttachmentID); err != nil {
			return err
		}
	}

	bouncedOnStr := todayTehran(p.occurredAt)
	if p.bounceDate != nil && !p.bounceDate.IsZero() {
		bouncedOnStr = p.bounceDate.UTC().Format("2006-01-02")
	}

	var bankFeeEntryID uuid.NullUUID
	if p.bankFeeMinorUnits != nil && *p.bankFeeMinorUnits > 0 {
		if err := s.isPeriodClosed(ctx, p.orgID, p.occurredAt); err != nil {
			return err
		}
		catID, err := resolveBankFeeCategoryTx(ctx, tx, p.orgID, p.bankFeeCategoryID)
		if err != nil {
			return err
		}
		var (
			feeAccountID uuid.NullUUID
			feeSiteID    uuid.NullUUID
		)
		if p.bankFeeMoneyAccountID != nil {
			feeAccount, err := sqlcgen.New(tx).MoneyAccountActiveSite(ctx, sqlcgen.MoneyAccountActiveSiteParams{OrgID: p.orgID, ID: *p.bankFeeMoneyAccountID})
			if errors.Is(err, sql.ErrNoRows) {
				return ErrMoneyAccountNotFound
			}
			if err != nil {
				return err
			}
			if !feeAccount.IsActive {
				return ErrMoneyAccountInactive
			}
			feeSiteID = feeAccount.SiteID
			feeAccountID = uuid.NullUUID{UUID: *p.bankFeeMoneyAccountID, Valid: true}
		} else {
			feeAccountID = p.effectiveAccountID
			feeSiteID = p.effectiveSiteID
		}

		minorStr := strconv.FormatInt(*p.bankFeeMinorUnits, 10)
		enteredAmount, err := fromMinorUnits(minorStr)
		if err != nil {
			return err
		}
		feeEntryID := uuid.New()
		title := "کارمزد برگشت چک"
		if trimmedSerial := strings.TrimSpace(p.serial); trimmedSerial != "" {
			title = "کارمزد برگشت چک " + trimmedSerial
		}
		if err := q.InsertChequeBankFeeEntry(ctx, sqlcgen.InsertChequeBankFeeEntryParams{
			ID:               feeEntryID,
			OrgID:            p.orgID,
			Title:            sql.NullString{String: title, Valid: true},
			Notes:            nullableText(p.reason),
			CategoryID:       uuid.NullUUID{UUID: catID, Valid: true},
			EnteredAmount:    sql.NullString{String: enteredAmount, Valid: true},
			AmountMinorUnits: sql.NullString{String: minorStr, Valid: true},
			PurchaseAt:       sql.NullTime{Time: p.occurredAt, Valid: true},
			AccountID:        feeAccountID,
			SiteID:           feeSiteID,
			SourceID:         uuid.NullUUID{UUID: p.chequeID, Valid: true},
			SourceVersion:    sql.NullInt32{Int32: int32(p.newVersion), Valid: true},
			UploaderSubject:  p.actor,
		}); err != nil {
			return err
		}
		if _, err := s.snapshotRecordValuationsTx(ctx, tx, p.orgID, "entry", feeEntryID, minorStr, p.occurredAt, 1); err != nil {
			return err
		}
		createdSnap, err := expenseSnapshotTx(ctx, tx, p.orgID, feeEntryID)
		if err != nil {
			return err
		}
		if _, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
			OrgID:           p.orgID,
			EntityID:        feeEntryID,
			Action:          revisions.ActionCreated,
			Actor:           p.actor,
			After:           createdSnap,
			RecordUnchanged: true,
		}); err != nil {
			return err
		}
		if err := s.repostTx(ctx, tx, LedgerRepostEvent{
			OrgID:     p.orgID,
			ExpenseID: feeEntryID,
			Action:    revisions.ActionCreated,
			Revision:  1,
			Actor:     p.actor,
			After:     createdSnap,
		}); err != nil {
			return err
		}
		// The bank fee is paid from its account on the entry (no payment row): E2 with
		// its money account. The loader reads that account for a cheque-sourced entry.
		if err := postLedgerEntryTx(ctx, tx, p.orgID, feeEntryID); err != nil {
			return err
		}
		if feeAccountID.Valid {
			var feeSitePtr *uuid.UUID
			if feeSiteID.Valid {
				id := feeSiteID.UUID
				feeSitePtr = &id
			}
			if err := s.insertImmediateEntryPaymentTx(ctx, tx, p.orgID, feeEntryID, EntryTypeOut, nil, ImmediateEntryPaymentInput{
				MoneyAccountID:   feeAccountID.UUID,
				SiteID:           feeSitePtr,
				EnteredAmount:    enteredAmount,
				AmountMinorUnits: minorStr,
				PaidAt:           p.occurredAt,
				Method:           PaymentMethodBankTransfer,
				Note:             &title,
				ActorSubject:     p.actor,
			}); err != nil {
				return err
			}
			if err := s.trySelfCloseReconciliationsTx(ctx, tx, p.orgID, feeAccountID.UUID, p.occurredAt, refs.Ref{
				Module: "finance", Type: "entry", ID: feeEntryID, Version: 1,
			}, p.actor); err != nil {
				return err
			}
		}
		bankFeeEntryID = uuid.NullUUID{UUID: feeEntryID, Valid: true}
	}

	var discrepancyID uuid.NullUUID
	if s.discrepancies != nil {
		discID, err := s.discrepancies.OpenChequeBouncedDiscrepancyTx(ctx, tx, ChequeBouncedDiscrepancyInput{
			ChequeID:      p.chequeID,
			ChequeVersion: int64(p.newVersion),
			SiteID:        nullUUIDPtr(p.effectiveSiteID),
			AmountMinor:   p.amountMinorUnits,
			Currency:      p.currency,
			DetectedAt:    p.occurredAt,
			DueOn:         p.followUpOn,
		})
		if err != nil {
			return err
		}
		if discID != uuid.Nil {
			discrepancyID = uuid.NullUUID{UUID: discID, Valid: true}
		}
	}

	return q.SetChequeBounceFields(ctx, sqlcgen.SetChequeBounceFieldsParams{
		BounceReason:            nullableText(p.reason),
		BouncedOn:               bouncedOnStr,
		CertificateAttachmentID: chequeNullUUID(p.certificateAttachmentID),
		FollowUpNote:            nullableText(p.followUpNote),
		FollowUpOn:              nullDateStringFromPtr(p.followUpOn),
		BankFeeEntryID:          bankFeeEntryID,
		DiscrepancyID:           discrepancyID,
		OrgID:                   p.orgID,
		ID:                      p.chequeID,
	})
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
		linked, err := sqlcgen.New(tx).LockActivePaymentsForCheque(ctx, sqlcgen.LockActivePaymentsForChequeParams{
			OrgID:    orgID,
			ChequeID: uuid.NullUUID{UUID: chequeID, Valid: true},
		})
		if err != nil {
			return err
		}

		q := sqlcgen.New(tx)
		// The non-bill entries of the linked payments are read before the voids, so their
		// money is reversed in the journal after them (ledger payment void rule).
		var paymentEntries []ledgerPaymentEntry
		for _, lp := range linked {
			entries, err := loadLedgerPaymentEntriesBeforeTx(ctx, tx, orgID, lp.ID)
			if err != nil {
				return err
			}
			paymentEntries = append(paymentEntries, entries...)
		}
		for _, lp := range linked {
			if err := q.VoidChequeLinkedPayment(ctx, sqlcgen.VoidChequeLinkedPaymentParams{
				VoidedBySubject: sql.NullString{String: actor, Valid: true},
				VoidReason:      sql.NullString{String: voidReason, Valid: true},
				OrgID:           orgID,
				ID:              lp.ID,
			}); err != nil {
				return err
			}
			refunded, err := paymentRefundedEvent(orgID, lp.ID.String(), lp.ID.String(), lp.AmountMinorUnits)
			if err != nil {
				return err
			}
			if err := outbox.Insert(ctx, tx, PaymentRefundedSubject, refunded); err != nil {
				return err
			}
			if lp.MoneyAccountID.Valid {
				if err := s.trySelfCloseReconciliationsTx(ctx, tx, orgID, lp.MoneyAccountID.UUID, lp.PaidAt.UTC(), refs.Ref{
					Module: "finance", Type: "payment", ID: lp.ID, Version: 1,
				}, actor); err != nil {
					return err
				}
			}
		}
		if err := resyncLedgerPaymentEntriesTx(ctx, tx, orgID, paymentEntries); err != nil {
			return err
		}
	}

	if res.ToStatus == ChequeStatusCleared {
		linked, err := sqlcgen.New(tx).LockActivePaymentsForCheque(ctx, sqlcgen.LockActivePaymentsForChequeParams{
			OrgID:    orgID,
			ChequeID: uuid.NullUUID{UUID: chequeID, Valid: true},
		})
		if err != nil {
			return err
		}
		for _, lp := range linked {
			if err := postLedgerPaymentTx(ctx, tx, orgID, lp.ID); err != nil {
				return err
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
	exists, err := s.queries.ChequeExists(ctx, sqlcgen.ChequeExistsParams{OrgID: orgID, ID: chequeID})
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrChequeNotFound
	}

	rows, err := s.queries.ListChequeEventRows(ctx, sqlcgen.ListChequeEventRowsParams{OrgID: orgID, ChequeID: chequeID})
	if err != nil {
		return nil, err
	}

	items := make([]ChequeEvent, 0, len(rows))
	subjects := make([]string, 0, len(rows))
	partyIDs := make([]uuid.UUID, 0)
	partySeen := make(map[uuid.UUID]struct{})

	for _, r := range rows {
		ev := ChequeEvent{
			ID:           r.ID.String(),
			ChequeID:     r.ChequeID.String(),
			Kind:         ChequeEventKind(r.Kind),
			OccurredAt:   r.OccurredAt.UTC(),
			ActorSubject: r.ActorSubject,
			ToStatus:     ChequeStatus(r.ToStatus),
			CreatedAt:    r.CreatedAt.UTC(),
		}
		if r.FromStatus.Valid {
			fs := ChequeStatus(r.FromStatus.String)
			ev.FromStatus = &fs
		}
		if r.PartyID.Valid {
			pid := r.PartyID.UUID.String()
			ev.PartyID = &pid
			if _, ok := partySeen[r.PartyID.UUID]; !ok {
				partySeen[r.PartyID.UUID] = struct{}{}
				partyIDs = append(partyIDs, r.PartyID.UUID)
			}
		}
		if r.MoneyAccountID.Valid {
			aid := r.MoneyAccountID.UUID.String()
			ev.MoneyAccountID = &aid
		}
		if r.AmountMinorUnits.Valid {
			v := r.AmountMinorUnits.Int64
			ev.AmountMinorUnits = &v
		}
		ev.Note = nullStrPtr(r.Note)
		subjects = append(subjects, ev.ActorSubject)
		items = append(items, ev)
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

// ListChequesForCalendar loads the starting account balance, prior delivered
// issued cheques, and payment cheques within [From, To] for GET /cheques/calendar.
func (s *PostgresStore) ListChequesForCalendar(ctx context.Context, filter ChequeCalendarFilter) (ChequeCalendarData, error) {
	orgID := tenancy.MustOrg(ctx)
	currency := "IRR"
	var currentBalance int64

	if filter.MoneyAccountID != nil {
		acc, err := s.MoneyAccount(ctx, *filter.MoneyAccountID)
		if err != nil {
			return ChequeCalendarData{}, err
		}
		bal, err := DeriveAccountBalance(ctx, s, *filter.MoneyAccountID)
		if err != nil {
			return ChequeCalendarData{}, err
		}
		currency = strings.ToUpper(strings.TrimSpace(acc.Currency))
		if currency == "" {
			currency = "IRR"
		}
		currentBalance = bal
	} else {
		accounts, err := s.MoneyAccounts(ctx, MoneyAccountListFilter{
			IncludeInactive: true,
			SiteID:          filter.SiteID,
			SiteScope:       filter.SiteScope,
		})
		if err != nil {
			return ChequeCalendarData{}, err
		}
		for _, acc := range accounts {
			if strings.EqualFold(acc.Currency, currency) {
				currentBalance += acc.BalanceMinorUnits
			}
		}
	}

	fromStr := calendarDayUTC(filter.From).Format("2006-01-02")
	toStr := calendarDayUTC(filter.To).Format("2006-01-02")

	rangeParams := sqlcgen.ListChequesForCalendarRangeParams{
		OrgID:         orgID,
		DueFrom:       fromStr,
		DueTo:         toStr,
		RestrictSites: filter.SiteScope.Restrict,
		SiteIdsCsv:    uuidsCSV(filter.SiteScope.SiteIDs),
	}
	if filter.MoneyAccountID != nil {
		rangeParams.FilterMoneyAccount = true
		rangeParams.MoneyAccountID = *filter.MoneyAccountID
	}
	if filter.SiteID != nil {
		rangeParams.FilterSite = true
		rangeParams.SiteID = *filter.SiteID
	}
	rangeRows, err := s.queries.ListChequesForCalendarRange(ctx, rangeParams)
	if err != nil {
		return ChequeCalendarData{}, err
	}
	cheques := make([]Cheque, 0, len(rangeRows))
	for _, row := range rangeRows {
		ch, err := chequeFromByIDRow(sqlcgen.GetChequeByIDRow(row))
		if err != nil {
			return ChequeCalendarData{}, err
		}
		cheques = append(cheques, ch)
	}
	if err := s.enrichChequeParties(ctx, cheques); err != nil {
		return ChequeCalendarData{}, err
	}

	priorParams := sqlcgen.ListPriorDeliveredIssuedChequesForCalendarParams{
		OrgID:         orgID,
		DueBefore:     fromStr,
		Currency:      currency,
		RestrictSites: filter.SiteScope.Restrict,
	}
	if filter.MoneyAccountID != nil {
		priorParams.FilterMoneyAccount = true
		priorParams.MoneyAccountID = *filter.MoneyAccountID
	}
	if filter.SiteID != nil {
		priorParams.FilterSite = true
		priorParams.SiteID = *filter.SiteID
	}
	if filter.SiteScope.Restrict {
		siteIDs := make([]string, 0, len(filter.SiteScope.SiteIDs))
		for _, id := range filter.SiteScope.SiteIDs {
			siteIDs = append(siteIDs, id.String())
		}
		priorParams.AllowedSitesCsv = strings.Join(siteIDs, ",")
	}
	priorRows, err := s.queries.ListPriorDeliveredIssuedChequesForCalendar(ctx, priorParams)
	if err != nil {
		return ChequeCalendarData{}, err
	}

	prior := make([]DueChequeExposure, 0, len(priorRows))
	for _, r := range priorRows {
		prior = append(prior, DueChequeExposure{
			Direction:        ChequeDirection(r.Direction),
			Purpose:          ChequePurpose(r.Purpose),
			Status:           ChequeStatus(r.Status),
			DueDate:          normalizePostgresDate(r.DueDate),
			AmountMinorUnits: r.AmountMinorUnits,
		})
	}

	return ChequeCalendarData{
		Currency:                 currency,
		CurrentBalanceMinorUnits: currentBalance,
		PriorDeliveredIssued:     prior,
		Cheques:                  cheques,
	}, nil
}

// reminderSiteArgs maps the optional site filter onto the arguments the reminder
// queries read: a flag and id for the single-site filter, and a flag and CSV for
// the site restriction.
type reminderSiteArgs struct {
	filterSite bool
	siteID     uuid.UUID
	restrict   bool
	siteIDsCSV string
}

func reminderSiteArgsFrom(siteID *uuid.UUID, scope SiteScopeFilter) reminderSiteArgs {
	args := reminderSiteArgs{restrict: scope.Restrict, siteIDsCSV: uuidsCSV(scope.SiteIDs)}
	if siteID != nil {
		args.filterSite = true
		args.siteID = *siteID
	}
	return args
}

// ListChequeReminderCandidates loads payment-cheque reminder inputs within site scope.
func (s *PostgresStore) ListChequeReminderCandidates(ctx context.Context, filter ChequeRemindersFilter) (ChequeRemindersData, error) {
	orgID := tenancy.MustOrg(ctx)
	sites := reminderSiteArgsFrom(filter.SiteID, filter.SiteScope)

	shortRows, err := s.queries.ListShortBalanceChequeCandidates(ctx, sqlcgen.ListShortBalanceChequeCandidatesParams{
		OrgID:         orgID,
		DueTo:         filter.DueWindowEndTehran,
		FilterSite:    sites.filterSite,
		SiteID:        sites.siteID,
		RestrictSites: sites.restrict,
		SiteIdsCsv:    sites.siteIDsCSV,
	})
	if err != nil {
		return ChequeRemindersData{}, err
	}
	shortCandidates := make([]Cheque, 0, len(shortRows))
	for _, row := range shortRows {
		ch, err := chequeFromByIDRow(sqlcgen.GetChequeByIDRow(row))
		if err != nil {
			return ChequeRemindersData{}, err
		}
		shortCandidates = append(shortCandidates, ch)
	}
	if err := s.enrichChequeParties(ctx, shortCandidates); err != nil {
		return ChequeRemindersData{}, err
	}

	accountIDs := make([]uuid.UUID, 0)
	seenAcc := make(map[uuid.UUID]struct{})
	for _, ch := range shortCandidates {
		if ch.MoneyAccountID == nil {
			continue
		}
		accID, parseErr := uuid.Parse(*ch.MoneyAccountID)
		if parseErr != nil {
			continue
		}
		if _, ok := seenAcc[accID]; ok {
			continue
		}
		seenAcc[accID] = struct{}{}
		accountIDs = append(accountIDs, accID)
	}

	balances := make(map[uuid.UUID]int64, len(accountIDs))
	currencies := make(map[uuid.UUID]string, len(accountIDs))
	if len(accountIDs) > 0 {
		movementsByAcc, err := s.ListAccountsMovements(ctx, accountIDs)
		if err != nil {
			return ChequeRemindersData{}, err
		}
		for _, id := range accountIDs {
			balances[id] = DeriveBalance(0, movementsByAcc[id])
		}
		csvIDs := make([]string, 0, len(accountIDs))
		for _, id := range accountIDs {
			csvIDs = append(csvIDs, id.String())
		}
		accRows, err := s.queries.MoneyAccountCurrencies(ctx, sqlcgen.MoneyAccountCurrenciesParams{
			OrgID:         orgID,
			AccountIdsCsv: strings.Join(csvIDs, ","),
		})
		if err != nil {
			return ChequeRemindersData{}, err
		}
		for _, acc := range accRows {
			currencies[acc.ID] = strings.ToUpper(strings.TrimSpace(acc.Currency))
		}
	}

	dueTodayRows, err := s.queries.ListReceivedDueTodayCheques(ctx, sqlcgen.ListReceivedDueTodayChequesParams{
		OrgID:         orgID,
		DueOn:         filter.TodayTehran,
		FilterSite:    sites.filterSite,
		SiteID:        sites.siteID,
		RestrictSites: sites.restrict,
		SiteIdsCsv:    sites.siteIDsCSV,
	})
	if err != nil {
		return ChequeRemindersData{}, err
	}
	receivedDueToday := make([]Cheque, 0, len(dueTodayRows))
	for _, row := range dueTodayRows {
		ch, err := chequeFromByIDRow(sqlcgen.GetChequeByIDRow(row))
		if err != nil {
			return ChequeRemindersData{}, err
		}
		receivedDueToday = append(receivedDueToday, ch)
	}
	if err := s.enrichChequeParties(ctx, receivedDueToday); err != nil {
		return ChequeRemindersData{}, err
	}

	sayadRows, err := s.queries.ListUnregisteredSayadCheques(ctx, sqlcgen.ListUnregisteredSayadChequesParams{
		OrgID:         orgID,
		FilterSite:    sites.filterSite,
		SiteID:        sites.siteID,
		RestrictSites: sites.restrict,
		SiteIdsCsv:    sites.siteIDsCSV,
	})
	if err != nil {
		return ChequeRemindersData{}, err
	}
	unregisteredSayad := make([]Cheque, 0, len(sayadRows))
	for _, row := range sayadRows {
		ch, err := chequeFromByIDRow(sqlcgen.GetChequeByIDRow(row))
		if err != nil {
			return ChequeRemindersData{}, err
		}
		unregisteredSayad = append(unregisteredSayad, ch)
	}
	if err := s.enrichChequeParties(ctx, unregisteredSayad); err != nil {
		return ChequeRemindersData{}, err
	}

	return ChequeRemindersData{
		ShortBalanceCandidates:      shortCandidates,
		AccountBalances:             balances,
		AccountCurrencies:           currencies,
		ReceivedDueTodayUndeposited: receivedDueToday,
		DeliveredUnregisteredSayad:  unregisteredSayad,
	}, nil
}
