package ledger

// IsBill reports whether an entry of this nature and direction, when it has a
// party, posts to the party's payable or receivable instead of a money account
// (the bill rule of the posting contract, section 4, D2). Callers use it to decide
// whether a payment record is needed for the entry: a bill is paid by a separate
// payment record, any other entry carries its money on the entry itself.
func IsBill(nature Nature, dir Direction) bool {
	rule, ok := natureRules[nature]
	return ok && rule.Billable && (dir == rule.Normal || rule.BillOnOther)
}
