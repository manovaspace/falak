package parties

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// A request without a permission checker advertises no party actions, even for
// a caller whose static role would hold every permission.
func TestPartyAllowedActionsFailClosedWithoutChecker(t *testing.T) {
	var got []string
	app := fiber.New()
	app.Get("/", func(c fiber.Ctx) error {
		c.Locals("principal", identity.Principal{
			Subject: "u1",
			OrgID:   uuid.New(),
			Roles:   []authorization.Role{identity.RoleOwner},
		})
		got = computePartyAllowedActionsWithPerms(resolvePartyActionPermissions(c), Party{})
		return c.SendStatus(fiber.StatusOK)
	})
	res, err := app.Test(httptest.NewRequest("GET", "/", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if got == nil || len(got) != 0 {
		t.Fatalf("party allowed_actions without checker = %#v, want empty non-nil slice", got)
	}
}
