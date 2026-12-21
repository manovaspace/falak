package people

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"time"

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
	PayPayslip(ctx context.Context, id uuid.UUID, expected int64, accountID uuid.UUID, method, actor string) (Payslip, error)
	VoidPayslip(ctx context.Context, id uuid.UUID, expected int64, reason, actor string) (Payslip, error)
	VoidPayslipPayment(ctx context.Context, id uuid.UUID, expected int64, reason, actor string) (Payslip, error)
	// Staff advances (#546): the settlement a draft carries, its pay, and the advance itself.
	SetAdvanceSettlement(ctx context.Context, id uuid.UUID, expected int64, amountMinor int64, actor string) (Payslip, error)
	AdvanceSettlementMinor(ctx context.Context, id uuid.UUID) (int64, error)
	AdvanceSummary(ctx context.Context, partyID uuid.UUID) (AdvanceSummary, error)
	RecordAdvance(ctx context.Context, in NewAdvance, actor string) (AdvanceResult, error)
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
	// Revised counts approved or paid payslips whose employee's document changed
	// since it was last seen. The payslip keeps its amounts; it shows as behind.
	Revised  int `json:"revised"`
	Inactive int `json:"inactive"`
	Unlinked int `json:"unlinked"`
	// Invalid counts employees with an amount out of range. A fraction never
	// counts here: generation refuses it with a 422 fractional_toman error.
	Invalid int `json:"invalid"`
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
	// Every fraction is listed before anything is written, so the caller can fix them all at
	// once. The document and the rates of the period are checked together.
	items, err := wholeTomanItems(state.State)
	if err != nil {
		return result, err
	}
	work, rateItems, err := loadWorkPay(ctx, queries, org, period)
	if err != nil {
		return result, err
	}
	items = append(items, rateItems...)
	if len(items) > 0 {
		return result, &FractionalTomanError{Items: items}
	}
	plan, err := BuildPayslipPlanWithWork(state.State, period, links, work)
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
		if current.Status == PayslipApproved || current.Status == PayslipPaid {
			if err := s.reviseLockedPayslip(ctx, tx, org, current, draft, actor, result); err != nil {
				return err
			}
		}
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

// reviseLockedPayslip notices that the People document now says something other
// than an approved or paid payslip. The payslip keeps its amounts; generation
// records the new draft fingerprint and a revision, and the payslip shows as
// behind its finance entry. A repeat run with the same document records nothing.
func (s *Store) reviseLockedPayslip(ctx context.Context, tx *sql.Tx, org uuid.UUID, current Payslip, draft Draft, actor string, result *GenerateResult) error {
	queries := s.queries.WithTx(tx)
	state, err := queries.GetPayslipFinanceState(ctx, sqlcgen.GetPayslipFinanceStateParams{OrgID: org, ID: current.ID})
	if err != nil {
		return err
	}
	desired := payslipContentHash(draft.payslip(nil))
	known := payslipContentHash(current)
	if state.DocumentDraftHash.Valid {
		known = state.DocumentDraftHash.String
	}
	if desired == known {
		return nil
	}
	if _, err := queries.SetPayslipDocumentDraftHash(ctx, sqlcgen.SetPayslipDocumentDraftHashParams{
		OrgID: org, ID: current.ID, DocumentDraftHash: sql.NullString{String: desired, Valid: true},
	}); err != nil {
		return err
	}
	if _, err := s.payslipRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID: org, EntityID: current.ID, Action: "updated", Actor: actor, RecordUnchanged: true,
		Before:  snapshot(current),
		After:   snapshot(current),
		Details: map[string]any{"document_changed": true, "document_draft_hash": desired},
	}); err != nil {
		return err
	}
	result.Revised++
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
			write: func(*sql.Tx) error {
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

// ApprovePayslip moves a draft to approved and posts its salary entry in the same
// transaction: the entry (gross labor cost, source people/payslip) and the payslip
// status either both commit or neither does. A repeated approval is refused by the
// status check, and the entry is unique per payslip in the database.
func (s *Store) ApprovePayslip(ctx context.Context, id uuid.UUID, expected int64, actor string) (Payslip, error) {
	ledger, err := s.financeLedger()
	if err != nil {
		return Payslip{}, err
	}
	return s.changePayslip(ctx, id, expected, actor, func(queries *sqlcgen.Queries, org uuid.UUID, current Payslip) (payslipChange, error) {
		if current.Status != PayslipDraft {
			return payslipChange{}, ErrPayslipNotDraft
		}
		next := current
		next.Status = PayslipApproved
		next.Version = current.Version + 1
		return payslipChange{
			action: "approved",
			next:   next,
			write: func(tx *sql.Tx) error {
				affected, err := queries.ApprovePayslip(ctx, sqlcgen.ApprovePayslipParams{OrgID: org, ID: current.ID})
				if err != nil {
					return err
				}
				if affected != 1 {
					return ErrPayslipNotDraft
				}
				// The entry is the labor cost: earnings, base and allowances plus the KPI
				// bonus. Deductions are withheld from pay, so they stay owed on the entry
				// until a payment or another settlement covers them.
				entryID, err := ledger.PostEntry(ctx, tx, PayslipEntryPost{
					PayslipID: current.ID, PartyID: current.PartyID, Period: current.Period,
					OccurredAt: time.Now().UTC(), EarningsMinor: current.GrossMinor + current.KPIBonusMinor,
					Version: next.Version, Actor: actor,
				})
				if err != nil {
					return err
				}
				affected, err = queries.SetPayslipFinanceEntry(ctx, sqlcgen.SetPayslipFinanceEntryParams{
					OrgID: org, ID: current.ID,
					FinanceEntryID:       uuid.NullUUID{UUID: entryID, Valid: true},
					FinanceSourceVersion: sql.NullInt32{Int32: int32(next.Version), Valid: true},
				})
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

// PayPayslip settles an approved payslip's net pay: a payment from the money
// account against the payslip's entry, and the status change to paid, in one
// transaction. An advance settlement the payslip carries is not paid in cash: the
// cash payment is the net pay less the settlement, and the settlement posts its
// repayment in the same transaction. The payment's idempotency key is derived from
// the payslip, so the database holds one payment per payslip. The caller checks the
// account and amount permissions before calling (on the cash amount).
func (s *Store) PayPayslip(ctx context.Context, id uuid.UUID, expected int64, accountID uuid.UUID, method, actor string) (Payslip, error) {
	ledger, err := s.financeLedger()
	if err != nil {
		return Payslip{}, err
	}
	return s.changePayslip(ctx, id, expected, actor, func(queries *sqlcgen.Queries, org uuid.UUID, current Payslip) (payslipChange, error) {
		if current.Status != PayslipApproved || current.FinanceEntryID == nil {
			return payslipChange{}, ErrPayslipNotApproved
		}
		if current.NetMinor <= 0 {
			return payslipChange{}, ErrPayslipNetNotPayable
		}
		settled, _, err := advanceSettlementTx(ctx, queries, org, current.ID)
		if err != nil {
			return payslipChange{}, err
		}
		cashMinor := current.NetMinor - settled
		if cashMinor <= 0 {
			return payslipChange{}, ErrPayslipNetNotPayable
		}
		paidAt := time.Now().UTC()
		next := current
		next.Status = PayslipPaid
		next.MoneyAccountID = &accountID
		next.PaidAt = &paidAt
		entryID := *current.FinanceEntryID
		return payslipChange{
			action: "paid",
			next:   next,
			details: map[string]any{
				"money_account_id":   accountID.String(),
				"amount_minor_units": formatMinor(cashMinor),
			},
			write: func(tx *sql.Tx) error {
				paymentID, err := ledger.PayEntry(ctx, tx, PayslipPaymentPost{
					PayslipID: current.ID, EntryID: entryID, PartyID: current.PartyID, MoneyAccountID: accountID,
					AmountMinor: cashMinor, Method: method, PaidAt: paidAt, Actor: actor,
				})
				if err != nil {
					return err
				}
				affected, err := queries.SetPayslipPaid(ctx, sqlcgen.SetPayslipPaidParams{
					OrgID: org, ID: current.ID,
					FinancePaymentID: uuid.NullUUID{UUID: paymentID, Valid: true},
					MoneyAccountID:   uuid.NullUUID{UUID: accountID, Valid: true},
					PaidAt:           sql.NullTime{Time: paidAt, Valid: true},
				})
				if err != nil {
					return err
				}
				if affected != 1 {
					return ErrPayslipNotApproved
				}
				if settled > 0 {
					if err := s.settleAdvanceTx(ctx, tx, queries, org, current, entryID, settled, paidAt, actor); err != nil {
						return err
					}
				}
				return nil
			},
		}, nil
	})
}

// settleAdvanceTx posts a payslip's advance settlement and records its rows on the
// settlement, inside the pay transaction. The open balance is read under lock again,
// because another payslip may have settled the same advance since the draft was saved.
func (s *Store) settleAdvanceTx(ctx context.Context, tx *sql.Tx, queries *sqlcgen.Queries, org uuid.UUID,
	current Payslip, salaryEntryID uuid.UUID, settled int64, paidAt time.Time, actor string,
) error {
	advances, err := s.advanceLedger()
	if err != nil {
		return err
	}
	owed, err := advances.OpenAdvance(ctx, tx, current.PartyID)
	if err != nil {
		return err
	}
	if settled > owed {
		return ErrAdvanceSettlementExceedsOpen
	}
	rec, err := advances.SettleAdvance(ctx, tx, AdvanceSettlementPost{
		PartyID: current.PartyID, SalaryEntryID: salaryEntryID, Period: current.Period,
		AmountMinor: settled, PaidAt: paidAt, Actor: actor,
	})
	if err != nil {
		return err
	}
	affected, err := queries.SetAdvanceSettlementPosted(ctx, sqlcgen.SetAdvanceSettlementPostedParams{
		OrgID: org, PayslipID: current.ID,
		RepaymentEntryID:   uuid.NullUUID{UUID: rec.RepaymentEntryID, Valid: true},
		RepaymentPaymentID: uuid.NullUUID{UUID: rec.RepaymentPaymentID, Valid: true},
		OffsetPaymentID:    uuid.NullUUID{UUID: rec.OffsetPaymentID, Valid: true},
	})
	if err != nil {
		return err
	}
	if affected != 1 {
		return ErrAdvanceSettlementInvalid
	}
	return nil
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
		// judged is the finance step that runs after commit; write sets it.
		var judged func()
		return payslipChange{
			action:  "voided",
			next:    next,
			details: map[string]any{"reason": reason},
			write: func(tx *sql.Tx) error {
				affected, err := queries.VoidPayslip(ctx, sqlcgen.VoidPayslipParams{
					OrgID: org, ID: current.ID, VoidReason: sql.NullString{String: reason, Valid: true},
				})
				if err != nil {
					return err
				}
				if affected != 1 {
					return ErrPayslipNotVoidable
				}
				if current.Status == PayslipApproved && current.FinanceEntryID != nil {
					ledger, err := s.financeLedger()
					if err != nil {
						return err
					}
					// Refused while the entry has active payments; the whole void rolls back.
					judged, err = ledger.VoidEntry(ctx, tx, *current.FinanceEntryID, actor, reason)
					return err
				}
				return nil
			},
			afterCommit: func() {
				if judged != nil {
					judged()
				}
			},
		}, nil
	})
}

// VoidPayslipPayment reverses a paid payslip's payment: the payment is voided through
// the finance port, and the payslip goes back to approved with its pay fields cleared.
// The entry stays posted, so the payslip can be paid again or voided. The revision
// records the reversal with its reason and the voided payment's id, no amounts. The
// caller checks the permissions before calling.
func (s *Store) VoidPayslipPayment(ctx context.Context, id uuid.UUID, expected int64, reason, actor string) (Payslip, error) {
	ledger, err := s.financeLedger()
	if err != nil {
		return Payslip{}, err
	}
	return s.changePayslip(ctx, id, expected, actor, func(queries *sqlcgen.Queries, org uuid.UUID, current Payslip) (payslipChange, error) {
		if current.Status != PayslipPaid || current.FinancePaymentID == nil {
			return payslipChange{}, ErrPayslipNotPaid
		}
		paymentID := *current.FinancePaymentID
		next := current
		next.Status = PayslipApproved
		next.FinancePaymentID = nil
		next.MoneyAccountID = nil
		next.PaidAt = nil
		return payslipChange{
			action:  "payment_voided",
			next:    next,
			details: map[string]any{"reason": reason, "payment_id": paymentID.String()},
			write: func(tx *sql.Tx) error {
				if err := ledger.VoidPayment(ctx, tx, paymentID, actor, reason); err != nil {
					return err
				}
				// The advance settlement the payment reversal takes back: its repayment and
				// offset rows are voided with the payment, and the settlement waits for a new pay.
				_, posted, err := advanceSettlementTx(ctx, queries, org, current.ID)
				if err != nil {
					return err
				}
				if posted != nil {
					advances, err := s.advanceLedger()
					if err != nil {
						return err
					}
					if err := advances.VoidAdvanceSettlement(ctx, tx, *posted, actor, reason); err != nil {
						return err
					}
					if _, err := queries.ClearAdvanceSettlementPosted(ctx, sqlcgen.ClearAdvanceSettlementPostedParams{OrgID: org, PayslipID: current.ID}); err != nil {
						return err
					}
				}
				affected, err := queries.ClearPayslipPayment(ctx, sqlcgen.ClearPayslipPaymentParams{OrgID: org, ID: current.ID})
				if err != nil {
					return err
				}
				if affected != 1 {
					return ErrPayslipNotPaid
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
	write   func(tx *sql.Tx) error
	// afterCommit runs once the transaction has committed; nil when none is needed.
	afterCommit func()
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
	if err := change.write(tx); err != nil {
		return Payslip{}, err
	}
	updated, err := s.loadPayslipByID(ctx, queries, org, id)
	if err != nil {
		return Payslip{}, err
	}
	if err := tx.Commit(); err != nil {
		return Payslip{}, err
	}
	if change.afterCommit != nil {
		change.afterCommit()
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
	state, err := queries.GetPayslipFinanceState(ctx, sqlcgen.GetPayslipFinanceStateParams{OrgID: org, ID: payslip.ID})
	if err != nil {
		return Payslip{}, err
	}
	payslip.FinanceEntryID = nullUUIDPtrFrom(state.FinanceEntryID)
	if state.FinanceSourceVersion.Valid {
		version := int64(state.FinanceSourceVersion.Int32)
		payslip.FinanceSourceVersion = &version
	}
	payslip.FinancePaymentID = nullUUIDPtrFrom(state.FinancePaymentID)
	payslip.MoneyAccountID = nullUUIDPtrFrom(state.MoneyAccountID)
	payslip.PaidAt = nullTimePtr(state.PaidAt)
	payslip.DocumentDraftHash = nullStringPtr(state.DocumentDraftHash)
	settled, err := queries.GetPayslipAdvanceSettlementAmount(ctx, sqlcgen.GetPayslipAdvanceSettlementAmountParams{OrgID: org, PayslipID: payslip.ID})
	if err != nil {
		return Payslip{}, err
	}
	payslip.AdvanceSettlementMinor, err = strconv.ParseInt(settled, 10, 64)
	if err != nil {
		return Payslip{}, fmt.Errorf("people: payslip advance settlement: %w", err)
	}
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
