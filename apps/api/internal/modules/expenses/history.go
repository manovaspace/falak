package expenses

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// Revision is one entry of a expense's version history. Snapshot is set only on
// the single-revision read; the list omits it.
type Revision struct {
	Revision       int                `json:"revision"`
	ParentRevision *int               `json:"parent_revision"`
	RestoredFrom   *int               `json:"restored_from"`
	Action         string             `json:"action"`
	Actor          RevisionActor      `json:"actor"`
	CreatedAt      time.Time          `json:"created_at"`
	Changes        []revisions.Change `json:"changes"`
	Details        map[string]any     `json:"details,omitempty"`
	Snapshot       map[string]any     `json:"snapshot,omitempty"`
}

// RevisionActor names the subject that made a change. Name is resolved through
// the identity port when the revision is read and is empty when it is unknown.
type RevisionActor struct {
	Subject string `json:"subject"`
	Name    string `json:"name"`
}

// expenseSnapshot is the editable state of a expense that a revision stores.
// Every key is always present, so a stored snapshot has the same shape as a
// fresh one and a diff never reports a missing key as a change.
type expenseSnapshot struct {
	Type                string               `json:"type"`
	Title               *string              `json:"title"`
	CategoryID          string               `json:"category_id"`
	Amount              string               `json:"amount"`
	Quantity            *string              `json:"quantity"`
	QuantityUnit        *string              `json:"quantity_unit"`
	Notes               *string              `json:"notes"`
	PurchaseAt          string               `json:"purchase_at"`
	PeriodFrom          *string              `json:"period_from"`
	PeriodTo            *string              `json:"period_to"`
	DueOn               *string              `json:"due_on"`
	AccountID           *string              `json:"account_id"`
	ToMoneyAccountID    *string              `json:"to_money_account_id"`
	ProviderID          *string              `json:"provider_id"`
	CounterpartyPartyID *string              `json:"counterparty_party_id"`
	PersonPartyID       *string              `json:"person_party_id"`
	SiteID              *string              `json:"site_id"`
	Extras              map[string]any       `json:"extras"`
	Lines               []snapshotLine       `json:"lines"`
	Allocations         []snapshotAllocation `json:"allocations"`
}

// snapshotLine is one expense/entry line without its row identifiers, which
// differ between the stored line and the edit that writes it.
type snapshotLine struct {
	ItemID      *string              `json:"item_id"`
	CategoryID  *string              `json:"category_id"`
	SiteID      *string              `json:"site_id"`
	Description string               `json:"description"`
	Quantity    float64              `json:"quantity"`
	UnitPrice   float64              `json:"unit_price"`
	TotalPrice  float64              `json:"total_price"`
	Extras      map[string]any       `json:"extras"`
	Allocations []snapshotAllocation `json:"allocations"`
}

type snapshotAllocation struct {
	SiteID      string `json:"site_id"`
	BasisPoints int    `json:"basis_points"`
}

func snapshotAllocationsOf(allocs []EntryAllocation) []snapshotAllocation {
	out := make([]snapshotAllocation, 0, len(allocs))
	for _, a := range allocs {
		out = append(out, snapshotAllocation{
			SiteID:      canonicalUUID(a.SiteID),
			BasisPoints: a.BasisPoints,
		})
	}
	slices.SortFunc(out, func(a, b snapshotAllocation) int {
		if a.SiteID != b.SiteID {
			return strings.Compare(a.SiteID, b.SiteID)
		}
		return a.BasisPoints - b.BasisPoints
	})
	return out
}

// snapshotOf builds the editable state of an expense.
func snapshotOf(r Expense) expenseSnapshot {
	return snapshotOfEntry(Entry{
		Type:          "out",
		Title:         r.Title,
		CategoryID:    &r.CategoryID,
		EnteredAmount: r.EnteredAmount,
		Quantity:      r.Quantity,
		QuantityUnit:  r.QuantityUnit,
		Notes:         r.Notes,
		OccurredAt:    r.PurchaseAt,
		DueOn:         r.DueOn,
		AccountID:     r.AccountID,
		ProviderID:    r.ProviderID,
		SiteID:        r.SiteID,
		Extras:        r.Extras,
		Lines:         r.Lines,
	})
}

// snapshotOfEntry builds the editable state of an entry.
func snapshotOfEntry(e Entry) expenseSnapshot {
	extras := e.Extras
	if extras == nil {
		extras = map[string]any{}
	}
	lines := make([]snapshotLine, 0, len(e.Lines))
	for _, line := range e.Lines {
		lines = append(lines, snapshotLineOf(line))
	}
	var quantity *string
	if e.Quantity != nil {
		trimmed := trimToman(*e.Quantity)
		quantity = &trimmed
	}
	catID := ""
	if e.CategoryID != nil {
		catID = canonicalUUID(*e.CategoryID)
	}
	entryType := e.Type
	if entryType == "" {
		entryType = "out"
	}
	return expenseSnapshot{
		Type:                entryType,
		Title:               e.Title,
		CategoryID:          catID,
		Amount:              trimToman(e.EnteredAmount),
		Quantity:            quantity,
		QuantityUnit:        e.QuantityUnit,
		Notes:               e.Notes,
		PurchaseAt:          e.OccurredAt.UTC().Format(time.RFC3339Nano),
		PeriodFrom:          e.PeriodFrom,
		PeriodTo:            e.PeriodTo,
		DueOn:               e.DueOn,
		AccountID:           canonicalOptionalUUID(e.AccountID),
		ToMoneyAccountID:    canonicalOptionalUUID(e.ToMoneyAccountID),
		ProviderID:          canonicalOptionalUUID(e.ProviderID),
		CounterpartyPartyID: canonicalOptionalUUID(e.CounterpartyPartyID),
		PersonPartyID:       canonicalOptionalUUID(e.PersonPartyID),
		SiteID:              canonicalOptionalUUID(e.SiteID),
		Extras:              extras,
		Lines:               lines,
		Allocations:         snapshotAllocationsOf(e.Allocations),
	}
}

func snapshotLineOf(line ExpenseLine) snapshotLine {
	total := line.TotalPrice
	if total == 0 && line.Quantity != 0 && line.UnitPrice != 0 {
		total = line.Quantity * line.UnitPrice
	}
	extras := line.Extras
	if extras == nil {
		extras = map[string]any{}
	}
	return snapshotLine{
		ItemID:      canonicalOptionalUUID(line.ItemID),
		CategoryID:  canonicalOptionalUUID(line.CategoryID),
		SiteID:      canonicalOptionalUUID(line.SiteID),
		Description: line.Description,
		Quantity:    line.Quantity,
		UnitPrice:   line.UnitPrice,
		TotalPrice:  total,
		Extras:      extras,
		Allocations: snapshotAllocationsOf(line.Allocations),
	}
}

// canonicalUUID returns the lowercase canonical form of a UUID string, or the
// input unchanged when it is not a UUID (validation has already refused those).
func canonicalUUID(value string) string {
	if parsed, err := uuid.Parse(value); err == nil {
		return parsed.String()
	}
	return value
}

// canonicalOptionalUUID maps nil and a blank string to nil, and any other value
// to its canonical form.
func canonicalOptionalUUID(value *string) *string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	canonical := canonicalUUID(strings.TrimSpace(*value))
	return &canonical
}

// asMap converts the snapshot to the generic form the revisions package diffs
// and the API returns. Numbers keep their text through UseNumber, so the
// comparison and the stored JSON stay exact.
func (s expenseSnapshot) asMap() (map[string]any, error) {
	encoded, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return decodeSnapshotMap(encoded)
}

func decodeSnapshotMap(raw []byte) (map[string]any, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var values map[string]any
	if err := decoder.Decode(&values); err != nil {
		return nil, err
	}
	if values == nil {
		values = map[string]any{}
	}
	return values, nil
}

// snapshotFromMap reads a stored snapshot back into the typed form a restore is
// built from.
func snapshotFromMap(values map[string]any) (expenseSnapshot, error) {
	encoded, err := json.Marshal(values)
	if err != nil {
		return expenseSnapshot{}, err
	}
	var snapshot expenseSnapshot
	if err := json.Unmarshal(encoded, &snapshot); err != nil {
		return expenseSnapshot{}, err
	}
	return snapshot, nil
}

// updateFromSnapshot builds the full edit that makes a expense match a snapshot.
// Every editable field is set, including the nullable ones, so applying it does
// not depend on the expense's current state.
func updateFromSnapshot(snapshot expenseSnapshot) (ExpenseUpdate, error) {
	minor, err := toMinorUnits(snapshot.Amount)
	if err != nil {
		return ExpenseUpdate{}, err
	}
	purchaseAt, err := time.Parse(time.RFC3339Nano, snapshot.PurchaseAt)
	if err != nil {
		return ExpenseUpdate{}, err
	}
	if snapshot.Type == EntryTypeTransfer {
		update := ExpenseUpdate{
			IsTransfer:       true,
			Title:            snapshot.Title,
			EnteredAmount:    snapshot.Amount,
			AmountMinorUnits: minor,
			Notes:            snapshot.Notes,
			PurchaseAt:       purchaseAt.UTC(),
			SetAccount:       true,
			SetToAccount:     true,
			SetExtras:        true,
			Extras:           snapshot.Extras,
		}
		if snapshot.AccountID != nil {
			account, err := uuid.Parse(*snapshot.AccountID)
			if err != nil {
				return ExpenseUpdate{}, err
			}
			update.AccountID = &account
		}
		if snapshot.ToMoneyAccountID != nil {
			toAccount, err := uuid.Parse(*snapshot.ToMoneyAccountID)
			if err != nil {
				return ExpenseUpdate{}, err
			}
			update.ToMoneyAccountID = &toAccount
		}
		return update, nil
	}
	categoryID, err := uuid.Parse(snapshot.CategoryID)
	if err != nil {
		return ExpenseUpdate{}, err
	}
	update := ExpenseUpdate{
		Title:                  snapshot.Title,
		CategoryID:             categoryID.String(),
		EnteredAmount:          snapshot.Amount,
		AmountMinorUnits:       minor,
		Quantity:               snapshot.Quantity,
		QuantityUnit:           snapshot.QuantityUnit,
		Notes:                  snapshot.Notes,
		PurchaseAt:             purchaseAt.UTC(),
		SetPeriodFrom:          true,
		SetPeriodTo:            true,
		SetDueOn:               true,
		SetAccount:             true,
		SetProviderID:          true,
		SetCounterpartyPartyID: true,
		SetPersonPartyID:       true,
		SetSiteID:              true,
		SetExtras:              true,
		Extras:                 snapshot.Extras,
		SetLines:               true,
		SetAllocations:         true,
	}
	if snapshot.PeriodFrom != nil {
		periodFrom, err := time.Parse("2006-01-02", *snapshot.PeriodFrom)
		if err != nil {
			return ExpenseUpdate{}, err
		}
		update.PeriodFrom = &periodFrom
	}
	if snapshot.PeriodTo != nil {
		periodTo, err := time.Parse("2006-01-02", *snapshot.PeriodTo)
		if err != nil {
			return ExpenseUpdate{}, err
		}
		update.PeriodTo = &periodTo
	}
	if snapshot.DueOn != nil {
		dueOn, err := time.Parse("2006-01-02", *snapshot.DueOn)
		if err != nil {
			return ExpenseUpdate{}, err
		}
		update.DueOn = &dueOn
	}
	if snapshot.AccountID != nil {
		account, err := uuid.Parse(*snapshot.AccountID)
		if err != nil {
			return ExpenseUpdate{}, err
		}
		update.AccountID = &account
	}
	if snapshot.ProviderID != nil {
		provider, err := uuid.Parse(*snapshot.ProviderID)
		if err != nil {
			return ExpenseUpdate{}, err
		}
		update.ProviderID = &provider
	}
	if snapshot.CounterpartyPartyID != nil {
		cp, err := uuid.Parse(*snapshot.CounterpartyPartyID)
		if err != nil {
			return ExpenseUpdate{}, err
		}
		update.CounterpartyPartyID = &cp
	}
	if snapshot.PersonPartyID != nil {
		person, err := uuid.Parse(*snapshot.PersonPartyID)
		if err != nil {
			return ExpenseUpdate{}, err
		}
		update.PersonPartyID = &person
	}
	if snapshot.SiteID != nil {
		site, err := uuid.Parse(*snapshot.SiteID)
		if err != nil {
			return ExpenseUpdate{}, err
		}
		update.SiteID = &site
	}
	update.Allocations = make([]EntryAllocation, 0, len(snapshot.Allocations))
	for _, a := range snapshot.Allocations {
		update.Allocations = append(update.Allocations, EntryAllocation{SiteID: a.SiteID, BasisPoints: a.BasisPoints})
	}
	update.Lines = make([]ExpenseLine, 0, len(snapshot.Lines))
	for _, line := range snapshot.Lines {
		allocs := make([]EntryAllocation, 0, len(line.Allocations))
		for _, a := range line.Allocations {
			allocs = append(allocs, EntryAllocation{SiteID: a.SiteID, BasisPoints: a.BasisPoints})
		}
		update.Lines = append(update.Lines, ExpenseLine{
			ItemID:      line.ItemID,
			CategoryID:  line.CategoryID,
			SiteID:      line.SiteID,
			Description: line.Description,
			Quantity:    line.Quantity,
			UnitPrice:   line.UnitPrice,
			TotalPrice:  line.TotalPrice,
			Extras:      line.Extras,
			Allocations: allocs,
		})
	}
	return update, nil
}

// expenseRecorder manages optimistic row locking, diffing, revision insertion,
// and version bumping on expenses.expenses and expenses.expense_revisions.
var expenseRecorder = mustExpenseRecorder()

func mustExpenseRecorder() *revisions.Recorder {
	rec, err := revisions.NewRecorder(revisions.Config{
		EntityTable:         "expenses.expenses",
		RevisionTable:       "expenses.expense_revisions",
		EntityIDColumn:      "expense_id",
		BaselineActorColumn: "uploader_subject",
		StatusColumn:        "record_status",
		ExcludedStatuses:    []string{"draft"},
		TerminalStatuses:    []string{"void"},
	})
	if err != nil {
		panic(err)
	}
	return rec
}

func mapRecorderError(err error) error {
	switch {
	case errors.Is(err, revisions.ErrEntityNotFound):
		return ErrExpenseNotFound
	case errors.Is(err, revisions.ErrTerminalState):
		return ErrExpenseVoided
	case errors.Is(err, revisions.ErrVersionConflict):
		return ErrExpenseVersionConflict
	default:
		return err
	}
}

// expenseSnapshotTx returns the generic snapshot of an entry or expense's
// current state, read inside tx.
func expenseSnapshotTx(ctx context.Context, tx *sql.Tx, orgID, expenseID uuid.UUID) (map[string]any, error) {
	state, err := loadEntryStateTx(ctx, tx, orgID, expenseID)
	if err != nil {
		return nil, err
	}
	return snapshotOfEntry(state).asMap()
}

// ListRevisions returns one page of the expense's history, newest first. A
// expense with no revision rows reads as one synthesized created revision from
// its current baseline.
func (s *PostgresStore) ListRevisions(ctx context.Context, expenseID string, limit, offset int) ([]Revision, int, error) {
	orgID := tenancy.MustOrg(ctx)
	id, err := uuid.Parse(expenseID)
	if err != nil {
		return nil, 0, errInvalidExpenseID
	}
	uploader, createdAt, err := s.expenseBaseline(ctx, orgID, id)
	if err != nil {
		return nil, 0, err
	}
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM expenses.expense_revisions WHERE org_id=$1 AND expense_id=$2`, orgID, id).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		items := []Revision{}
		if offset == 0 && limit >= 1 {
			items = append(items, synthesizedRevision(uploader, createdAt))
		}
		if err := s.applyRevisionNames(ctx, items); err != nil {
			return nil, 0, err
		}
		return items, 1, nil
	}
	rows, err := s.db.QueryContext(ctx, revisionSelect+` WHERE org_id=$1 AND expense_id=$2 ORDER BY revision DESC LIMIT $3 OFFSET $4`, orgID, id, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	items := make([]Revision, 0)
	for rows.Next() {
		item, err := scanRevision(rows)
		if err != nil {
			_ = rows.Close()
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, 0, err
	}
	// Release the connection before resolving names through the identity port.
	if err := rows.Close(); err != nil {
		return nil, 0, err
	}
	if err := s.applyRevisionNames(ctx, items); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// Revision returns one revision with its snapshot. When the expense has no
// revision rows, revision 1 is the synthesized created revision and its snapshot
// is the expense's current state.
func (s *PostgresStore) Revision(ctx context.Context, expenseID string, revision int) (Revision, error) {
	orgID := tenancy.MustOrg(ctx)
	id, err := uuid.Parse(expenseID)
	if err != nil {
		return Revision{}, errInvalidExpenseID
	}
	uploader, createdAt, err := s.expenseBaseline(ctx, orgID, id)
	if err != nil {
		return Revision{}, err
	}
	if revision < 1 {
		return Revision{}, ErrRevisionNotFound
	}
	item, err := scanRevisionDetail(s.db.QueryRowContext(ctx, `SELECT `+revisionColumns+`,snapshot FROM expenses.expense_revisions WHERE org_id=$1 AND expense_id=$2 AND revision=$3`, orgID, id, revision))
	if err == nil {
		return s.revisionWithName(ctx, item)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Revision{}, err
	}
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM expenses.expense_revisions WHERE org_id=$1 AND expense_id=$2`, orgID, id).Scan(&total); err != nil {
		return Revision{}, err
	}
	if total != 0 || revision != 1 {
		return Revision{}, ErrRevisionNotFound
	}
	current, err := s.Entry(ctx, id.String())
	if err != nil {
		return Revision{}, err
	}
	snapshot, err := snapshotOfEntry(current).asMap()
	if err != nil {
		return Revision{}, err
	}
	item = synthesizedRevision(uploader, createdAt)
	item.Snapshot = snapshot
	return s.revisionWithName(ctx, item)
}

// RestoreRevision applies the edit built from an older revision. The edit runs
// through applyExpenseUpdate, so the version check, the paid-total rule and the
// no-change rule are the same as an ordinary edit. A changed expense appends a
// "restored" revision that names the revision it copied.
func (s *PostgresStore) RestoreRevision(ctx context.Context, input RestoreInput) error {
	orgID := tenancy.MustOrg(ctx)
	edit := input.Edit
	edit.ID = input.ExpenseID
	edit.ExpectedVersion = input.ExpectedVersion
	edit.Actor = input.Actor
	restoredFrom := input.Revision
	counterparty, err := s.resolveUpdateCounterparty(ctx, edit)
	if err != nil {
		return err
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var dropped []uuid.UUID
	if _, err := s.applyExpenseUpdate(ctx, tx, orgID, edit, revisions.ActionRestored, &restoredFrom, counterparty, &dropped); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.dismissRemovedBillLinesAfterCommit(ctx, orgID, dropped, edit.Actor)
	return nil
}

// expenseBaseline returns who created the entry and when, the source of the
// synthesized revision. An entry that does not exist in the organization is
// ErrExpenseNotFound.
func (s *PostgresStore) expenseBaseline(ctx context.Context, orgID, expenseID uuid.UUID) (string, time.Time, error) {
	var uploader string
	var createdAt time.Time
	err := s.db.QueryRowContext(ctx, `SELECT uploader_subject,created_at FROM expenses.expenses WHERE org_id=$1 AND id=$2 AND record_status IN ('posted','void')`, orgID, expenseID).Scan(&uploader, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return "", time.Time{}, ErrExpenseNotFound
	}
	if err != nil {
		return "", time.Time{}, err
	}
	return uploader, createdAt, nil
}

// synthesizedRevision is the created revision a expense without history reads as.
func synthesizedRevision(uploader string, createdAt time.Time) Revision {
	return Revision{
		Revision:  1,
		Action:    revisions.ActionCreated,
		Actor:     RevisionActor{Subject: uploader},
		CreatedAt: createdAt,
		Changes:   []revisions.Change{},
	}
}

// revisionColumns are the summary columns of a revision, which the list and the
// single-revision read both return. The single read adds the snapshot.
const revisionColumns = `revision,parent_revision,restored_from,action,actor_subject,created_at,changes,details`

const revisionSelect = `SELECT ` + revisionColumns + ` FROM expenses.expense_revisions`

// scanRevision reads one row selected by revisionSelect.
func scanRevision(scanner interface{ Scan(...any) error }) (Revision, error) {
	var item Revision
	var parent, restored sql.NullInt64
	var changes, details []byte
	if err := scanner.Scan(&item.Revision, &parent, &restored, &item.Action, &item.Actor.Subject, &item.CreatedAt, &changes, &details); err != nil {
		return Revision{}, err
	}
	return decodeRevisionColumns(item, parent, restored, changes, details)
}

// scanRevisionDetail reads a row selected by revisionSelect with the snapshot
// column appended.
func scanRevisionDetail(scanner interface{ Scan(...any) error }) (Revision, error) {
	var item Revision
	var parent, restored sql.NullInt64
	var changes, details, snapshotRaw []byte
	if err := scanner.Scan(&item.Revision, &parent, &restored, &item.Action, &item.Actor.Subject, &item.CreatedAt, &changes, &details, &snapshotRaw); err != nil {
		return Revision{}, err
	}
	item, err := decodeRevisionColumns(item, parent, restored, changes, details)
	if err != nil {
		return Revision{}, err
	}
	item.Snapshot, err = decodeSnapshotMap(snapshotRaw)
	if err != nil {
		return Revision{}, err
	}
	return item, nil
}

func decodeRevisionColumns(item Revision, parent, restored sql.NullInt64, changes, details []byte) (Revision, error) {
	if parent.Valid {
		value := int(parent.Int64)
		item.ParentRevision = &value
	}
	if restored.Valid {
		value := int(restored.Int64)
		item.RestoredFrom = &value
	}
	item.Changes = []revisions.Change{}
	if len(changes) > 0 {
		if err := json.Unmarshal(changes, &item.Changes); err != nil {
			return Revision{}, err
		}
	}
	if item.Changes == nil {
		item.Changes = []revisions.Change{}
	}
	if len(details) > 0 {
		values, err := decodeSnapshotMap(details)
		if err != nil {
			return Revision{}, err
		}
		item.Details = values
	}
	return item, nil
}

// applyRevisionNames resolves the actor name of each revision in one identity call.
func (s *PostgresStore) applyRevisionNames(ctx context.Context, items []Revision) error {
	if len(items) == 0 {
		return nil
	}
	subjects := make([]string, 0, len(items))
	for _, item := range items {
		subjects = append(subjects, item.Actor.Subject)
	}
	names, err := s.displayNames(ctx, subjects)
	if err != nil {
		return err
	}
	for i := range items {
		items[i].Actor.Name = names[items[i].Actor.Subject]
	}
	return nil
}

func (s *PostgresStore) revisionWithName(ctx context.Context, item Revision) (Revision, error) {
	items := []Revision{item}
	if err := s.applyRevisionNames(ctx, items); err != nil {
		return Revision{}, err
	}
	return items[0], nil
}

// Sensitive-field masking rules (ADR-053, ADR-083, ADR-089).
var payrollSensitiveFieldRules = map[string]revisions.MaskMode{
	"salary":          revisions.MaskRedact,
	"base_wage":       revisions.MaskRedact,
	"net_pay":         revisions.MaskRedact,
	"payslip_id":      revisions.MaskRedact,
	"allowances":      revisions.MaskRedact,
	"deductions":      revisions.MaskRedact,
	"kpi_bonus":       revisions.MaskRedact,
	"employee_id":     revisions.MaskRedact,
	"employee_name":   revisions.MaskRedact,
	"person_party_id": revisions.MaskRedact,
	"person_name":     revisions.MaskRedact,
}

var payrollDocumentFieldRules = map[string]revisions.MaskMode{
	"amount":             revisions.MaskRedact,
	"entered_amount":     revisions.MaskRedact,
	"amount_minor_units": revisions.MaskRedact,
	"unit_price":         revisions.MaskRedact,
	"total_price":        revisions.MaskRedact,
	"title":              revisions.MaskRedact,
	"notes":              revisions.MaskRedact,
	"description":        revisions.MaskRedact,
	// A payroll entry's counterparty is the employee.
	"counterparty_party_id": revisions.MaskRedact,
	"counterparty_name":     revisions.MaskRedact,
	"person_party_id":       revisions.MaskRedact,
	"person_name":           revisions.MaskRedact,
}

var partySensitiveFieldRules = revisions.PartySensitiveFieldRules()

func canUnmaskPayroll(c fiber.Ctx) bool {
	return identity.HasPermission(c, identity.PermPeoplePayrollRead)
}

func canUnmaskPartySensitive(c fiber.Ctx) bool {
	return identity.HasPermission(c, identity.PermPartiesSensitiveRead)
}

func mapSignalsPayroll(m map[string]any) bool {
	if len(m) == 0 {
		return false
	}
	if src, ok := m["source_module"].(string); ok && strings.EqualFold(strings.TrimSpace(src), "people") {
		return true
	}
	if flag, ok := m["is_payroll"].(bool); ok && flag {
		return true
	}
	if runID, ok := m["payroll_run_id"]; ok && runID != nil {
		return true
	}
	return false
}

func isPayrollExpense(item Expense) bool {
	return isPayrollSourceAndExtras(item.sourceModule, item.Extras)
}

func isPayrollEntry(item Entry) bool {
	return isPayrollSourceAndExtras(derefString(item.SourceModule), item.Extras)
}

func isPayrollRevision(item Revision, expenseIsPayroll bool) bool {
	if expenseIsPayroll {
		return true
	}
	if mapSignalsPayroll(item.Details) {
		return true
	}
	if item.Snapshot != nil {
		if extras, ok := item.Snapshot["extras"].(map[string]any); ok && mapSignalsPayroll(extras) {
			return true
		}
	}
	for _, ch := range item.Changes {
		if ch.Field != "extras" {
			continue
		}
		if before, ok := ch.Before.(map[string]any); ok && mapSignalsPayroll(before) {
			return true
		}
		if after, ok := ch.After.(map[string]any); ok && mapSignalsPayroll(after) {
			return true
		}
	}
	return false
}

func maskRulesForCaller(c fiber.Ctx, payrollDoc bool) map[string]revisions.MaskMode {
	var sets []map[string]revisions.MaskMode
	if !canUnmaskPayroll(c) {
		sets = append(sets, payrollSensitiveFieldRules)
		if payrollDoc {
			sets = append(sets, payrollDocumentFieldRules)
		}
	}
	if !canUnmaskPartySensitive(c) {
		sets = append(sets, partySensitiveFieldRules)
	}
	if len(sets) == 0 {
		return nil
	}
	return revisions.MergeMaskRules(sets...)
}

func maskRevisionForCaller(c fiber.Ctx, item Revision, expenseIsPayroll bool) Revision {
	rules := maskRulesForCaller(c, isPayrollRevision(item, expenseIsPayroll))
	if len(rules) == 0 {
		return item
	}
	if item.Snapshot != nil {
		item.Snapshot = revisions.MaskMap(item.Snapshot, rules)
	}
	if len(item.Changes) > 0 {
		item.Changes = revisions.MaskChanges(item.Changes, rules)
	}
	if item.Details != nil {
		item.Details = revisions.MaskMap(item.Details, rules)
	}
	return item
}
