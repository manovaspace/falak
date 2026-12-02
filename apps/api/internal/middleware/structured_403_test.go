package middleware

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

func TestStructured403FieldsOnRespondErrorAndErrorHandler(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler})
	app.Get("/period-closed", func(c fiber.Ctx) error {
		return apierr.New(fiber.StatusForbidden, apierr.PeriodClosed, "fiscal period is closed")
	})
	app.Get("/module-disabled", func(c fiber.Ctx) error {
		return RespondError(c, fiber.StatusForbidden, apierr.ModuleNotEnabled, "module is not enabled for this organization", fiber.Map{"module": "people"})
	})
	app.Get("/member-suspended", func(c fiber.Ctx) error {
		return RespondError(c, fiber.StatusForbidden, apierr.MembershipSuspended, "membership is suspended")
	})

	cases := []struct {
		path          string
		wantError     string
		wantReason    string
		wantFixableBy []string
		wantModule    string
	}{
		{
			path:          "/period-closed",
			wantError:     "period_closed",
			wantReason:    "period_closed",
			wantFixableBy: []string{"owner", "admin", "accountant"},
		},
		{
			path:          "/module-disabled",
			wantError:     "module_not_enabled",
			wantReason:    "module_not_enabled",
			wantFixableBy: []string{"owner"},
			wantModule:    "people",
		},
		{
			path:          "/member-suspended",
			wantError:     "membership_suspended",
			wantReason:    "member_suspended",
			wantFixableBy: []string{"owner", "admin"},
		},
		{
			path:          "/amount-limit",
			wantError:     "amount_limit_exceeded",
			wantReason:    "amount_limit_exceeded",
			wantFixableBy: []string{"owner", "admin"},
		},
		{
			path:          "/forbidden",
			wantError:     "forbidden",
			wantReason:    "forbidden",
			wantFixableBy: []string{"owner", "admin"},
		},
	}

	app.Get("/amount-limit", func(c fiber.Ctx) error {
		return RespondError(c, fiber.StatusForbidden, apierr.AmountLimitExceeded, "amount exceeds limit", fiber.Map{"limit_minor_units": 100})
	})
	app.Get("/forbidden", func(c fiber.Ctx) error {
		return apierr.New(fiber.StatusForbidden, apierr.Forbidden, "insufficient permission")
	})

	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			resp, err := app.Test(httptest.NewRequest(http.MethodGet, tc.path, nil), fiber.TestConfig{Timeout: 0})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != http.StatusForbidden {
				t.Fatalf("status = %d, want 403", resp.StatusCode)
			}
			raw, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			var body struct {
				Error      string   `json:"error"`
				Reason     string   `json:"reason"`
				FixableBy  []string `json:"fixable_by"`
				Module     string   `json:"module"`
				StatusCode int      `json:"statusCode"`
			}
			if err := json.Unmarshal(raw, &body); err != nil {
				t.Fatalf("decode %s: %v", raw, err)
			}
			if body.Error != tc.wantError {
				t.Fatalf("error = %q, want %q (raw=%s)", body.Error, tc.wantError, raw)
			}
			if body.Reason != tc.wantReason {
				t.Fatalf("reason = %q, want %q (raw=%s)", body.Reason, tc.wantReason, raw)
			}
			if !slices.Equal(body.FixableBy, tc.wantFixableBy) {
				t.Fatalf("fixable_by = %v, want %v (raw=%s)", body.FixableBy, tc.wantFixableBy, raw)
			}
			if tc.wantModule != "" && body.Module != tc.wantModule {
				t.Fatalf("module = %q, want %q", body.Module, tc.wantModule)
			}
		})
	}
}
