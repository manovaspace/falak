package expenses

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// A request without a permission checker advertises no entry actions, even for
// a caller whose static role would hold every permission.
func TestEntryAllowedActionsFailClosedWithoutChecker(t *testing.T) {
	var got []string
	app := fiber.New()
	app.Get("/", func(c fiber.Ctx) error {
		c.Locals("principal", identity.Principal{
			Subject: "u1",
			OrgID:   uuid.New(),
			Roles:   []authorization.Role{identity.RoleOwner},
		})
		got = computeEntryAllowedActionsWithEval(newActionEvaluator(c, Handler{}), Entry{RecordStatus: "active"})
		return c.SendStatus(fiber.StatusOK)
	})
	res, err := app.Test(httptest.NewRequest("GET", "/", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if got == nil || len(got) != 0 {
		t.Fatalf("entry allowed_actions without checker = %#v, want empty non-nil slice", got)
	}
}
