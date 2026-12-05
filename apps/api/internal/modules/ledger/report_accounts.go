package ledger

// NatureAccount returns the one account a nature posts to (the posting contract,
// section 3). The reports read it to map journal lines back to natures.
func NatureAccount(nature Nature) (string, bool) {
	rule, ok := natureRules[nature]
	if !ok {
		return "", false
	}
	return rule.Account, true
}
