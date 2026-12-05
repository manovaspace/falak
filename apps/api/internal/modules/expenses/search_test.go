package expenses

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestLikeEscapedKeepsWildcardsLiteral(t *testing.T) {
	for input, want := range map[string]string{
		"":           "",
		"milk":       "milk",
		"100%":       `100\%`,
		"a_b":        `a\_b`,
		`back\slash`: `back\\slash`,
		"آب پرتقال":  "آب پرتقال",
	} {
		if got := likeEscaped(input); got != want {
			t.Errorf("likeEscaped(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestExpenseFiltersBuildsNormalisedSearchAndStatus(t *testing.T) {
	app := newTestApp()
	var where, rank string
	var args []any
	var buildErr error
	app.Get("/", func(c fiber.Ctx) error {
		where, args, rank, buildErr = expenseFilters(c)
		return c.SendStatus(204)
	})
	response, err := app.Test(httptest.NewRequest("GET", "/?q=%D8%A2%D8%A8&status=paid", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 204 {
		t.Fatalf("status = %d, want 204", response.StatusCode)
	}
	if buildErr != nil {
		t.Fatal(buildErr)
	}
	if len(args) != 2 {
		t.Fatalf("args = %#v, want the search term and status", args)
	}
	if args[0] != "آب" {
		t.Fatalf("search arg = %#v, want the literal term", args[0])
	}
	if args[1] != "paid" {
		t.Fatalf("status arg = %#v, want paid", args[1])
	}
	for _, fragment := range []string{"search_norm($1)", "similarity(search_norm(r.title), search_norm($1))", "pay.paid >= (r.amount_minor_units - r.payable_reduction_minor_units)"} {
		if !strings.Contains(where, fragment) {
			t.Fatalf("where clause missing %q: %s", fragment, where)
		}
	}
	for _, fragment := range []string{"THEN 0", "THEN 1", "ELSE 2"} {
		if !strings.Contains(rank, fragment) {
			t.Fatalf("rank missing %q: %s", fragment, rank)
		}
	}
}

func TestExpenseFiltersRejectsUnknownStatus(t *testing.T) {
	app := newTestApp()
	var buildErr error
	app.Get("/", func(c fiber.Ctx) error {
		_, _, _, buildErr = expenseFilters(c)
		return c.SendStatus(204)
	})
	if _, err := app.Test(httptest.NewRequest("GET", "/?status=lost", nil), fiber.TestConfig{Timeout: 0}); err != nil {
		t.Fatal(err)
	}
	if buildErr == nil {
		t.Fatal("unknown status was accepted")
	}
}
