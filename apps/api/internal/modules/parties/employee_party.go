package parties

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

// ErrEmployeeSubjectLinked means the account subject of an employee already
// belongs to a different party. Linking would make two parties one person, so
// the write is refused and nothing changes.
var ErrEmployeeSubjectLinked = errors.New("employee subject is already linked to another party")

const (
	maxPartyDisplayNameRunes = 120
	maxEngagementPositionLen = 120
)

// EmployeePartySync is the party and engagement that People asks the directory
// to hold for one employee. People owns the name, position, subject and active
// flag; the directory owns everything else on the party.
type EmployeePartySync struct {
	// PartyID and EngagementID are the stored link. Both are nil when the
	// employee has no party yet.
	PartyID      *uuid.UUID
	EngagementID *uuid.UUID
	DisplayName  string
	Position     *string
	// Subject is the Orbit account of the same person, nil when there is none.
	Subject      *string
	IsActive     bool
	ActorSubject string
}

// EmployeePartyLink is the party and engagement that hold one employee.
type EmployeePartyLink struct {
	PartyID      uuid.UUID
	EngagementID uuid.UUID
}

// SyncEmployeePartyTx creates or updates the staff party and its full-time
// engagement for one employee, inside the caller's transaction. A party is
// found by the stored link first, then by the account subject (so an employee
// who is also a member shares that member's party), and created only when
// neither exists. It is idempotent: a second call with the same input changes
// nothing.
//
// A party can be more than an employee. The sync therefore changes the party
// only as far as the employee owns it:
//   - the staff engagement always follows the employee's position and active flag;
//   - the party's name and active flag follow the employee only when the party
//     has no active role other than staff and no account subject;
//   - an employee without a subject never clears the party's subject; an
//     employee with one sets or changes it, and is refused when another party
//     holds it.
func (s *PostgresStore) SyncEmployeePartyTx(ctx context.Context, tx *sql.Tx, in EmployeePartySync) (EmployeePartyLink, error) {
	if tx == nil {
		return EmployeePartyLink{}, sql.ErrTxDone
	}
	org := orgID(ctx)
	q := s.queries.WithTx(tx)

	name := truncateRunes(strings.TrimSpace(in.DisplayName), maxPartyDisplayNameRunes)
	subject := sql.NullString{}
	if in.Subject != nil {
		if trimmed := strings.TrimSpace(*in.Subject); trimmed != "" {
			subject = sql.NullString{String: trimmed, Valid: true}
		}
	}
	position := trimNullString(in.Position, maxEngagementPositionLen)

	partyID := uuid.Nil
	if in.PartyID != nil {
		partyID = *in.PartyID
	}
	if subject.Valid {
		holder, err := q.GetPartyBySubject(ctx, sqlcgen.GetPartyBySubjectParams{OrgID: org, UserSubject: subject})
		switch {
		case err == nil:
			if partyID != uuid.Nil && holder.ID != partyID {
				return EmployeePartyLink{}, ErrEmployeeSubjectLinked
			}
			partyID = holder.ID
		case errors.Is(err, sql.ErrNoRows):
		default:
			return EmployeePartyLink{}, err
		}
	}

	if partyID == uuid.Nil {
		// A new party is created with the employee's name and flag. It is
		// inactive only when the employee is inactive and it has no subject,
		// because a party with a subject is someone who may sign in.
		inserted, err := q.InsertPartyRow(ctx, sqlcgen.InsertPartyRowParams{
			ID:               uuid.New(),
			OrgID:            org,
			Kind:             string(KindPerson),
			DisplayName:      name,
			UserSubject:      subject,
			IsActive:         in.IsActive || subject.Valid,
			Extras:           []byte("{}"),
			CreatedBySubject: in.ActorSubject,
		})
		if err != nil {
			return EmployeePartyLink{}, err
		}
		p, err := mapPartyRow(inserted)
		if err != nil {
			return EmployeePartyLink{}, err
		}
		if err := s.recordPartyCreatedTx(ctx, tx, org, p, in.ActorSubject); err != nil {
			return EmployeePartyLink{}, err
		}
		partyID = p.ID
	} else {
		if err := s.syncExistingEmployeePartyTx(ctx, tx, q, org, partyID, name, subject, in.IsActive, in.ActorSubject); err != nil {
			return EmployeePartyLink{}, err
		}
	}

	if _, err := q.UpsertPartyRole(ctx, sqlcgen.UpsertPartyRoleParams{
		ID: uuid.New(), OrgID: org, PartyID: partyID, Role: string(RoleStaff),
	}); err != nil {
		return EmployeePartyLink{}, err
	}

	engagementID, err := s.syncEmployeeEngagementTx(ctx, q, org, partyID, in.EngagementID, position, in.IsActive)
	if err != nil {
		return EmployeePartyLink{}, err
	}
	return EmployeePartyLink{PartyID: partyID, EngagementID: engagementID}, nil
}

// DeactivateEmployeePartyTx retires an employee who left the document or was
// deactivated. The staff engagement is always made inactive. The party is made
// inactive only when it is the employee's alone (no other active role and no
// account subject). The account subject is never cleared, so the party keeps
// the member it belongs to and a later sync reuses it.
func (s *PostgresStore) DeactivateEmployeePartyTx(ctx context.Context, tx *sql.Tx, link EmployeePartyLink, actor string) error {
	if tx == nil {
		return sql.ErrTxDone
	}
	org := orgID(ctx)
	q := s.queries.WithTx(tx)

	existing, err := q.GetPartyRowForUpdate(ctx, sqlcgen.GetPartyRowForUpdateParams{OrgID: org, ID: link.PartyID})
	if err != nil {
		return err
	}
	if existing.IsActive {
		free, err := s.partyOnlyEmployeeTx(ctx, q, org, existing)
		if err != nil {
			return err
		}
		if free {
			if err := s.updatePartyTx(ctx, tx, q, org, existing, existing.DisplayName, false, actor); err != nil {
				return err
			}
		}
	}

	eg, err := q.GetPartyEngagementForUpdate(ctx, sqlcgen.GetPartyEngagementForUpdateParams{OrgID: org, PartyID: link.PartyID, ID: link.EngagementID})
	if err != nil {
		return err
	}
	if eg.IsActive {
		if _, err := q.UpdatePartyEngagement(ctx, sqlcgen.UpdatePartyEngagementParams{
			OrgID:           org,
			PartyID:         link.PartyID,
			ID:              link.EngagementID,
			SiteID:          eg.SiteID,
			Type:            eg.Type,
			Label:           eg.Label,
			Position:        eg.Position,
			StartsOn:        eg.StartsOn,
			EndsOn:          eg.EndsOn,
			Insured:         eg.Insured,
			InsuranceNumber: eg.InsuranceNumber,
			IsActive:        false,
		}); err != nil {
			return err
		}
	}
	return nil
}

// syncExistingEmployeePartyTx applies one employee to a party that already
// exists: it sets or changes the subject when the employee has one, and takes
// the employee's name and active flag only when the party is the employee's
// alone.
func (s *PostgresStore) syncExistingEmployeePartyTx(ctx context.Context, tx *sql.Tx, q *sqlcgen.Queries, org, partyID uuid.UUID, name string, subject sql.NullString, active bool, actor string) error {
	existing, err := q.GetPartyRowForUpdate(ctx, sqlcgen.GetPartyRowForUpdateParams{OrgID: org, ID: partyID})
	if err != nil {
		return err
	}
	subjectAfter := existing.UserSubject
	if subject.Valid && existing.UserSubject != subject {
		if _, err := q.SetPartyUserSubject(ctx, sqlcgen.SetPartyUserSubjectParams{OrgID: org, ID: partyID, UserSubject: subject}); err != nil {
			return err
		}
		subjectAfter = subject
	}
	otherActive, err := q.CountActiveOtherPartyRoles(ctx, sqlcgen.CountActiveOtherPartyRolesParams{OrgID: org, PartyID: partyID})
	if err != nil {
		return err
	}
	own := otherActive == 0 && !subjectAfter.Valid

	nextName := existing.DisplayName
	nextActive := existing.IsActive
	if own {
		nextName = name
		nextActive = active
	}
	if nextName == existing.DisplayName && nextActive == existing.IsActive {
		if subjectAfter != existing.UserSubject {
			return s.recordPartyStateTx(ctx, tx, q, org, existing, actor)
		}
		return nil
	}
	return s.updatePartyTx(ctx, tx, q, org, existing, nextName, nextActive, actor)
}

// partyOnlyEmployeeTx reports whether a party belongs to its employee alone:
// no active role other than staff and no account subject.
func (s *PostgresStore) partyOnlyEmployeeTx(ctx context.Context, q *sqlcgen.Queries, org uuid.UUID, party sqlcgen.PartiesParty) (bool, error) {
	if party.UserSubject.Valid {
		return false, nil
	}
	otherActive, err := q.CountActiveOtherPartyRoles(ctx, sqlcgen.CountActiveOtherPartyRolesParams{OrgID: org, PartyID: party.ID})
	if err != nil {
		return false, err
	}
	return otherActive == 0, nil
}

// updatePartyTx writes a party's name and active flag, then records one
// revision with the row before and after.
func (s *PostgresStore) updatePartyTx(ctx context.Context, tx *sql.Tx, q *sqlcgen.Queries, org uuid.UUID, existing sqlcgen.PartiesParty, name string, active bool, actor string) error {
	if _, err := q.UpdatePartyRow(ctx, sqlcgen.UpdatePartyRowParams{
		OrgID:        org,
		ID:           existing.ID,
		Kind:         existing.Kind,
		DisplayName:  name,
		FirstName:    existing.FirstName,
		LastName:     existing.LastName,
		NationalCode: existing.NationalCode,
		LegalName:    existing.LegalName,
		NationalID:   existing.NationalID,
		EconomicCode: existing.EconomicCode,
		Mobile:       existing.Mobile,
		Email:        existing.Email,
		Description:  existing.Description,
		IsActive:     active,
		Extras:       existing.Extras,
	}); err != nil {
		return err
	}
	return s.recordPartyStateTx(ctx, tx, q, org, existing, actor)
}

// recordPartyStateTx records an update revision from the row as it was to the
// row as it is now.
func (s *PostgresStore) recordPartyStateTx(ctx context.Context, tx *sql.Tx, q *sqlcgen.Queries, org uuid.UUID, before sqlcgen.PartiesParty, actor string) error {
	reloaded, err := q.GetPartyRow(ctx, sqlcgen.GetPartyRowParams{OrgID: org, ID: before.ID})
	if err != nil {
		return err
	}
	beforeParty, err := mapPartyRow(before)
	if err != nil {
		return err
	}
	afterParty, err := mapPartyRow(reloaded)
	if err != nil {
		return err
	}
	return s.recordPartyChangeTx(ctx, tx, org, actor, beforeParty, afterParty)
}

// syncEmployeeEngagementTx keeps the stored full-time engagement in line with
// the employee's position and active flag, or creates it when there is none.
func (s *PostgresStore) syncEmployeeEngagementTx(ctx context.Context, q *sqlcgen.Queries, org, partyID uuid.UUID, engagementID *uuid.UUID, position sql.NullString, active bool) (uuid.UUID, error) {
	if engagementID == nil {
		inserted, err := q.InsertPartyEngagement(ctx, sqlcgen.InsertPartyEngagementParams{
			ID:       uuid.New(),
			OrgID:    org,
			PartyID:  partyID,
			Type:     string(EngagementFullTime),
			Position: position,
			IsActive: active,
		})
		if err != nil {
			return uuid.Nil, err
		}
		return inserted.ID, nil
	}
	eg, err := q.GetPartyEngagementForUpdate(ctx, sqlcgen.GetPartyEngagementForUpdateParams{OrgID: org, PartyID: partyID, ID: *engagementID})
	if err != nil {
		return uuid.Nil, err
	}
	if eg.Position.String == position.String && eg.Position.Valid == position.Valid && eg.IsActive == active {
		return eg.ID, nil
	}
	updated, err := q.UpdatePartyEngagement(ctx, sqlcgen.UpdatePartyEngagementParams{
		OrgID:           org,
		PartyID:         partyID,
		ID:              eg.ID,
		SiteID:          eg.SiteID,
		Type:            eg.Type,
		Label:           eg.Label,
		Position:        position,
		StartsOn:        eg.StartsOn,
		EndsOn:          eg.EndsOn,
		Insured:         eg.Insured,
		InsuranceNumber: eg.InsuranceNumber,
		IsActive:        active,
	})
	if err != nil {
		return uuid.Nil, err
	}
	return updated.ID, nil
}

// recordPartyChangeTx appends an update revision for a party row that changed.
func (s *PostgresStore) recordPartyChangeTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, actor string, before, after Party) error {
	_, err := s.recordPartyUpdatedTx(ctx, tx, org, nil, actor, before, after, nil, false)
	return err
}

func truncateRunes(s string, limit int) string {
	if utf8.RuneCountInString(s) <= limit {
		return s
	}
	runes := []rune(s)
	return string(runes[:limit])
}
