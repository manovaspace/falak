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

// A cheque or guarantee advertises no actions without a permission checker, even
// for an owner whose static role would hold every permission.
func TestChequeAndGuaranteeAllowedActionsFailClosedWithoutChecker(t *testing.T) {
	var cheque, guarantee []string
	app := fiber.New()
	app.Get("/", func(c fiber.Ctx) error {
		c.Locals("principal", identity.Principal{
			Subject: "u1",
			OrgID:   uuid.New(),
			Roles:   []authorization.Role{identity.RoleOwner},
		})
		eval := newActionEvaluator(c, Handler{})
		cheque = computeChequeAllowedActionsWithEval(eval, Cheque{
			Purpose: ChequePurposePayment, Direction: ChequeDirectionIssued, Status: ChequeStatusCleared,
		})
		guarantee = computeGuaranteeAllowedActionsWithEval(eval, Guarantee{Status: ChequeStatusHeld})
		return c.SendStatus(fiber.StatusOK)
	})
	res, err := app.Test(httptest.NewRequest("GET", "/", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if cheque == nil || len(cheque) != 0 {
		t.Fatalf("cheque allowed_actions without checker = %#v, want empty non-nil slice", cheque)
	}
	if guarantee == nil || len(guarantee) != 0 {
		t.Fatalf("guarantee allowed_actions without checker = %#v, want empty non-nil slice", guarantee)
	}
}
