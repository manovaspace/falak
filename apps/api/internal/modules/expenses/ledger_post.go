package expenses

// The journal side of the money write paths (ADR-088, manovaspace/falak#834).
//
// Every helper here reads one posted row inside the caller's transaction and
// hands the record to the ledger package through the ledger store. The same
// loader serves the write paths and the backfill (BackfillLedger), so a record
// gets the same lines whichever path writes it first.
//
// Three outcomes, kept apart:
//   - a skip: the record has no journal entry by design (a payment with no
//     counterparty, an uncleared cheque payment, a payment that settles a non-bill
//     entry, an entry whose money is not yet paid, a draft). Nothing is written.
//   - a refusal (ledgerstore.RefusedError): the pure posting or the loader refused
//     the record. A user-facing write logs it with the record type, id and error,
//     writes no journal entry for that record, and goes on. The backfill collects
//     it as a gap and exits non-zero.
//   - a database failure: returned, and the caller's transaction rolls back.
//
// A posting into a closed fiscal period is a fourth outcome: the ledger store
// returns ErrPeriodClosed, journalRefusal turns it into ErrPeriodClosed, and the
// write rolls back, so the user gets the period_closed error. It is not logged and
// skipped (ADR-088).
//
// Edits are journaled by version. An entry's journal key carries its version
// (expenses.expenses.version, bumped by the revisions recorder on every change).
// A change posts the new version and a reversal of the previous version's entry,
// in the same transaction (resyncLedgerEntryTx). When the previous version's month
// is closed, the change is a late correction instead: both posts go to the open
// period at the change time and point at the previous version (correctLedgerEntryTx).

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/ledger"
	ledgerstore "github.com/manovaspace/falak/apps/api/internal/modules/ledger/store"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

// Source types of the journal keys. The version of an entry is its expenses
// version; a reversal is keyed by the version it reverses. A payment is never
// edited, so its version is always 1.
const (
	ledgerSourceEntry         = "expense_entry"
	ledgerSourceEntryReversal = "expense_entry_reversal"
	ledgerSourcePayment       = "expense_payment"
	ledgerSourcePaymentVoid   = "expense_payment_void"
	ledgerPaymentVersion      = 1

	ledgerRecordEntry   = "entry"
	ledgerRecordPayment = "payment"
)

// ledgerRow is one loaded record: the pure record, its business date, and its
// state. Skip is non-empty when the record has no journal entry by design.
type ledgerRow struct {
	Record   ledger.Record
	At       time.Time
	Status   string
	VoidedAt *time.Time
	Skip     string
}

func refused(format string, args ...any) error {
	return &ledgerstore.RefusedError{Err: fmt.Errorf(format, args...)}
}

// loadLedgerEntry reads an entry as the ledger sees it. A draft is skipped. A
// shape the loader cannot post is a refusal.
func loadLedgerEntry(ctx context.Context, q *sqlcgen.Queries, orgID, entryID uuid.UUID) (ledgerRow, error) {
	row, err := q.LedgerEntryForJournal(ctx, sqlcgen.LedgerEntryForJournalParams{OrgID: orgID, ID: entryID})
	if err != nil {
		return ledgerRow{}, fmt.Errorf("ledger: load entry %s: %w", entryID, err)
	}
	if row.RecordStatus != "posted" && row.RecordStatus != "void" {
		return ledgerRow{Status: row.RecordStatus, Skip: "draft entry"}, nil
	}
	if !row.BusinessAt.Valid {
		return ledgerRow{}, refused("entry %s has no business date", entryID)
	}
	if row.Version < 1 {
		return ledgerRow{}, refused("entry %s has no version", entryID)
	}
	out := ledgerRow{At: row.BusinessAt.Time, Status: row.RecordStatus, VoidedAt: nullTimePtr(row.VoidedAt)}
	r := ledger.Record{
		SourceType:    ledgerSourceEntry,
		SourceID:      entryID,
		SourceVersion: int(row.Version),
		AmountMinor:   row.AmountMinor,
		SiteID:        optionalUUID(row.SiteID),
		PersonID:      optionalUUID(row.PersonPartyID),
	}
	switch row.Type {
	case "in", "out":
		if !row.CategoryID.Valid {
			return ledgerRow{}, refused("entry %s has no category", entryID)
		}
		nature, err := q.GetExpenseCategoryNature(ctx, sqlcgen.GetExpenseCategoryNatureParams{OrgID: orgID, ID: row.CategoryID.UUID})
		if err != nil {
			return ledgerRow{}, err
		}
		dir := ledgerDirection(row.Type)
		r.EntryType = ledger.EntryType(row.Type)
		r.Nature = ledger.Nature(nature)
		r.PartyID = optionalUUID(row.CounterpartyPartyID)
		// DEFAULT (ledger hooks, #836, D6): a person is posted only where the account of the
		// nature takes person detail. The person of any other nature is not journaled.
		person := r.PersonID
		r.PersonID = nil
		if ledger.NatureTakesPerson(r.Nature) {
			r.PersonID = person
		}
		// DEFAULT (ledger hooks, #836): an advance's employee is its party. Account 1210 is
		// party detail only, so the employee is the party when no counterparty is set.
		if r.Nature == ledger.NatureFinancing && r.PartyID == nil {
			r.PartyID = person
		}
		if r.PartyID != nil && ledger.IsBill(r.Nature, dir) {
			// A bill posts its payable (manovaspace/falak#693, D14): the total less the
			// received shortfall. The journal key carries the bill's payable generation, so
			// a moved shortfall re-posts under the next key (resyncLedgerEntryTx).
			payable := row.AmountMinor - min(row.PayableReductionMinor, row.AmountMinor)
			if payable == 0 {
				out.Skip = "payable is zero: the received quantity covers the bill"
				return out, nil
			}
			key, err := ledgerEntryKeyVersion(row.Version, row.PayableLedgerGeneration)
			if err != nil {
				return ledgerRow{}, refused("entry %s: %v", entryID, err)
			}
			r.AmountMinor = payable
			r.SourceVersion = key
			// A bill posts to payable or receivable. Its money is the payment record that
			// settles it.
			out.Record = r
			return out, nil
		}
		payments, err := q.LedgerEntryPayments(ctx, sqlcgen.LedgerEntryPaymentsParams{OrgID: orgID, EntryID: entryID})
		if err != nil {
			return ledgerRow{}, err
		}
		// DEFAULT (ledger hooks): a paid asset sale to a named buyer is money only (E13).
		// Account 1301 takes no party detail, so the buyer is not passed. A sale on
		// credit has no rule; it has no money side and is skipped below.
		if r.Nature == ledger.NatureAssets && dir == ledger.DirectionIn {
			r.PartyID = nil
		}
		// A voided payment moved no money: only live payments are the money side, so a
		// reopened day close (its payment voided) reads as an unpaid entry.
		var live []sqlcgen.LedgerEntryPaymentsRow
		for _, p := range payments {
			if !p.VoidedAt.Valid {
				live = append(live, p)
			}
		}
		switch len(live) {
		case 0:
			// A cheque bank fee is paid on the entry itself: it has no payment row, and
			// its money account is the entry's account. The source type tells it apart
			// from an unpaid entry that carries an account.
			source, err := q.LedgerEntrySource(ctx, sqlcgen.LedgerEntrySourceParams{OrgID: orgID, ID: entryID})
			if err != nil {
				return ledgerRow{}, err
			}
			if !source.SourceType.Valid || source.SourceType.String != "cheque" || !source.AccountID.Valid {
				out.Skip = "entry has no money side (no party and no payment)"
				return out, nil
			}
			if err := setLedgerMoney(ctx, q, orgID, source.AccountID.UUID, &r); err != nil {
				return ledgerRow{}, err
			}
		case 1:
			if !live[0].MoneyAccountID.Valid {
				if r.Nature == ledger.NatureFinancing && dir == ledger.DirectionIn && r.PartyID != nil {
					break
				}
				out.Skip = "payment of the entry has no money account"
				return out, nil
			}
			if err := setLedgerMoney(ctx, q, orgID, live[0].MoneyAccountID.UUID, &r); err != nil {
				return ledgerRow{}, err
			}
		default:
			out.Skip = "entry is paid by more than one payment (split payments are not journaled)"
			return out, nil
		}
	case "transfer":
		if !row.AccountID.Valid || !row.ToMoneyAccountID.Valid {
			return ledgerRow{}, refused("transfer %s has no money account on one side", entryID)
		}
		r.EntryType = ledger.EntryTransfer
		if err := setLedgerMoney(ctx, q, orgID, row.AccountID.UUID, &r); err != nil {
			return ledgerRow{}, err
		}
		if err := setLedgerToMoney(ctx, q, orgID, row.ToMoneyAccountID.UUID, &r); err != nil {
			return ledgerRow{}, err
		}
	case "opening", "adjustment":
		var dir ledger.Direction
		switch {
		case row.AdjustmentDirection.Valid && row.AdjustmentDirection.String == "in":
			dir = ledger.DirectionIn
		case row.AdjustmentDirection.Valid && row.AdjustmentDirection.String == "out":
			dir = ledger.DirectionOut
		default:
			out.Skip = row.Type + " entry without a stored direction"
			return out, nil
		}
		if !row.AccountID.Valid {
			return ledgerRow{}, refused("%s entry %s has no money account", row.Type, entryID)
		}
		r.EntryType = ledger.EntryType(row.Type)
		r.Direction = dir
		if err := setLedgerMoney(ctx, q, orgID, row.AccountID.UUID, &r); err != nil {
			return ledgerRow{}, err
		}
	default:
		out.Skip = fmt.Sprintf("entry type %q is not journaled yet", row.Type)
		return out, nil
	}
	out.Record = r
	return out, nil
}

// loadLedgerPayment reads a payment as the ledger sees it. Only a payment to a
// bill is a journal record of its own; the rest is skipped with the reason.
func loadLedgerPayment(ctx context.Context, q *sqlcgen.Queries, orgID, paymentID uuid.UUID) (ledgerRow, error) {
	row, err := q.LedgerPaymentForJournal(ctx, sqlcgen.LedgerPaymentForJournalParams{OrgID: orgID, ID: paymentID})
	if err != nil {
		return ledgerRow{}, fmt.Errorf("ledger: load payment %s: %w", paymentID, err)
	}
	out := ledgerRow{At: row.PaidAt, VoidedAt: nullTimePtr(row.VoidedAt)}
	if row.ChequeID.Valid {
		if !row.ChequeStatus.Valid || row.ChequeStatus.String != string(ChequeStatusCleared) {
			out.Skip = "cheque-linked payment (cheque is not cleared yet)"
			return out, nil
		}
		if row.ChequeStatusAt.Valid {
			out.At = row.ChequeStatusAt.Time
		}
	}
	switch {
	case !row.CounterpartyPartyID.Valid:
		out.Skip = "payment without a counterparty: its entry carries the money"
		return out, nil
	case !row.MoneyAccountID.Valid:
		out.Skip = "payment without a money account (non-cash settlement, journaled on the financing entry)"
		return out, nil
	}
	allocated, err := q.LedgerPaymentAllocatedEntries(ctx, sqlcgen.LedgerPaymentAllocatedEntriesParams{OrgID: orgID, PaymentID: paymentID})
	if err != nil {
		return ledgerRow{}, err
	}
	for _, entry := range allocated {
		if (entry.Type != "in" && entry.Type != "out") || !entry.Nature.Valid ||
			!ledger.IsBill(ledger.Nature(entry.Nature.String), ledgerDirection(entry.Type)) {
			out.Skip = "payment settles a non-bill entry: its money is on the entry"
			return out, nil
		}
	}
	r := ledger.Record{
		Payment:       true,
		Direction:     ledger.Direction(row.Direction),
		PartyID:       optionalUUID(row.CounterpartyPartyID),
		SiteID:        optionalUUID(row.SiteID),
		AmountMinor:   row.AmountMinor,
		SourceType:    ledgerSourcePayment,
		SourceID:      paymentID,
		SourceVersion: ledgerPaymentVersion,
	}
	if err := setLedgerMoney(ctx, q, orgID, row.MoneyAccountID.UUID, &r); err != nil {
		return ledgerRow{}, err
	}
	out.Record = r
	return out, nil
}

func ledgerDirection(entryType string) ledger.Direction {
	if entryType == "out" {
		return ledger.DirectionOut
	}
	return ledger.DirectionIn
}

// setLedgerMoney fills the money side of a record from its money account row. The
// holder is set only for a personal account, the only kind that takes one.
func setLedgerMoney(ctx context.Context, q *sqlcgen.Queries, orgID, accountID uuid.UUID, r *ledger.Record) error {
	account, err := q.LedgerMoneyAccount(ctx, sqlcgen.LedgerMoneyAccountParams{OrgID: orgID, ID: accountID})
	if err != nil {
		return fmt.Errorf("ledger: money account %s: %w", accountID, err)
	}
	id := accountID
	r.MoneyKind = ledger.MoneyKind(account.Kind)
	r.TipBox = account.IsTipBox
	r.MoneyAccountID = &id
	if r.MoneyKind == ledger.MoneyPersonal {
		r.MoneyHolderID = optionalUUID(account.HolderPartyID)
	}
	return nil
}

func setLedgerToMoney(ctx context.Context, q *sqlcgen.Queries, orgID, accountID uuid.UUID, r *ledger.Record) error {
	account, err := q.LedgerMoneyAccount(ctx, sqlcgen.LedgerMoneyAccountParams{OrgID: orgID, ID: accountID})
	if err != nil {
		return fmt.Errorf("ledger: receiving money account %s: %w", accountID, err)
	}
	id := accountID
	r.ToMoneyKind = ledger.MoneyKind(account.Kind)
	r.ToTipBox = account.IsTipBox
	r.ToMoneyAccountID = &id
	// The holder of a receiving personal account is its party on the 2210 line (#836).
	r.ToMoneyHolderID = nil
	if r.ToMoneyKind == ledger.MoneyPersonal {
		r.ToMoneyHolderID = optionalUUID(account.HolderPartyID)
	}
	return nil
}

// ledgerPayableGenerationStride spaces the journal key of a bill by its payable
// generation (manovaspace/falak#693, D14). Generation 0 keeps the expense version as
// the key, so a bill journaled before its shortfall moved keeps its key.
const ledgerPayableGenerationStride = 1000000

// ledgerEntryKeyVersion returns the journal source version of an entry: its expense
// version at generation 0, and version plus generation times the stride after that.
// Every (version, generation) pair gives a distinct key, so a re-post never collides
// with an earlier posting, including when a shortfall returns to an earlier value.
func ledgerEntryKeyVersion(version int64, generation int32) (int, error) {
	if version < 1 || version >= ledgerPayableGenerationStride {
		return 0, fmt.Errorf("version %d is outside the journal key range", version)
	}
	if generation < 0 {
		return 0, fmt.Errorf("payable generation %d is negative", generation)
	}
	key := int64(version) + int64(generation)*ledgerPayableGenerationStride
	if key > math.MaxInt32 {
		return 0, fmt.Errorf("payable generation %d exceeds the journal key range", generation)
	}
	return int(key), nil
}

// journalRefusal decides what a user-facing write does with an error from the
// journal. A refusal is logged with the record and dropped; a posting into a
// closed fiscal period is returned as ErrPeriodClosed; any other error (a database
// failure) is returned as it is. A returned error rolls the write back.
func journalRefusal(err error, recordType string, recordID uuid.UUID) error {
	if err == nil {
		return nil
	}
	var refusal *ledgerstore.RefusedError
	if errors.As(err, &refusal) {
		slog.Default().Warn("ledger refused record; no journal entry written",
			"record_type", recordType, "record_id", recordID.String(), "error", err.Error())
		return nil
	}
	if errors.Is(err, ledgerstore.ErrPeriodClosed) {
		return ErrPeriodClosed
	}
	return err
}

// backfillPeriodRefusal turns a posting into a closed period into a refusal for the
// backfill: the record is listed as a gap, the run goes on, and the record is not
// written into a locked month.
func backfillPeriodRefusal(err error) error {
	if errors.Is(err, ledgerstore.ErrPeriodClosed) {
		return &ledgerstore.RefusedError{Err: err}
	}
	return err
}

// loadLedgerBefore reads an entry's journal row before a change. A refusal is
// logged and the entry is read as not journaled, so no reversal is written for it.
func loadLedgerBefore(ctx context.Context, tx *sql.Tx, orgID, entryID uuid.UUID) (ledgerRow, error) {
	row, err := loadLedgerEntry(ctx, sqlcgen.New(tx), orgID, entryID)
	if err == nil {
		return row, nil
	}
	if rerr := journalRefusal(err, ledgerRecordEntry, entryID); rerr != nil {
		return ledgerRow{}, rerr
	}
	return ledgerRow{Skip: err.Error()}, nil
}

// postLedgerEntryTx journals an entry as it is now. A skip writes nothing.
func postLedgerEntryTx(ctx context.Context, tx *sql.Tx, orgID, entryID uuid.UUID) error {
	row, err := loadLedgerEntry(ctx, sqlcgen.New(tx), orgID, entryID)
	if err != nil {
		return journalRefusal(err, ledgerRecordEntry, entryID)
	}
	if row.Skip != "" {
		return nil
	}
	_, err = ledgerstore.PostTx(ctx, tx, row.Record, row.At)
	return journalRefusal(err, ledgerRecordEntry, entryID)
}

// postLedgerEntryWithPaymentsTx journals an entry and every payment allocated to it.
// The write paths that create an entry with its payments call it last.
func postLedgerEntryWithPaymentsTx(ctx context.Context, tx *sql.Tx, orgID, entryID uuid.UUID) error {
	if err := postLedgerEntryTx(ctx, tx, orgID, entryID); err != nil {
		return err
	}
	payments, err := sqlcgen.New(tx).LedgerEntryPayments(ctx, sqlcgen.LedgerEntryPaymentsParams{OrgID: orgID, EntryID: entryID})
	if err != nil {
		return err
	}
	for _, payment := range payments {
		if err := postLedgerPaymentTx(ctx, tx, orgID, payment.ID); err != nil {
			return err
		}
	}
	return nil
}

// postLedgerPaymentTx journals a payment as it is now. A skip writes nothing.
func postLedgerPaymentTx(ctx context.Context, tx *sql.Tx, orgID, paymentID uuid.UUID) error {
	row, err := loadLedgerPayment(ctx, sqlcgen.New(tx), orgID, paymentID)
	if err != nil {
		return journalRefusal(err, ledgerRecordPayment, paymentID)
	}
	if row.Skip != "" {
		return nil
	}
	_, err = postPaymentJournal(ctx, tx, row)
	return journalRefusal(err, ledgerRecordPayment, paymentID)
}

// postLedgerPaymentReversalTx journals the void of a payment: the original (if it
// is not posted yet) and the reversal dated at the void. Call it after the void is
// written.
func postLedgerPaymentReversalTx(ctx context.Context, tx *sql.Tx, orgID, paymentID uuid.UUID) error {
	return postLedgerPaymentTx(ctx, tx, orgID, paymentID)
}

// postPaymentJournal posts the original of a payment and, when it is voided, its
// reversal dated at the void. Both are idempotent under their keys. It reports
// whether either inserted a journal entry.
func postPaymentJournal(ctx context.Context, tx *sql.Tx, row ledgerRow) (bool, error) {
	original, err := ledgerstore.PostTx(ctx, tx, row.Record, row.At)
	if err != nil {
		return false, err
	}
	if row.VoidedAt == nil {
		return original.Inserted, nil
	}
	voided := row.Record
	reversalRecord := ledger.Record{
		EntryType:     ledger.EntryReversal,
		Reverses:      &voided,
		SourceType:    ledgerSourcePaymentVoid,
		SourceID:      voided.SourceID,
		SourceVersion: ledgerPaymentVersion,
	}
	// A void of a payment in a closed month is a late correction: the reversal
	// posts at the void time, in the open period, and points at the original.
	closed, err := ledgerstore.IsPeriodClosedTx(ctx, tx, row.At)
	if err != nil {
		return false, err
	}
	if closed {
		reversalRecord.CorrectsSource = &voided
	}
	reversal, err := ledgerstore.PostTx(ctx, tx, reversalRecord, *row.VoidedAt)
	if err != nil {
		return false, err
	}
	return original.Inserted || reversal.Inserted, nil
}

// resyncLedgerEntryTx brings the journal of an entry in line with its stored state
// after a change in the same transaction. prev is the entry's journal row read
// before the change; the entry's stored state after the change is read here.
//
//  1. The new state is posted under its version, when it is posted (not voided).
//     A refusal here is logged and leaves the previous journal as it was.
//  2. The previous version is reversed, when it was posted and not reversed yet,
//     by a reversal keyed by its version. The original is posted first when it is
//     not in the journal, so the reversal always has its original.
//
// An edit posts both steps; a void posts only the reversal (the stored state is
// void); a restore of a voided entry posts only the new version. A change to an
// entry whose previous version sits in a closed fiscal period is a late correction
// (correctLedgerEntryTx) and posts in the open period.
func resyncLedgerEntryTx(ctx context.Context, tx *sql.Tx, orgID, entryID uuid.UUID, prev ledgerRow, changedAt time.Time) error {
	current, err := loadLedgerEntry(ctx, sqlcgen.New(tx), orgID, entryID)
	if err != nil {
		return journalRefusal(err, ledgerRecordEntry, entryID)
	}
	if prev.Skip == "" && prev.Status == "posted" {
		closed, err := ledgerstore.IsPeriodClosedTx(ctx, tx, prev.At)
		if err != nil {
			return err
		}
		if closed {
			return correctLedgerEntryTx(ctx, tx, entryID, prev, current, changedAt)
		}
	}
	if current.Skip == "" && current.Status == "posted" {
		if _, err := ledgerstore.PostTx(ctx, tx, current.Record, current.At); err != nil {
			return journalRefusal(err, ledgerRecordEntry, entryID)
		}
	}
	if prev.Skip != "" || prev.Status != "posted" {
		return nil
	}
	original := prev.Record
	if _, err := ledgerstore.PostTx(ctx, tx, original, prev.At); err != nil {
		return journalRefusal(err, ledgerRecordEntry, entryID)
	}
	at := changedAt
	if current.VoidedAt != nil {
		at = *current.VoidedAt
	}
	_, err = ledgerstore.PostTx(ctx, tx, ledger.Record{
		EntryType:     ledger.EntryReversal,
		Reverses:      &original,
		SourceType:    ledgerSourceEntryReversal,
		SourceID:      entryID,
		SourceVersion: original.SourceVersion,
	}, at)
	return journalRefusal(err, ledgerRecordEntry, entryID)
}

// correctLedgerEntryTx journals a change to an entry whose previous version is in a
// closed fiscal period (ADR-088, late correction). The original is never edited. The
// new version and the reversal of the previous version post at changedAt (the
// reversal at the void time when the entry is voided), in the open period, and both
// carry corrects_source_id pointing at the previous version's journal entry. The
// original is posted first when it is missing; in a closed period that refuses the
// change with ErrPeriodClosed, because a correction needs its original.
func correctLedgerEntryTx(ctx context.Context, tx *sql.Tx, entryID uuid.UUID, prev, current ledgerRow, changedAt time.Time) error {
	original := prev.Record
	if _, err := ledgerstore.PostTx(ctx, tx, original, prev.At); err != nil {
		return journalRefusal(err, ledgerRecordEntry, entryID)
	}
	if current.Skip == "" && current.Status == "posted" {
		next := current.Record
		next.CorrectsSource = &original
		if _, err := ledgerstore.PostTx(ctx, tx, next, changedAt); err != nil {
			return journalRefusal(err, ledgerRecordEntry, entryID)
		}
	}
	at := changedAt
	if current.VoidedAt != nil {
		at = *current.VoidedAt
	}
	_, err := ledgerstore.PostTx(ctx, tx, ledger.Record{
		EntryType:      ledger.EntryReversal,
		Reverses:       &original,
		CorrectsSource: &original,
		SourceType:     ledgerSourceEntryReversal,
		SourceID:       entryID,
		SourceVersion:  original.SourceVersion,
	}, at)
	return journalRefusal(err, ledgerRecordEntry, entryID)
}

// LedgerJournalReposter is the ledger's LedgerReposter (M8, manovaspace/falak#693). It
// re-posts a bill's journal entry when the bill's received shortfall moves: the live
// posting is reversed under its key and the bill is posted under its next generation key,
// in the same transaction. The other actions are journaled by their write paths, so the
// reposter does nothing for them. Wired in the app; a nil reposter keeps the journal as it
// was.
type LedgerJournalReposter struct{}

// NewLedgerJournalReposter returns the journal reposter the app wires into the expenses
// store.
func NewLedgerJournalReposter() LedgerJournalReposter {
	return LedgerJournalReposter{}
}

// RepostExpenseTx implements LedgerReposter. It is idempotent: when the live posting already
// has the same key and amount as the bill now posts, it writes nothing.
func (LedgerJournalReposter) RepostExpenseTx(ctx context.Context, tx *sql.Tx, event LedgerRepostEvent) error {
	if event.Action != ledgerActionPayableReduction || event.journalBefore == nil {
		return nil
	}
	prev := *event.journalBefore
	current, err := loadLedgerEntry(ctx, sqlcgen.New(tx), event.OrgID, event.ExpenseID)
	if err != nil {
		return journalRefusal(err, ledgerRecordEntry, event.ExpenseID)
	}
	if prev.Skip == "" && current.Skip == "" && prev.Status == "posted" && current.Status == "posted" &&
		prev.Record.SourceVersion == current.Record.SourceVersion && prev.Record.AmountMinor == current.Record.AmountMinor {
		return nil
	}
	return resyncLedgerEntryTx(ctx, tx, event.OrgID, event.ExpenseID, prev, time.Now().UTC())
}

// ledgerBackfillEntry journals one posted entry of the backfill, at its current
// version. It reports whether a journal entry was inserted.
func ledgerBackfillEntry(ctx context.Context, tx *sql.Tx, orgID, entryID uuid.UUID) (bool, string, error) {
	row, err := loadLedgerEntry(ctx, sqlcgen.New(tx), orgID, entryID)
	if err != nil {
		return false, "", err
	}
	if row.Skip != "" {
		return false, row.Skip, nil
	}
	posted, err := ledgerstore.PostTx(ctx, tx, row.Record, row.At)
	if err != nil {
		return false, "", backfillPeriodRefusal(err)
	}
	return posted.Inserted, "", nil
}

// ledgerBackfillPayment journals one payment of the backfill, with its reversal
// when it is voided. It reports whether a journal entry was inserted.
func ledgerBackfillPayment(ctx context.Context, tx *sql.Tx, orgID, paymentID uuid.UUID) (bool, string, error) {
	row, err := loadLedgerPayment(ctx, sqlcgen.New(tx), orgID, paymentID)
	if err != nil {
		return false, "", err
	}
	if row.Skip != "" {
		return false, row.Skip, nil
	}
	wrote, err := postPaymentJournal(ctx, tx, row)
	return wrote, "", backfillPeriodRefusal(err)
}

// Payment void rule (ledger). A non-bill entry's money is its payment: the loader
// reads live payments only. So when a payment is voided, every non-bill entry it is
// allocated to is resynced in the same transaction (resyncLedgerEntryTx): its journal
// is reversed at the void and re-posted from its stored state. A bill is never
// resynced here: a voided bill payment reverses the payment record (P1/P2), not the
// bill. The rule is the same for the write path and the backfill.
type ledgerPaymentEntry struct {
	EntryID uuid.UUID
	Before  ledgerRow
}

// loadLedgerPaymentEntriesBeforeTx reads the journal row of each non-bill entry a
// payment is allocated to, before the payment is voided. Call it before the void.
func loadLedgerPaymentEntriesBeforeTx(ctx context.Context, tx *sql.Tx, orgID, paymentID uuid.UUID) ([]ledgerPaymentEntry, error) {
	allocated, err := sqlcgen.New(tx).LedgerPaymentAllocatedEntries(ctx, sqlcgen.LedgerPaymentAllocatedEntriesParams{OrgID: orgID, PaymentID: paymentID})
	if err != nil {
		return nil, err
	}
	var out []ledgerPaymentEntry
	for _, entry := range allocated {
		// The same bill test the payment loader uses: a bill entry is not resynced.
		if (entry.Type == "in" || entry.Type == "out") && entry.Nature.Valid &&
			ledger.IsBill(ledger.Nature(entry.Nature.String), ledgerDirection(entry.Type)) {
			continue
		}
		before, err := loadLedgerBefore(ctx, tx, orgID, entry.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, ledgerPaymentEntry{EntryID: entry.ID, Before: before})
	}
	return out, nil
}

// resyncLedgerPaymentEntriesTx resyncs the entries read by loadLedgerPaymentEntriesBeforeTx
// after the payment void, in the same transaction.
func resyncLedgerPaymentEntriesTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, entries []ledgerPaymentEntry) error {
	changedAt := time.Now().UTC()
	for _, entry := range entries {
		if err := resyncLedgerEntryTx(ctx, tx, orgID, entry.EntryID, entry.Before, changedAt); err != nil {
			return err
		}
	}
	return nil
}

func optionalUUID(id uuid.NullUUID) *uuid.UUID {
	if !id.Valid {
		return nil
	}
	value := id.UUID
	return &value
}

func nullTimePtr(t sql.NullTime) *time.Time {
	if !t.Valid {
		return nil
	}
	value := t.Time
	return &value
}
