package people

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
)

// ErrEmployeeSubjectLinked means an employee's account subject already belongs
// to another party, so the employee cannot be that member's party.
var ErrEmployeeSubjectLinked = errors.New("employee subject is already linked to another party")

// EmployeeParty is what People asks the party directory to hold for one
// employee. Link is the stored link, zero when the employee has none yet.
type EmployeeParty struct {
	Link         *EmployeeLink
	Profile      EmployeeProfile
	ActorSubject string
}

// EmployeeLink is the party and engagement that hold one employee.
type EmployeeLink struct {
	EmployeeID   string
	PartyID      uuid.UUID
	EngagementID uuid.UUID
}

// PartyPort is the parties directory People writes through (ADR-052). Both
// methods run inside the People transaction, so the document and its parties
// commit or roll back together. Adapters live in the composition root.
type PartyPort interface {
	// SyncEmployee creates or updates the party and engagement of one employee
	// and returns the link to store. It is idempotent.
	SyncEmployee(ctx context.Context, tx *sql.Tx, in EmployeeParty) (EmployeeLink, error)
	// DeactivateEmployee retires the party of an employee removed from the
	// document. The link stays stored, so a later save reactivates it.
	DeactivateEmployee(ctx context.Context, tx *sql.Tx, link EmployeeLink, actorSubject string) error
}
