package inventory

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestMovementSummaryRejectsInvalidRequests(t *testing.T) {
	app := fiber.New()
	// Validation fails before the store is touched, so none is needed here.
	app.Get("/", (&Handler{}).GetMovementSummary)
	cases := map[string]string{
		"missing bounds":    "",
		"missing to":        "?from=2026-10-01",
		"inverted range":    "?from=2026-10-10&to=2026-10-01",
		"bad interval":      "?from=2026-10-01&to=2026-10-02&interval=week",
		"daily range cap":   "?from=2024-01-01&to=2026-01-01",
		"hourly range cap":  "?from=2026-09-01&to=2026-10-30&interval=3h",
		"unknown timezone":  "?from=2026-10-01&to=2026-10-02&timezone=Mars/Base",
		"local timezone":    "?from=2026-10-01&to=2026-10-02&timezone=Local",
		"bad date":          "?from=yesterday&to=2026-10-02",
		"overlong timezone": "?from=2026-10-01&to=2026-10-02&timezone=Aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	}
	for name, query := range cases {
		t.Run(name, func(t *testing.T) {
			res, err := app.Test(httptest.NewRequest("GET", "/"+query, nil))
			if err != nil {
				t.Fatal(err)
			}
			if res.StatusCode != 400 {
				t.Fatalf("status %d, want 400", res.StatusCode)
			}
		})
	}
}
