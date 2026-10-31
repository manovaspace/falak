package inventory

import "testing"

func TestEscapeSearchKeepsLikeMetacharactersLiteral(t *testing.T) {
	for input, want := range map[string]string{
		"":           "",
		"milk":       "milk",
		"100%":       `100\%`,
		"a_b":        `a\_b`,
		`back\slash`: `back\\slash`,
		"آب پرتقال":  "آب پرتقال",
	} {
		if got := escapeSearch(input); got != want {
			t.Errorf("escapeSearch(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestSearchPatternWrapsEscapedTerm(t *testing.T) {
	if got := searchPattern(""); got != "" {
		t.Fatalf("searchPattern(\"\") = %q, want empty", got)
	}
	if got := searchPattern("50%"); got != `%50\%%` {
		t.Fatalf(`searchPattern("50%%") = %q`, got)
	}
}
