package expenses

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

var (
	ErrDuplicateReferenceNo           = errors.New("an entry with this reference_no already exists for this counterparty")
	ErrCreditAllocationExists         = errors.New("credit allocation already exists between these entries")
	ErrCreditAllocationExceedsBalance = errors.New("credit allocation exceeds remaining balance")
	ErrCreditAllocationInvalid        = errors.New("invalid credit allocation")
)

const maxReferenceNoLen = 120

// CreditAllocation links an `in` credit/refund entry to an `out` target bill.
type CreditAllocation struct {
	ID               string    `json:"id"`
	CreditEntryID    string    `json:"credit_entry_id"`
	TargetEntryID    string    `json:"target_entry_id"`
	AmountMinorUnits string    `json:"amount_minor_units"`
	CreatedAt        time.Time `json:"created_at"`
	CreatedBy        *string   `json:"created_by,omitempty"`
}

// EntryInstallmentInput is one installment row provided on entry create/update/PUT.
type EntryInstallmentInput struct {
	InstallmentNo    int     `json:"installment_no"`
	DueOn            string  `json:"due_on"`
	AmountMinorUnits string  `json:"amount_minor_units"`
	Note             *string `json:"note,omitempty"`
}

// EntryInstallmentRowInput is a validated installment ready for persistence.
type EntryInstallmentRowInput struct {
	InstallmentNo    int32
	DueOn            time.Time
	AmountMinorUnits int64
	Note             *string
}

// EntryInstallment is an entry's installment row with FIFO-derived payment status.
type EntryInstallment struct {
	ID                  string    `json:"id"`
	InstallmentNo       int       `json:"installment_no"`
	DueOn               string    `json:"due_on"`
	AmountMinorUnits    string    `json:"amount_minor_units"`
	PaidMinorUnits      string    `json:"paid_minor_units"`
	RemainingMinorUnits string    `json:"remaining_minor_units"`
	Status              string    `json:"status"`
	Note                *string   `json:"note,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
}

// PartyBalanceFilter scopes GET /expenses/party-balances.
type PartyBalanceFilter struct {
	SiteScope      SiteScopeFilter
	ExcludePayroll bool
}

// PartyBalance reports per-party open payables, receivables (not netted),
// unapplied credits, and AP aging buckets in Asia/Tehran.
type PartyBalance struct {
	CounterpartyPartyID  string  `json:"counterparty_party_id"`
	CounterpartyName     *string `json:"counterparty_name"`
	PayableMinorUnits    string  `json:"payable_minor_units"`
	ReceivableMinorUnits string  `json:"receivable_minor_units"`
	UnappliedCreditUnits string  `json:"unapplied_credit_minor_units"`
	CurrentMinorUnits    string  `json:"current_minor_units"`
	Days1To30MinorUnits  string  `json:"days_1_30_minor_units"`
	Days31To60MinorUnits string  `json:"days_31_60_minor_units"`
	Days61To90MinorUnits string  `json:"days_61_90_minor_units"`
	Days90PlusMinorUnits string  `json:"days_90_plus_minor_units"`
}

func normalizeReferenceNo(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(trimmed) > maxReferenceNoLen {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidReferenceNo, "reference_no must be at most 120 characters")
	}
	return &trimmed, nil
}

func isDuplicateReferenceNoError(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "expenses_org_counterparty_reference_no_uq"
}

func isDuplicateCreditAllocationError(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "credit_allocations_credit_target_uq"
}

func validateInstallments(inputs []EntryInstallmentInput, entryAmountMinorUnits string) ([]EntryInstallmentRowInput, error) {
	if len(inputs) == 0 {
		return nil, nil
	}
	entryTotal, ok := new(big.Int).SetString(strings.TrimSpace(entryAmountMinorUnits), 10)
	if !ok || entryTotal.Sign() <= 0 {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInstallmentsInvalid, "entry amount must be positive when setting installments")
	}
	seenNos := make(map[int]bool, len(inputs))
	sum := new(big.Int)
	out := make([]EntryInstallmentRowInput, 0, len(inputs))
	for _, in := range inputs {
		if in.InstallmentNo <= 0 {
			return nil, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInstallmentsInvalid, "installment_no must be positive")
		}
		if seenNos[in.InstallmentNo] {
			return nil, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInstallmentsInvalid, fmt.Sprintf("duplicate installment_no %d", in.InstallmentNo))
		}
		seenNos[in.InstallmentNo] = true

		dueOn, err := time.Parse(time.DateOnly, strings.TrimSpace(in.DueOn))
		if err != nil {
			return nil, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInstallmentsInvalid, "installment due_on must be YYYY-MM-DD")
		}
		amt, err := strconv.ParseInt(strings.TrimSpace(in.AmountMinorUnits), 10, 64)
		if err != nil || amt <= 0 {
			return nil, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInstallmentsInvalid, "installment amount_minor_units must be a positive integer")
		}
		sum.Add(sum, big.NewInt(amt))

		var note *string
		if in.Note != nil {
			if trimmed := strings.TrimSpace(*in.Note); trimmed != "" {
				note = &trimmed
			}
		}
		out = append(out, EntryInstallmentRowInput{
			InstallmentNo:    int32(in.InstallmentNo),
			DueOn:            dueOn,
			AmountMinorUnits: amt,
			Note:             note,
		})
	}
	if sum.Cmp(entryTotal) != 0 {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInstallmentsInvalid, "sum of installment amounts must equal entry amount_minor_units")
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].InstallmentNo < out[j].InstallmentNo
	})
	return out, nil
}

// deriveInstallments applies entryPaidMinorUnits across installments in ascending
// installment_no order (FIFO) and computes paid/remaining/status against todayTehran.
func deriveInstallments(rows []EntryInstallment, entryPaidMinorUnits string, todayTehran string) []EntryInstallment {
	if len(rows) == 0 {
		return nil
	}
	out := make([]EntryInstallment, len(rows))
	copy(out, rows)
	sort.Slice(out, func(i, j int) bool {
		return out[i].InstallmentNo < out[j].InstallmentNo
	})

	pool, ok := new(big.Int).SetString(strings.TrimSpace(entryPaidMinorUnits), 10)
	if !ok || pool.Sign() < 0 {
		pool = new(big.Int)
	}

	for i := range out {
		amt, amtOK := new(big.Int).SetString(strings.TrimSpace(out[i].AmountMinorUnits), 10)
		if !amtOK || amt.Sign() < 0 {
			amt = new(big.Int)
		}
		paid := new(big.Int)
		if pool.Sign() > 0 {
			if pool.Cmp(amt) >= 0 {
				paid.Set(amt)
			} else {
				paid.Set(pool)
			}
			pool.Sub(pool, paid)
		}
		rem := new(big.Int).Sub(amt, paid)
		if rem.Sign() < 0 {
			rem.SetInt64(0)
		}
		out[i].PaidMinorUnits = paid.String()
		out[i].RemainingMinorUnits = rem.String()
		switch {
		case rem.Sign() == 0:
			out[i].Status = statusPaid
		case todayTehran != "" && out[i].DueOn < todayTehran:
			out[i].Status = "overdue"
		case paid.Sign() > 0:
			out[i].Status = statusPartial
		default:
			out[i].Status = statusUnpaid
		}
	}
	return out
}

func replaceEntryInstallmentsTx(ctx context.Context, queries *sqlcgen.Queries, orgID, entryID uuid.UUID, inputs []EntryInstallmentRowInput) ([]EntryInstallment, error) {
	if err := queries.DeleteEntryInstallments(ctx, sqlcgen.DeleteEntryInstallmentsParams{
		OrgID:   orgID,
		EntryID: entryID,
	}); err != nil {
		return nil, err
	}
	if len(inputs) == 0 {
		return []EntryInstallment{}, nil
	}
	out := make([]EntryInstallment, 0, len(inputs))
	for _, in := range inputs {
		row, err := queries.InsertEntryInstallment(ctx, sqlcgen.InsertEntryInstallmentParams{
			ID:               uuid.New(),
			OrgID:            orgID,
			EntryID:          entryID,
			InstallmentNo:    in.InstallmentNo,
			DueOn:            in.DueOn,
			AmountMinorUnits: in.AmountMinorUnits,
			Note:             nullString(in.Note),
		})
		if err != nil {
			return nil, err
		}
		out = append(out, EntryInstallment{
			ID:               row.ID.String(),
			InstallmentNo:    int(row.InstallmentNo),
			DueOn:            row.DueOn.Format(time.DateOnly),
			AmountMinorUnits: strconv.FormatInt(row.AmountMinorUnits, 10),
			Note:             nullStrPtr(row.Note),
			CreatedAt:        row.CreatedAt.UTC(),
		})
	}
	return out, nil
}

func loadEntryInstallmentsTx(ctx context.Context, db sqlcgen.DBTX, orgID, entryID uuid.UUID, entryPaidMinorUnits, today string) ([]EntryInstallment, error) {
	rows, err := sqlcgen.New(db).ListEntryInstallments(ctx, sqlcgen.ListEntryInstallmentsParams{
		OrgID:   orgID,
		EntryID: entryID,
	})
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	raw := make([]EntryInstallment, 0, len(rows))
	for _, r := range rows {
		raw = append(raw, EntryInstallment{
			ID:               r.ID.String(),
			InstallmentNo:    int(r.InstallmentNo),
			DueOn:            r.DueOn.Format(time.DateOnly),
			AmountMinorUnits: strconv.FormatInt(r.AmountMinorUnits, 10),
			Note:             nullStrPtr(r.Note),
			CreatedAt:        r.CreatedAt.UTC(),
		})
	}
	return deriveInstallments(raw, entryPaidMinorUnits, today), nil
}

func (s *PostgresStore) ListEntryCreditAllocations(ctx context.Context, entryID uuid.UUID) ([]CreditAllocation, error) {
	orgID := tenancy.MustOrg(ctx)
	rows, err := s.queries.ListEntryCreditAllocations(ctx, sqlcgen.ListEntryCreditAllocationsParams{
		OrgID:   orgID,
		EntryID: entryID,
	})
	if err != nil {
		return nil, err
	}
	items := make([]CreditAllocation, 0, len(rows))
	for _, r := range rows {
		items = append(items, CreditAllocation{
			ID:               r.ID.String(),
			CreditEntryID:    r.CreditEntryID.String(),
			TargetEntryID:    r.TargetEntryID.String(),
			AmountMinorUnits: strconv.FormatInt(r.AmountMinorUnits, 10),
			CreatedAt:        r.CreatedAt.UTC(),
			CreatedBy:        nullStrPtr(r.CreatedBy),
		})
	}
	return items, nil
}

func (s *PostgresStore) CreateCreditAllocation(ctx context.Context, creditEntryID, targetEntryID uuid.UUID, amountMinorUnits int64, actor string) (CreditAllocation, error) {
	if creditEntryID == targetEntryID || amountMinorUnits <= 0 {
		return CreditAllocation{}, ErrCreditAllocationInvalid
	}
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return CreditAllocation{}, err
	}
	defer func() { _ = tx.Rollback() }()
	queries := sqlcgen.New(tx)

	// Lock both entries in deterministic UUID order to prevent deadlocks.
	firstID, secondID := creditEntryID, targetEntryID
	if firstID.String() > secondID.String() {
		firstID, secondID = secondID, firstID
	}
	firstRow, err := queries.LockEntryForCreditAllocation(ctx, sqlcgen.LockEntryForCreditAllocationParams{OrgID: orgID, EntryID: firstID})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return CreditAllocation{}, ErrExpenseNotFound
		}
		return CreditAllocation{}, err
	}
	secondRow, err := queries.LockEntryForCreditAllocation(ctx, sqlcgen.LockEntryForCreditAllocationParams{OrgID: orgID, EntryID: secondID})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return CreditAllocation{}, ErrExpenseNotFound
		}
		return CreditAllocation{}, err
	}

	creditRow, targetRow := firstRow, secondRow
	if firstID != creditEntryID {
		creditRow, targetRow = secondRow, firstRow
	}

	if creditRow.RecordStatus == "void" || targetRow.RecordStatus == "void" {
		return CreditAllocation{}, ErrExpenseVoided
	}
	if creditRow.RecordStatus != "posted" || targetRow.RecordStatus != "posted" {
		return CreditAllocation{}, ErrCreditAllocationInvalid
	}
	if creditRow.Type != EntryTypeIn || targetRow.Type != EntryTypeOut {
		return CreditAllocation{}, ErrCreditAllocationInvalid
	}
	if !creditRow.CounterpartyPartyID.Valid || !targetRow.CounterpartyPartyID.Valid || creditRow.CounterpartyPartyID.UUID != targetRow.CounterpartyPartyID.UUID {
		return CreditAllocation{}, ErrCreditAllocationInvalid
	}

	creditSettled, err := queries.SumEntrySettledForCreditAllocation(ctx, sqlcgen.SumEntrySettledForCreditAllocationParams{OrgID: orgID, EntryID: creditEntryID})
	if err != nil {
		return CreditAllocation{}, err
	}
	creditRemaining := creditRow.AmountMinorUnits - creditSettled
	if creditRemaining < amountMinorUnits {
		return CreditAllocation{}, ErrCreditAllocationExceedsBalance
	}

	targetSettled, err := queries.SumEntrySettledForCreditAllocation(ctx, sqlcgen.SumEntrySettledForCreditAllocationParams{OrgID: orgID, EntryID: targetEntryID})
	if err != nil {
		return CreditAllocation{}, err
	}
	targetRemaining := targetRow.AmountMinorUnits - targetRow.PayableReductionMinorUnits - targetSettled
	if targetRemaining < amountMinorUnits {
		return CreditAllocation{}, ErrCreditAllocationExceedsBalance
	}

	var createdBy *string
	if strings.TrimSpace(actor) != "" {
		a := strings.TrimSpace(actor)
		createdBy = &a
	}
	inserted, err := queries.InsertCreditAllocation(ctx, sqlcgen.InsertCreditAllocationParams{
		ID:               uuid.New(),
		OrgID:            orgID,
		CreditEntryID:    creditEntryID,
		TargetEntryID:    targetEntryID,
		AmountMinorUnits: amountMinorUnits,
		CreatedBy:        nullString(createdBy),
	})
	if err != nil {
		if isDuplicateCreditAllocationError(err) {
			return CreditAllocation{}, ErrCreditAllocationExists
		}
		return CreditAllocation{}, err
	}
	if err := tx.Commit(); err != nil {
		return CreditAllocation{}, err
	}
	return CreditAllocation{
		ID:               inserted.ID.String(),
		CreditEntryID:    inserted.CreditEntryID.String(),
		TargetEntryID:    inserted.TargetEntryID.String(),
		AmountMinorUnits: strconv.FormatInt(inserted.AmountMinorUnits, 10),
		CreatedAt:        inserted.CreatedAt.UTC(),
		CreatedBy:        nullStrPtr(inserted.CreatedBy),
	}, nil
}

func (s *PostgresStore) ReplaceEntryInstallments(ctx context.Context, entryID uuid.UUID, inputs []EntryInstallmentInput) ([]EntryInstallment, error) {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	queries := sqlcgen.New(tx)

	locked, err := queries.LockEntryForCreditAllocation(ctx, sqlcgen.LockEntryForCreditAllocationParams{
		OrgID:   orgID,
		EntryID: entryID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrExpenseNotFound
		}
		return nil, err
	}
	if locked.RecordStatus == "void" {
		return nil, ErrExpenseVoided
	}
	if locked.RecordStatus != "posted" {
		return nil, ErrExpenseNotFound
	}
	validated, err := validateInstallments(inputs, strconv.FormatInt(locked.AmountMinorUnits, 10))
	if err != nil {
		return nil, err
	}
	raw, err := replaceEntryInstallmentsTx(ctx, queries, orgID, entryID, validated)
	if err != nil {
		return nil, err
	}
	settled, err := queries.SumEntrySettledForCreditAllocation(ctx, sqlcgen.SumEntrySettledForCreditAllocationParams{
		OrgID:   orgID,
		EntryID: entryID,
	})
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return deriveInstallments(raw, strconv.FormatInt(settled, 10), todayTehran(time.Now())), nil
}

func (s *PostgresStore) ListPartyBalances(ctx context.Context, filter PartyBalanceFilter) ([]PartyBalance, string, error) {
	orgID := tenancy.MustOrg(ctx)
	today := todayTehran(time.Now())
	todayDate, _ := time.Parse(time.DateOnly, today)
	restrict, allowedSitesCSV := siteScopeQueryArgs(filter.SiteScope)
	ownActive := filter.SiteScope.Restrict && filter.SiteScope.OwnerSubject != "" && (filter.SiteScope.OwnAllSites || len(filter.SiteScope.OwnSiteIDs) > 0)
	ownSitesCSV := ""
	if ownActive && !filter.SiteScope.OwnAllSites {
		ownSitesCSV = uuidCSV(mergeUUIDSlices(filter.SiteScope.SiteIDs, filter.SiteScope.OwnSiteIDs))
	}
	rows, err := s.queries.ListPartyBalances(ctx, sqlcgen.ListPartyBalancesParams{
		OrgID:          orgID,
		ExcludePayroll: filter.ExcludePayroll,
		RestrictSites:  restrict,
		SiteIdsCsv:     allowedSitesCSV,
		OwnSubject:     ownSubject(ownActive, filter.SiteScope.OwnerSubject),
		OwnAllSites:    ownActive && filter.SiteScope.OwnAllSites,
		OwnSiteIdsCsv:  ownSitesCSV,
		Today:          todayDate,
	})
	if err != nil {
		return nil, "", err
	}
	partyIDs := make([]uuid.UUID, 0, len(rows))
	for _, r := range rows {
		if r.CounterpartyPartyID.Valid {
			partyIDs = append(partyIDs, r.CounterpartyPartyID.UUID)
		}
	}
	partyNames := map[uuid.UUID]string{}
	if s.partyReader != nil && len(partyIDs) > 0 {
		partyNames, err = s.partyReader.PartyNames(ctx, partyIDs)
		if err != nil {
			return nil, "", err
		}
	}
	items := make([]PartyBalance, 0, len(rows))
	for _, r := range rows {
		if !r.CounterpartyPartyID.Valid {
			continue
		}
		var namePtr *string
		if name, ok := partyNames[r.CounterpartyPartyID.UUID]; ok && strings.TrimSpace(name) != "" {
			n := name
			namePtr = &n
		}
		items = append(items, PartyBalance{
			CounterpartyPartyID:  r.CounterpartyPartyID.UUID.String(),
			CounterpartyName:     namePtr,
			PayableMinorUnits:    strconv.FormatInt(r.PayableMinorUnits, 10),
			ReceivableMinorUnits: strconv.FormatInt(r.ReceivableMinorUnits, 10),
			UnappliedCreditUnits: strconv.FormatInt(r.UnappliedCreditMinorUnits, 10),
			CurrentMinorUnits:    strconv.FormatInt(r.CurrentMinorUnits, 10),
			Days1To30MinorUnits:  strconv.FormatInt(r.Days130MinorUnits, 10),
			Days31To60MinorUnits: strconv.FormatInt(r.Days3160MinorUnits, 10),
			Days61To90MinorUnits: strconv.FormatInt(r.Days6190MinorUnits, 10),
			Days90PlusMinorUnits: strconv.FormatInt(r.Days90PlusMinorUnits, 10),
		})
	}
	return items, today, nil
}

func (h Handler) listEntryCreditAllocations(c fiber.Ctx) error {
	entry, err := h.findEntry(c)
	if err != nil {
		return err
	}
	if err := refusePayrollEntryRead(c, entry); err != nil {
		return err
	}
	entryID, err := uuid.Parse(entry.ID)
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid entry ID")
	}
	items, err := h.Store.ListEntryCreditAllocations(c.Context(), entryID)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load credit allocations")
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h Handler) createEntryCreditAllocation(c fiber.Ctx) error {
	creditEntry, err := h.findEntry(c)
	if err != nil {
		return err
	}
	if err := refusePayrollEntryWrite(creditEntry); err != nil {
		return err
	}
	if creditEntry.RecordStatus == "void" {
		return apierr.New(fiber.StatusConflict, apierr.ExpenseVoided, ErrExpenseVoided.Error())
	}
	creditEntryID, err := uuid.Parse(creditEntry.ID)
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid entry ID")
	}
	var req struct {
		TargetEntryID    string `json:"target_entry_id"`
		AmountMinorUnits string `json:"amount_minor_units"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid credit allocation body")
	}
	targetEntryID, err := uuid.Parse(strings.TrimSpace(req.TargetEntryID))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.CreditAllocationInvalid, "target_entry_id must be a valid UUID")
	}
	if err := h.refusePayrollEntry(c, targetEntryID.String()); err != nil {
		return err
	}
	amt, err := strconv.ParseInt(strings.TrimSpace(req.AmountMinorUnits), 10, 64)
	if err != nil || amt <= 0 {
		return apierr.New(fiber.StatusBadRequest, apierr.CreditAllocationInvalid, "amount_minor_units must be a positive integer")
	}
	created, err := h.Store.CreateCreditAllocation(c.Context(), creditEntryID, targetEntryID, amt, identity.Subject(c))
	if err != nil {
		switch {
		case errors.Is(err, ErrExpenseNotFound):
			return apierr.New(fiber.StatusNotFound, apierr.ExpenseNotFound, "entry not found")
		case errors.Is(err, ErrExpenseVoided):
			return apierr.New(fiber.StatusConflict, apierr.ExpenseVoided, err.Error())
		case errors.Is(err, ErrCreditAllocationExists):
			return apierr.New(fiber.StatusConflict, apierr.CreditAllocationExists, err.Error())
		case errors.Is(err, ErrCreditAllocationExceedsBalance):
			return apierr.New(fiber.StatusConflict, apierr.CreditAllocationExceedsRemaining, err.Error())
		case errors.Is(err, ErrCreditAllocationInvalid):
			return apierr.New(fiber.StatusBadRequest, apierr.CreditAllocationInvalid, err.Error())
		default:
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to create credit allocation")
		}
	}
	return c.Status(fiber.StatusCreated).JSON(created)
}

func (h Handler) putEntryInstallments(c fiber.Ctx) error {
	if err := h.refusePayrollEntry(c, c.Params("id")); err != nil {
		return err
	}
	entry, err := h.findEntry(c)
	if err != nil {
		return err
	}
	if err := requireSiteEntryAccess(c.Context(), entry.SiteID, entry.UploaderSubject, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
		return err
	}
	entryID, err := uuid.Parse(entry.ID)
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid entry ID")
	}
	var req struct {
		Installments []EntryInstallmentInput `json:"installments"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid installments body")
	}
	items, err := h.Store.ReplaceEntryInstallments(c.Context(), entryID, req.Installments)
	if err != nil {
		var failure *apierr.Failure
		if errors.As(err, &failure) {
			return failure
		}
		if errors.Is(err, ErrExpenseNotFound) {
			return apierr.New(fiber.StatusNotFound, apierr.ExpenseNotFound, "entry not found")
		}
		if errors.Is(err, ErrExpenseVoided) {
			return apierr.New(fiber.StatusConflict, apierr.ExpenseVoided, err.Error())
		}
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to save entry installments")
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h Handler) listPartyBalances(c fiber.Ctx) error {
	scope, err := entryReadScopeFor(c.Context(), identity.PermFinanceEntriesRead, identity.PermFinanceEntriesReadOwn)
	if err != nil {
		return err
	}
	items, today, err := h.Store.ListPartyBalances(c.Context(), PartyBalanceFilter{
		SiteScope:      scope,
		ExcludePayroll: payrollRowsHidden(c.Context()),
	})
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load party balances")
	}
	return c.JSON(fiber.Map{
		"as_of": today,
		"items": items,
	})
}
