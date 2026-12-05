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

// NatureTakesPerson reports whether the account of a nature carries person detail
// (section 4, D6). A person given for any other nature is not posted (#836).
func NatureTakesPerson(nature Nature) bool {
	code, ok := NatureAccount(nature)
	if !ok {
		return false
	}
	acc, ok := lookupAccount(code)
	return ok && acc.PersonDetail
}
