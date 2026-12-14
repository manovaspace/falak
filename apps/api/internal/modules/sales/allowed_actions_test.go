package sales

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

// dayCloseActionsFor runs computeDayCloseAllowedActions inside a request whose
// locals are set by attach.
func dayCloseActionsFor(t *testing.T, attach func(c fiber.Ctx), dc DayClose) []string {
	t.Helper()
	var got []string
	app := fiber.New()
	app.Get("/", func(c fiber.Ctx) error {
		attach(c)
		got = computeDayCloseAllowedActions(c.Context(), dc)
		return c.SendStatus(fiber.StatusOK)
	})
	res, err := app.Test(httptest.NewRequest("GET", "/", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	return got
}

var dayCloseOpenActions = []string{ActionEdit, ActionFinalize}

func dayCloseGrants(sites ...string) []identitytest.Grant {
	return []identitytest.Grant{
		{Permission: identity.PermSalesDayCloseWrite, Sites: sites},
		{Permission: identity.PermSalesDayCloseFinalize, Sites: sites},
		{Permission: identity.PermSalesDayCloseReopen, Sites: sites},
	}
}

func TestDayCloseAllowedActionsFailClosedWithoutChecker(t *testing.T) {
	principal := identity.Principal{Subject: "u1", OrgID: uuid.New()}
	attachPrincipalOnly := func(c fiber.Ctx) { c.Locals("principal", principal) }
	open := DayClose{Status: DayCloseStatusOpen, SiteID: uuid.New()}

	got := dayCloseActionsFor(t, attachPrincipalOnly, open)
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

func TestDayCloseAllowedActionsOrgWideGrant(t *testing.T) {
	principal := identity.Principal{Subject: "u1", OrgID: uuid.New()}
	stub := identitytest.Stub{Grants: dayCloseGrants()}
	attach := func(c fiber.Ctx) { identitytest.Attach(c, principal, stub) }

	open := DayClose{Status: DayCloseStatusOpen, SiteID: uuid.New()}
	if got := dayCloseActionsFor(t, attach, open); !slices.Equal(got, dayCloseOpenActions) {
		t.Fatalf("open day close actions = %v, want %v", got, dayCloseOpenActions)
	}
	closed := DayClose{Status: DayCloseStatusClosed, SiteID: uuid.New()}
	if got := dayCloseActionsFor(t, attach, closed); !slices.Equal(got, []string{ActionReopen}) {
		t.Fatalf("closed day close actions = %v, want [%s]", got, ActionReopen)
	}
}

func TestDayCloseAllowedActionsSiteScopedGrant(t *testing.T) {
	principal := identity.Principal{Subject: "u1", OrgID: uuid.New()}
	siteA := uuid.New()
	siteB := uuid.New()
	stub := identitytest.Stub{Grants: dayCloseGrants(siteA.String())}
	attach := func(c fiber.Ctx) { identitytest.Attach(c, principal, stub) }

	if got := dayCloseActionsFor(t, attach, DayClose{Status: DayCloseStatusOpen, SiteID: siteA}); !slices.Equal(got, dayCloseOpenActions) {
		t.Fatalf("site A day close actions = %v, want %v", got, dayCloseOpenActions)
	}
	if got := dayCloseActionsFor(t, attach, DayClose{Status: DayCloseStatusOpen, SiteID: siteB}); len(got) != 0 {
		t.Fatalf("site B day close actions = %v, want none", got)
	}
}
