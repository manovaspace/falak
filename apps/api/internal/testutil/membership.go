package testutil

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

// ActiveMembers is an identity membership port that lists every subject as an
// active member. Tests that grant roles to arbitrary subjects wire it in place
// of the Orbit Auth gateway. It satisfies identity.MembershipPort structurally.
type ActiveMembers struct{}

// ActiveMember always reports an active membership.
func (ActiveMembers) ActiveMember(fiber.Ctx, uuid.UUID, string) (bool, error) {
	return true, nil
}
