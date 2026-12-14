package discrepancies

import (
	"encoding/json"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity/identitytest"
)

// allowedActionsFor runs computeAllowedActions inside a request whose locals
// are set by attach.
func allowedActionsFor(t *testing.T, attach func(c fiber.Ctx), d Discrepancy) []string {
	t.Helper()
	var got []string
	app := fiber.New()
	app.Get("/", func(c fiber.Ctx) error {
		attach(c)
		got = computeAllowedActions(c.Context(), d)
		return c.SendStatus(fiber.StatusOK)
	})
	res, err := app.Test(httptest.NewRequest("GET", "/", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	return got
}

var allDiscrepancyActions = []string{ActionResolve, ActionDismiss, ActionReassign, ActionReschedule}

func TestAllowedActionsFailClosedWithoutChecker(t *testing.T) {
	principal := identity.Principal{Subject: "u1", OrgID: uuid.New()}
	attachPrincipalOnly := func(c fiber.Ctx) { c.Locals("principal", principal) }
	open := Discrepancy{Status: StatusOpen}

	got := allowedActionsFor(t, attachPrincipalOnly, open)
	if got == nil || len(got) != 0 {
		t.Fatalf("allowed_actions without checker = %#v, want empty non-nil slice", got)
	}

	open.AllowedActions = got
	raw, err := json.Marshal(open)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	if string(fields["allowed_actions"]) != "[]" {
		t.Fatalf("serialized allowed_actions = %s, want []", fields["allowed_actions"])
	}
}

func TestAllowedActionsOrgWideGrant(t *testing.T) {
	principal := identity.Principal{Subject: "u1", OrgID: uuid.New()}
	stub := identitytest.Stub{Grants: []identitytest.Grant{{Permission: identity.PermDiscrepanciesResolve}}}
	attach := func(c fiber.Ctx) { identitytest.Attach(c, principal, stub) }

	siteID := uuid.New()
	if got := allowedActionsFor(t, attach, Discrepancy{Status: StatusOpen, SiteID: &siteID}); !slices.Equal(got, allDiscrepancyActions) {
		t.Fatalf("open item actions = %v, want %v", got, allDiscrepancyActions)
	}
	if got := allowedActionsFor(t, attach, Discrepancy{Status: StatusOpen}); !slices.Equal(got, allDiscrepancyActions) {
		t.Fatalf("open org-wide item actions = %v, want %v", got, allDiscrepancyActions)
	}
	if got := allowedActionsFor(t, attach, Discrepancy{Status: StatusResolved, SiteID: &siteID}); len(got) != 0 {
		t.Fatalf("resolved item actions = %v, want none", got)
	}
}

func TestAllowedActionsSiteScopedGrant(t *testing.T) {
	principal := identity.Principal{Subject: "u1", OrgID: uuid.New()}
	siteA := uuid.New()
	siteB := uuid.New()
	stub := identitytest.Stub{Grants: []identitytest.Grant{{
		Permission: identity.PermDiscrepanciesResolve,
		Sites:      []string{siteA.String()},
	}}}
	attach := func(c fiber.Ctx) { identitytest.Attach(c, principal, stub) }

	if got := allowedActionsFor(t, attach, Discrepancy{Status: StatusOpen, SiteID: &siteA}); !slices.Equal(got, allDiscrepancyActions) {
		t.Fatalf("site A item actions = %v, want %v", got, allDiscrepancyActions)
	}
	if got := allowedActionsFor(t, attach, Discrepancy{Status: StatusOpen, SiteID: &siteB}); len(got) != 0 {
		t.Fatalf("site B item actions = %v, want none", got)
	}
	// An item with no site is checked organization-wide, which site A alone does not grant.
	if got := allowedActionsFor(t, attach, Discrepancy{Status: StatusOpen}); len(got) != 0 {
		t.Fatalf("org-wide item actions = %v, want none", got)
	}
}
