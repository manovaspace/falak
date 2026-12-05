package ledger

import "github.com/google/uuid"

// Record is one money record as the ledger sees it. It carries the facts a
// posting needs and nothing else.
//
// Which fields apply depends on the kind of record:
//   - Payment: set Payment, Direction and PartyID; EntryType and Nature stay empty.
//   - in / out entry: set EntryType and Nature. Direction is optional and, when
//     set, must equal EntryType. A bill with a party sets PartyID and no money
//     account; any other entry sets a money account.
//   - transfer: set EntryType, MoneyKind/TipBox/MoneyAccountID (from) and
//     ToMoneyKind/ToTipBox/ToMoneyAccountID (to). No Direction, Nature, party or person.
//   - opening or adjustment: set EntryType, Direction and one money account.
//     No Nature, party or person.
//   - reversal: set EntryType and Reverses only. The lines are the original's lines
//     with debit and credit swapped.
type Record struct {
	// Payment marks a payment record (a separate record kind, not an entry).
	Payment bool
	// EntryType is the entry type. Empty for payments.
	EntryType EntryType
	// Direction is in or out. Required for payments, opening and adjustment.
	Direction Direction
	// Nature is the closed nature of an in or out entry. Empty otherwise.
	Nature Nature

	// MoneyKind is the money account kind on the money side of the posting.
	MoneyKind MoneyKind
	// TipBox marks a cash_box that is the site's tip box (account 1102).
	TipBox bool
	// MoneyAccountID identifies the money account (per-account detail).
	MoneyAccountID *uuid.UUID
	// MoneyHolderID is the holder party of a personal money account. Required
	// for MoneyKind personal and forbidden for other kinds.
	MoneyHolderID *uuid.UUID

	// ToMoneyKind, ToTipBox and ToMoneyAccountID describe the receiving account
	// of a transfer.
	ToMoneyKind      MoneyKind
	ToTipBox         bool
	ToMoneyAccountID *uuid.UUID
	// ToMoneyHolderID is the holder party of a receiving personal account (#836).
	ToMoneyHolderID *uuid.UUID

	// AmountMinor is the amount in minor units. It must be positive except on a
	// reversal, which takes the amount of its original.
	AmountMinor int64

	// PartyID is the counterparty: the payee or payer of a bill, the party of a
	// payment, the employee of an advance.
	PartyID *uuid.UUID
	// PersonID is the person an owner, staff or tip line belongs to.
	PersonID *uuid.UUID
	// SiteID is the site of every line of the record.
	SiteID *uuid.UUID

	// SourceType, SourceID and SourceVersion point to the module record this
	// posting derives from (ADR-088). They are carried, not used for posting.
	SourceType    string
	SourceID      uuid.UUID
	SourceVersion int

	// Reverses is the original record of a reversal.
	Reverses *Record

	// CorrectsSource is the original record a late correction points at (ADR-088):
	// a change to an entry whose fiscal period is closed posts its new version and
	// its reversal in the open period, with this reference. The pure posting does
	// not read it; the ledger store resolves it to the original's journal entry.
	CorrectsSource *Record
}

// Line is one journal line. Exactly one of the debit and credit sides is set by
// Side; the amount is always positive.
type Line struct {
	Side        Side
	Account     string
	AmountMinor int64
	SiteID      *uuid.UUID
	PartyID     *uuid.UUID
	PersonID    *uuid.UUID
	// MoneyAccountID is set on lines that move money, so per-account cash is
	// reconstructable.
	MoneyAccountID *uuid.UUID
}
