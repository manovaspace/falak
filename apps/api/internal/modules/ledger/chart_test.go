package ledger

import (
	"regexp"
	"testing"
)

var codePattern = regexp.MustCompile(`^[1-5][0-9]{3}$`)

func TestChartCodesUniqueAndClassed(t *testing.T) {
	seen := map[string]bool{}
	classByDigit := map[byte]Class{
		'1': ClassAsset, '2': ClassLiability, '3': ClassEquity, '4': ClassIncome, '5': ClassExpense,
	}
	for _, a := range Chart() {
		if !codePattern.MatchString(a.Code) {
			t.Errorf("account %q is not a 4-digit code in 1xxx-5xxx", a.Code)
		}
		if seen[a.Code] {
			t.Errorf("account %q is defined twice", a.Code)
		}
		seen[a.Code] = true
		if want := classByDigit[a.Code[0]]; a.Class != want {
			t.Errorf("account %q has class %q, want %q from its first digit", a.Code, a.Class, want)
		}
		if a.NameFA == "" || a.NameEN == "" {
			t.Errorf("account %q needs both a Persian and an English name", a.Code)
		}
	}
}

// natureClass is the expected class of the one account each nature maps to.
var natureClass = map[Nature]Class{
	NatureSales:         ClassIncome,
	NatureOtherIncome:   ClassIncome,
	NatureCostOfSales:   ClassExpense,
	NatureStaff:         ClassExpense,
	NatureOperating:     ClassExpense,
	NatureTax:           ClassExpense,
	NatureAssets:        ClassAsset,
	NatureOwner:         ClassEquity,
	NatureFinancing:     ClassAsset,
	NatureHeldForOthers: ClassLiability,
}

// TestEveryNatureMapsToOneAccount: each of the ten natures has exactly one
// account in the rule table, that account exists in the chart, and it has the
// expected class.
func TestEveryNatureMapsToOneAccount(t *testing.T) {
	if len(natureRules) != len(natureClass) {
		t.Fatalf("natureRules has %d natures, want %d", len(natureRules), len(natureClass))
	}
	for nature, class := range natureClass {
		rule, ok := natureRules[nature]
		if !ok {
			t.Errorf("nature %q has no rule", nature)
			continue
		}
		acc, ok := lookupAccount(rule.Account)
		if !ok {
			t.Errorf("nature %q maps to %q, which is not in the chart", nature, rule.Account)
			continue
		}
		if acc.Class != class {
			t.Errorf("nature %q maps to %q (class %q), want class %q", nature, rule.Account, acc.Class, class)
		}
	}
}

// TestEveryMoneyKindMapsToOneAccount: each money kind, and the tip box, maps to
// one account in the chart, and no two of them share an account.
func TestEveryMoneyKindMapsToOneAccount(t *testing.T) {
	kinds := []MoneyKind{MoneyCashBox, MoneyPettyCash, MoneyBankAccount, MoneyBankCard, MoneyPOSTerminal, MoneyMarketplace, MoneyPersonal}
	if len(moneyAccountCodes) != len(kinds) {
		t.Fatalf("moneyAccountCodes has %d kinds, want %d", len(moneyAccountCodes), len(kinds))
	}
	// The tip box is cash_box with TipBox set; it is the eighth account.
	codes := map[string]string{"tip_box": AccountTipBox}
	for _, k := range kinds {
		codes[string(k)] = moneyAccountCodes[k]
	}
	owner := map[string]string{}
	for kind, code := range codes {
		if _, ok := lookupAccount(code); !ok {
			t.Errorf("money kind %q maps to %q, which is not in the chart", kind, code)
		}
		if other, dup := owner[code]; dup {
			t.Errorf("money kinds %q and %q share account %q", other, kind, code)
		}
		owner[code] = kind
	}
}
