package people

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strconv"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// PayslipPersister is the payslip storage the handler needs. *Store implements it.
type PayslipPersister interface {
	GeneratePayslips(ctx context.Context, period, actor string) (GenerateResult, error)
	ListPayslips(ctx context.Context, period string) ([]Payslip, error)
	GetPayslip(ctx context.Context, id uuid.UUID) (Payslip, error)
	UpdatePayslipNote(ctx context.Context, id uuid.UUID, expected int64, note *string, actor string) (Payslip, error)
	ApprovePayslip(ctx context.Context, id uuid.UUID, expected int64, actor string) (Payslip, error)
	VoidPayslip(ctx context.Context, id uuid.UUID, expected int64, reason, actor string) (Payslip, error)
}

// GenerateResult says what one generation did for a period. Only Created and
// Refreshed change data; a second run over an unchanged document reports
// Unchanged for every draft and writes nothing.
type GenerateResult struct {
	Period    string `json:"period"`
	Created   int    `json:"created"`
	Refreshed int    `json:"refreshed"`
	Unchanged int    `json:"unchanged"`
	Locked    int    `json:"locked"`
	Inactive  int    `json:"inactive"`
	Unlinked  int    `json:"unlinked"`
	Invalid   int    `json:"invalid"`
	// StaleDrafts lists employees with a draft for the period that generation
	// no longer drafts (inactive, removed or unlinked). Their drafts are kept;
	// a manager voids them.
	StaleDrafts []string `json:"stale_drafts"`
}

// newPayslipRecorder writes the payslip revisions. Void is terminal for the Recorder.
func newPayslipRecorder() *revisions.Recorder {
	recorder, err := revisions.NewRecorder(revisions.Config{
		EntityTable:      "people.payslips",
		RevisionTable:    "people.payslip_revisions",
		EntityIDColumn:   "payslip_id",
		StatusColumn:     "status",
		TerminalStatuses: []string{PayslipVoid},
	})
	if err != nil {
		panic(err)
	}
	return recorder
}

// GeneratePayslips creates or refreshes draft payslips for one period from the
// stored document. It runs in one transaction that first locks the document row,
// so a concurrent save or generation waits for it.
func (s *Store) GeneratePayslips(ctx context.Context, period, actor string) (GenerateResult, error) {
	result := GenerateResult{Period: period, StaleDrafts: []string{}}
	org := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return result, err
	}
	defer func() { _ = tx.Rollback() }()
	queries := s.queries.WithTx(tx)

	if err := queries.LockPeopleState(ctx, org); err != nil {
		return result, err
	}
	state, err := queries.GetPeopleState(ctx, org)
	if errors.Is(err, sql.ErrNoRows) {
		// No People document yet: nothing to pay.
		return result, nil
	}
	if err != nil {
		return result, err
	}
	linkRows, err := queries.ListEmployeePartyLinks(ctx, org)
	if err != nil {
		return result, err
	}
	links := make(map[string]EmployeeLink, len(linkRows))
	for _, row := range linkRows {
		links[row.EmployeeID] = EmployeeLink{EmployeeID: row.EmployeeID, PartyID: row.PartyID, EngagementID: row.EngagementID}
	}
	plan, err := BuildPayslipPlan(state.State, period, links)
	if err != nil {
		return result, err
	}
	result.Inactive, result.Unlinked, result.Invalid = plan.Inactive, plan.Unlinked, plan.Invalid

	drafted := make(map[string]struct{}, len(plan.Drafts))
	for _, draft := range plan.Drafts {
		drafted[draft.EmployeeID] = struct{}{}
		if err := s.upsertDraft(ctx, tx, org, draft, actor, &result); err != nil {
			return result, err
		}
	}

	live, err := queries.ListPayslipsForPeriod(ctx, sqlcgen.ListPayslipsForPeriodParams{OrgID: org, Period: period})
	if err != nil {
		return result, err
	}
	for _, row := range live {
		if row.Status != PayslipDraft {
			continue
		}
		if _, ok := drafted[row.EmployeeID]; !ok {
			result.StaleDrafts = append(result.StaleDrafts, row.EmployeeID)
		}
	}
	sort.Strings(result.StaleDrafts)
	if err := tx.Commit(); err != nil {
		return GenerateResult{}, err
	}
	return result, nil
}

// upsertDraft creates the employee's draft for the period, refreshes it when the
// document changed, or leaves it alone. Approved, paid and void payslips are
// never overwritten; a void one does not block a new draft.
func (s *Store) upsertDraft(ctx context.Context, tx *sql.Tx, org uuid.UUID, draft Draft, actor string, result *GenerateResult) error {
	queries := s.queries.WithTx(tx)
	stored, err := queries.LockLivePayslipForEmployee(ctx, sqlcgen.LockLivePayslipForEmployeeParams{
		OrgID: org, Period: draft.Period, EmployeeID: draft.EmployeeID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		payslip := draft.payslip(nil)
		payslip.ID = uuid.New()
		if err := s.insertPayslip(ctx, tx, org, payslip); err != nil {
			return err
		}
		if _, err := s.payslipRecorder.Record(ctx, tx, revisions.RecordInput{
			OrgID: org, EntityID: payslip.ID, Action: "created", Actor: actor, After: snapshot(payslip),
		}); err != nil {
			return err
		}
		result.Created++
		return nil
	}
	if err != nil {
		return err
	}
	current, err := s.loadPayslip(ctx, queries, org, payslipFromLockLive(stored))
	if err != nil {
		return err
	}
	if current.Status != PayslipDraft {
		result.Locked++
		return nil
	}
	desired := draft.payslip(current.Note)
	desired.ID = current.ID
	if reflect.DeepEqual(snapshot(current), snapshot(desired)) {
		result.Unchanged++
		return nil
	}
	affected, err := queries.RefreshDraftPayslip(ctx, sqlcgen.RefreshDraftPayslipParams{
		OrgID:               org,
		ID:                  current.ID,
		PartyID:             desired.PartyID,
		EngagementID:        desired.EngagementID,
		AllowanceMinorUnits: formatMinor(desired.AllowanceMinor),
		GrossMinorUnits:     formatMinor(desired.GrossMinor),
		KpiBonusMinorUnits:  formatMinor(desired.KPIBonusMinor),
		DeductionMinorUnits: formatMinor(desired.DeductionMinor),
		NetMinorUnits:       formatMinor(desired.NetMinor),
	})
	if err != nil {
		return err
	}
	if affected != 1 {
		return fmt.Errorf("people: refresh of draft payslip %s touched %d rows", current.ID, affected)
	}
	if err := queries.DeletePayslipLines(ctx, sqlcgen.DeletePayslipLinesParams{OrgID: org, PayslipID: current.ID}); err != nil {
		return err
	}
	if err := s.insertLines(ctx, queries, org, current.ID, desired.Lines); err != nil {
		return err
	}
	if _, err := s.payslipRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID: org, EntityID: current.ID, Action: "updated", Actor: actor,
		Before: snapshot(current), After: snapshot(desired),
	}); err != nil {
		return err
	}
	result.Refreshed++
	return nil
}

func (s *Store) insertPayslip(ctx context.Context, tx *sql.Tx, org uuid.UUID, payslip Payslip) error {
	queries := s.queries.WithTx(tx)
	if err := queries.InsertPayslip(ctx, sqlcgen.InsertPayslipParams{
		ID:                  payslip.ID,
		OrgID:               org,
		Period:              payslip.Period,
		EmployeeID:          payslip.EmployeeID,
		PartyID:             payslip.PartyID,
		EngagementID:        payslip.EngagementID,
		AllowanceMinorUnits: formatMinor(payslip.AllowanceMinor),
		GrossMinorUnits:     formatMinor(payslip.GrossMinor),
		KpiBonusMinorUnits:  formatMinor(payslip.KPIBonusMinor),
		DeductionMinorUnits: formatMinor(payslip.DeductionMinor),
		NetMinorUnits:       formatMinor(payslip.NetMinor),
		Note:                sql.NullString{},
	}); err != nil {
		return err
	}
	return s.insertLines(ctx, queries, org, payslip.ID, payslip.Lines)
}

func (s *Store) insertLines(ctx context.Context, queries *sqlcgen.Queries, org, payslipID uuid.UUID, lines []PayslipLine) error {
	for _, line := range lines {
		if err := queries.InsertPayslipLine(ctx, sqlcgen.InsertPayslipLineParams{
			ID:               uuid.New(),
			OrgID:            org,
			PayslipID:        payslipID,
			Position:         int32(line.Position),
			Kind:             line.Kind,
			Code:             line.Code,
			AmountMinorUnits: formatMinor(line.AmountMinor),
		}); err != nil {
			return err
		}
	}
	return nil
}

// ListPayslips returns the live payslips of a period, without their lines.
func (s *Store) ListPayslips(ctx context.Context, period string) ([]Payslip, error) {
	org := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := s.queries.WithTx(tx).ListPayslipsForPeriod(ctx, sqlcgen.ListPayslipsForPeriodParams{OrgID: org, Period: period})
	if err != nil {
		return nil, err
	}
	result := make([]Payslip, 0, len(rows))
	for _, row := range rows {
		payslip, err := newPayslip(row.ID, row.Period, row.EmployeeID, row.PartyID, row.EngagementID, row.Status,
			row.AllowanceMinorUnits, row.GrossMinorUnits, row.KpiBonusMinorUnits, row.DeductionMinorUnits, row.NetMinorUnits,
			row.Note, row.VoidReason, row.Version)
		if err != nil {
			return nil, err
		}
		result = append(result, payslip)
	}
	return result, nil
}

// GetPayslip returns one payslip with its lines.
func (s *Store) GetPayslip(ctx context.Context, id uuid.UUID) (Payslip, error) {
	org := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Payslip{}, err
	}
	defer func() { _ = tx.Rollback() }()
	return s.loadPayslipByID(ctx, s.queries.WithTx(tx), org, id)
}

// UpdatePayslipNote changes the note of a draft payslip. expected is the version
// the caller read.
func (s *Store) UpdatePayslipNote(ctx context.Context, id uuid.UUID, expected int64, note *string, actor string) (Payslip, error) {
	return s.changePayslip(ctx, id, expected, actor, func(queries *sqlcgen.Queries, org uuid.UUID, current Payslip) (payslipChange, error) {
		if current.Status != PayslipDraft {
			return payslipChange{}, ErrPayslipNotDraft
		}
		next := current
		next.Note = note
		return payslipChange{
			action: "updated",
			next:   next,
			write: func() error {
				affected, err := queries.SetDraftPayslipNote(ctx, sqlcgen.SetDraftPayslipNoteParams{OrgID: org, ID: current.ID, Note: sqlNullString(note)})
				if err != nil {
					return err
				}
				if affected != 1 {
					return ErrPayslipNotDraft
				}
				return nil
			},
		}, nil
	})
}

// ApprovePayslip moves a draft to approved. Approved payslips refuse edits.
func (s *Store) ApprovePayslip(ctx context.Context, id uuid.UUID, expected int64, actor string) (Payslip, error) {
	return s.changePayslip(ctx, id, expected, actor, func(queries *sqlcgen.Queries, org uuid.UUID, current Payslip) (payslipChange, error) {
		if current.Status != PayslipDraft {
			return payslipChange{}, ErrPayslipNotDraft
		}
		next := current
		next.Status = PayslipApproved
		return payslipChange{
			action: "approved",
			next:   next,
			write: func() error {
				affected, err := queries.ApprovePayslip(ctx, sqlcgen.ApprovePayslipParams{OrgID: org, ID: current.ID})
				if err != nil {
					return err
				}
				if affected != 1 {
					return ErrPayslipNotDraft
				}
				return nil
			},
		}, nil
	})
}

// VoidPayslip voids a draft or approved payslip with a reason. Paid and void
// payslips cannot be voided. The void is recorded in the revisions with its reason.
func (s *Store) VoidPayslip(ctx context.Context, id uuid.UUID, expected int64, reason, actor string) (Payslip, error) {
	return s.changePayslip(ctx, id, expected, actor, func(queries *sqlcgen.Queries, org uuid.UUID, current Payslip) (payslipChange, error) {
		if current.Status != PayslipDraft && current.Status != PayslipApproved {
			return payslipChange{}, ErrPayslipNotVoidable
		}
		next := current
		next.Status = PayslipVoid
		next.VoidReason = &reason
		return payslipChange{
			action:  "voided",
			next:    next,
			details: map[string]any{"reason": reason},
			write: func() error {
				affected, err := queries.VoidPayslip(ctx, sqlcgen.VoidPayslipParams{
					OrgID: org, ID: current.ID, VoidReason: sql.NullString{String: reason, Valid: true},
				})
				if err != nil {
					return err
				}
				if affected != 1 {
					return ErrPayslipNotVoidable
				}
				return nil
			},
		}, nil
	})
}

// payslipChange is one edit decided by a change function: the revision action,
// the payslip after the edit, the revision details, and the write itself. The
// write runs after the Recorder has locked the row and recorded the revision,
// because the Recorder refuses a row that is already in a terminal status.
type payslipChange struct {
	action  string
	next    Payslip
	details map[string]any
	write   func() error
}

// changePayslip locks one payslip, checks the expected version, records the
// change through the Recorder, then writes it.
func (s *Store) changePayslip(ctx context.Context, id uuid.UUID, expected int64, actor string,
	decide func(queries *sqlcgen.Queries, org uuid.UUID, current Payslip) (payslipChange, error),
) (Payslip, error) {
	org := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Payslip{}, err
	}
	defer func() { _ = tx.Rollback() }()
	queries := s.queries.WithTx(tx)

	current, err := s.loadPayslipLocked(ctx, queries, org, id)
	if err != nil {
		return Payslip{}, err
	}
	change, err := decide(queries, org, current)
	if err != nil {
		return Payslip{}, err
	}
	expectedVersion := int(expected)
	if _, err := s.payslipRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID: org, EntityID: id, ExpectedVersion: &expectedVersion, Action: change.action, Actor: actor,
		Before: snapshot(current), After: snapshot(change.next), Details: change.details,
		RecordUnchanged: change.action != "updated",
	}); err != nil {
		return Payslip{}, err
	}
	if err := change.write(); err != nil {
		return Payslip{}, err
	}
	updated, err := s.loadPayslipByID(ctx, queries, org, id)
	if err != nil {
		return Payslip{}, err
	}
	if err := tx.Commit(); err != nil {
		return Payslip{}, err
	}
	return updated, nil
}

// loadPayslipLocked reads one payslip with its row locked. The change functions
// run only after the lock, so the status they check is the one they write over.
func (s *Store) loadPayslipLocked(ctx context.Context, queries *sqlcgen.Queries, org, id uuid.UUID) (Payslip, error) {
	row, err := queries.LockPayslip(ctx, sqlcgen.LockPayslipParams{OrgID: org, ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return Payslip{}, ErrPayslipNotFound
	}
	if err != nil {
		return Payslip{}, err
	}
	return s.loadPayslip(ctx, queries, org, payslipFromLock(row))
}

func (s *Store) loadPayslipByID(ctx context.Context, queries *sqlcgen.Queries, org, id uuid.UUID) (Payslip, error) {
	row, err := queries.GetPayslip(ctx, sqlcgen.GetPayslipParams{OrgID: org, ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return Payslip{}, ErrPayslipNotFound
	}
	if err != nil {
		return Payslip{}, err
	}
	return s.loadPayslip(ctx, queries, org, payslipFromGet(row))
}

// loadPayslip fills the lines of a payslip already read.
func (s *Store) loadPayslip(ctx context.Context, queries *sqlcgen.Queries, org uuid.UUID, payslip Payslip) (Payslip, error) {
	rows, err := queries.ListPayslipLines(ctx, sqlcgen.ListPayslipLinesParams{OrgID: org, PayslipID: payslip.ID})
	if err != nil {
		return Payslip{}, err
	}
	payslip.Lines = make([]PayslipLine, 0, len(rows))
	for _, row := range rows {
		amount, err := strconv.ParseInt(row.AmountMinorUnits, 10, 64)
		if err != nil {
			return Payslip{}, fmt.Errorf("people: payslip line amount: %w", err)
		}
		payslip.Lines = append(payslip.Lines, PayslipLine{Position: int(row.Position), Kind: row.Kind, Code: row.Code, AmountMinor: amount})
	}
	return payslip, nil
}

func sqlNullString(value *string) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *value, Valid: true}
}

func nullStringPtr(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	text := value.String
	return &text
}

func newPayslip(id uuid.UUID, period, employeeID string, partyID, engagementID uuid.UUID, status,
	allowance, gross, kpi, deduction, net string, note, voidReason sql.NullString, version int32,
) (Payslip, error) {
	amounts := make([]int64, 5)
	for i, text := range []string{allowance, gross, kpi, deduction, net} {
		value, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			return Payslip{}, fmt.Errorf("people: payslip amount: %w", err)
		}
		amounts[i] = value
	}
	return Payslip{
		ID: id, Period: period, EmployeeID: employeeID, PartyID: partyID, EngagementID: engagementID,
		Status: status, AllowanceMinor: amounts[0], GrossMinor: amounts[1], KPIBonusMinor: amounts[2],
		DeductionMinor: amounts[3], NetMinor: amounts[4], Note: nullStringPtr(note), VoidReason: nullStringPtr(voidReason),
		Version: int64(version),
	}, nil
}

func payslipFromGet(row sqlcgen.GetPayslipRow) Payslip {
	return mustPayslip(newPayslip(row.ID, row.Period, row.EmployeeID, row.PartyID, row.EngagementID, row.Status,
		row.AllowanceMinorUnits, row.GrossMinorUnits, row.KpiBonusMinorUnits, row.DeductionMinorUnits, row.NetMinorUnits,
		row.Note, row.VoidReason, row.Version))
}

func payslipFromLock(row sqlcgen.LockPayslipRow) Payslip {
	return mustPayslip(newPayslip(row.ID, row.Period, row.EmployeeID, row.PartyID, row.EngagementID, row.Status,
		row.AllowanceMinorUnits, row.GrossMinorUnits, row.KpiBonusMinorUnits, row.DeductionMinorUnits, row.NetMinorUnits,
		row.Note, row.VoidReason, row.Version))
}

func payslipFromLockLive(row sqlcgen.LockLivePayslipForEmployeeRow) Payslip {
	return mustPayslip(newPayslip(row.ID, row.Period, row.EmployeeID, row.PartyID, row.EngagementID, row.Status,
		row.AllowanceMinorUnits, row.GrossMinorUnits, row.KpiBonusMinorUnits, row.DeductionMinorUnits, row.NetMinorUnits,
		row.Note, row.VoidReason, row.Version))
}

// mustPayslip is used for rows the database just produced from numeric(30,0)
// columns written by this package; a parse failure there is a bug, not input.
func mustPayslip(payslip Payslip, err error) Payslip {
	if err != nil {
		panic(err)
	}
	return payslip
}
