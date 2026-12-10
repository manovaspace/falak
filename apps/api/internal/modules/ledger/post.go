package ledger

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// Errors returned by Post and CheckBalanced. Callers match them with errors.Is.
var (
	ErrUnknownEntryType       = errors.New("ledger: unknown entry type")
	ErrUnknownDirection       = errors.New("ledger: unknown direction")
	ErrUnknownNature          = errors.New("ledger: unknown nature")
	ErrUnknownMoneyKind       = errors.New("ledger: unknown money account kind")
	ErrUnknownAccount         = errors.New("ledger: unknown account code")
	ErrAmountNotPositive      = errors.New("ledger: amount must be positive minor units")
	ErrDirectionRequired      = errors.New("ledger: direction is required for this record")
	ErrDirectionMismatch      = errors.New("ledger: direction does not match entry type")
	ErrDirectionNotDefined    = errors.New("ledger: nature has no meaning in this direction")
	ErrNatureRequired         = errors.New("ledger: nature is required for in and out entries")
	ErrFieldNotAllowed        = errors.New("ledger: field is not allowed on this record")
	ErrMoneyAccountRequired   = errors.New("ledger: money account is required when the posting moves money")
	ErrMoneyAccountIDRequired = errors.New("ledger: money account id is required when the posting moves money")
	ErrMoneyOnBill            = errors.New("ledger: a bill with a party posts to payable or receivable; it must not carry a money account (pay it with a payment record)")
	ErrTipBoxKind             = errors.New("ledger: tip box applies only to cash_box")
	ErrHolderRequired         = errors.New("ledger: personal money account needs its holder party")
	ErrHolderNotAllowed       = errors.New("ledger: holder party applies only to personal money accounts")
	ErrTransferSameAccount    = errors.New("ledger: transfer needs two distinct money accounts")
	ErrPaymentEntryType       = errors.New("ledger: a payment has no entry type")
	ErrPartyRequired          = errors.New("ledger: counterparty party is required")
	ErrDetailMissing          = errors.New("ledger: account needs a party or person detail that is missing")
	ErrReversalRecord         = errors.New("ledger: reversal needs its original record")
	ErrReversalFields         = errors.New("ledger: reversal takes only its original record")
	ErrUnbalanced             = errors.New("ledger: journal entry is not balanced")
	ErrLineInvalid            = errors.New("ledger: journal line is invalid")
)

// Post returns the balanced journal lines of one record. It is a pure function:
// the same record always gives the same lines. An invalid record is an error,
// never a silent skip, and so is a set of lines that do not balance.
func Post(r Record) ([]Line, error) {
	var (
		lines []Line
		err   error
	)
	switch {
	case r.Payment:
		lines, err = postPayment(r)
	case r.EntryType == EntryReversal:
		lines, err = postReversal(r)
	case r.EntryType == EntryIn, r.EntryType == EntryOut:
		lines, err = postEntry(r)
	case r.EntryType == EntryTransfer:
		lines, err = postTransfer(r)
	case r.EntryType == EntryOpening:
		lines, err = postBalance(r, AccountOpeningEquity)
	case r.EntryType == EntryAdjustment:
		lines, err = postBalance(r, AccountDiscrepancy)
	default:
		err = fmt.Errorf("%w: %q", ErrUnknownEntryType, r.EntryType)
	}
	if err != nil {
		return nil, err
	}
	if err := checkLines(lines); err != nil {
		return nil, err
	}
	if err := checkDetailUsed(r, lines); err != nil {
		return nil, err
	}
	if err := CheckBalanced(lines); err != nil {
		return nil, err
	}
	return lines, nil
}

// CheckBalanced reports an error unless every line is valid and the debit sum
// equals the credit sum. Post calls it on its own output.
func CheckBalanced(lines []Line) error {
	if len(lines) < 2 {
		return fmt.Errorf("%w: %d line(s)", ErrUnbalanced, len(lines))
	}
	var debit, credit int64
	for _, l := range lines {
		if l.AmountMinor <= 0 {
			return fmt.Errorf("%w: amount %d on %s", ErrLineInvalid, l.AmountMinor, l.Account)
		}
		switch l.Side {
		case SideDebit:
			debit += l.AmountMinor
		case SideCredit:
			credit += l.AmountMinor
		default:
			return fmt.Errorf("%w: side %q on %s", ErrLineInvalid, l.Side, l.Account)
		}
	}
	if debit != credit {
		return fmt.Errorf("%w: debits %d, credits %d", ErrUnbalanced, debit, credit)
	}
	return nil
}

// postEntry posts an in or out entry of a nature. The nature account takes the
// side of the direction (out: debit, in: credit); the counter account is the
// opposite side and is either the party's payable or receivable (an unpaid bill)
// or the money account.
func postEntry(r Record) ([]Line, error) {
	dir, err := entryDirection(r)
	if err != nil {
		return nil, err
	}
	if err := checkAmount(r); err != nil {
		return nil, err
	}
	if err := rejectTransferFields(r); err != nil {
		return nil, err
	}
	if r.Nature == "" {
		return nil, ErrNatureRequired
	}
	rule, ok := natureRules[r.Nature]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownNature, r.Nature)
	}
	if dir != rule.Normal && !rule.OtherAllowed {
		return nil, fmt.Errorf("%w: %s %s", ErrDirectionNotDefined, r.Nature, dir)
	}
	if r.PartyID != nil && rule.Billable && (dir == rule.Normal || rule.BillOnOther) {
		if r.MoneyKind != "" || r.MoneyAccountID != nil || r.MoneyHolderID != nil || r.TipBox {
			return nil, ErrMoneyOnBill
		}
		counter := AccountReceivable
		if rule.Normal == DirectionOut && !(r.Nature == NatureAssets && dir == DirectionIn) {
			counter = AccountPayable
		}
		return pairLines(dir, rule.Account, counter, nil, r), nil
	}
	// Q2: a non-cash financing in entry with a party settles an advance against
	// salary payable (Dr 2101, Cr 1210), with no money line.
	if r.Nature == NatureFinancing && dir == DirectionIn && r.PartyID != nil &&
		r.MoneyKind == "" && r.MoneyAccountID == nil && r.MoneyHolderID == nil && !r.TipBox {
		return pairLines(dir, rule.Account, AccountPayable, nil, r), nil
	}
	counter, err := moneyCode(r.MoneyKind, r.TipBox, r.MoneyHolderID, r.MoneyAccountID)
	if err != nil {
		return nil, err
	}
	return pairLines(dir, rule.Account, counter, r.MoneyAccountID, r), nil
}

// postPayment posts a payment of a bill. Paying a payable (out) debits the
// payable and credits money; receiving a receivable (in) debits money and credits
// the receivable. A payment always carries the counterparty.
func postPayment(r Record) ([]Line, error) {
	if r.EntryType != "" {
		return nil, ErrPaymentEntryType
	}
	if r.Nature != "" {
		return nil, fmt.Errorf("%w: nature on a payment", ErrFieldNotAllowed)
	}
	if err := rejectTransferFields(r); err != nil {
		return nil, err
	}
	dir, err := requireDirection(r)
	if err != nil {
		return nil, err
	}
	if err := checkAmount(r); err != nil {
		return nil, err
	}
	if r.PartyID == nil {
		return nil, ErrPartyRequired
	}
	account := AccountReceivable
	if dir == DirectionOut {
		account = AccountPayable
	}
	counter, err := moneyCode(r.MoneyKind, r.TipBox, r.MoneyHolderID, r.MoneyAccountID)
	if err != nil {
		return nil, err
	}
	return pairLines(dir, account, counter, r.MoneyAccountID, r), nil
}

// postBalance posts an opening or adjustment against one equity account:
// in debits money and credits equity; out debits equity and credits money.
func postBalance(r Record, equity string) ([]Line, error) {
	dir, err := requireDirection(r)
	if err != nil {
		return nil, err
	}
	if r.Nature != "" {
		return nil, fmt.Errorf("%w: nature on %s", ErrFieldNotAllowed, r.EntryType)
	}
	if err := rejectTransferFields(r); err != nil {
		return nil, err
	}
	if err := checkAmount(r); err != nil {
		return nil, err
	}
	counter, err := moneyCode(r.MoneyKind, r.TipBox, r.MoneyHolderID, r.MoneyAccountID)
	if err != nil {
		return nil, err
	}
	return pairLines(dir, equity, counter, r.MoneyAccountID, r), nil
}

// postTransfer posts a move between two of the organization's money accounts:
// debit the receiving account, credit the sending account. It has no nature.
func postTransfer(r Record) ([]Line, error) {
	if r.Direction != "" {
		return nil, fmt.Errorf("%w: direction on a transfer", ErrFieldNotAllowed)
	}
	if r.Nature != "" {
		return nil, fmt.Errorf("%w: nature on a transfer", ErrFieldNotAllowed)
	}
	if r.PartyID != nil || r.PersonID != nil {
		return nil, fmt.Errorf("%w: party or person on a transfer", ErrFieldNotAllowed)
	}
	if r.Reverses != nil || r.Payment {
		return nil, fmt.Errorf("%w: payment or reversal fields on a transfer", ErrFieldNotAllowed)
	}
	if err := checkAmount(r); err != nil {
		return nil, err
	}
	from, err := moneyCode(r.MoneyKind, r.TipBox, r.MoneyHolderID, r.MoneyAccountID)
	if err != nil {
		return nil, err
	}
	to, err := moneyCode(r.ToMoneyKind, r.ToTipBox, r.ToMoneyHolderID, r.ToMoneyAccountID)
	if err != nil {
		return nil, err
	}
	if *r.MoneyAccountID == *r.ToMoneyAccountID {
		return nil, ErrTransferSameAccount
	}
	// A personal account is a liability to its holder (D5): its line carries the holder
	// as party on each side of the transfer (#836, D11 amended).
	toLine := newLine(SideDebit, to, r.AmountMinor, r, r.ToMoneyAccountID)
	if to == AccountPersonalCurrent {
		toLine.PartyID = r.ToMoneyHolderID
	}
	return []Line{
		toLine,
		newLine(SideCredit, from, r.AmountMinor, r, r.MoneyAccountID),
	}, nil
}

// postReversal returns the mirror of the original's lines: every debit becomes a
// credit and the reverse. The reversal record carries only Reverses.
func postReversal(r Record) ([]Line, error) {
	if r.Reverses == nil {
		return nil, ErrReversalRecord
	}
	base := r
	base.Reverses = nil
	base.EntryType = ""
	if base != (Record{}) {
		return nil, ErrReversalFields
	}
	original, err := Post(*r.Reverses)
	if err != nil {
		return nil, err
	}
	return mirror(original), nil
}

// pairLines builds the two lines of a posting. Out: debit the account, credit the
// counter. In: debit the counter, credit the account.
func pairLines(dir Direction, account, counter string, counterMoneyID *uuid.UUID, r Record) []Line {
	if dir == DirectionOut {
		return []Line{
			newLine(SideDebit, account, r.AmountMinor, r, nil),
			newLine(SideCredit, counter, r.AmountMinor, r, counterMoneyID),
		}
	}
	return []Line{
		newLine(SideDebit, counter, r.AmountMinor, r, counterMoneyID),
		newLine(SideCredit, account, r.AmountMinor, r, nil),
	}
}

// newLine builds one line. The site is on every line. Party and person are set
// only where the account has that detail (see detailFor).
func newLine(side Side, code string, amount int64, r Record, moneyID *uuid.UUID) Line {
	party, person := detailFor(code, r)
	return Line{
		Side:           side,
		Account:        code,
		AmountMinor:    amount,
		SiteID:         r.SiteID,
		PartyID:        party,
		PersonID:       person,
		MoneyAccountID: moneyID,
	}
}

// detailFor returns the party and person a line on the account carries. The
// personal money account is the exception: its party is the holder.
func detailFor(code string, r Record) (party, person *uuid.UUID) {
	if code == AccountPersonalCurrent {
		return r.MoneyHolderID, nil
	}
	acc, ok := lookupAccount(code)
	if !ok {
		return nil, nil
	}
	if acc.PartyDetail {
		party = r.PartyID
	}
	if acc.PersonDetail {
		person = r.PersonID
	}
	return party, person
}

// moneyCode resolves the account of a money side. It is an error when the kind is
// unknown, when a tip box is not a cash box, when the account id is missing, and
// when a personal account lacks its holder or a holder is given for another kind.
func moneyCode(kind MoneyKind, tipBox bool, holder, accountID *uuid.UUID) (string, error) {
	if kind == "" {
		return "", ErrMoneyAccountRequired
	}
	code, ok := moneyAccountCodes[kind]
	if !ok {
		return "", fmt.Errorf("%w: %q", ErrUnknownMoneyKind, kind)
	}
	if tipBox {
		if kind != MoneyCashBox {
			return "", ErrTipBoxKind
		}
		code = AccountTipBox
	}
	if accountID == nil {
		return "", ErrMoneyAccountIDRequired
	}
	if kind == MoneyPersonal {
		if holder == nil {
			return "", ErrHolderRequired
		}
	} else if holder != nil {
		return "", ErrHolderNotAllowed
	}
	return code, nil
}

// entryDirection is the direction of an in or out entry. EntryType carries it;
// a Direction that disagrees is an error.
func entryDirection(r Record) (Direction, error) {
	var dir Direction
	switch r.EntryType {
	case EntryIn:
		dir = DirectionIn
	case EntryOut:
		dir = DirectionOut
	default:
		return "", fmt.Errorf("%w: %q", ErrUnknownEntryType, r.EntryType)
	}
	if r.Direction != "" && r.Direction != dir {
		return "", ErrDirectionMismatch
	}
	return dir, nil
}

// requireDirection returns the record's direction, which must be in or out.
func requireDirection(r Record) (Direction, error) {
	switch r.Direction {
	case DirectionIn, DirectionOut:
		return r.Direction, nil
	case "":
		return "", ErrDirectionRequired
	default:
		return "", fmt.Errorf("%w: %q", ErrUnknownDirection, r.Direction)
	}
}

func checkAmount(r Record) error {
	if r.AmountMinor <= 0 {
		return fmt.Errorf("%w: %d", ErrAmountNotPositive, r.AmountMinor)
	}
	return nil
}

// rejectTransferFields refuses the transfer-only fields and the reversal and
// payment markers on an entry or a payment.
func rejectTransferFields(r Record) error {
	switch {
	case r.ToMoneyKind != "":
		return fmt.Errorf("%w: to_money_kind", ErrFieldNotAllowed)
	case r.ToTipBox:
		return fmt.Errorf("%w: to_tip_box", ErrFieldNotAllowed)
	case r.ToMoneyAccountID != nil:
		return fmt.Errorf("%w: to_money_account_id", ErrFieldNotAllowed)
	case r.Reverses != nil:
		return fmt.Errorf("%w: reverses", ErrFieldNotAllowed)
	}
	return nil
}

// checkLines verifies each line: its account exists, its amount is positive, and
// the account's required detail is present.
func checkLines(lines []Line) error {
	for _, l := range lines {
		acc, ok := lookupAccount(l.Account)
		if !ok {
			return fmt.Errorf("%w: %q", ErrUnknownAccount, l.Account)
		}
		if l.AmountMinor <= 0 {
			return fmt.Errorf("%w: amount %d on %s", ErrLineInvalid, l.AmountMinor, l.Account)
		}
		if acc.PartyRequired && l.PartyID == nil {
			return fmt.Errorf("%w: party on %s", ErrDetailMissing, l.Account)
		}
		if acc.PersonRequired && l.PersonID == nil {
			return fmt.Errorf("%w: person on %s", ErrDetailMissing, l.Account)
		}
	}
	return nil
}

// checkDetailUsed refuses a party or person that no line carries. Such a value
// would be dropped silently (an owner with a party, for example).
func checkDetailUsed(r Record, lines []Line) error {
	if r.PartyID != nil && !anyLine(lines, func(l Line) bool { return l.PartyID != nil && *l.PartyID == *r.PartyID }) {
		return fmt.Errorf("%w: party is not used by this posting", ErrFieldNotAllowed)
	}
	if r.PersonID != nil && !anyLine(lines, func(l Line) bool { return l.PersonID != nil && *l.PersonID == *r.PersonID }) {
		return fmt.Errorf("%w: person is not used by this posting", ErrFieldNotAllowed)
	}
	return nil
}

func anyLine(lines []Line, match func(Line) bool) bool {
	for _, l := range lines {
		if match(l) {
			return true
		}
	}
	return false
}

// mirror swaps the debit and credit side of every line.
func mirror(lines []Line) []Line {
	out := make([]Line, len(lines))
	for i, l := range lines {
		if l.Side == SideDebit {
			l.Side = SideCredit
		} else {
			l.Side = SideDebit
		}
		out[i] = l
	}
	return out
}
