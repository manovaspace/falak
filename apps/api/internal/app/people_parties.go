package app

import (
	"context"
	"database/sql"
	"errors"

	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/people"
)

// NewPeoplePartyPort returns the People party port backed by the parties
// directory. The composition root wires it into the People store.
func NewPeoplePartyPort(store *parties.PostgresStore) people.PartyPort {
	return peoplePartyPort{store: store}
}

// peoplePartyPort adapts the parties directory to the People party port
// (ADR-052). People never names parties tables; it reaches them only here.
type peoplePartyPort struct{ store *parties.PostgresStore }

// SyncEmployee creates or updates the party and engagement of one employee in
// the caller's transaction.
func (p peoplePartyPort) SyncEmployee(ctx context.Context, tx *sql.Tx, in people.EmployeeParty) (people.EmployeeLink, error) {
	input := parties.EmployeePartySync{
		DisplayName:  in.Profile.DisplayName(),
		Position:     in.Profile.PositionLabel(),
		Subject:      in.Profile.Subject,
		IsActive:     in.Profile.Active,
		ActorSubject: in.ActorSubject,
	}
	if in.Link != nil {
		partyID, engagementID := in.Link.PartyID, in.Link.EngagementID
		input.PartyID = &partyID
		input.EngagementID = &engagementID
	}
	link, err := p.store.SyncEmployeePartyTx(ctx, tx, input)
	if errors.Is(err, parties.ErrEmployeeSubjectLinked) {
		return people.EmployeeLink{}, people.ErrEmployeeSubjectLinked
	}
	if err != nil {
		return people.EmployeeLink{}, err
	}
	return people.EmployeeLink{EmployeeID: in.Profile.ID, PartyID: link.PartyID, EngagementID: link.EngagementID}, nil
}

// DeactivateEmployee retires the party of an employee removed from the document.
func (p peoplePartyPort) DeactivateEmployee(ctx context.Context, tx *sql.Tx, link people.EmployeeLink, actorSubject string) error {
	return p.store.DeactivateEmployeePartyTx(ctx, tx, parties.EmployeePartyLink{PartyID: link.PartyID, EngagementID: link.EngagementID}, actorSubject)
}
