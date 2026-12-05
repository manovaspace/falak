package expenses

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/manovaspace/falak/apps/api/internal/modules/metering"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/observability"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
	orbit "github.com/manovaspace/orbit-kit/observability"
)

// CategoryUsageChecker reports whether another module (such as M1 finance
// entries, #493) already references categoryID inside tx so its nature must
// remain locked.
type CategoryUsageChecker interface {
	CategoryInUseTx(ctx context.Context, tx *sql.Tx, orgID, categoryID uuid.UUID) (bool, error)
}

// AccountUsageChecker reports whether another module or future finance entity
// (such as M1 entries #493 or payments #494) already references accountID
// inside tx so its kind and currency must remain locked.
type AccountUsageChecker interface {
	AccountInUseTx(ctx context.Context, tx *sql.Tx, orgID, accountID uuid.UUID) (bool, error)
}

// PostgresStore is the Store implementation. Every SQL statement, transaction,
// and row lock the expenses module uses lives in this file.
type PostgresStore struct {
	db       *sql.DB
	queries  *sqlcgen.Queries
	identity Identity
	// limits refuses an expense or a stored file the plan has no room for. nil
	// admits every write; the production wiring always sets it (WithLimits).
	limits planlimits.Limits
	// periods checks whether a fiscal period is closed (M8 #460 seam). nil
	// treats every period as open.
	periods PeriodChecker
	// reposter handles journal re-posting on edit/restore/void inside the same
	// transaction (M8 #460 seam). nil is a no-op.
	reposter LedgerReposter
	// categoryUsage extends the nature-lock check to M1 entries (#493 seam).
	categoryUsage CategoryUsageChecker
	// accountUsage extends the kind/currency-lock check to M1 entries (#493) and payments (#494).
	accountUsage AccountUsageChecker
	// parties mirrors provider and account holder writes inside the same
	// transaction during the one-release alias window (#491).
	parties PartySyncPort
	// partyReader checks party existence and resolves batch display names across
	// module boundaries without joining parties.* tables.
	partyReader PartyReader
	// rates reads platform reference units and rate quotes through a port (ADR-052).
	rates ValuationRateReader
	// discrepancies opens and self-closes cross-module discrepancies through a port (ADR-052, ADR-084).
	discrepancies DiscrepancyWriter
	// receiveDiscrepancies reconciles purchase discrepancies after bill and receive changes (issue 622).
	receiveDiscrepancies ReceiveDiscrepancies
	// testBeforeChequeTransitionCommit is an unexported test hook that runs
	// inside TransitionCheque after applying money effects and before Commit.
	testBeforeChequeTransitionCommit func() error
	// testBeforeChequeCreateCommit is an unexported test hook that runs
	// inside CreateCheque after replacing an old cheque and before Commit.
	testBeforeChequeCreateCommit func() error
}

func NewPostgresStore(db *sql.DB, identityClient Identity) *PostgresStore {
	return &PostgresStore{db: db, queries: sqlcgen.New(db), identity: identityClient}
}

// WithDiscrepancies sets the cross-module discrepancy port (ADR-052, ADR-084).
func (s *PostgresStore) WithDiscrepancies(discrepancies DiscrepancyWriter) *PostgresStore {
	s.discrepancies = discrepancies
	return s
}

// WithPartyReader sets the read-only party resolver used for entry party names
// and provider->counterparty backfill checks.
func (s *PostgresStore) WithPartyReader(parties PartyReader) *PostgresStore {
	s.partyReader = parties
	return s
}

// WithLimits sets the plan limit port the expense writes check. It returns the
// store so the wiring reads in one expression.
func (s *PostgresStore) WithLimits(limits planlimits.Limits) *PostgresStore {
	s.limits = limits
	return s
}

// WithPeriodChecker sets the fiscal period lock checker (M8 seam).
func (s *PostgresStore) WithPeriodChecker(periods PeriodChecker) *PostgresStore {
	s.periods = periods
	return s
}

// WithLedgerReposter sets the journal re-posting hook (M8 seam).
func (s *PostgresStore) WithLedgerReposter(reposter LedgerReposter) *PostgresStore {
	s.reposter = reposter
	return s
}

// WithCategoryUsageChecker sets the entry usage hook for category nature locks (#493 seam).
func (s *PostgresStore) WithCategoryUsageChecker(checker CategoryUsageChecker) *PostgresStore {
	s.categoryUsage = checker
	return s
}

// WithAccountUsageChecker sets the entry/payment usage hook for money-account
// kind and currency locks (#493/#494 seam).
func (s *PostgresStore) WithAccountUsageChecker(checker AccountUsageChecker) *PostgresStore {
	s.accountUsage = checker
	return s
}

// WithPartySync sets the transactional party mirror hook used by provider and
// account mutations during the one-release alias window.
func (s *PostgresStore) WithPartySync(parties PartySyncPort) *PostgresStore {
	s.parties = parties
	return s
}

func (s *PostgresStore) isCategoryInUseTx(ctx context.Context, tx *sql.Tx, orgID, categoryID uuid.UUID) (bool, error) {
	inExpenses, err := sqlcgen.New(tx).ExpenseCategoryInUse(ctx, sqlcgen.ExpenseCategoryInUseParams{OrgID: orgID, CategoryID: categoryID})
	if err != nil {
		return false, err
	}
	if inExpenses.Bool {
		return true, nil
	}
	if s.categoryUsage != nil {
		return s.categoryUsage.CategoryInUseTx(ctx, tx, orgID, categoryID)
	}
	return false, nil
}

func (s *PostgresStore) categoryNatureLocked(ctx context.Context, orgID, categoryID uuid.UUID) (bool, error) {
	if s.categoryUsage == nil {
		inExpenses, err := s.queries.ExpenseCategoryInUse(ctx, sqlcgen.ExpenseCategoryInUseParams{OrgID: orgID, CategoryID: categoryID})
		if err != nil {
			return false, err
		}
		return inExpenses.Bool, nil
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	return s.isCategoryInUseTx(ctx, tx, orgID, categoryID)
}

func (s *PostgresStore) lockedCategoryIDs(ctx context.Context, orgID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]bool, error) {
	locked := make(map[uuid.UUID]bool, len(ids))
	if len(ids) == 0 {
		return locked, nil
	}
	inUseIDs, err := s.queries.ListExpenseCategoryIDsInUse(ctx, orgID)
	if err != nil {
		return nil, err
	}
	for _, id := range inUseIDs {
		locked[id] = true
	}
	if s.categoryUsage != nil {
		var tx *sql.Tx
		defer func() {
			if tx != nil {
				_ = tx.Rollback()
			}
		}()
		for _, id := range ids {
			if locked[id] {
				continue
			}
			if tx == nil {
				tx, err = database.BeginTx(ctx, s.db, nil)
				if err != nil {
					return nil, err
				}
			}
			inUse, err := s.categoryUsage.CategoryInUseTx(ctx, tx, orgID, id)
			if err != nil {
				return nil, err
			}
			if inUse {
				locked[id] = true
			}
		}
	}
	return locked, nil
}

func (s *PostgresStore) isAccountInUseTx(ctx context.Context, tx *sql.Tx, orgID, accountID uuid.UUID) (bool, error) {
	queries := sqlcgen.New(tx)
	account := uuid.NullUUID{UUID: accountID, Valid: true}
	inExpenses, err := queries.MoneyAccountUsedByExpenses(ctx, sqlcgen.MoneyAccountUsedByExpensesParams{OrgID: orgID, AccountID: account})
	if err != nil {
		return false, err
	}
	if inExpenses {
		return true, nil
	}
	inPayments, err := queries.MoneyAccountUsedByPayments(ctx, sqlcgen.MoneyAccountUsedByPaymentsParams{OrgID: orgID, MoneyAccountID: account})
	if err != nil {
		return false, err
	}
	if inPayments {
		return true, nil
	}
	inCheques, err := queries.MoneyAccountUsedByCheques(ctx, sqlcgen.MoneyAccountUsedByChequesParams{OrgID: orgID, MoneyAccountID: account})
	if err != nil {
		return false, err
	}
	if inCheques {
		return true, nil
	}
	if s.accountUsage != nil {
		return s.accountUsage.AccountInUseTx(ctx, tx, orgID, accountID)
	}
	return false, nil
}

func (s *PostgresStore) counterpartyForProvider(ctx context.Context, providerID uuid.NullUUID) (uuid.NullUUID, error) {
	if !providerID.Valid || s.partyReader == nil {
		return uuid.NullUUID{}, nil
	}
	exists, err := s.partyReader.PartyExists(ctx, providerID.UUID)
	if err != nil {
		return uuid.NullUUID{}, err
	}
	if !exists {
		return uuid.NullUUID{}, nil
	}
	return providerID, nil
}

func (s *PostgresStore) isPeriodClosed(ctx context.Context, orgID uuid.UUID, at time.Time) error {
	if s.periods == nil {
		return nil
	}
	closed, err := s.periods.IsPeriodClosed(ctx, orgID, at)
	if err != nil {
		return err
	}
	if closed {
		return ErrPeriodClosed
	}
	return nil
}

// IsPeriodClosed reports whether at falls inside a closed fiscal period for the
// context organization.
func (s *PostgresStore) IsPeriodClosed(ctx context.Context, at time.Time) (bool, error) {
	if s.periods == nil {
		return false, nil
	}
	return s.periods.IsPeriodClosed(ctx, tenancy.MustOrg(ctx), at)
}

func (s *PostgresStore) repostTx(ctx context.Context, tx *sql.Tx, event LedgerRepostEvent) error {
	if s.reposter == nil {
		return nil
	}
	return s.reposter.RepostExpenseTx(ctx, tx, event)
}

// expensePaidLateral derives the paid Rial total once per expense so listing,
// counting, and status filtering share one definition. The allocations and
// payment rows are correlated to the expense's organization, so a ledger row
// cannot contribute to another organization's expense.
const expensePaidLateral = ` LEFT JOIN LATERAL (SELECT COALESCE(SUM(pa.amount_minor_units),0) AS paid FROM expenses.payment_allocations pa JOIN expenses.payments p ON p.org_id=pa.org_id AND p.id=pa.payment_id WHERE pa.org_id=r.org_id AND pa.entry_id=r.id AND p.voided_at IS NULL AND ` + settledPaymentChequeCondition + `) pay ON TRUE`

const expenseCountFrom = ` FROM expenses.expenses r JOIN expenses.expense_categories c ON c.org_id=r.org_id AND c.id=r.category_id` + expensePaidLateral

// Display names are resolved through the identity port, never by joining
// identity tables. The empty string keeps the column positions stable.
// expenseReferenceJoins resolves the account account and provider names. Both
// joins match on (org_id, id), so a row from another organization never names
// a expense. A expense with no account or provider gets NULL names.
const expenseReferenceJoins = ` LEFT JOIN expenses.accounts pa ON pa.org_id=r.org_id AND pa.id=r.account_id LEFT JOIN expenses.providers rc ON rc.org_id=r.org_id AND rc.id=r.provider_id`

const expenseSelect = `SELECT r.id,r.title,r.category_id,c.name_fa,c.name_en,r.currency_code,r.denomination_code,r.entered_amount::text,r.amount_minor_units::text,r.quantity::text,r.quantity_unit,r.notes,r.purchase_at,r.uploader_subject,''::text,att.first_filename,att.first_media_type,att.first_size_bytes,r.created_at,att.first_object_key,r.due_on::text,COALESCE(pay.paid,0)::text,r.extras,r.account_id::text,CASE WHEN NULLIF(btrim(pa.holder_name),'') IS NOT NULL AND NULLIF(btrim(pa.bank_name),'') IS NOT NULL THEN pa.holder_name||' — '||pa.bank_name ELSE NULLIF(btrim(pa.label),'') END,r.provider_id::text,rc.name,r.version,r.record_status,r.site_id::text,r.voided_at,r.voided_by_subject,r.void_reason,att.attachment_count,att.has_receipt,COALESCE(r.source_module,''),r.payable_reduction_minor_units::text FROM expenses.expenses r JOIN expenses.expense_categories c ON c.org_id=r.org_id AND c.id=r.category_id` + expenseReferenceJoins + expensePaidLateral + attachmentSummaryLateral

// scopeExpenseWhere appends the organization from the request context and
// excludes drafts to a filter fragment built by the HTTP layer. The caller's
// argument slice is not reused, so its placeholder numbering stays intact.
// Expense filters are written against the r alias used by the count, list,
// and export queries.
func scopeExpenseWhere(where string, args []any, orgID uuid.UUID) (string, []any) {
	args = append(append([]any{}, args...), orgID)
	condition := fmt.Sprintf("r.org_id=$%d AND r.record_status='posted' AND r.type='out'", len(args))
	if where == "" {
		return " WHERE " + condition, args
	}
	return where + " AND " + condition, args
}

// displayNames resolves each subject once for a page of rows. A nil port keeps
// the empty names (unit tests that only exercise amount rules).
func (s *PostgresStore) displayNames(ctx context.Context, subjects []string) (map[string]string, error) {
	if s.identity == nil {
		return map[string]string{}, nil
	}
	return s.identity.DisplayNames(ctx, subjects)
}

func (s *PostgresStore) applyExpenseNames(ctx context.Context, items []Expense) error {
	subjects := make([]string, 0, len(items))
	for _, item := range items {
		subjects = append(subjects, item.UploaderSubject)
	}
	names, err := s.displayNames(ctx, subjects)
	if err != nil {
		return err
	}
	for i := range items {
		items[i].UploaderName = names[items[i].UploaderSubject]
	}
	return nil
}

func (s *PostgresStore) applyPaymentNames(ctx context.Context, payments []Payment) error {
	subjects := make([]string, 0, len(payments))
	for _, payment := range payments {
		subjects = append(subjects, payment.RecordedBySubject)
	}
	names, err := s.displayNames(ctx, subjects)
	if err != nil {
		return err
	}
	for i := range payments {
		payments[i].RecordedByName = names[payments[i].RecordedBySubject]
	}
	return nil
}

func mapCategoryFields(
	id uuid.UUID,
	parentID uuid.NullUUID,
	depth int16,
	nature, slug, nameFA, nameEN string,
	standardCode sql.NullString,
	rawToggles json.RawMessage,
	sortOrder int32,
	isActive bool,
) (ExpenseCategory, error) {
	toggles, err := decodeFieldToggles(rawToggles)
	if err != nil {
		return ExpenseCategory{}, err
	}
	var parentPtr *string
	if parentID.Valid {
		s := parentID.UUID.String()
		parentPtr = &s
	}
	var stdPtr *string
	if standardCode.Valid {
		s := standardCode.String
		stdPtr = &s
	}
	return ExpenseCategory{
		ID:                   id.String(),
		ParentID:             parentPtr,
		Depth:                int(depth),
		Nature:               CategoryNature(nature),
		Slug:                 slug,
		NameFA:               nameFA,
		NameEN:               nameEN,
		StandardCategoryCode: stdPtr,
		FieldToggles:         toggles,
		SortOrder:            int(sortOrder),
		IsActive:             isActive,
	}, nil
}

func (s *PostgresStore) Categories(ctx context.Context, includeInactive bool) ([]ExpenseCategory, error) {
	orgID := tenancy.MustOrg(ctx)
	org := nullableOrg(orgID)
	var list []ExpenseCategory
	var ids []uuid.UUID
	if includeInactive {
		rows, err := s.queries.ListAllExpenseCategories(ctx, org)
		if err != nil {
			return nil, err
		}
		list = make([]ExpenseCategory, 0, len(rows))
		ids = make([]uuid.UUID, 0, len(rows))
		for _, row := range rows {
			cat, err := mapCategoryFields(row.ID, row.ParentID, row.Depth, row.Nature, row.Slug, row.NameFa, row.NameEn, row.StandardCategoryCode, row.FieldToggles, row.SortOrder, row.IsActive)
			if err != nil {
				return nil, err
			}
			list = append(list, cat)
			ids = append(ids, row.ID)
		}
	} else {
		rows, err := s.queries.ListExpenseCategories(ctx, org)
		if err != nil {
			return nil, err
		}
		list = make([]ExpenseCategory, 0, len(rows))
		ids = make([]uuid.UUID, 0, len(rows))
		for _, row := range rows {
			cat, err := mapCategoryFields(row.ID, row.ParentID, row.Depth, row.Nature, row.Slug, row.NameFa, row.NameEn, row.StandardCategoryCode, row.FieldToggles, row.SortOrder, row.IsActive)
			if err != nil {
				return nil, err
			}
			list = append(list, cat)
			ids = append(ids, row.ID)
		}
	}
	locked, err := s.lockedCategoryIDs(ctx, orgID, ids)
	if err != nil {
		return nil, err
	}
	for i, id := range ids {
		list[i].NatureLocked = locked[id]
	}
	return list, nil
}

func (s *PostgresStore) Category(ctx context.Context, id uuid.UUID) (ExpenseCategory, error) {
	orgID := tenancy.MustOrg(ctx)
	row, err := s.queries.GetExpenseCategory(ctx, sqlcgen.GetExpenseCategoryParams{
		OrgID: nullableOrg(orgID),
		ID:    id,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return ExpenseCategory{}, ErrExpenseCategoryNotFound
	}
	if err != nil {
		return ExpenseCategory{}, err
	}
	cat, err := mapCategoryFields(row.ID, row.ParentID, row.Depth, row.Nature, row.Slug, row.NameFa, row.NameEn, row.StandardCategoryCode, row.FieldToggles, row.SortOrder, row.IsActive)
	if err != nil {
		return ExpenseCategory{}, err
	}
	locked, err := s.categoryNatureLocked(ctx, orgID, id)
	if err != nil {
		return ExpenseCategory{}, err
	}
	cat.NatureLocked = locked
	return cat, nil
}

func (s *PostgresStore) CategoryActive(ctx context.Context, id uuid.UUID) (bool, error) {
	return s.queries.ExpenseCategoryActive(ctx, sqlcgen.ExpenseCategoryActiveParams{OrgID: nullableOrg(tenancy.MustOrg(ctx)), ID: id})
}

func (s *PostgresStore) CategoryNames(ctx context.Context, id uuid.UUID) (string, string, error) {
	row, err := s.queries.ExpenseCategoryNames(ctx, sqlcgen.ExpenseCategoryNamesParams{OrgID: nullableOrg(tenancy.MustOrg(ctx)), ID: id})
	if err != nil {
		return "", "", err
	}
	return row.NameFa, row.NameEn, nil
}

func normalizeAuditActor(actor string) string {
	trimmed := strings.TrimSpace(actor)
	if trimmed == "" {
		return "system"
	}
	return trimmed
}

func (s *PostgresStore) InsertExpenseCategory(ctx context.Context, insert ExpenseCategoryInsert) (ExpenseCategory, error) {
	org := tenancy.MustOrg(ctx)
	var id uuid.UUID
	var err error
	if insert.ID == "" {
		id = uuid.New()
	} else {
		id, err = uuid.Parse(insert.ID)
		if err != nil {
			return ExpenseCategory{}, err
		}
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return ExpenseCategory{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := s.queries.WithTx(tx)

	depth := int16(1)
	nature := NatureOperating
	var parentID uuid.NullUUID
	if insert.ParentID != nil {
		parent, err := q.GetExpenseCategory(ctx, sqlcgen.GetExpenseCategoryParams{OrgID: nullableOrg(org), ID: *insert.ParentID})
		if errors.Is(err, sql.ErrNoRows) {
			return ExpenseCategory{}, ErrExpenseCategoryInvalidParent
		}
		if err != nil {
			return ExpenseCategory{}, err
		}
		if int(parent.Depth) >= MaxCategoryDepth {
			return ExpenseCategory{}, ErrExpenseCategoryMaxDepth
		}
		depth = parent.Depth + 1
		nature = CategoryNature(parent.Nature)
		parentID = uuid.NullUUID{UUID: *insert.ParentID, Valid: true}
	}
	if insert.Nature != nil {
		if !ValidNature(*insert.Nature) {
			return ExpenseCategory{}, ErrExpenseCategoryInvalidNature
		}
		nature = *insert.Nature
	}

	var stdCode sql.NullString
	if insert.StandardCategoryCode != nil {
		code := strings.ToLower(strings.TrimSpace(*insert.StandardCategoryCode))
		if code != "" {
			exists, err := q.StandardCategoryExists(ctx, code)
			if err != nil {
				return ExpenseCategory{}, err
			}
			if !exists {
				return ExpenseCategory{}, ErrExpenseCategoryInvalidStandardCode
			}
			stdCode = sql.NullString{String: code, Valid: true}
		}
	}

	toggles := DefaultCoreFieldToggles()
	if insert.FieldToggles != nil {
		toggles = *insert.FieldToggles
	}
	if err := toggles.Validate(); err != nil {
		return ExpenseCategory{}, err
	}
	togglesJSON, err := json.Marshal(toggles)
	if err != nil {
		return ExpenseCategory{}, err
	}

	maxOrder, err := q.MaxExpenseCategorySortOrder(ctx, nullableOrg(org))
	if err != nil {
		return ExpenseCategory{}, err
	}
	sortOrder := maxOrder + 1
	if insert.SortOrder > 0 {
		sortOrder = int32(insert.SortOrder)
	}

	row, err := q.InsertExpenseCategory(ctx, sqlcgen.InsertExpenseCategoryParams{
		ID:                   id,
		OrgID:                nullableOrg(org),
		ParentID:             parentID,
		Depth:                depth,
		Nature:               string(nature),
		Slug:                 insert.Slug,
		NameFa:               insert.NameFA,
		NameEn:               insert.NameEN,
		StandardCategoryCode: stdCode,
		FieldToggles:         togglesJSON,
		SortOrder:            sortOrder,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return ExpenseCategory{}, ErrExpenseCategoryConflict
		}
		return ExpenseCategory{}, err
	}
	created, err := mapCategoryFields(row.ID, row.ParentID, row.Depth, row.Nature, row.Slug, row.NameFa, row.NameEn, row.StandardCategoryCode, row.FieldToggles, row.SortOrder, row.IsActive)
	if err != nil {
		return ExpenseCategory{}, err
	}
	afterJSON, err := json.Marshal(created)
	if err != nil {
		return ExpenseCategory{}, err
	}
	if err := q.InsertCategoryAudit(ctx, sqlcgen.InsertCategoryAuditParams{
		OrgID:        org,
		ActorSubject: normalizeAuditActor(insert.Actor),
		Action:       "category.created",
		TargetID:     id,
		After:        sql.NullString{String: string(afterJSON), Valid: true},
	}); err != nil {
		return ExpenseCategory{}, err
	}
	if err := tx.Commit(); err != nil {
		return ExpenseCategory{}, err
	}
	return created, nil
}

func (s *PostgresStore) UpdateExpenseCategory(ctx context.Context, update ExpenseCategoryUpdate) (ExpenseCategory, error) {
	org := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return ExpenseCategory{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := s.queries.WithTx(tx)

	currentRow, err := q.GetExpenseCategoryForUpdate(ctx, sqlcgen.GetExpenseCategoryForUpdateParams{
		OrgID: nullableOrg(org),
		ID:    update.ID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return ExpenseCategory{}, ErrExpenseCategoryNotFound
	}
	if err != nil {
		return ExpenseCategory{}, err
	}
	natureLocked, err := s.isCategoryInUseTx(ctx, tx, org, update.ID)
	if err != nil {
		return ExpenseCategory{}, err
	}
	beforeCat, err := mapCategoryFields(currentRow.ID, currentRow.ParentID, currentRow.Depth, currentRow.Nature, currentRow.Slug, currentRow.NameFa, currentRow.NameEn, currentRow.StandardCategoryCode, currentRow.FieldToggles, currentRow.SortOrder, currentRow.IsActive)
	if err != nil {
		return ExpenseCategory{}, err
	}
	beforeCat.NatureLocked = natureLocked

	parentID := currentRow.ParentID
	depth := currentRow.Depth
	if update.SetParentID {
		if update.ParentID == nil {
			parentID = uuid.NullUUID{}
			depth = 1
		} else {
			if *update.ParentID == update.ID {
				return ExpenseCategory{}, ErrExpenseCategoryInvalidParent
			}
			targetParent, err := q.GetExpenseCategory(ctx, sqlcgen.GetExpenseCategoryParams{
				OrgID: nullableOrg(org),
				ID:    *update.ParentID,
			})
			if errors.Is(err, sql.ErrNoRows) {
				return ExpenseCategory{}, ErrExpenseCategoryInvalidParent
			}
			if err != nil {
				return ExpenseCategory{}, err
			}
			// Cycle check: ensure targetParent is not a descendant of update.ID.
			descendantIDs, err := q.ExpenseCategoryDescendantIDs(ctx, sqlcgen.ExpenseCategoryDescendantIDsParams{
				OrgID: org, CategoryID: update.ID,
			})
			if err != nil {
				return ExpenseCategory{}, err
			}
			if slices.Contains(descendantIDs, *update.ParentID) {
				return ExpenseCategory{}, ErrExpenseCategoryInvalidParent
			}
			depth = targetParent.Depth + 1
			parentID = uuid.NullUUID{UUID: *update.ParentID, Valid: true}
		}
		maxSubtreeRel, err := q.ExpenseCategorySubtreeMaxRel(ctx, sqlcgen.ExpenseCategorySubtreeMaxRelParams{
			OrgID: org, CategoryID: update.ID,
		})
		if err != nil {
			return ExpenseCategory{}, err
		}
		if int(depth)+int(maxSubtreeRel) > MaxCategoryDepth {
			return ExpenseCategory{}, ErrExpenseCategoryMaxDepth
		}
	}

	nature := currentRow.Nature
	if update.Nature != nil {
		if !ValidNature(*update.Nature) {
			return ExpenseCategory{}, ErrExpenseCategoryInvalidNature
		}
		if string(*update.Nature) != currentRow.Nature {
			if natureLocked {
				return ExpenseCategory{}, ErrExpenseCategoryNatureLocked
			}
			nature = string(*update.Nature)
		}
	}

	nameFA := currentRow.NameFa
	if update.NameFA != nil {
		nameFA = *update.NameFA
	}
	nameEN := currentRow.NameEn
	if update.NameEN != nil {
		nameEN = *update.NameEN
	}

	stdCode := currentRow.StandardCategoryCode
	if update.SetStandardCode {
		if update.StandardCategoryCode == nil {
			stdCode = sql.NullString{}
		} else {
			code := strings.ToLower(strings.TrimSpace(*update.StandardCategoryCode))
			if code == "" {
				stdCode = sql.NullString{}
			} else {
				exists, err := q.StandardCategoryExists(ctx, code)
				if err != nil {
					return ExpenseCategory{}, err
				}
				if !exists {
					return ExpenseCategory{}, ErrExpenseCategoryInvalidStandardCode
				}
				stdCode = sql.NullString{String: code, Valid: true}
			}
		}
	}

	toggles := beforeCat.FieldToggles
	if update.FieldToggles != nil {
		toggles, err = toggles.Merge(*update.FieldToggles)
		if err != nil {
			return ExpenseCategory{}, err
		}
	}
	togglesJSON, err := json.Marshal(toggles)
	if err != nil {
		return ExpenseCategory{}, err
	}

	sortOrder := currentRow.SortOrder
	if update.SortOrder != nil {
		sortOrder = int32(*update.SortOrder)
	}
	isActive := currentRow.IsActive
	if update.SetActive {
		isActive = update.Active
	}

	updatedRow, err := q.UpdateExpenseCategory(ctx, sqlcgen.UpdateExpenseCategoryParams{
		ID:                   update.ID,
		OrgID:                nullableOrg(org),
		ParentID:             parentID,
		Depth:                depth,
		Nature:               nature,
		NameFa:               nameFA,
		NameEn:               nameEN,
		StandardCategoryCode: stdCode,
		FieldToggles:         togglesJSON,
		SortOrder:            sortOrder,
		IsActive:             isActive,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return ExpenseCategory{}, ErrExpenseCategoryConflict
		}
		return ExpenseCategory{}, err
	}
	if depthDelta := depth - currentRow.Depth; depthDelta != 0 {
		if err := q.ShiftExpenseCategoryDescendantDepths(ctx, sqlcgen.ShiftExpenseCategoryDescendantDepthsParams{
			DepthDelta: depthDelta, OrgID: org, CategoryID: update.ID,
		}); err != nil {
			return ExpenseCategory{}, err
		}
	}

	afterCat, err := mapCategoryFields(updatedRow.ID, updatedRow.ParentID, updatedRow.Depth, updatedRow.Nature, updatedRow.Slug, updatedRow.NameFa, updatedRow.NameEn, updatedRow.StandardCategoryCode, updatedRow.FieldToggles, updatedRow.SortOrder, updatedRow.IsActive)
	if err != nil {
		return ExpenseCategory{}, err
	}
	afterCat.NatureLocked = natureLocked
	beforeJSON, err := json.Marshal(beforeCat)
	if err != nil {
		return ExpenseCategory{}, err
	}
	afterJSON, err := json.Marshal(afterCat)
	if err != nil {
		return ExpenseCategory{}, err
	}
	if err := q.InsertCategoryAudit(ctx, sqlcgen.InsertCategoryAuditParams{
		OrgID:        org,
		ActorSubject: normalizeAuditActor(update.Actor),
		Action:       "category.updated",
		TargetID:     update.ID,
		Before:       sql.NullString{String: string(beforeJSON), Valid: true},
		After:        sql.NullString{String: string(afterJSON), Valid: true},
	}); err != nil {
		return ExpenseCategory{}, err
	}
	if err := tx.Commit(); err != nil {
		return ExpenseCategory{}, err
	}
	return afterCat, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (s *PostgresStore) CountExpenses(ctx context.Context, where string, args []any) (int, error) {
	where, args = scopeExpenseWhere(where, args, tenancy.MustOrg(ctx))
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*)`+expenseCountFrom+where, args...).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

func (s *PostgresStore) ListExpenses(ctx context.Context, query ExpenseListQuery) ([]Expense, error) {
	where, args := scopeExpenseWhere(query.Where, query.Args, tenancy.MustOrg(ctx))
	queryArgs := append(append([]any{}, args...), query.PageSize, query.Offset)
	rows, err := s.db.QueryContext(ctx, expenseSelect+where+query.Order+fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2), queryArgs...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := make([]Expense, 0)
	today := todayTehran(time.Now())
	for rows.Next() {
		item, _, err := scanExpense(rows)
		if err != nil {
			return nil, err
		}
		deriveExpenseForDay(&item, today)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Release the connection before resolving names: the identity port may use
	// the same pool, including a one-connection test pool.
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := s.applyExpenseNames(ctx, items); err != nil {
		return nil, err
	}
	if len(items) > 0 {
		orgID := tenancy.MustOrg(ctx)
		expIDs := make([]uuid.UUID, 0, len(items))
		for _, it := range items {
			if parsed, parseErr := uuid.Parse(it.ID); parseErr == nil {
				expIDs = append(expIDs, parsed)
			}
		}
		valsMap, err := s.loadCurrentValuationsMap(ctx, s.db, orgID, "entry", expIDs)
		if err != nil {
			return nil, err
		}
		for i := range items {
			vals := valsMap[items[i].ID]
			if vals == nil {
				vals = []Valuation{}
			}
			items[i].Valuations = vals
		}
	}
	return items, nil
}

// Expense returns the full read model and returns ErrExpenseNotFound when the
// row is missing, so the HTTP layer keeps mapping a missing expense to 404.
func (s *PostgresStore) Expense(ctx context.Context, id string) (Expense, *string, error) {
	item, key, err := loadExpense(ctx, s.db, id)
	if errors.Is(err, sql.ErrNoRows) {
		return Expense{}, nil, ErrExpenseNotFound
	}
	if err != nil {
		return Expense{}, nil, err
	}
	items := []Expense{item}
	if err := s.applyExpenseNames(ctx, items); err != nil {
		return Expense{}, nil, err
	}
	item = items[0]
	if err := s.applyPaymentNames(ctx, item.Payments); err != nil {
		return Expense{}, nil, err
	}
	orgID := tenancy.MustOrg(ctx)
	if expUUID, parseErr := uuid.Parse(item.ID); parseErr == nil {
		valsMap, err := s.loadCurrentValuationsMap(ctx, s.db, orgID, "entry", []uuid.UUID{expUUID})
		if err != nil {
			return Expense{}, nil, err
		}
		item.Valuations = valsMap[item.ID]
	}
	if item.Valuations == nil {
		item.Valuations = []Valuation{}
	}
	if len(item.Payments) > 0 {
		payIDs := make([]uuid.UUID, 0, len(item.Payments))
		for _, p := range item.Payments {
			if parsed, parseErr := uuid.Parse(p.ID); parseErr == nil {
				payIDs = append(payIDs, parsed)
			}
		}
		payVals, err := s.loadCurrentValuationsMap(ctx, s.db, orgID, "payment", payIDs)
		if err != nil {
			return Expense{}, nil, err
		}
		for i := range item.Payments {
			vals := payVals[item.Payments[i].ID]
			if vals == nil {
				vals = []Valuation{}
			}
			item.Payments[i].Valuations = vals
		}
	}
	return item, key, nil
}

// ExpenseByCreationKey resolves a create's idempotency key inside the caller's
// organization. The lookup is scoped by org_id, so another organization's key
// is never visible here.
func (s *PostgresStore) ExpenseByCreationKey(ctx context.Context, key string) (string, string, bool, error) {
	row, err := sqlcgen.New(s.db).GetExpenseIDByCreationKey(ctx, sqlcgen.GetExpenseIDByCreationKeyParams{
		OrgID:       tenancy.MustOrg(ctx),
		CreationKey: sql.NullString{String: key, Valid: true},
	})
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", false, nil
	}
	if err != nil {
		return "", "", false, err
	}
	return row.ID.String(), row.CreationHash, true, nil
}

func (s *PostgresStore) InsertExpense(ctx context.Context, input ExpenseInsert) error {
	// The expense and its optional first payment commit together. A create-time
	// payment has no idempotency key: NULL is the absence of one, not a value.
	orgID := tenancy.MustOrg(ctx)
	expenseID, err := uuid.Parse(input.ID)
	if err != nil {
		return err
	}
	categoryID, err := uuid.Parse(input.CategoryID)
	if err != nil {
		return err
	}
	accountID, err := nullableUUID(input.AccountID)
	if err != nil {
		return err
	}
	providerID, err := nullableUUID(input.ProviderID)
	if err != nil {
		return err
	}
	counterpartyID, err := s.counterpartyForProvider(ctx, providerID)
	if err != nil {
		return err
	}
	siteID, err := nullableUUID(input.SiteID)
	if err != nil {
		return err
	}
	extras, err := encodeExpenseExtras(input.Extras)
	if err != nil {
		return err
	}
	if err := s.isPeriodClosed(ctx, orgID, input.PurchaseAt); err != nil {
		return err
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	// The plan check runs before the write and counts under the subscription
	// lock, so the expense and the file it stores are admitted or refused together.
	if err := s.admitExpenseTx(ctx, tx, orgID, input.FileSize); err != nil {
		return err
	}
	queries := s.queries.WithTx(tx)
	if err := queries.InsertExpense(ctx, sqlcgen.InsertExpenseParams{
		ID: expenseID, OrgID: nullableOrg(orgID), Title: nullString(input.Title),
		CategoryID:       uuid.NullUUID{UUID: categoryID, Valid: true},
		EnteredAmount:    sql.NullString{String: input.EnteredAmount, Valid: true},
		AmountMinorUnits: sql.NullString{String: input.AmountMinorUnits, Valid: true},
		Quantity:         nullString(input.Quantity), QuantityUnit: nullString(input.QuantityUnit), Notes: nullString(input.Notes),
		PurchaseAt:      sql.NullTime{Time: input.PurchaseAt, Valid: true},
		UploaderSubject: input.UploaderSubject,
		DueOn:           nullTime(input.DueOn),
		Extras:          extras, AccountID: accountID, ProviderID: providerID, CounterpartyPartyID: counterpartyID, SiteID: siteID,
	}); err != nil {
		return err
	}
	if input.ObjectKey != nil && input.OriginalFilename != nil && input.MediaType != nil && input.FileSize != nil {
		if _, err := insertAttachmentTx(ctx, queries, orgID, AttachmentInsert{
			ID:               uuid.New(),
			OwnerType:        AttachmentOwnerEntry,
			OwnerID:          expenseID,
			Kind:             AttachmentKindReceipt,
			ObjectKey:        *input.ObjectKey,
			OriginalFilename: *input.OriginalFilename,
			MediaType:        *input.MediaType,
			SizeBytes:        *input.FileSize,
			SHA256:           input.SHA256,
			Position:         0,
			CreatedBySubject: input.UploaderSubject,
		}); err != nil {
			return err
		}
	}
	// The creation key is written in the same transaction as the expense. The
	// unique index on (org_id, creation_key) rejects a concurrent create with the
	// same key, which then rolls back with its own expense and usage row.
	if input.CreationKey != nil && input.CreationHash != nil {
		if err := queries.SetExpenseCreationKey(ctx, sqlcgen.SetExpenseCreationKeyParams{OrgID: orgID, ID: expenseID, CreationKey: sql.NullString{String: *input.CreationKey, Valid: true}, CreationHash: sql.NullString{String: *input.CreationHash, Valid: true}}); err != nil {
			if isUniqueViolation(err) {
				return errExpenseCreationKeyTaken
			}
			return err
		}
	}
	if input.InitialPayment != nil {
		if err := s.insertLegacyInitialPaymentTx(
			ctx, tx, orgID, expenseID, siteID, accountID, counterpartyID,
			input.UploaderSubject, input.InitialPayment.EnteredAmount, input.InitialPayment.AmountMinorUnits,
			input.InitialPayment.PaidAt.UTC(), input.InitialPayment.Method, EntryTypeOut,
		); err != nil {
			return err
		}
		if accountID.Valid {
			if err := s.trySelfCloseReconciliationsTx(ctx, tx, orgID, accountID.UUID, input.InitialPayment.PaidAt.UTC(), refs.Ref{
				Module: "finance", Type: "entry", ID: expenseID, Version: 1,
			}, input.UploaderSubject); err != nil {
				return err
			}
		}
	}
	if _, err := s.snapshotRecordValuationsTx(ctx, tx, orgID, "entry", expenseID, input.AmountMinorUnits, input.PurchaseAt, 1); err != nil {
		return err
	}
	if err := replaceExpenseLines(ctx, queries, orgID, expenseID, input.Lines); err != nil {
		return err
	}
	// The asset lines of the bill are announced in the same transaction as the bill
	// (manovaspace/falak#624), as createEntry does.
	var sellerID *uuid.UUID
	if counterpartyID.Valid {
		sellerID = &counterpartyID.UUID
	}
	var entrySite *uuid.UUID
	if siteID.Valid {
		entrySite = &siteID.UUID
	}
	entryCategory := categoryID
	if err := insertAssetLineEventsTx(ctx, tx, orgID, expenseID, input.UploaderSubject, input.PurchaseAt, "IRR",
		sellerID, &entryCategory, entrySite, input.AmountMinorUnits, input.Lines); err != nil {
		return err
	}
	// Revision 1 is the expense as created; the version column defaults to 1.
	created, err := expenseSnapshotTx(ctx, tx, orgID, expenseID)
	if err != nil {
		return err
	}
	if _, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           orgID,
		EntityID:        expenseID,
		Action:          revisions.ActionCreated,
		Actor:           input.UploaderSubject,
		After:           created,
		RecordUnchanged: true,
	}); err != nil {
		return mapRecorderError(err)
	}
	expensePayload := metering.ExpensesCreatedPayload{
		OrgID:     orgID.String(),
		ExpenseID: input.ID,
		Delta:     1,
	}
	if err := metering.RecordUsageTx(ctx, tx, orgID, metering.MeterExpenses, 1, uuid.NewString(), metering.SubjectExpensesCreated, expensePayload); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *PostgresStore) resolveUpdateCounterparty(ctx context.Context, update ExpenseUpdate) (uuid.NullUUID, error) {
	if update.SetCounterpartyPartyID {
		if update.CounterpartyPartyID == nil {
			return uuid.NullUUID{}, nil
		}
		return uuid.NullUUID{UUID: *update.CounterpartyPartyID, Valid: true}, nil
	}
	if !update.SetProviderID || update.ProviderID == nil {
		return uuid.NullUUID{}, nil
	}
	return s.counterpartyForProvider(ctx, uuid.NullUUID{UUID: *update.ProviderID, Valid: true})
}

func (s *PostgresStore) UpdateExpense(ctx context.Context, update ExpenseUpdate) error {
	orgID := tenancy.MustOrg(ctx)
	counterparty, err := s.resolveUpdateCounterparty(ctx, update)
	if err != nil {
		return err
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var dropped []uuid.UUID
	if _, err := s.applyExpenseUpdate(ctx, tx, orgID, update, revisions.ActionUpdated, nil, counterparty, &dropped); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.ReconcileBillLinesAfterCommit(ctx, orgID, update.ID, nil, nil, update.Actor)
	s.dismissRemovedBillLinesAfterCommit(ctx, orgID, dropped, update.Actor)
	return nil
}

// applyExpenseUpdate writes one edit or restore inside tx. It locks the expense
// via expenseRecorder, refuses terminal void state, stale expected_version,
// closed fiscal periods, and totals below the paid sum, writes the edit without
// touching payments/attachments/links, appends a revision when the stored state
// changed, and invokes the M8 ledger re-post seam inside the same transaction. The
// ids of the bill lines the write dropped are stored in droppedLines (#676).
func (s *PostgresStore) applyExpenseUpdate(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, update ExpenseUpdate, action string, restoredFrom *int, counterparty uuid.NullUUID, droppedLines *[]uuid.UUID) (bool, error) {
	// The lock serializes edits, voids and payments on this expense: a payment
	// cannot land between the paid sum and the update, and two edits cannot both
	// pass the version check.
	locked, err := expenseRecorder.Lock(ctx, tx, orgID, update.ID, update.ExpectedVersion)
	if err != nil {
		return false, mapRecorderError(err)
	}
	paidMinor, err := sqlcgen.New(tx).SumActiveAllocationsForEntry(ctx, sqlcgen.SumActiveAllocationsForEntryParams{OrgID: orgID, EntryID: update.ID})
	if err != nil {
		return false, err
	}
	if err := checkTotalCoversPaid(update.AmountMinorUnits, paidMinor); err != nil {
		return false, err
	}
	beforeState, err := loadEntryStateTx(ctx, tx, orgID, update.ID)
	if err != nil {
		return false, err
	}
	if err := s.isPeriodClosed(ctx, orgID, beforeState.OccurredAt); err != nil {
		return false, err
	}
	if !update.PurchaseAt.Equal(beforeState.OccurredAt) {
		if err := s.isPeriodClosed(ctx, orgID, update.PurchaseAt); err != nil {
			return false, err
		}
	}
	before, err := snapshotOfEntry(beforeState).asMap()
	if err != nil {
		return false, err
	}
	if err := s.writeExpenseUpdate(ctx, tx, orgID, update, counterparty, droppedLines); err != nil {
		return false, err
	}
	after, err := expenseSnapshotTx(ctx, tx, orgID, update.ID)
	if err != nil {
		return false, err
	}
	var revDetails map[string]any
	amountChanged := !minorUnitsEqual(beforeState.AmountMinorUnits, update.AmountMinorUnits)
	occurredAtChanged := !beforeState.OccurredAt.Equal(update.PurchaseAt)
	if amountChanged || occurredAtChanged {
		beforeVals, afterVals, valErr := s.supersedeAndSnapshotEntryValuationsTx(ctx, tx, orgID, update.ID, update.AmountMinorUnits, update.PurchaseAt, locked.Version+1)
		if valErr != nil {
			return false, valErr
		}
		revDetails = map[string]any{
			"valuations_before": valuationRevisionDetails(beforeVals),
			"valuations_after":  valuationRevisionDetails(afterVals),
		}
	}
	result, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           orgID,
		EntityID:        update.ID,
		ExpectedVersion: update.ExpectedVersion,
		Action:          action,
		Actor:           update.Actor,
		RestoredFrom:    restoredFrom,
		Details:         revDetails,
		Before:          before,
		After:           after,
	})
	if err != nil {
		return false, mapRecorderError(err)
	}
	if !result.Changed {
		return false, nil
	}
	if err := s.repostTx(ctx, tx, LedgerRepostEvent{
		OrgID:     orgID,
		ExpenseID: update.ID,
		Action:    action,
		Revision:  result.Version,
		Actor:     update.Actor,
		Before:    before,
		After:     after,
	}); err != nil {
		return false, err
	}
	if err := s.trySelfCloseReconciliationsForEntryTx(ctx, tx, orgID, beforeState, int64(result.Version), update.Actor); err != nil {
		return false, err
	}
	if afterState, loadErr := loadEntryStateTx(ctx, tx, orgID, update.ID); loadErr == nil {
		if err := s.trySelfCloseReconciliationsForEntryTx(ctx, tx, orgID, afterState, int64(result.Version), update.Actor); err != nil {
			return false, err
		}
	} else {
		return false, loadErr
	}
	return true, nil
}

// VoidExpense marks a posted expense as voided (terminal), appends the final
// voided revision, and invokes the ledger re-post seam inside one transaction.
func (s *PostgresStore) VoidExpense(ctx context.Context, input VoidExpenseInput) error {
	return s.voidRecord(ctx, input, true)
}

func (s *PostgresStore) voidRecord(ctx context.Context, input VoidExpenseInput, outOnly bool) error {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	released, err := activeReceiptBatchesTx(ctx, tx, orgID, input.ID)
	if err != nil {
		return err
	}
	if err := s.voidRecordTx(ctx, tx, orgID, input, outOnly); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.judgeReleasedReceiptsAfterCommit(ctx, orgID, input.ID, released, input.Actor)
	s.ReconcileBillLinesAfterCommit(ctx, orgID, input.ID, nil, nil, input.Actor)
	return nil
}

// voidRecordTx voids one entry inside the caller's transaction. A payroll entry
// posted by People is voided only through the payslip (input.FromPayslip).
func (s *PostgresStore) voidRecordTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, input VoidExpenseInput, outOnly bool) error {
	if _, err := expenseRecorder.Lock(ctx, tx, orgID, input.ID, input.ExpectedVersion); err != nil {
		return mapRecorderError(err)
	}
	loaded, err := sqlcgen.New(tx).LoadExpenseTypeAndSource(ctx, sqlcgen.LoadExpenseTypeAndSourceParams{OrgID: orgID, ID: input.ID})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrExpenseNotFound
		}
		return err
	}
	entryType, sourceModule := loaded.Type, loaded.SourceModule
	if !input.FromPayslip && isPayrollSourceModule(sourceModule) {
		return ErrPayrollEntryManaged
	}
	if outOnly && entryType != "out" {
		return ErrExpenseNotFound
	}
	beforeState, err := loadEntryStateTx(ctx, tx, orgID, input.ID)
	if err != nil {
		return err
	}
	if err := s.isPeriodClosed(ctx, orgID, beforeState.OccurredAt); err != nil {
		return err
	}
	activePayments, err := sqlcgen.New(tx).CountActiveAllocationsForEntry(ctx, sqlcgen.CountActiveAllocationsForEntryParams{OrgID: orgID, EntryID: input.ID})
	if err != nil {
		return err
	}
	if activePayments > 0 {
		return ErrExpenseHasActivePayments
	}
	before, err := snapshotOfEntry(beforeState).asMap()
	if err != nil {
		return err
	}
	var details map[string]any
	if input.Reason != nil && strings.TrimSpace(*input.Reason) != "" {
		details = map[string]any{"reason": strings.TrimSpace(*input.Reason)}
	}
	result, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           orgID,
		EntityID:        input.ID,
		ExpectedVersion: input.ExpectedVersion,
		Action:          revisions.ActionVoided,
		Actor:           input.Actor,
		Details:         details,
		Before:          before,
		After:           before,
		RecordUnchanged: true,
	})
	if err != nil {
		return mapRecorderError(err)
	}
	if err := sqlcgen.New(tx).VoidPostedExpense(ctx, sqlcgen.VoidPostedExpenseParams{
		OrgID:           orgID,
		ID:              input.ID,
		VoidedBySubject: sql.NullString{String: input.Actor, Valid: true},
		VoidReason:      nullableText(input.Reason),
	}); err != nil {
		return err
	}
	if err := s.repostTx(ctx, tx, LedgerRepostEvent{
		OrgID:     orgID,
		ExpenseID: input.ID,
		Action:    revisions.ActionVoided,
		Revision:  result.Version,
		Actor:     input.Actor,
		Before:    before,
		After:     before,
	}); err != nil {
		return err
	}
	if err := s.trySelfCloseReconciliationsForEntryTx(ctx, tx, orgID, beforeState, int64(result.Version), input.Actor); err != nil {
		return err
	}
	if err := unlinkReceiveAllocationsTx(ctx, tx, orgID, input.ID, input.Actor); err != nil {
		return err
	}
	if err := releaseBillReceiptLinksTx(ctx, tx, orgID, input.ID); err != nil {
		return err
	}
	if err := voidAssetLineEventsTx(ctx, tx, orgID, input.ID, input.Actor); err != nil {
		return err
	}
	return nil
}

// writeExpenseUpdate writes the expense's edited columns, extras and lines
// inside the caller's transaction, which already holds the expense lock. The ids of
// the lines the edit dropped are stored in droppedLines.
func (s *PostgresStore) writeExpenseUpdate(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, update ExpenseUpdate, counterparty uuid.NullUUID, droppedLines *[]uuid.UUID) error {
	var quantity, unit any
	if update.Quantity != nil {
		quantity = *update.Quantity
	}
	if update.QuantityUnit != nil {
		unit = *update.QuantityUnit
	}
	args := []any{update.ID, update.Title, update.EnteredAmount, update.AmountMinorUnits, quantity, unit, update.Notes, update.PurchaseAt}
	optionalSetClause := ""
	if !update.IsTransfer && update.CategoryID != "" {
		args = append(args, update.CategoryID)
		optionalSetClause += fmt.Sprintf(",category_id=$%d", len(args))
	}
	if update.SetDueOn {
		var dueOn any
		if update.DueOn != nil {
			dueOn = *update.DueOn
		}
		args = append(args, dueOn)
		optionalSetClause += fmt.Sprintf(",due_on=$%d", len(args))
	}
	if update.SetAccount {
		args = append(args, optionalUUIDArg(update.AccountID))
		optionalSetClause += fmt.Sprintf(",account_id=$%d", len(args))
	}
	if update.SetToAccount {
		args = append(args, optionalUUIDArg(update.ToMoneyAccountID))
		optionalSetClause += fmt.Sprintf(",to_money_account_id=$%d", len(args))
	}
	if update.SetProviderID {
		args = append(args, optionalUUIDArg(update.ProviderID))
		optionalSetClause += fmt.Sprintf(",provider_id=$%d", len(args))
		if !update.SetCounterpartyPartyID {
			args = append(args, counterparty)
			optionalSetClause += fmt.Sprintf(",counterparty_party_id=$%d", len(args))
		}
	}
	if update.SetCounterpartyPartyID {
		args = append(args, optionalUUIDArg(update.CounterpartyPartyID))
		optionalSetClause += fmt.Sprintf(",counterparty_party_id=$%d", len(args))
	}
	if update.SetPersonPartyID {
		args = append(args, optionalUUIDArg(update.PersonPartyID))
		optionalSetClause += fmt.Sprintf(",person_party_id=$%d", len(args))
	}
	if update.SetPeriodFrom {
		args = append(args, nullTime(update.PeriodFrom))
		optionalSetClause += fmt.Sprintf(",period_from=$%d", len(args))
	}
	if update.SetPeriodTo {
		args = append(args, nullTime(update.PeriodTo))
		optionalSetClause += fmt.Sprintf(",period_to=$%d", len(args))
	}
	if update.SetSiteID {
		args = append(args, optionalUUIDArg(update.SiteID))
		optionalSetClause += fmt.Sprintf(",site_id=$%d", len(args))
	}
	args = append(args, orgID)
	updateSQL := `UPDATE expenses.expenses SET title=$2,entered_amount=$3,amount_minor_units=$4,quantity=$5,quantity_unit=$6,notes=$7,purchase_at=$8` + optionalSetClause + `,updated_at=now() WHERE id=$1 AND org_id=` + fmt.Sprintf("$%d", len(args))
	if _, err := tx.ExecContext(ctx, updateSQL, args...); err != nil {
		return err
	}
	if update.SetExtras {
		extras, err := encodeExpenseExtras(update.Extras)
		if err != nil {
			return err
		}
		if err := sqlcgen.New(tx).UpdateExpenseExtras(ctx, sqlcgen.UpdateExpenseExtrasParams{ID: update.ID, OrgID: orgID, Extras: extras}); err != nil {
			return err
		}
	}
	queries := sqlcgen.New(tx)
	if update.SetLines {
		linked, err := receiveLinkedTx(ctx, tx, orgID, update.ID)
		if err != nil {
			return err
		}
		if linked {
			return ErrExpenseReceiveLinked
		}
		dropped, err := replaceExpenseLinesTracked(ctx, queries, orgID, update.ID, update.Lines)
		if err != nil {
			return err
		}
		*droppedLines = dropped
	}
	if update.SetAllocations {
		if err := replaceEntryLevelAllocations(ctx, queries, orgID, update.ID, update.Allocations); err != nil {
			return err
		}
	}
	return nil
}

// ExportExpenses opens the filtered export stream. The rows are read in keyset
// batches inside one read-only REPEATABLE READ transaction, so every batch sees
// the same snapshot. The first batch is read here, so a query error fails the
// request before any byte is sent. The stream then reads one row at a time
// under socket backpressure and aborts chunked transmission on a read error, so
// a partial CSV cannot end successfully.
func (s *PostgresStore) ExportExpenses(ctx context.Context, query ExpenseExportQuery) (io.ReadCloser, error) {
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, err
	}
	stream := &expenseCSVStream{
		tx:            tx,
		queries:       sqlcgen.New(tx),
		params:        query.params(tenancy.MustOrg(ctx)),
		ctx:           ctx,
		today:         todayTehran(time.Now()),
		unmaskPayroll: canUnmaskPayrollContext(ctx),
	}
	if err := stream.loadBatch(); err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	return stream, nil
}

// RecordPayment adds a payment to the expense ledger.
//
// The idempotency key is resolved before the balance check so a retried request
// returns the payment that already succeeded even when the expense is now full.
// A key owned by another expense is a conflict, never a replay. Otherwise the
// expense row is locked, the voided-excluded sum is read, and the insert commits
// only when the sum still fits under the total; the balance check repeats the
// key lookup inside the lock so a duplicate that waited while the first request
// committed still returns that payment instead of an overpayment. Concurrent
// callers therefore serialize on the expense row and cannot overpay it.
func (s *PostgresStore) RecordPayment(ctx context.Context, in PaymentRecord) (Payment, error) {
	orgID := tenancy.MustOrg(ctx)
	requestHash := paymentRequestHash(in.ExpenseID, in.EnteredAmount, in.AmountMinorUnits, in.Method, textOrEmpty(in.SiteID))
	if in.IdempotencyKey != "" {
		existing, err := paymentForExpense(ctx, s.db, orgID, in.IdempotencyKey, in.ExpenseID)
		if err == nil {
			if err := checkReplayHash(existing, requestHash); err != nil {
				return Payment{}, err
			}
			return s.paymentWithName(ctx, existing)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return Payment{}, err
		}
	}

	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Payment{}, err
	}
	defer func() { _ = tx.Rollback() }()

	expenseUUID, err := uuid.Parse(in.ExpenseID)
	if err != nil {
		return Payment{}, errInvalidExpenseID
	}
	locked, err := sqlcgen.New(tx).LockOutExpenseForPayment(ctx, sqlcgen.LockOutExpenseForPaymentParams{OrgID: orgID, ID: expenseUUID})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Payment{}, ErrExpenseNotFound
		}
		return Payment{}, err
	}
	totalMinor, expenseSiteID, expenseAccountID, expenseCounterpartyID, recordStatus := locked.AmountMinorUnits, locked.SiteID, locked.AccountID, locked.CounterpartyPartyID, locked.RecordStatus
	if recordStatus == "draft" {
		return Payment{}, ErrExpenseNotFound
	}
	if recordStatus == "void" {
		return Payment{}, ErrExpenseVoided
	}
	if err := s.isPeriodClosed(ctx, orgID, in.PaidAt); err != nil {
		return Payment{}, err
	}
	paymentSiteID, err := nullableUUID(in.SiteID)
	if err != nil {
		return Payment{}, err
	}
	if in.SiteID == nil && expenseSiteID.Valid {
		paymentSiteID = expenseSiteID
	}
	paidMinor, err := sqlcgen.New(tx).SumActiveAllocationsForEntry(ctx, sqlcgen.SumActiveAllocationsForEntryParams{OrgID: orgID, EntryID: expenseUUID})
	if err != nil {
		return Payment{}, err
	}
	var overpayment *OverpaymentError
	if err := checkPaymentFits(totalMinor, paidMinor, in.AmountMinorUnits); err != nil {
		// The pre-check can miss a concurrent duplicate that committed while this
		// request waited for the lock. Resolve the key against the locked state
		// before reporting an overpayment.
		if errors.As(err, &overpayment) && in.IdempotencyKey != "" {
			existing, keyErr := paymentForExpense(ctx, tx, orgID, in.IdempotencyKey, in.ExpenseID)
			if keyErr == nil {
				if hashErr := checkReplayHash(existing, requestHash); hashErr != nil {
					return Payment{}, hashErr
				}
				if commitErr := tx.Commit(); commitErr != nil {
					return Payment{}, commitErr
				}
				return s.paymentWithName(ctx, existing)
			}
			if !errors.Is(keyErr, sql.ErrNoRows) {
				return Payment{}, keyErr
			}
		}
		return Payment{}, err
	}

	closedMethod, ok := LegacyPaymentMethodIn(in.Method)
	if !ok {
		closedMethod = in.Method
	}
	insertedUUID, err := sqlcgen.New(tx).InsertOutgoingPaymentIfNew(ctx, sqlcgen.InsertOutgoingPaymentIfNewParams{
		ID:                  uuid.New(),
		OrgID:               orgID,
		MoneyAccountID:      expenseAccountID,
		CounterpartyPartyID: expenseCounterpartyID,
		EnteredAmount:       in.EnteredAmount,
		AmountMinorUnits:    in.AmountMinorUnits,
		PaidAt:              in.PaidAt,
		Method:              closedMethod,
		Reference:           nullString(in.Reference),
		Note:                nullString(in.Note),
		RecordedBySubject:   in.ActorSubject,
		IdempotencyKey:      sql.NullString{String: in.IdempotencyKey, Valid: in.IdempotencyKey != ""},
		RequestHash:         sql.NullString{String: requestHash, Valid: true},
		SiteID:              paymentSiteID,
	})
	if errors.Is(err, sql.ErrNoRows) && in.IdempotencyKey != "" {
		// A concurrent request with the same key won the insert. Return its row
		// when it belongs to this expense; a key owned by another expense is a
		// conflict, never a cross-expense response. The lookup is scoped to the
		// organization, so a key held by another organization is a conflict
		// without reading that organization's payment.
		existing, findErr := paymentForExpense(ctx, tx, orgID, in.IdempotencyKey, in.ExpenseID)
		if errors.Is(findErr, sql.ErrNoRows) {
			return Payment{}, ErrIdempotencyKeyConflict
		}
		if findErr != nil {
			return Payment{}, findErr
		}
		if err := checkReplayHash(existing, requestHash); err != nil {
			return Payment{}, err
		}
		if err := tx.Commit(); err != nil {
			return Payment{}, err
		}
		return s.paymentWithName(ctx, existing)
	}
	if err != nil {
		return Payment{}, err
	}
	insertedID := insertedUUID.String()
	if err := sqlcgen.New(tx).InsertEntryPaymentAllocation(ctx, sqlcgen.InsertEntryPaymentAllocationParams{
		ID:                uuid.New(),
		OrgID:             orgID,
		PaymentID:         insertedUUID,
		EntryID:           expenseUUID,
		AmountMinorUnits:  in.AmountMinorUnits,
		RecordedBySubject: in.ActorSubject,
	}); err != nil {
		return Payment{}, err
	}
	payUUID := insertedUUID
	if _, err := s.snapshotRecordValuationsTx(ctx, tx, orgID, "payment", payUUID, in.AmountMinorUnits, in.PaidAt, 1); err != nil {
		return Payment{}, err
	}
	// The payment is not part of the editable snapshot, so the snapshot is
	// unchanged; the revision records the payment in its details and bumps the version.
	snapshot, err := expenseSnapshotTx(ctx, tx, orgID, expenseUUID)
	if err != nil {
		return Payment{}, err
	}
	if _, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           orgID,
		EntityID:        expenseUUID,
		Action:          revisions.ActionPaymentRecorded,
		Actor:           in.ActorSubject,
		Before:          snapshot,
		After:           snapshot,
		Details:         map[string]any{"payment_id": insertedID, "entered_amount": in.EnteredAmount, "amount_minor_units": in.AmountMinorUnits, "method": in.Method},
		RecordUnchanged: true,
	}); err != nil {
		return Payment{}, mapRecorderError(err)
	}
	payment := Payment{
		ID:                insertedID,
		ExpenseID:         in.ExpenseID,
		EnteredAmount:     in.EnteredAmount,
		AmountMinorUnits:  in.AmountMinorUnits,
		PaidAt:            in.PaidAt,
		Method:            in.Method,
		Reference:         in.Reference,
		RecordedBySubject: in.ActorSubject,
	}
	created, err := paymentCreatedEvent(orgID, payment)
	if err != nil {
		return Payment{}, err
	}
	succeeded, err := paymentSucceededEvent(orgID, payment)
	if err != nil {
		return Payment{}, err
	}
	if err := outbox.Insert(ctx, tx, PaymentCreatedSubject, created); err != nil {
		return Payment{}, err
	}
	if err := outbox.Insert(ctx, tx, PaymentSucceededSubject, succeeded); err != nil {
		return Payment{}, err
	}
	if expenseAccountID.Valid {
		if err := s.trySelfCloseReconciliationsTx(ctx, tx, orgID, expenseAccountID.UUID, in.PaidAt.UTC(), refs.Ref{
			Module: "finance", Type: "payment", ID: payUUID, Version: 1,
		}, in.ActorSubject); err != nil {
			return Payment{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Payment{}, err
	}
	return s.paymentForEntry(ctx, insertedID, in.ExpenseID)
}

// Payment lifecycle subjects from ADR-048. `expenses.payment.recorded` and
// `expenses.payment.voided` are withdrawn and must not be published: an expense
// is not a payment.
const (
	PaymentCreatedSubject   = "payments.payment.created"
	PaymentSucceededSubject = "payments.payment.succeeded"
	PaymentFailedSubject    = "payments.payment.failed"
	PaymentRefundedSubject  = "payments.payment.refunded"

	paymentEventSource  = "falak"
	paymentEventVersion = "1"
	// paymentCurrency is the only currency the expenses ledger records.
	paymentCurrency = "IRR"
)

// The payload types are the complete version 1 contract. A key is added only
// by the contract's versioning rule, never silently.
type (
	paymentCreatedPayload struct {
		PaymentID string `json:"payment_id"`
		OrgID     string `json:"org_id"`
		Amount    string `json:"amount"`
		Currency  string `json:"currency"`
		Method    string `json:"method"`
	}
	paymentSucceededPayload struct {
		PaymentID   string    `json:"payment_id"`
		OrgID       string    `json:"org_id"`
		ProviderRef string    `json:"provider_ref"`
		PaidAt      time.Time `json:"paid_at"`
	}
	paymentFailedPayload struct {
		PaymentID  string `json:"payment_id"`
		OrgID      string `json:"org_id"`
		ReasonCode string `json:"reason_code"`
	}
	paymentRefundedPayload struct {
		PaymentID string `json:"payment_id"`
		OrgID     string `json:"org_id"`
		RefundID  string `json:"refund_id"`
		Amount    string `json:"amount"`
	}
)

// paymentCreatedEvent is the fact that the payment row exists.
func paymentCreatedEvent(orgID uuid.UUID, payment Payment) (messagebus.Envelope, error) {
	return paymentEnvelope(PaymentCreatedSubject, payment.ID, paymentCreatedPayload{
		PaymentID: payment.ID,
		OrgID:     orgID.String(),
		Amount:    payment.AmountMinorUnits,
		Currency:  paymentCurrency,
		Method:    payment.Method,
	})
}

// paymentSucceededEvent is the fact that the payment was confirmed. Falak
// records confirmed expenses, so a recorded payment has already succeeded.
func paymentSucceededEvent(orgID uuid.UUID, payment Payment) (messagebus.Envelope, error) {
	var providerRef string
	if payment.Reference != nil {
		providerRef = *payment.Reference
	}
	return paymentEnvelope(PaymentSucceededSubject, payment.ID, paymentSucceededPayload{
		PaymentID:   payment.ID,
		OrgID:       orgID.String(),
		ProviderRef: providerRef,
		PaidAt:      payment.PaidAt.UTC(),
	})
}

// paymentFailedEvent reports a declined or timed-out payment. No Falak path
// records a failure yet; the constructor keeps the lifecycle contract complete.
func paymentFailedEvent(orgID uuid.UUID, paymentID, reasonCode string) (messagebus.Envelope, error) {
	return paymentEnvelope(PaymentFailedSubject, paymentID, paymentFailedPayload{
		PaymentID:  paymentID,
		OrgID:      orgID.String(),
		ReasonCode: reasonCode,
	})
}

// paymentRefundedEvent reports a settled refund. Voiding a payment refunds its
// full amount, and the refund id is the voided payment's own id.
func paymentRefundedEvent(orgID uuid.UUID, paymentID, refundID, amount string) (messagebus.Envelope, error) {
	return paymentEnvelope(PaymentRefundedSubject, paymentID, paymentRefundedPayload{
		PaymentID: paymentID,
		OrgID:     orgID.String(),
		RefundID:  refundID,
		Amount:    amount,
	})
}

// paymentEnvelope assembles the ADR-048 envelope. The payment id is the
// correlation id so every event for one payment shares an ordering key, and
// the idempotency key stays stable across redelivery and re-emission.
func paymentEnvelope(subject, paymentID string, payload any) (messagebus.Envelope, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return messagebus.Envelope{}, err
	}
	env, err := messagebus.NewEnvelope(subject, data, paymentEventSource, paymentEventVersion)
	if err != nil {
		return messagebus.Envelope{}, err
	}
	env.CorrelationID = paymentID
	env.Metadata["idempotency_key"] = paymentID + ":" + subject
	return env, nil
}

// VoidPayment marks one payment as voided and appends a payment_voided revision.
// The expense row is locked first so the version bump serializes with edits and
// other payments; the append-only trigger allows exactly one void per row. The
// update and the already-voided probe are scoped to the caller's organization.
func (s *PostgresStore) VoidPayment(ctx context.Context, expenseID, paymentID, actor, reason string) (Payment, error) {
	orgID := tenancy.MustOrg(ctx)
	expenseUUID, err := uuid.Parse(expenseID)
	if err != nil {
		return Payment{}, errInvalidExpenseID
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Payment{}, err
	}
	defer func() { _ = tx.Rollback() }()
	locked, err := sqlcgen.New(tx).LockOutExpenseRecordStatusForUpdate(ctx, sqlcgen.LockOutExpenseRecordStatusForUpdateParams{OrgID: orgID, ID: expenseUUID})
	if err != nil {
		// A payment on a missing expense reads as a missing payment, as it always has.
		if errors.Is(err, sql.ErrNoRows) {
			return Payment{}, ErrPaymentNotFound
		}
		return Payment{}, err
	}
	recordStatus := locked
	if recordStatus == "draft" {
		return Payment{}, ErrPaymentNotFound
	}
	if recordStatus == "void" {
		return Payment{}, ErrExpenseVoided
	}

	// The update returns the fields the event needs, so the transaction never
	// reads through s.db while it holds a connection. Reading outside the
	// transaction here would deadlock a single-connection pool.
	paymentUUID, err := uuid.Parse(paymentID)
	if err != nil {
		return Payment{}, errInvalidPaymentID
	}
	q := sqlcgen.New(tx)
	loaded, err := q.LoadPaymentAllocationForVoid(ctx, sqlcgen.LoadPaymentAllocationForVoidParams{OrgID: orgID, ID: paymentUUID, EntryID: expenseUUID})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Payment{}, ErrPaymentNotFound
		}
		return Payment{}, err
	}
	paidAt := loaded.PaidAt
	moneyAccountID := loaded.MoneyAccountID
	if loaded.VoidedAt.Valid {
		return Payment{}, ErrPaymentAlreadyVoided
	}
	hasOther, err := q.PaymentHasOtherAllocations(ctx, sqlcgen.PaymentHasOtherAllocationsParams{OrgID: orgID, PaymentID: paymentUUID, EntryID: expenseUUID})
	if err != nil {
		return Payment{}, err
	}
	if hasOther {
		return Payment{}, ErrPaymentHasOtherAllocations
	}
	if err := s.isPeriodClosed(ctx, orgID, paidAt); err != nil {
		return Payment{}, err
	}
	voided, err := q.VoidExpensePayment(ctx, sqlcgen.VoidExpensePaymentParams{
		OrgID:           orgID,
		ID:              paymentUUID,
		VoidedBySubject: nullString(&actor),
		VoidReason:      nullString(&reason),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Payment{}, ErrPaymentAlreadyVoided
	}
	if err != nil {
		return Payment{}, err
	}
	voidedID, amountMinor := voided.ID.String(), voided.AmountMinorUnits
	snapshot, err := expenseSnapshotTx(ctx, tx, orgID, expenseUUID)
	if err != nil {
		return Payment{}, err
	}
	if _, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           orgID,
		EntityID:        expenseUUID,
		Action:          revisions.ActionPaymentVoided,
		Actor:           actor,
		Before:          snapshot,
		After:           snapshot,
		Details:         map[string]any{"payment_id": voidedID, "amount_minor_units": amountMinor, "reason": reason},
		RecordUnchanged: true,
	}); err != nil {
		return Payment{}, mapRecorderError(err)
	}
	refunded, err := paymentRefundedEvent(orgID, voidedID, voidedID, amountMinor)
	if err != nil {
		return Payment{}, err
	}
	if err := outbox.Insert(ctx, tx, PaymentRefundedSubject, refunded); err != nil {
		return Payment{}, err
	}
	if moneyAccountID.Valid {
		if payUUID, parseErr := uuid.Parse(voidedID); parseErr == nil {
			if err := s.trySelfCloseReconciliationsTx(ctx, tx, orgID, moneyAccountID.UUID, paidAt.UTC(), refs.Ref{
				Module: "finance", Type: "payment", ID: payUUID, Version: 1,
			}, actor); err != nil {
				return Payment{}, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return Payment{}, err
	}
	return s.paymentForEntry(ctx, voidedID, expenseID)
}

func (s *PostgresStore) paymentForEntry(ctx context.Context, id, expenseID string) (Payment, error) {
	paymentID, err := uuid.Parse(id)
	if err != nil {
		return Payment{}, ErrPaymentNotFound
	}
	expenseUUID, err := uuid.Parse(expenseID)
	if err != nil {
		return Payment{}, errInvalidExpenseID
	}
	row, err := sqlcgen.New(s.db).GetEntryPaymentByID(ctx, sqlcgen.GetEntryPaymentByIDParams{
		OrgID:   tenancy.MustOrg(ctx),
		ID:      paymentID,
		EntryID: expenseUUID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Payment{}, ErrPaymentNotFound
	}
	if err != nil {
		return Payment{}, err
	}
	return s.paymentWithName(ctx, paymentFromColumns(row.ID, row.EntryID, row.EnteredAmount, row.AmountMinorUnits, row.PaidAt, row.RecordedAt, row.Method, row.Reference, row.Note, row.RecordedBySubject, row.RecordedByName, row.VoidedAt, row.VoidedBySubject, row.VoidReason, row.RequestHash, row.SiteID))
}

// paymentWithName resolves the recorder's display name through the identity
// port. Callers must not hold a transaction: the port may use the same pool.
func (s *PostgresStore) paymentWithName(ctx context.Context, payment Payment) (Payment, error) {
	names, err := s.displayNames(ctx, []string{payment.RecordedBySubject})
	if err != nil {
		return Payment{}, err
	}
	payment.RecordedByName = names[payment.RecordedBySubject]
	if payUUID, parseErr := uuid.Parse(payment.ID); parseErr == nil {
		valsMap, err := s.loadCurrentValuationsMap(ctx, s.db, tenancy.MustOrg(ctx), "payment", []uuid.UUID{payUUID})
		if err != nil {
			return Payment{}, err
		}
		payment.Valuations = valsMap[payment.ID]
	}
	if payment.Valuations == nil {
		payment.Valuations = []Valuation{}
	}
	return payment, nil
}

// expenseFromByIDRow maps the row of GetExpenseByID to the expense read model
// and returns the storage object key of its first attachment.
func expenseFromByIDRow(row sqlcgen.GetExpenseByIDRow) (Expense, *string, error) {
	extras, err := decodeExpenseExtras(row.Extras)
	if err != nil {
		return Expense{}, nil, err
	}
	item := Expense{
		ID:                         row.ID.String(),
		Version:                    int(row.Version),
		RecordStatus:               row.RecordStatus,
		Title:                      optionalStringPointer(row.Title),
		CategoryID:                 row.CategoryID.UUID.String(),
		CategoryNameFA:             row.NameFa,
		CategoryNameEN:             row.NameEn,
		CurrencyCode:               row.CurrencyCode,
		CurrencyLabel:              "Rial",
		Denomination:               row.DenominationCode,
		EnteredAmount:              row.EnteredAmount,
		AmountMinorUnits:           row.AmountMinorUnits,
		DueOn:                      optionalNonEmptyString(row.DueOn),
		AccountID:                  optionalUUIDPointer(row.AccountID),
		AccountName:                accountDisplayName(row.HolderName, row.BankName, row.Label),
		ProviderID:                 optionalUUIDPointer(row.ProviderID),
		ProviderName:               optionalStringPointer(row.ProviderName),
		SiteID:                     optionalUUIDPointer(row.SiteID),
		PaidMinorUnits:             row.PaidMinorUnits,
		PayableReductionMinorUnits: row.PayableReductionMinorUnits,
		Quantity:                   optionalNonEmptyString(row.Quantity),
		QuantityUnit:               optionalStringPointer(row.QuantityUnit),
		Notes:                      optionalStringPointer(row.Notes),
		Extras:                     extras,
		PurchaseAt:                 row.PurchaseAt.Time,
		UploaderSubject:            row.UploaderSubject,
		OriginalFilename:           optionalStringPointer(row.FirstFilename),
		MediaType:                  optionalStringPointer(row.FirstMediaType),
		FileSize:                   optionalInt64Pointer(row.FirstSizeBytes),
		AttachmentCount:            int(row.AttachmentCount),
		HasReceipt:                 row.HasReceipt,
		CreatedAt:                  row.CreatedAt,
		VoidedAt:                   optionalTimePointer(row.VoidedAt),
		VoidedBySubject:            optionalStringPointer(row.VoidedBySubject),
		VoidReason:                 optionalStringPointer(row.VoidReason),
		sourceModule:               row.SourceModule,
	}
	return item, optionalStringPointer(row.FirstObjectKey), nil
}

// accountDisplayName is the account label of an expense read: holder and bank
// when both are set, otherwise the trimmed account label.
func accountDisplayName(holder, bank, label sql.NullString) *string {
	if hasNonBlank(holder) && hasNonBlank(bank) {
		name := holder.String + " — " + bank.String
		return &name
	}
	if !hasNonBlank(label) {
		return nil
	}
	name := strings.Trim(label.String, " ")
	return &name
}

func hasNonBlank(value sql.NullString) bool {
	return value.Valid && strings.Trim(value.String, " ") != ""
}

// optionalNonEmptyString maps the empty string a COALESCE default yields for a
// NULL column back to an absent value.
func optionalNonEmptyString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func scanExpense(scanner interface{ Scan(...any) error }) (Expense, *string, error) {
	var item Expense
	var objectKey *string
	var extras json.RawMessage
	var accountID, accountName, providerID, providerName, siteID, voidedBy, voidReason sql.NullString
	var voidedAt sql.NullTime
	err := scanner.Scan(&item.ID, &item.Title, &item.CategoryID, &item.CategoryNameFA, &item.CategoryNameEN, &item.CurrencyCode, &item.Denomination, &item.EnteredAmount, &item.AmountMinorUnits, &item.Quantity, &item.QuantityUnit, &item.Notes, &item.PurchaseAt, &item.UploaderSubject, &item.UploaderName, &item.OriginalFilename, &item.MediaType, &item.FileSize, &item.CreatedAt, &objectKey, &item.DueOn, &item.PaidMinorUnits, &extras, &accountID, &accountName, &providerID, &providerName, &item.Version, &item.RecordStatus, &siteID, &voidedAt, &voidedBy, &voidReason, &item.AttachmentCount, &item.HasReceipt, &item.sourceModule, &item.PayableReductionMinorUnits)
	if err != nil {
		return item, objectKey, err
	}
	item.AccountID = optionalStringPointer(accountID)
	item.AccountName = optionalStringPointer(accountName)
	item.ProviderID = optionalStringPointer(providerID)
	item.ProviderName = optionalStringPointer(providerName)
	item.SiteID = optionalStringPointer(siteID)
	if voidedAt.Valid {
		t := voidedAt.Time.UTC()
		item.VoidedAt = &t
	}
	item.VoidedBySubject = optionalStringPointer(voidedBy)
	item.VoidReason = optionalStringPointer(voidReason)
	item.Extras, err = decodeExpenseExtras(extras)
	item.CurrencyLabel = "Rial"
	return item, objectKey, err
}

// loadExpense is the full read model: derived amounts plus the payment ledger,
// oldest payment first. It returns the storage object key alongside the
// expense, and sql.ErrNoRows when the expense does not exist in the caller's
// organization.
func loadExpense(ctx context.Context, db *sql.DB, id string) (Expense, *string, error) {
	expenseID, err := uuid.Parse(id)
	if err != nil {
		return Expense{}, nil, errInvalidExpenseID
	}
	orgID := tenancy.MustOrg(ctx)
	row, err := sqlcgen.New(db).GetExpenseByID(ctx, sqlcgen.GetExpenseByIDParams{OrgID: orgID, ID: expenseID})
	if err != nil {
		return Expense{}, nil, err
	}
	item, key, err := expenseFromByIDRow(row)
	if err != nil {
		return Expense{}, nil, err
	}
	deriveExpense(&item, time.Now())
	payments, err := loadPayments(ctx, db, item.ID)
	if err != nil {
		return Expense{}, nil, err
	}
	item.Payments = payments
	lines, hasEntryLevelAllocations, err := loadExpenseLinesAndEntryAllocFlag(ctx, db, item.ID)
	if err != nil {
		return Expense{}, nil, err
	}
	item.Lines = lines
	item.hasEntryLevelAllocations = hasEntryLevelAllocations
	attachments, err := loadOwnerAttachments(ctx, db, orgID, item.ID)
	if err != nil {
		return Expense{}, nil, err
	}
	item.Attachments = attachments
	return item, key, nil
}

func (s *PostgresStore) insertLegacyInitialPaymentTx(
	ctx context.Context,
	tx *sql.Tx,
	orgID uuid.UUID,
	expenseID uuid.UUID,
	siteID uuid.NullUUID,
	accountID uuid.NullUUID,
	counterpartyID uuid.NullUUID,
	actor string,
	enteredAmount string,
	amountMinorUnits string,
	paidAt time.Time,
	rawMethod string,
	direction string,
) error {
	if err := s.isPeriodClosed(ctx, orgID, paidAt); err != nil {
		return err
	}
	closedMethod, ok := LegacyPaymentMethodIn(rawMethod)
	if !ok {
		closedMethod = rawMethod
	}
	paymentID := uuid.New()
	q := sqlcgen.New(tx)
	if err := q.InsertInitialExpensePayment(ctx, sqlcgen.InsertInitialExpensePaymentParams{
		ID:                  paymentID,
		OrgID:               orgID,
		Direction:           direction,
		MoneyAccountID:      accountID,
		CounterpartyPartyID: counterpartyID,
		EnteredAmount:       enteredAmount,
		AmountMinorUnits:    amountMinorUnits,
		PaidAt:              paidAt.UTC(),
		Method:              closedMethod,
		RecordedBySubject:   actor,
		SiteID:              siteID,
	}); err != nil {
		return err
	}
	if err := q.InsertEntryPaymentAllocation(ctx, sqlcgen.InsertEntryPaymentAllocationParams{
		ID:                uuid.New(),
		OrgID:             orgID,
		PaymentID:         paymentID,
		EntryID:           expenseID,
		AmountMinorUnits:  amountMinorUnits,
		RecordedBySubject: actor,
	}); err != nil {
		return err
	}
	_, err := s.snapshotRecordValuationsTx(ctx, tx, orgID, "payment", paymentID, amountMinorUnits, paidAt.UTC(), 1)
	return err
}

func loadPayments(ctx context.Context, db *sql.DB, expenseID string) ([]Payment, error) {
	expenseUUID, err := uuid.Parse(expenseID)
	if err != nil {
		return nil, errInvalidExpenseID
	}
	rows, err := sqlcgen.New(db).ListPaymentsForExpense(ctx, sqlcgen.ListPaymentsForExpenseParams{OrgID: tenancy.MustOrg(ctx), EntryID: expenseUUID})
	if err != nil {
		return nil, err
	}
	payments := make([]Payment, 0, len(rows))
	for _, row := range rows {
		payments = append(payments, paymentFromColumns(row.ID, row.EntryID, row.EnteredAmount, row.AmountMinorUnits, row.PaidAt, row.RecordedAt, row.Method, row.Reference, row.Note, row.RecordedBySubject, row.RecordedByName, row.VoidedAt, row.VoidedBySubject, row.VoidReason, row.RequestHash, row.SiteID))
	}
	return payments, nil
}

// paymentForExpense resolves an idempotency key for this expense. A key owned by
// another expense (or by a multi-allocation/unallocated payment) is a conflict:
// returning that row under this expense's path would leak a payment across expenses.
// The same read serves the pre-check on *sql.DB and the in-transaction lookups on *sql.Tx.
func paymentForExpense(ctx context.Context, db sqlcgen.DBTX, orgID uuid.UUID, key, expenseID string) (Payment, error) {
	rows, err := sqlcgen.New(db).ListPaymentsByIdempotencyKey(ctx, sqlcgen.ListPaymentsByIdempotencyKeyParams{
		OrgID:          orgID,
		IdempotencyKey: sql.NullString{String: key, Valid: true},
	})
	if err != nil {
		return Payment{}, err
	}
	found := make([]Payment, 0, len(rows))
	for _, row := range rows {
		found = append(found, paymentFromColumns(row.ID, row.EntryID, row.EnteredAmount, row.AmountMinorUnits, row.PaidAt, row.RecordedAt, row.Method, row.Reference, row.Note, row.RecordedBySubject, row.RecordedByName, row.VoidedAt, row.VoidedBySubject, row.VoidReason, row.RequestHash, row.SiteID))
	}
	if len(found) == 0 {
		return Payment{}, sql.ErrNoRows
	}
	if len(found) > 1 || found[0].ExpenseID != expenseID {
		return Payment{}, ErrIdempotencyKeyConflict
	}
	return found[0], nil
}

// checkReplayHash refuses a replay whose key was used for a different payment.
// A stored payment with no request hash predates the idempotency columns and
// keeps the replay it always had.
func checkReplayHash(existing Payment, requestHash string) error {
	if existing.RequestHash != "" && existing.RequestHash != requestHash {
		return ErrIdempotencyKeyConflict
	}
	return nil
}

// paymentFromColumns maps the columns of the payment reads in expense_reads.sql.
func paymentFromColumns(
	id uuid.UUID,
	entryID, enteredAmount, amountMinorUnits string,
	paidAt, recordedAt time.Time,
	method string,
	reference, note sql.NullString,
	recordedBySubject, recordedByName string,
	voidedAt sql.NullTime,
	voidedBySubject, voidReason sql.NullString,
	requestHash string,
	siteID uuid.NullUUID,
) Payment {
	return Payment{
		ID:                id.String(),
		ExpenseID:         entryID,
		SiteID:            optionalUUIDPointer(siteID),
		EnteredAmount:     enteredAmount,
		AmountMinorUnits:  amountMinorUnits,
		PaidAt:            paidAt,
		RecordedAt:        recordedAt,
		Method:            method,
		Reference:         optionalStringPointer(reference),
		Note:              optionalStringPointer(note),
		RecordedBySubject: recordedBySubject,
		RecordedByName:    recordedByName,
		VoidedAt:          optionalTimePointer(voidedAt),
		VoidedBySubject:   optionalStringPointer(voidedBySubject),
		VoidReason:        optionalStringPointer(voidReason),
		RequestHash:       requestHash,
	}
}

// nullableOrg adapts the resolved organization to the now NOT NULL org_id
// column. The name is kept so the call sites read the same across the expand
// and contract steps.
func nullableOrg(orgID uuid.UUID) uuid.UUID {
	return orgID
}

// loadExpenseLines reads the relational line items (and any per-line site
// allocations) for one entry or expense.
func loadExpenseLines(ctx context.Context, db sqlcgen.DBTX, expenseID string) ([]ExpenseLine, error) {
	lines, _, err := loadExpenseLinesAndEntryAllocFlag(ctx, db, expenseID)
	return lines, err
}

func loadExpenseLinesAndEntryAllocFlag(ctx context.Context, db sqlcgen.DBTX, expenseID string) ([]ExpenseLine, bool, error) {
	id, err := uuid.Parse(expenseID)
	if err != nil {
		return nil, false, err
	}
	orgID := tenancy.MustOrg(ctx)
	q := sqlcgen.New(db)
	rows, err := q.ListExpenseLines(ctx, sqlcgen.ListExpenseLinesParams{
		OrgID: orgID, ExpenseID: id,
	})
	if err != nil {
		return nil, false, err
	}
	allocRows, err := q.ListEntryAllocations(ctx, sqlcgen.ListEntryAllocationsParams{
		OrgID: orgID, EntryID: id,
	})
	if err != nil {
		return nil, false, err
	}
	hasEntryLevelAllocations := false
	lineAllocs := make(map[string][]EntryAllocation)
	for _, a := range allocRows {
		if !a.LineID.Valid {
			hasEntryLevelAllocations = true
			continue
		}
		lineAllocs[a.LineID.UUID.String()] = append(lineAllocs[a.LineID.UUID.String()], EntryAllocation{
			ID:          a.ID.String(),
			SiteID:      a.SiteID.String(),
			BasisPoints: int(a.BasisPoints),
		})
	}
	lines := make([]ExpenseLine, 0, len(rows))
	for _, row := range rows {
		quantity, err := strconv.ParseFloat(row.Quantity, 64)
		if err != nil {
			return nil, false, err
		}
		unitPrice, err := strconv.ParseFloat(row.UnitPrice, 64)
		if err != nil {
			return nil, false, err
		}
		totalPrice, err := strconv.ParseFloat(row.TotalPrice, 64)
		if err != nil {
			return nil, false, err
		}
		extras, err := decodeExpenseExtras(row.Extras)
		if err != nil {
			return nil, false, err
		}
		line := ExpenseLine{
			ID: row.ID.String(), ExpenseID: row.ExpenseID.String(), Description: row.Description,
			Quantity: quantity, UnitPrice: unitPrice, TotalPrice: totalPrice, Extras: extras,
			Allocations: lineAllocs[row.ID.String()],
		}
		if row.ItemID.Valid {
			itemID := row.ItemID.UUID.String()
			line.ItemID = &itemID
		}
		if row.CategoryID.Valid {
			catID := row.CategoryID.UUID.String()
			line.CategoryID = &catID
		}
		if row.SiteID.Valid {
			siteID := row.SiteID.UUID.String()
			line.SiteID = &siteID
		}
		registerAsAsset := row.RegisterAsAsset
		line.RegisterAsAsset = &registerAsAsset
		line.AssetSplit = row.AssetSplit
		if row.AssetID.Valid {
			assetID := row.AssetID.UUID.String()
			line.AssetID = &assetID
		}
		lines = append(lines, line)
	}
	return lines, hasEntryLevelAllocations, nil
}

// replaceExpenseLinesTracked replaces the lines like replaceExpenseLines and returns the
// ids of the stored lines that the new set drops (#676). Their discrepancy records are
// closed after the commit.
func replaceExpenseLinesTracked(ctx context.Context, queries *sqlcgen.Queries, orgID, expenseID uuid.UUID, lines []ExpenseLine) ([]uuid.UUID, error) {
	stored, err := queries.ListExpenseLines(ctx, sqlcgen.ListExpenseLinesParams{OrgID: orgID, ExpenseID: expenseID})
	if err != nil {
		return nil, err
	}
	storedIDs := make([]uuid.UUID, 0, len(stored))
	for _, row := range stored {
		storedIDs = append(storedIDs, row.ID)
	}
	if err := replaceExpenseLines(ctx, queries, orgID, expenseID, lines); err != nil {
		return nil, err
	}
	return droppedLineIDs(storedIDs, lines), nil
}

// droppedLineIDs returns the stored line ids that lines does not keep. A line keeps its
// id when the client sends it; a line sent without one gets a new id, so the stored one
// it replaces is dropped.
func droppedLineIDs(stored []uuid.UUID, lines []ExpenseLine) []uuid.UUID {
	kept := make(map[uuid.UUID]struct{}, len(lines))
	for _, line := range lines {
		if id, err := uuid.Parse(strings.TrimSpace(line.ID)); err == nil {
			kept[id] = struct{}{}
		}
	}
	var dropped []uuid.UUID
	for _, id := range stored {
		if _, ok := kept[id]; !ok {
			dropped = append(dropped, id)
		}
	}
	return dropped
}

// replaceExpenseLines writes the complete line set (and each line's
// allocations) for an entry or expense inside the caller's transaction.
func replaceExpenseLines(ctx context.Context, queries *sqlcgen.Queries, orgID, expenseID uuid.UUID, lines []ExpenseLine) error {
	if err := queries.DeleteExpenseLines(ctx, sqlcgen.DeleteExpenseLinesParams{OrgID: orgID, ExpenseID: expenseID}); err != nil {
		return err
	}
	for i := range lines {
		line := lines[i]
		itemID, err := parseNullUUID(line.ItemID, "expense line item_id must be a UUID")
		if err != nil {
			return err
		}
		categoryID, err := parseNullUUID(line.CategoryID, "expense line category_id must be a UUID")
		if err != nil {
			return err
		}
		siteID, err := parseNullUUID(line.SiteID, "expense line site_id must be a UUID")
		if err != nil {
			return err
		}
		extras, err := encodeExpenseExtras(line.Extras)
		if err != nil {
			return err
		}
		lineID := line.ID
		if lineID == "" {
			lineID = uuid.NewString()
		}
		id, err := uuid.Parse(lineID)
		if err != nil {
			return fmt.Errorf("expense line id must be a UUID: %w", err)
		}
		// The stored id is written back so the caller can name the line (asset events).
		lines[i].ID = id.String()
		total := lineTotal(line)
		if err := queries.InsertExpenseLine(ctx, sqlcgen.InsertExpenseLineParams{
			ID: id, OrgID: orgID, ExpenseID: expenseID,
			ItemID: itemID, CategoryID: categoryID, SiteID: siteID,
			Description:     line.Description,
			Quantity:        formatNumeric(line.Quantity),
			UnitPrice:       formatNumeric(line.UnitPrice),
			TotalPrice:      formatNumeric(total),
			Extras:          extras,
			RegisterAsAsset: line.RegisterAsAsset != nil && *line.RegisterAsAsset,
			AssetSplit:      assetSplitOrDefault(line.AssetSplit),
			AssetID:         assetIDNullUUID(line.AssetID),
		}); err != nil {
			return err
		}
		for _, alloc := range line.Allocations {
			allocSite, err := uuid.Parse(strings.TrimSpace(alloc.SiteID))
			if err != nil {
				return fmt.Errorf("allocation site_id must be a UUID: %w", err)
			}
			allocID := uuid.New()
			if strings.TrimSpace(alloc.ID) != "" {
				if parsed, err := uuid.Parse(alloc.ID); err == nil {
					allocID = parsed
				}
			}
			if err := queries.InsertEntryAllocation(ctx, sqlcgen.InsertEntryAllocationParams{
				ID: allocID, OrgID: orgID, EntryID: expenseID,
				LineID: uuid.NullUUID{UUID: id, Valid: true}, SiteID: allocSite, BasisPoints: int32(alloc.BasisPoints),
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

func parseNullUUID(raw *string, errMsg string) (uuid.NullUUID, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return uuid.NullUUID{}, nil
	}
	parsed, err := uuid.Parse(strings.TrimSpace(*raw))
	if err != nil {
		return uuid.NullUUID{}, fmt.Errorf("%s: %w", errMsg, err)
	}
	return uuid.NullUUID{UUID: parsed, Valid: true}, nil
}

func encodeExpenseExtras(extras map[string]any) (json.RawMessage, error) {
	if extras == nil {
		return json.RawMessage(`{}`), nil
	}
	encoded, err := json.Marshal(extras)
	if err != nil {
		return nil, err
	}
	return encoded, nil
}

func decodeExpenseExtras(raw json.RawMessage) (map[string]any, error) {
	if len(raw) == 0 {
		return map[string]any{}, nil
	}
	var extras map[string]any
	if err := json.Unmarshal(raw, &extras); err != nil {
		return nil, fmt.Errorf("decode expense extras: %w", err)
	}
	if extras == nil {
		extras = map[string]any{}
	}
	return extras, nil
}

func formatNumeric(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

// nullableKey stores no idempotency key as NULL: NULL is the absence of a key,
// and a unique index does not collide on NULLs.
func nullString(value *string) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *value, Valid: true}
}

// nullableUUID maps an absent or empty optional id to NULL and parses any other
// value. The HTTP layer validates ids before the store sees them.
func nullableUUID(value *string) (uuid.NullUUID, error) {
	if value == nil || *value == "" {
		return uuid.NullUUID{}, nil
	}
	parsed, err := uuid.Parse(*value)
	if err != nil {
		return uuid.NullUUID{}, err
	}
	return uuid.NullUUID{UUID: parsed, Valid: true}, nil
}

// optionalUUIDArg is the SQL argument for a nullable uuid column: nil binds NULL.
func optionalUUIDArg(value *uuid.UUID) any {
	if value == nil {
		return nil
	}
	return value.String()
}

func nullTime(value *time.Time) sql.NullTime {
	if value == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *value, Valid: true}
}

// expenseExportBatchSize bounds how many export rows are held in memory at once.
// It is a variable so a test can force small pages.
var expenseExportBatchSize = 500

type expenseCSVStream struct {
	tx            *sql.Tx
	queries       *sqlcgen.Queries
	params        sqlcgen.ListExpensesForExportParams
	batch         []sqlcgen.ListExpensesForExportRow
	next          int
	exhausted     bool
	ctx           context.Context
	today         string
	unmaskPayroll bool
	buffer        bytes.Buffer
	headerSent    bool
	complete      bool
	failed        bool
}

// loadBatch reads the next keyset page and moves the cursor past its last row.
func (s *expenseCSVStream) loadBatch() error {
	rows, err := s.queries.ListExpensesForExport(s.ctx, s.params)
	if err != nil {
		return err
	}
	s.batch, s.next = rows, 0
	if len(rows) < int(s.params.BatchSize) {
		s.exhausted = true
	}
	if len(rows) > 0 {
		last := rows[len(rows)-1]
		s.params.AfterPurchaseAt = sql.NullTime{Time: last.PurchaseAt.Time, Valid: last.PurchaseAt.Valid}
		s.params.AfterID = uuid.NullUUID{UUID: last.ID, Valid: true}
	}
	return nil
}

// nextRow returns the next export row, loading the following batch when the
// current one is spent. ok is false once the snapshot has no rows left.
func (s *expenseCSVStream) nextRow() (row sqlcgen.ListExpensesForExportRow, ok bool, err error) {
	if s.next >= len(s.batch) {
		if s.exhausted {
			return row, false, nil
		}
		if err := s.loadBatch(); err != nil {
			return row, false, err
		}
		if len(s.batch) == 0 {
			return row, false, nil
		}
	}
	row = s.batch[s.next]
	s.next++
	return row, true, nil
}

func (s *expenseCSVStream) Close() error {
	if !s.complete && !s.failed {
		_, _ = s.fail(io.ErrUnexpectedEOF)
	}
	err := s.tx.Rollback()
	if err != nil && !errors.Is(err, sql.ErrTxDone) && !s.failed {
		_, _ = s.fail(err)
		return err
	}
	return nil
}

func (s *expenseCSVStream) fail(err error) (int, error) {
	s.failed = true
	orbit.Logger().ErrorContext(s.ctx, "expense CSV stream incomplete",
		"correlation_id", observability.RequestID(s.ctx), "error", err)
	return 0, fmt.Errorf("expense CSV stream incomplete: %w", err)
}

func (s *expenseCSVStream) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if s.buffer.Len() > 0 {
		return s.buffer.Read(p)
	}
	var record []string
	if !s.headerSent {
		s.headerSent = true
		record = []string{"id", "title", "category", "currency", "denomination", "entered_amount", "amount_minor_units", "quantity", "quantity_unit", "notes", "purchase_at_utc", "uploader_subject", "filename", "due_on", "paid_toman", "remaining_toman", "status"}
	} else {
		row, ok, err := s.nextRow()
		if err != nil {
			return s.fail(err)
		}
		if !ok {
			s.complete = true
			return 0, io.EOF
		}
		id := row.ID.String()
		title, category, currency, denomination := row.Title, row.NameEn, row.CurrencyCode, row.DenominationCode
		amount, minor, quantity, unit, notes := row.EnteredAmount, row.AmountMinorUnits, row.Quantity, row.QuantityUnit, row.Notes
		at, subject, filename, dueOn := row.PurchaseAt.Time, row.UploaderSubject, row.Filename, row.DueOn
		paidMinor, sourceModule, reduction := row.PaidMinorUnits, row.SourceModule, row.PayableReductionMinorUnits
		extrasRaw := row.Extras
		// One derivation path for list, get, and CSV: the expense's totals come
		// from the same rules, not a second SQL expression.
		item := Expense{AmountMinorUnits: minor, PaidMinorUnits: paidMinor, PayableReductionMinorUnits: reduction}
		if dueOn != "" {
			item.DueOn = &dueOn
		}
		deriveExpenseForDay(&item, s.today)
		paidOut, remainingOut := item.PaidEnteredAmount, item.RemainingEnteredAmount
		if !s.unmaskPayroll {
			extrasMap, _ := decodeExpenseExtras(extrasRaw)
			if isPayrollSourceAndExtras(sourceModule, extrasMap) {
				title = revisions.RedactedPlaceholder
				amount = revisions.RedactedPlaceholder
				minor = revisions.RedactedPlaceholder
				quantity = ""
				notes = revisions.RedactedPlaceholder
				filename = ""
				paidOut = revisions.RedactedPlaceholder
				remainingOut = revisions.RedactedPlaceholder
			}
		}
		record = []string{id, title, category, currency, denomination, amount, minor, quantity, unit, notes, at.UTC().Format(time.RFC3339), subject, filename, dueOn, paidOut, remainingOut, item.Status}
		for i := range record {
			record[i] = spreadsheetSafe(record[i])
		}
	}
	w := csv.NewWriter(&s.buffer)
	if err := w.Write(record); err != nil {
		return s.fail(err)
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return s.fail(err)
	}
	return s.buffer.Read(p)
}

// nullableText maps a nil or blank optional value to NULL. The HTTP layer
// trims values first, so a blank string means the caller cleared the field.
func nullableText(value *string) sql.NullString {
	if value == nil || strings.TrimSpace(*value) == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: strings.TrimSpace(*value), Valid: true}
}

func optionalStringPointer(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	text := value.String
	return &text
}

func accountFromColumns(id uuid.UUID, holder string, subject sql.NullString, bank string, ref sql.NullString, active bool, created, updated time.Time) Account {
	return Account{
		ID: id.String(), HolderName: holder, HolderSubject: optionalStringPointer(subject),
		BankName: bank, AccountRef: optionalStringPointer(ref), IsActive: active,
		CreatedAt: created, UpdatedAt: updated,
	}
}

func providerFromColumns(id uuid.UUID, name string, description, phone sql.NullString, active bool, created, updated time.Time) Provider {
	return Provider{
		ID: id.String(), Name: name, Description: optionalStringPointer(description),
		Phone: optionalStringPointer(phone), IsActive: active, CreatedAt: created, UpdatedAt: updated,
	}
}

func (s *PostgresStore) Accounts(ctx context.Context, filter ReferenceListFilter) ([]Account, error) {
	rows, err := s.queries.ListAccounts(ctx, sqlcgen.ListAccountsParams{
		OrgID: tenancy.MustOrg(ctx), IncludeInactive: filter.IncludeInactive, Search: likeEscaped(filter.Search),
	})
	if err != nil {
		return nil, err
	}
	list := make([]Account, 0, len(rows))
	for _, row := range rows {
		list = append(list, accountFromColumns(row.ID, row.HolderName, row.HolderSubject, row.BankName, row.AccountRef, row.IsActive, row.CreatedAt, row.UpdatedAt))
	}
	return list, nil
}

func (s *PostgresStore) Account(ctx context.Context, id uuid.UUID) (Account, error) {
	row, err := s.queries.GetAccount(ctx, sqlcgen.GetAccountParams{OrgID: tenancy.MustOrg(ctx), ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return Account{}, ErrAccountNotFound
	}
	if err != nil {
		return Account{}, err
	}
	return accountFromColumns(row.ID, row.HolderName, row.HolderSubject, row.BankName, row.AccountRef, row.IsActive, row.CreatedAt, row.UpdatedAt), nil
}

func siteScopeQueryArgs(sites SiteScopeFilter) (bool, string) {
	if !sites.Restrict {
		return false, ""
	}
	parts := make([]string, 0, len(sites.SiteIDs))
	for _, id := range sites.SiteIDs {
		parts = append(parts, id.String())
	}
	return true, strings.Join(parts, ",")
}

func summaryScopeArgs(sites SiteScopeFilter) (restrict bool, csv string, ownerOnly bool, ownerSubject string) {
	if !sites.Restrict {
		return false, "", false, ""
	}
	if len(sites.SiteIDs) == 0 && (sites.OwnAllSites || len(sites.OwnSiteIDs) > 0) {
		if sites.OwnAllSites {
			return false, "", true, sites.OwnerSubject
		}
		r, c := siteScopeQueryArgs(SiteScopeFilter{Restrict: true, SiteIDs: sites.OwnSiteIDs})
		return r, c, true, sites.OwnerSubject
	}
	r, c := siteScopeQueryArgs(sites)
	return r, c, false, ""
}

// AccountSummary returns one account with the expense summary of every expense
// that names it within the caller's site scope. A missing account (or one in
// another organization) is ErrAccountNotFound.
func (s *PostgresStore) AccountSummary(ctx context.Context, id uuid.UUID, sites SiteScopeFilter) (AccountDetail, error) {
	account, err := s.Account(ctx, id)
	if err != nil {
		return AccountDetail{}, err
	}
	restrict, csv, ownerOnly, ownerSubject := summaryScopeArgs(sites)
	row, err := s.queries.AccountExpenseSummary(ctx, sqlcgen.AccountExpenseSummaryParams{
		OrgID:           tenancy.MustOrg(ctx),
		AccountID:       uuid.NullUUID{UUID: id, Valid: true},
		RestrictSites:   restrict,
		AllowedSitesCsv: csv,
		OwnerOnly:       ownerOnly,
		OwnerSubject:    ownerSubject,
	})
	if err != nil {
		return AccountDetail{}, err
	}
	summary, err := newExpenseSummary(int(row.ExpenseCount), int(row.UnpaidCount), row.TotalEnteredAmount, row.TotalMinorUnits, row.PaidMinorUnits, row.RemainingMinorUnits)
	if err != nil {
		return AccountDetail{}, err
	}
	return AccountDetail{Account: account, Summary: summary}, nil
}

func legacyAccountLabel(holderName, bankName string) string {
	label := strings.TrimSpace(holderName) + " — " + strings.TrimSpace(bankName)
	runes := []rune(label)
	if len(runes) > maxMoneyAccountLabel {
		return string(runes[:maxMoneyAccountLabel])
	}
	return label
}

func legacyCardNumber(ref *string) sql.NullString {
	if ref == nil {
		return sql.NullString{}
	}
	trimmed := strings.TrimSpace(*ref)
	if trimmed == "" || len([]rune(trimmed)) > maxMoneyAccountCard {
		return sql.NullString{}
	}
	return sql.NullString{String: trimmed, Valid: true}
}

func (s *PostgresStore) InsertAccount(ctx context.Context, input AccountInput) (Account, error) {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Account{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var holderPartyID uuid.NullUUID
	if s.parties != nil {
		partyID, err := s.parties.EnsureAccountHolderPartyTx(ctx, tx, input.HolderName, input.ActorSubject)
		if err != nil {
			return Account{}, err
		}
		if partyID != uuid.Nil {
			holderPartyID = uuid.NullUUID{UUID: partyID, Valid: true}
		}
	}

	accountID := uuid.New()
	label := legacyAccountLabel(input.HolderName, input.BankName)
	row, err := s.queries.WithTx(tx).InsertAccount(ctx, sqlcgen.InsertAccountParams{
		ID:            accountID,
		OrgID:         orgID,
		Label:         label,
		HolderName:    sql.NullString{String: input.HolderName, Valid: true},
		HolderSubject: nullableText(input.HolderSubject),
		HolderPartyID: holderPartyID,
		BankName:      sql.NullString{String: input.BankName, Valid: true},
		AccountRef:    nullableText(input.AccountRef),
		CardNumber:    legacyCardNumber(input.AccountRef),
		IsActive:      true,
	})
	if err != nil {
		return Account{}, err
	}

	createdMA, err := s.queries.WithTx(tx).GetMoneyAccount(ctx, sqlcgen.GetMoneyAccountParams{OrgID: orgID, ID: accountID})
	if err != nil {
		return Account{}, err
	}
	afterJSON, err := json.Marshal(moneyAccountFromColumns(
		createdMA.ID, createdMA.Kind, createdMA.Label, createdMA.Notes, createdMA.SiteID,
		createdMA.HolderPartyID, createdMA.Currency, createdMA.BankCode, createdMA.BankName,
		createdMA.AccountNumber, createdMA.Iban, createdMA.CardNumber, createdMA.IsTipBox,
		createdMA.LastReconciledAt, createdMA.LastReconciledDiffMinor, createdMA.IsActive,
		createdMA.CreatedAt, createdMA.UpdatedAt,
	))
	if err != nil {
		return Account{}, err
	}
	if err := s.queries.WithTx(tx).InsertMoneyAccountAudit(ctx, sqlcgen.InsertMoneyAccountAuditParams{
		OrgID:        orgID,
		ActorSubject: normalizeAuditActor(input.ActorSubject),
		Action:       "account.created",
		TargetID:     accountID,
		After:        sql.NullString{String: string(afterJSON), Valid: true},
	}); err != nil {
		return Account{}, err
	}
	if err := tx.Commit(); err != nil {
		return Account{}, err
	}
	return accountFromColumns(row.ID, row.HolderName, row.HolderSubject, row.BankName, row.AccountRef, row.IsActive, row.CreatedAt, row.UpdatedAt), nil
}

// UpdateAccount reads the row under a lock, applies the set fields, and
// writes the whole row back, so two partial updates cannot drop each other's
// fields.
func (s *PostgresStore) UpdateAccount(ctx context.Context, id uuid.UUID, patch AccountPatch) (Account, error) {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Account{}, err
	}
	defer func() { _ = tx.Rollback() }()
	queries := s.queries.WithTx(tx)
	current, err := queries.GetAccountForUpdate(ctx, sqlcgen.GetAccountForUpdateParams{OrgID: orgID, ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return Account{}, ErrAccountNotFound
	}
	if err != nil {
		return Account{}, err
	}
	beforeSnap := moneyAccountFromColumns(
		current.ID, current.Kind, current.Label, current.Notes, current.SiteID,
		current.HolderPartyID, current.Currency, current.BankCode, current.BankName,
		current.AccountNumber, current.Iban, current.CardNumber, current.IsTipBox,
		current.LastReconciledAt, current.LastReconciledDiffMinor, current.IsActive,
		current.CreatedAt, current.UpdatedAt,
	)

	holderName := current.HolderName
	if patch.HolderName != nil {
		holderName = sql.NullString{String: *patch.HolderName, Valid: true}
	}
	bankName := current.BankName
	if patch.BankName != nil {
		bankName = sql.NullString{String: *patch.BankName, Valid: true}
	}
	holderPartyID := current.HolderPartyID
	if patch.HolderName != nil && s.parties != nil {
		partyID, err := s.parties.EnsureAccountHolderPartyTx(ctx, tx, *patch.HolderName, patch.ActorSubject)
		if err != nil {
			return Account{}, err
		}
		if partyID != uuid.Nil {
			holderPartyID = uuid.NullUUID{UUID: partyID, Valid: true}
		}
	}
	label := current.Label
	if patch.HolderName != nil || patch.BankName != nil {
		if holderName.Valid && strings.TrimSpace(holderName.String) != "" && bankName.Valid && strings.TrimSpace(bankName.String) != "" {
			label = legacyAccountLabel(holderName.String, bankName.String)
		}
	}
	cardNumber := current.CardNumber
	if patch.AccountRef != nil {
		cardNumber = legacyCardNumber(patch.AccountRef)
	}

	params := sqlcgen.UpdateAccountParams{
		OrgID:         orgID,
		ID:            id,
		HolderName:    holderName,
		HolderSubject: current.HolderSubject,
		HolderPartyID: holderPartyID,
		BankName:      bankName,
		AccountRef:    current.AccountRef,
		Label:         label,
		CardNumber:    cardNumber,
		IsActive:      current.IsActive,
	}
	if patch.HolderSubject != nil {
		params.HolderSubject = nullableText(patch.HolderSubject)
	}
	if patch.AccountRef != nil {
		params.AccountRef = nullableText(patch.AccountRef)
	}
	if patch.IsActive != nil {
		params.IsActive = *patch.IsActive
	}
	row, err := queries.UpdateAccount(ctx, params)
	if err != nil {
		return Account{}, err
	}

	updatedMA, err := queries.GetMoneyAccount(ctx, sqlcgen.GetMoneyAccountParams{OrgID: orgID, ID: id})
	if err != nil {
		return Account{}, err
	}
	afterSnap := moneyAccountFromColumns(
		updatedMA.ID, updatedMA.Kind, updatedMA.Label, updatedMA.Notes, updatedMA.SiteID,
		updatedMA.HolderPartyID, updatedMA.Currency, updatedMA.BankCode, updatedMA.BankName,
		updatedMA.AccountNumber, updatedMA.Iban, updatedMA.CardNumber, updatedMA.IsTipBox,
		updatedMA.LastReconciledAt, updatedMA.LastReconciledDiffMinor, updatedMA.IsActive,
		updatedMA.CreatedAt, updatedMA.UpdatedAt,
	)
	beforeJSON, err := json.Marshal(beforeSnap)
	if err != nil {
		return Account{}, err
	}
	afterJSON, err := json.Marshal(afterSnap)
	if err != nil {
		return Account{}, err
	}
	if err := queries.InsertMoneyAccountAudit(ctx, sqlcgen.InsertMoneyAccountAuditParams{
		OrgID:        orgID,
		ActorSubject: normalizeAuditActor(patch.ActorSubject),
		Action:       "account.updated",
		TargetID:     id,
		Before:       sql.NullString{String: string(beforeJSON), Valid: true},
		After:        sql.NullString{String: string(afterJSON), Valid: true},
	}); err != nil {
		return Account{}, err
	}
	if err := tx.Commit(); err != nil {
		return Account{}, err
	}
	return accountFromColumns(row.ID, row.HolderName, row.HolderSubject, row.BankName, row.AccountRef, row.IsActive, row.CreatedAt, row.UpdatedAt), nil
}

func optionalUUIDPointer(v uuid.NullUUID) *string {
	if !v.Valid {
		return nil
	}
	s := v.UUID.String()
	return &s
}

func nullUUIDFromPtr(v *uuid.UUID) uuid.NullUUID {
	if v == nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: *v, Valid: true}
}

func optionalTimePointer(v sql.NullTime) *time.Time {
	if !v.Valid {
		return nil
	}
	t := v.Time
	return &t
}

func optionalInt64Pointer(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}
	n := v.Int64
	return &n
}

func moneyAccountFromColumns(
	id uuid.UUID,
	kind, label string,
	notes sql.NullString,
	siteID, holderPartyID uuid.NullUUID,
	currency string,
	bankCode, bankName, accountNumber, iban, cardNumber sql.NullString,
	isTipBox bool,
	lastReconciledAt sql.NullTime,
	lastReconciledDiffMinor sql.NullInt64,
	isActive bool,
	createdAt, updatedAt time.Time,
) MoneyAccount {
	return MoneyAccount{
		ID:                      id.String(),
		Kind:                    MoneyAccountKind(kind),
		Label:                   label,
		Notes:                   optionalStringPointer(notes),
		SiteID:                  optionalUUIDPointer(siteID),
		HolderPartyID:           optionalUUIDPointer(holderPartyID),
		Currency:                currency,
		BankCode:                optionalStringPointer(bankCode),
		BankName:                optionalStringPointer(bankName),
		AccountNumber:           optionalStringPointer(accountNumber),
		IBAN:                    optionalStringPointer(iban),
		CardNumber:              optionalStringPointer(cardNumber),
		IsTipBox:                isTipBox,
		LastReconciledAt:        optionalTimePointer(lastReconciledAt),
		LastReconciledDiffMinor: optionalInt64Pointer(lastReconciledDiffMinor),
		IsActive:                isActive,
		CreatedAt:               createdAt,
		UpdatedAt:               updatedAt,
	}
}

func isTipBoxUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "accounts_org_site_tip_box_uq"
}

func moneyAccountListQueryArgs(filter MoneyAccountListFilter) (kind sql.NullString, isTipBox sql.NullBool, notReconciledDays sql.NullInt32, asOf sql.NullTime, restrict bool, csv string) {
	if filter.Kind != nil {
		kind = sql.NullString{String: string(*filter.Kind), Valid: true}
	}
	if filter.IsTipBox != nil {
		isTipBox = sql.NullBool{Bool: *filter.IsTipBox, Valid: true}
	}
	if filter.NotReconciledDays != nil {
		notReconciledDays = sql.NullInt32{Int32: int32(*filter.NotReconciledDays), Valid: true}
	}
	if filter.AsOf != nil && !filter.AsOf.IsZero() {
		asOf = sql.NullTime{Time: filter.AsOf.UTC(), Valid: true}
	}
	restrict, csv = siteScopeQueryArgs(filter.SiteScope)
	return kind, isTipBox, notReconciledDays, asOf, restrict, csv
}

func (s *PostgresStore) MoneyAccounts(ctx context.Context, filter MoneyAccountListFilter) ([]MoneyAccount, error) {
	kind, isTipBox, notReconciledDays, asOf, restrict, csv := moneyAccountListQueryArgs(filter)
	sortOldestReconciled := filter.Sort == "oldest_reconciled" || filter.Sort == "last_reconciled_at"
	rows, err := s.queries.ListMoneyAccounts(ctx, sqlcgen.ListMoneyAccountsParams{
		OrgID:                tenancy.MustOrg(ctx),
		IncludeInactive:      filter.IncludeInactive,
		Kind:                 kind,
		SiteID:               nullUUIDFromPtr(filter.SiteID),
		IsTipBox:             isTipBox,
		NotReconciledDays:    notReconciledDays,
		AsOf:                 asOf,
		RestrictSites:        restrict,
		AllowedSitesCsv:      csv,
		Search:               likeEscaped(filter.Search),
		SortOldestReconciled: sortOldestReconciled,
	})
	if err != nil {
		return nil, err
	}
	accountIDs := make([]uuid.UUID, 0, len(rows))
	for _, r := range rows {
		accountIDs = append(accountIDs, r.ID)
	}
	movementsByAccount, err := s.ListAccountsMovements(ctx, accountIDs)
	if err != nil {
		return nil, err
	}
	dueChequesByAccount, err := s.ListIssuedDeliveredChequesForAccounts(ctx, accountIDs)
	if err != nil {
		return nil, err
	}
	tehranToday := todayTehran(time.Now())
	list := make([]MoneyAccount, 0, len(rows))
	for _, r := range rows {
		acc := moneyAccountFromColumns(
			r.ID, r.Kind, r.Label, r.Notes, r.SiteID, r.HolderPartyID, r.Currency,
			r.BankCode, r.BankName, r.AccountNumber, r.Iban, r.CardNumber, r.IsTipBox,
			r.LastReconciledAt, r.LastReconciledDiffMinor, r.IsActive, r.CreatedAt, r.UpdatedAt,
		)
		acc.BalanceMinorUnits = DeriveBalance(0, movementsByAccount[r.ID])
		acc.BalanceAfterDueChequesMinorUnits = DeriveBalanceAfterDueCheques(acc.BalanceMinorUnits, dueChequesByAccount[r.ID], tehranToday)
		list = append(list, acc)
	}
	return list, nil
}

// CountMoneyAccounts returns the count of money accounts matching filter
// without loading derived movement balances.
func (s *PostgresStore) CountMoneyAccounts(ctx context.Context, filter MoneyAccountListFilter) (int, error) {
	kind, isTipBox, notReconciledDays, asOf, restrict, csv := moneyAccountListQueryArgs(filter)
	total, err := s.queries.CountMoneyAccounts(ctx, sqlcgen.CountMoneyAccountsParams{
		OrgID:             tenancy.MustOrg(ctx),
		IncludeInactive:   filter.IncludeInactive,
		Kind:              kind,
		SiteID:            nullUUIDFromPtr(filter.SiteID),
		IsTipBox:          isTipBox,
		NotReconciledDays: notReconciledDays,
		AsOf:              asOf,
		RestrictSites:     restrict,
		AllowedSitesCsv:   csv,
		Search:            likeEscaped(filter.Search),
	})
	if err != nil {
		return 0, err
	}
	return int(total), nil
}

// CountStaleMoneyAccounts counts active non-tip-box accounts within site scope
// not reconciled within DefaultStaleReconciledDays (7 Tehran calendar days).
func (s *PostgresStore) CountStaleMoneyAccounts(ctx context.Context, scope SiteScopeFilter) (int, error) {
	notTipBox := false
	days := DefaultStaleReconciledDays
	return s.CountMoneyAccounts(ctx, MoneyAccountListFilter{
		IsTipBox:          &notTipBox,
		NotReconciledDays: &days,
		SiteScope:         scope,
	})
}

func (s *PostgresStore) MoneyAccount(ctx context.Context, id uuid.UUID) (MoneyAccount, error) {
	r, err := s.queries.GetMoneyAccount(ctx, sqlcgen.GetMoneyAccountParams{OrgID: tenancy.MustOrg(ctx), ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return MoneyAccount{}, ErrMoneyAccountNotFound
	}
	if err != nil {
		return MoneyAccount{}, err
	}
	return moneyAccountFromColumns(
		r.ID, r.Kind, r.Label, r.Notes, r.SiteID, r.HolderPartyID, r.Currency,
		r.BankCode, r.BankName, r.AccountNumber, r.Iban, r.CardNumber, r.IsTipBox,
		r.LastReconciledAt, r.LastReconciledDiffMinor, r.IsActive, r.CreatedAt, r.UpdatedAt,
	), nil
}

// MoneyAccountExpenseSummary computes total posted out entries paid through or
// assigned to id and their unpaid remainder within the caller's site scope.
func (s *PostgresStore) MoneyAccountExpenseSummary(ctx context.Context, id uuid.UUID, sites SiteScopeFilter) (MoneyAccountExpenseSummary, error) {
	restrict, allowedCSV := siteScopeQueryArgs(sites)
	_, ownCSV := siteScopeQueryArgs(SiteScopeFilter{Restrict: true, SiteIDs: sites.OwnSiteIDs})
	ownerScope := sites.Restrict && sites.OwnerSubject != "" && (sites.OwnAllSites || len(sites.OwnSiteIDs) > 0)
	row, err := s.queries.MoneyAccountExpenseSummary(ctx, sqlcgen.MoneyAccountExpenseSummaryParams{
		OrgID:           tenancy.MustOrg(ctx),
		AccountID:       id,
		RestrictSites:   restrict,
		AllowedSitesCsv: allowedCSV,
		OwnerScope:      ownerScope,
		OwnerSubject:    sites.OwnerSubject,
		OwnAllSites:     sites.OwnAllSites,
		OwnSitesCsv:     ownCSV,
	})
	if err != nil {
		return MoneyAccountExpenseSummary{}, err
	}
	return MoneyAccountExpenseSummary{
		TotalMinorUnits:  row.TotalMinorUnits,
		UnpaidMinorUnits: row.UnpaidMinorUnits,
		OpenCount:        int(row.OpenCount),
	}, nil
}

func (s *PostgresStore) InsertMoneyAccount(ctx context.Context, input MoneyAccountInput) (MoneyAccount, error) {
	if err := validateMoneyAccountInvariants(input.Kind, input.IsTipBox, input.SiteID, input.HolderPartyID); err != nil {
		return MoneyAccount{}, err
	}
	currency := strings.ToUpper(strings.TrimSpace(input.Currency))
	if currency == "" {
		currency = "IRR"
	}
	if !ValidCurrency(currency) {
		return MoneyAccount{}, ErrMoneyAccountInvalidCurrency
	}

	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return MoneyAccount{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := s.queries.WithTx(tx)

	id := uuid.New()
	if input.ID != nil && *input.ID != uuid.Nil {
		id = *input.ID
	}
	r, err := q.InsertMoneyAccount(ctx, sqlcgen.InsertMoneyAccountParams{
		ID:            id,
		OrgID:         orgID,
		Kind:          string(input.Kind),
		Label:         strings.TrimSpace(input.Label),
		Notes:         nullableText(input.Notes),
		SiteID:        nullUUIDFromPtr(input.SiteID),
		HolderPartyID: nullUUIDFromPtr(input.HolderPartyID),
		Currency:      currency,
		BankCode:      nullableText(input.BankCode),
		BankName:      nullableText(input.BankName),
		AccountNumber: nullableText(input.AccountNumber),
		Iban:          nullableText(input.IBAN),
		CardNumber:    nullableText(input.CardNumber),
		IsTipBox:      input.IsTipBox,
		IsActive:      true,
	})
	if err != nil {
		if isTipBoxUniqueViolation(err) {
			return MoneyAccount{}, ErrMoneyAccountTipBoxExists
		}
		return MoneyAccount{}, err
	}
	created := moneyAccountFromColumns(
		r.ID, r.Kind, r.Label, r.Notes, r.SiteID, r.HolderPartyID, r.Currency,
		r.BankCode, r.BankName, r.AccountNumber, r.Iban, r.CardNumber, r.IsTipBox,
		r.LastReconciledAt, r.LastReconciledDiffMinor, r.IsActive, r.CreatedAt, r.UpdatedAt,
	)
	afterJSON, err := json.Marshal(created)
	if err != nil {
		return MoneyAccount{}, err
	}
	if err := q.InsertMoneyAccountAudit(ctx, sqlcgen.InsertMoneyAccountAuditParams{
		OrgID:        orgID,
		ActorSubject: normalizeAuditActor(input.ActorSubject),
		Action:       "account.created",
		TargetID:     id,
		After:        sql.NullString{String: string(afterJSON), Valid: true},
	}); err != nil {
		return MoneyAccount{}, err
	}
	if err := tx.Commit(); err != nil {
		return MoneyAccount{}, err
	}
	return created, nil
}

func (s *PostgresStore) UpdateMoneyAccount(ctx context.Context, id uuid.UUID, patch MoneyAccountPatch) (MoneyAccount, error) {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return MoneyAccount{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := s.queries.WithTx(tx)

	current, err := q.GetMoneyAccountForUpdate(ctx, sqlcgen.GetMoneyAccountForUpdateParams{OrgID: orgID, ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return MoneyAccount{}, ErrMoneyAccountNotFound
	}
	if err != nil {
		return MoneyAccount{}, err
	}

	before := moneyAccountFromColumns(
		current.ID, current.Kind, current.Label, current.Notes, current.SiteID,
		current.HolderPartyID, current.Currency, current.BankCode, current.BankName,
		current.AccountNumber, current.Iban, current.CardNumber, current.IsTipBox,
		current.LastReconciledAt, current.LastReconciledDiffMinor, current.IsActive,
		current.CreatedAt, current.UpdatedAt,
	)

	kind := MoneyAccountKind(current.Kind)
	currency := current.Currency
	kindChanged := patch.Kind != nil && *patch.Kind != kind
	currencyChanged := patch.Currency != nil && strings.ToUpper(strings.TrimSpace(*patch.Currency)) != currency
	if kindChanged || currencyChanged {
		inUse, err := s.isAccountInUseTx(ctx, tx, orgID, id)
		if err != nil {
			return MoneyAccount{}, err
		}
		if inUse {
			if kindChanged {
				return MoneyAccount{}, ErrMoneyAccountKindLocked
			}
			return MoneyAccount{}, ErrMoneyAccountCurrencyLocked
		}
		if kindChanged {
			kind = *patch.Kind
		}
		if currencyChanged {
			currency = strings.ToUpper(strings.TrimSpace(*patch.Currency))
		}
	}

	label := current.Label
	if patch.Label != nil {
		label = strings.TrimSpace(*patch.Label)
	}
	notes := current.Notes
	if patch.Notes != nil {
		notes = nullableText(patch.Notes)
	}
	siteID := current.SiteID
	if patch.SetSiteID {
		siteID = nullUUIDFromPtr(patch.SiteID)
	}
	holderPartyID := current.HolderPartyID
	if patch.SetHolderPartyID {
		holderPartyID = nullUUIDFromPtr(patch.HolderPartyID)
	}
	bankCode := current.BankCode
	if patch.BankCode != nil {
		bankCode = nullableText(patch.BankCode)
	}
	bankName := current.BankName
	if patch.BankName != nil {
		bankName = nullableText(patch.BankName)
	}
	accountNumber := current.AccountNumber
	if patch.AccountNumber != nil {
		accountNumber = nullableText(patch.AccountNumber)
	}
	iban := current.Iban
	if patch.IBAN != nil {
		iban = nullableText(patch.IBAN)
	}
	cardNumber := current.CardNumber
	if patch.CardNumber != nil {
		cardNumber = nullableText(patch.CardNumber)
	}
	isTipBox := current.IsTipBox
	if patch.IsTipBox != nil {
		isTipBox = *patch.IsTipBox
	}
	isActive := current.IsActive
	if patch.IsActive != nil {
		isActive = *patch.IsActive
	}

	var effSite, effHolder *uuid.UUID
	if siteID.Valid {
		v := siteID.UUID
		effSite = &v
	}
	if holderPartyID.Valid {
		v := holderPartyID.UUID
		effHolder = &v
	}
	if err := validateMoneyAccountInvariants(kind, isTipBox, effSite, effHolder); err != nil {
		return MoneyAccount{}, err
	}
	if !ValidCurrency(currency) {
		return MoneyAccount{}, ErrMoneyAccountInvalidCurrency
	}

	r, err := q.UpdateMoneyAccount(ctx, sqlcgen.UpdateMoneyAccountParams{
		OrgID:         orgID,
		ID:            id,
		Kind:          string(kind),
		Label:         label,
		Notes:         notes,
		SiteID:        siteID,
		HolderPartyID: holderPartyID,
		Currency:      currency,
		BankCode:      bankCode,
		BankName:      bankName,
		AccountNumber: accountNumber,
		Iban:          iban,
		CardNumber:    cardNumber,
		IsTipBox:      isTipBox,
		IsActive:      isActive,
	})
	if err != nil {
		if isTipBoxUniqueViolation(err) {
			return MoneyAccount{}, ErrMoneyAccountTipBoxExists
		}
		return MoneyAccount{}, err
	}
	after := moneyAccountFromColumns(
		r.ID, r.Kind, r.Label, r.Notes, r.SiteID, r.HolderPartyID, r.Currency,
		r.BankCode, r.BankName, r.AccountNumber, r.Iban, r.CardNumber, r.IsTipBox,
		r.LastReconciledAt, r.LastReconciledDiffMinor, r.IsActive, r.CreatedAt, r.UpdatedAt,
	)
	beforeJSON, err := json.Marshal(before)
	if err != nil {
		return MoneyAccount{}, err
	}
	afterJSON, err := json.Marshal(after)
	if err != nil {
		return MoneyAccount{}, err
	}
	if err := q.InsertMoneyAccountAudit(ctx, sqlcgen.InsertMoneyAccountAuditParams{
		OrgID:        orgID,
		ActorSubject: normalizeAuditActor(patch.ActorSubject),
		Action:       "account.updated",
		TargetID:     id,
		Before:       sql.NullString{String: string(beforeJSON), Valid: true},
		After:        sql.NullString{String: string(afterJSON), Valid: true},
	}); err != nil {
		return MoneyAccount{}, err
	}
	if err := tx.Commit(); err != nil {
		return MoneyAccount{}, err
	}
	return after, nil
}

func (s *PostgresStore) Providers(ctx context.Context, filter ReferenceListFilter) ([]Provider, error) {
	rows, err := s.queries.ListProviders(ctx, sqlcgen.ListProvidersParams{
		OrgID: tenancy.MustOrg(ctx), IncludeInactive: filter.IncludeInactive, Search: likeEscaped(filter.Search),
	})
	if err != nil {
		return nil, err
	}
	list := make([]Provider, 0, len(rows))
	for _, row := range rows {
		list = append(list, providerFromColumns(row.ID, row.Name, row.Description, row.Phone, row.IsActive, row.CreatedAt, row.UpdatedAt))
	}
	return list, nil
}

func (s *PostgresStore) Provider(ctx context.Context, id uuid.UUID) (Provider, error) {
	row, err := s.queries.GetProvider(ctx, sqlcgen.GetProviderParams{OrgID: tenancy.MustOrg(ctx), ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return Provider{}, ErrProviderNotFound
	}
	if err != nil {
		return Provider{}, err
	}
	return providerFromColumns(row.ID, row.Name, row.Description, row.Phone, row.IsActive, row.CreatedAt, row.UpdatedAt), nil
}

// ProviderSummary returns one provider with the expense summary of every
// expense that names it within the caller's site scope. A missing provider (or
// one in another organization) is ErrProviderNotFound.
func (s *PostgresStore) ProviderSummary(ctx context.Context, id uuid.UUID, sites SiteScopeFilter) (ProviderDetail, error) {
	provider, err := s.Provider(ctx, id)
	if err != nil {
		return ProviderDetail{}, err
	}
	restrict, csv, ownerOnly, ownerSubject := summaryScopeArgs(sites)
	row, err := s.queries.ProviderExpenseSummary(ctx, sqlcgen.ProviderExpenseSummaryParams{
		OrgID:           tenancy.MustOrg(ctx),
		ProviderID:      uuid.NullUUID{UUID: id, Valid: true},
		RestrictSites:   restrict,
		AllowedSitesCsv: csv,
		OwnerOnly:       ownerOnly,
		OwnerSubject:    ownerSubject,
	})
	if err != nil {
		return ProviderDetail{}, err
	}
	summary, err := newExpenseSummary(int(row.ExpenseCount), int(row.UnpaidCount), row.TotalEnteredAmount, row.TotalMinorUnits, row.PaidMinorUnits, row.RemainingMinorUnits)
	if err != nil {
		return ProviderDetail{}, err
	}
	return ProviderDetail{Provider: provider, Summary: summary}, nil
}

// requireUniqueActiveProviderName refuses a provider row that would share its
// normalised name with another active provider of the organization. It locks
// the name inside the caller's transaction first, so two writes that name the
// same provider run one after the other. id is the row being written (uuid.Nil
// for a create).
func requireUniqueActiveProviderName(ctx context.Context, queries *sqlcgen.Queries, orgID, id uuid.UUID, name string) error {
	if err := queries.LockProviderName(ctx, sqlcgen.LockProviderNameParams{OrgID: orgID, Name: name}); err != nil {
		return err
	}
	taken, err := queries.ActiveProviderNameTaken(ctx, sqlcgen.ActiveProviderNameTakenParams{OrgID: orgID, ExcludeID: id, Name: name})
	if err != nil {
		return err
	}
	if taken {
		return ErrProviderNameTaken
	}
	return nil
}

func (s *PostgresStore) InsertProvider(ctx context.Context, input ProviderInput) (Provider, error) {
	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Provider{}, err
	}
	defer func() { _ = tx.Rollback() }()
	queries := s.queries.WithTx(tx)
	if isActive {
		if err := requireUniqueActiveProviderName(ctx, queries, orgID, uuid.Nil, input.Name); err != nil {
			return Provider{}, err
		}
	}
	row, err := queries.InsertProvider(ctx, sqlcgen.InsertProviderParams{
		ID: uuid.New(), OrgID: orgID, Name: input.Name,
		Description: nullableText(input.Description), Phone: nullableText(input.Phone), IsActive: isActive,
	})
	if err != nil {
		return Provider{}, err
	}
	provider := providerFromColumns(row.ID, row.Name, row.Description, row.Phone, row.IsActive, row.CreatedAt, row.UpdatedAt)
	if s.parties != nil {
		if err := s.parties.SyncProviderPartyTx(ctx, tx, row.ID, provider.Name, provider.Description, provider.Phone, provider.IsActive, input.ActorSubject); err != nil {
			return Provider{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Provider{}, err
	}
	return provider, nil
}

// UpdateProvider follows UpdateAccount: lock, merge the set fields, write
// the whole row.
func (s *PostgresStore) UpdateProvider(ctx context.Context, id uuid.UUID, patch ProviderPatch) (Provider, error) {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Provider{}, err
	}
	defer func() { _ = tx.Rollback() }()
	queries := s.queries.WithTx(tx)
	current, err := queries.GetProviderForUpdate(ctx, sqlcgen.GetProviderForUpdateParams{OrgID: orgID, ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return Provider{}, ErrProviderNotFound
	}
	if err != nil {
		return Provider{}, err
	}
	params := sqlcgen.UpdateProviderParams{
		OrgID: orgID, ID: id, Name: current.Name, Description: current.Description,
		Phone: current.Phone, IsActive: current.IsActive,
	}
	if patch.Name != nil {
		params.Name = *patch.Name
	}
	if patch.Description != nil {
		params.Description = nullableText(patch.Description)
	}
	if patch.Phone != nil {
		params.Phone = nullableText(patch.Phone)
	}
	if patch.IsActive != nil {
		params.IsActive = *patch.IsActive
	}
	// Only a row that becomes active under a new name is checked. A provider that
	// was already active under its name keeps its edits, even when a legacy
	// duplicate exists.
	if params.IsActive && (!current.IsActive || params.Name != current.Name) {
		if err := requireUniqueActiveProviderName(ctx, queries, orgID, id, params.Name); err != nil {
			return Provider{}, err
		}
	}
	row, err := queries.UpdateProvider(ctx, params)
	if err != nil {
		return Provider{}, err
	}
	provider := providerFromColumns(row.ID, row.Name, row.Description, row.Phone, row.IsActive, row.CreatedAt, row.UpdatedAt)
	if s.parties != nil {
		if err := s.parties.SyncProviderPartyTx(ctx, tx, row.ID, provider.Name, provider.Description, provider.Phone, provider.IsActive, patch.ActorSubject); err != nil {
			return Provider{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Provider{}, err
	}
	return provider, nil
}

// assetSplitOrDefault returns the stored split of an asset line, per unit when the
// line names none.
func assetSplitOrDefault(split string) string {
	if split == "" {
		return AssetSplitPerUnit
	}
	return split
}

// assetIDNullUUID parses the asset a line repairs or improves; an empty value is
// null.
func assetIDNullUUID(raw *string) uuid.NullUUID {
	if raw == nil {
		return uuid.NullUUID{}
	}
	id, err := uuid.Parse(strings.TrimSpace(*raw))
	if err != nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: id, Valid: true}
}
