package inventory

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

// TestMovementBatchAuthorizationPicksCheckByAction: a receive batch runs the
// receive check; every other action, and a body that does not parse, runs the
// write check.
func TestMovementBatchAuthorizationPicksCheckByAction(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{name: "receive runs the receive check", body: `{"action":"receive"}`, want: "receive"},
		{name: "transfer runs the write check", body: `{"action":"transfer"}`, want: "write"},
		{name: "consume runs the write check", body: `{"action":"consume"}`, want: "write"},
		{name: "adjust runs the write check", body: `{"action":"adjust"}`, want: "write"},
		{name: "unparseable body runs the write check", body: `{"action":`, want: "write"},
		{name: "empty body runs the write check", body: ``, want: "write"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var ran string
			stub := func(name string) fiber.Handler {
				return func(c fiber.Ctx) error {
					ran = name
					return c.SendStatus(fiber.StatusNoContent)
				}
			}
			app := fiber.New()
			app.Post("/movements/batches", movementBatchAuthorization(stub("receive"), stub("write")))

			req := httptest.NewRequest(http.MethodPost, "/movements/batches", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			_ = resp.Body.Close()
			if ran != tc.want {
				t.Fatalf("check run = %q, want %q", ran, tc.want)
			}
		})
	}
}
