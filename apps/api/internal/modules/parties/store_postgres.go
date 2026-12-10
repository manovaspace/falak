package parties

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

const (
	maxDisplayName     = 120
	maxNamePart        = 80
	maxNationalCode    = 32
	maxLegalName       = 160
	maxEconomicCode    = 32
	maxMobileLen       = 32
	maxEmailLen        = 320
	maxDescriptionLen  = 500
	maxSubjectLen      = 128
	maxPaymentValueLen = 64
	maxBankCodeLen     = 32
	maxLabelLen        = 120
	maxInsuranceLen    = 64
)

var mobilePattern = regexp.MustCompile(`^[+0-9 -]{1,32}$`)

// PostgresStore persists parties, roles, immutable payment details,
// engagements, and revisions in schema parties.
type PostgresStore struct {
	db       *sql.DB
	queries  *sqlcgen.Queries
	recorder *revisions.Recorder
	sites    SiteReader
}

// NewPostgresStore constructs a parties PostgresStore.
func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{
		db:       db,
		queries:  sqlcgen.New(db),
		recorder: newPartyRecorder(),
	}
}

// WithSites wires the structure port used to verify site_id on engagements.
func (s *PostgresStore) WithSites(sites SiteReader) *PostgresStore {
	s.sites = sites
	return s
}

func orgID(ctx context.Context) uuid.UUID { return tenancy.MustOrg(ctx) }

func (s *PostgresStore) ListParties(ctx context.Context, filter ListPartiesFilter) ([]Party, int, error) {
	org := orgID(ctx)
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 {
		pageSize = 50
	}
	if pageSize > 200 {
		pageSize = 200
	}

	where, args := partyListWhere(org, filter)
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var total int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM parties.parties p`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	listArgs := append(append([]any{}, args...), pageSize, offset)
	query := partySelectColumns + ` FROM parties.parties p` + where +
		fmt.Sprintf(` ORDER BY p.is_active DESC, p.display_name ASC, p.id ASC LIMIT $%d OFFSET $%d`, len(listArgs)-1, len(listArgs))
	items, err := queryPartiesTx(ctx, tx, query, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	if err := hydratePartiesSubresourcesTx(ctx, tx, org, items, false, SiteScopeFilter{}); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *PostgresStore) ExportParties(ctx context.Context, filter ListPartiesFilter) ([]Party, error) {
	org := orgID(ctx)
	where, args := partyListWhere(org, filter)
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	query := partySelectColumns + ` FROM parties.parties p` + where + ` ORDER BY p.is_active DESC, p.display_name ASC, p.id ASC`
	items, err := queryPartiesTx(ctx, tx, query, args...)
	if err != nil {
		return nil, err
	}
	if err := hydratePartiesSubresourcesTx(ctx, tx, org, items, false, SiteScopeFilter{}); err != nil {
		return nil, err
	}
	return items, nil
}

// LookupPartyNames returns active parties whose display name matches the
// filter, ordered by name. It reads only the columns PartyLookupRecord carries.
func (s *PostgresStore) LookupPartyNames(ctx context.Context, filter PartyLookupFilter) ([]PartyLookupRecord, error) {
	params := sqlcgen.LookupPartyNamesParams{
		OrgID:     orgID(ctx),
		PartyKind: sql.NullString{String: string(filter.Kind), Valid: filter.Kind != ""},
		PartyRole: sql.NullString{String: string(filter.Role), Valid: filter.Role != ""},
		Search:    sql.NullString{String: likeEscaped(filter.Search), Valid: filter.Search != ""},
		RowLimit:  int32(filter.Limit),
	}
	if filter.SiteID != nil && *filter.SiteID != uuid.Nil {
		params.SiteID = uuid.NullUUID{UUID: *filter.SiteID, Valid: true}
	}
	if filter.EngagementType != "" {
		params.EngagementType = sql.NullString{String: string(filter.EngagementType), Valid: true}
	}
	rows, err := s.queries.LookupPartyNames(ctx, params)
	if err != nil {
		return nil, err
	}
	out := make([]PartyLookupRecord, 0, len(rows))
	for _, row := range rows {
		out = append(out, PartyLookupRecord{
			ID:       row.ID,
			Name:     row.DisplayName,
			Kind:     PartyKind(row.Kind),
			IsActive: row.IsActive,
		})
	}
	return out, nil
}

func partyListWhere(org uuid.UUID, filter ListPartiesFilter) (string, []any) {
	conditions := []string{"p.org_id = $1"}
	args := []any{org}
	if !filter.IncludeInactive {
		conditions = append(conditions, "p.is_active = TRUE")
	}
	if kind := strings.TrimSpace(filter.Kind); kind != "" {
		args = append(args, kind)
		conditions = append(conditions, fmt.Sprintf("p.kind = $%d", len(args)))
	}
	if role := strings.TrimSpace(filter.Role); role != "" {
		args = append(args, role)
		conditions = append(conditions, fmt.Sprintf("EXISTS (SELECT 1 FROM parties.party_roles r WHERE r.org_id = p.org_id AND r.party_id = p.id AND r.role = $%d)", len(args)))
	}
	if filter.SiteID != nil && *filter.SiteID != uuid.Nil {
		args = append(args, *filter.SiteID)
		conditions = append(conditions, fmt.Sprintf("EXISTS (SELECT 1 FROM parties.engagements e WHERE e.org_id = p.org_id AND e.party_id = p.id AND e.site_id = $%d AND e.is_active = TRUE)", len(args)))
	}
	if search := strings.TrimSpace(filter.Search); search != "" {
		escaped := likeEscaped(search)
		args = append(args, escaped)
		n := len(args)
		conditions = append(conditions, fmt.Sprintf(`(
			public.search_norm(p.display_name) LIKE '%%' || public.search_norm($%d::text) || '%%'
			OR public.search_norm(COALESCE(p.legal_name, '')) LIKE '%%' || public.search_norm($%d::text) || '%%'
			OR public.search_norm(COALESCE(p.mobile, '')) LIKE '%%' || public.search_norm($%d::text) || '%%'
			OR public.search_norm(COALESCE(p.email, '')) LIKE '%%' || public.search_norm($%d::text) || '%%'
		)`, n, n, n, n))
	}
	return " WHERE " + strings.Join(conditions, " AND "), args
}

func (s *PostgresStore) GetParty(ctx context.Context, id uuid.UUID) (Party, error) {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Party{}, err
	}
	defer func() { _ = tx.Rollback() }()

	party, err := loadPartyTx(ctx, tx, org, id)
	if err != nil {
		return Party{}, err
	}
	items := []Party{party}
	if err := hydratePartiesSubresourcesTx(ctx, tx, org, items, true, SiteScopeFilter{}); err != nil {
		return Party{}, err
	}
	return items[0], nil
}

func (s *PostgresStore) CreateParty(ctx context.Context, input CreatePartyInput) (Party, error) {
	if !ValidPartyKind(input.Kind) {
		return Party{}, invalidError(apierr.PartyInvalidKind, "kind must be person or organization")
	}
	displayName, err := normalizeRequiredText(input.DisplayName, "display_name", maxDisplayName)
	if err != nil {
		return Party{}, err
	}
	for _, r := range input.Roles {
		if !ValidPartyRole(r.Role) {
			return Party{}, invalidError(apierr.PartyInvalidRole, "invalid party role")
		}
	}
	for _, pd := range input.PaymentDetails {
		if err := validatePaymentDetailInput(pd); err != nil {
			return Party{}, err
		}
	}
	for _, eg := range input.Engagements {
		if err := s.validateEngagementInput(ctx, eg); err != nil {
			return Party{}, err
		}
	}

	org := orgID(ctx)
	id := uuid.New()
	if input.ID != nil && *input.ID != uuid.Nil {
		id = *input.ID
	}
	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}
	extrasJSON, err := encodeExtras(input.Extras)
	if err != nil {
		return Party{}, invalidError(apierr.InvalidBody, "invalid extras object")
	}
	mobile, err := normalizeOptionalMobile(input.Mobile)
	if err != nil {
		return Party{}, err
	}

	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Party{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := s.queries.WithTx(tx)

	row, err := q.InsertPartyRow(ctx, sqlcgen.InsertPartyRowParams{
		ID:               id,
		OrgID:            org,
		Kind:             string(input.Kind),
		DisplayName:      displayName,
		FirstName:        trimNullString(input.FirstName, maxNamePart),
		LastName:         trimNullString(input.LastName, maxNamePart),
		NationalCode:     trimNullString(input.NationalCode, maxNationalCode),
		LegalName:        trimNullString(input.LegalName, maxLegalName),
		NationalID:       trimNullString(input.NationalID, maxNationalCode),
		EconomicCode:     trimNullString(input.EconomicCode, maxEconomicCode),
		Mobile:           mobile,
		Email:            trimNullString(input.Email, maxEmailLen),
		Description:      trimNullString(input.Description, maxDescriptionLen),
		IsActive:         isActive,
		Extras:           extrasJSON,
		CreatedBySubject: strings.TrimSpace(input.ActorSubject),
	})
	if err != nil {
		return Party{}, err
	}
	for _, roleIn := range input.Roles {
		since, until, err := parseRoleDates(roleIn.Since, roleIn.Until)
		if err != nil {
			return Party{}, err
		}
		if _, err := q.UpsertPartyRole(ctx, sqlcgen.UpsertPartyRoleParams{
			ID:      uuid.New(),
			OrgID:   org,
			PartyID: id,
			Role:    string(roleIn.Role),
			Since:   since,
			Until:   until,
		}); err != nil {
			return Party{}, err
		}
	}
	for _, pd := range input.PaymentDetails {
		if _, err := insertPaymentDetailTx(ctx, q, org, id, pd); err != nil {
			return Party{}, err
		}
	}
	for _, eg := range input.Engagements {
		if _, err := insertEngagementTx(ctx, q, org, id, eg); err != nil {
			return Party{}, err
		}
	}

	party, err := mapPartyRow(row)
	if err != nil {
		return Party{}, err
	}
	if err := s.recordPartyCreatedTx(ctx, tx, org, party, input.ActorSubject); err != nil {
		return Party{}, err
	}
	items := []Party{party}
	if err := hydratePartiesSubresourcesTx(ctx, tx, org, items, true, SiteScopeFilter{}); err != nil {
		return Party{}, err
	}
	if err := tx.Commit(); err != nil {
		return Party{}, err
	}
	return items[0], nil
}

func (s *PostgresStore) UpdateParty(ctx context.Context, id uuid.UUID, input UpdatePartyInput) (Party, error) {
	if input.ExpectedVersion < 1 {
		return Party{}, invalidError(apierr.VersionConflict, "expected_version must be >= 1")
	}
	if input.Kind != nil && !ValidPartyKind(*input.Kind) {
		return Party{}, invalidError(apierr.PartyInvalidKind, "kind must be person or organization")
	}
	if input.Mobile != nil {
		if _, err := normalizeOptionalMobile(input.Mobile); err != nil {
			return Party{}, err
		}
	}

	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Party{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := s.queries.WithTx(tx)

	if _, err := s.recorder.Lock(ctx, tx, org, id, &input.ExpectedVersion); err != nil {
		return Party{}, mapRecorderErr(err)
	}
	currentRow, err := q.GetPartyRowForUpdate(ctx, sqlcgen.GetPartyRowForUpdateParams{OrgID: org, ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return Party{}, ErrNotFound
	}
	if err != nil {
		return Party{}, err
	}
	beforeParty, err := mapPartyRow(currentRow)
	if err != nil {
		return Party{}, err
	}

	params := sqlcgen.UpdatePartyRowParams{
		OrgID:        org,
		ID:           id,
		Kind:         currentRow.Kind,
		DisplayName:  currentRow.DisplayName,
		FirstName:    currentRow.FirstName,
		LastName:     currentRow.LastName,
		NationalCode: currentRow.NationalCode,
		LegalName:    currentRow.LegalName,
		NationalID:   currentRow.NationalID,
		EconomicCode: currentRow.EconomicCode,
		Mobile:       currentRow.Mobile,
		Email:        currentRow.Email,
		Description:  currentRow.Description,
		IsActive:     currentRow.IsActive,
		Extras:       currentRow.Extras,
	}
	if input.Kind != nil {
		params.Kind = string(*input.Kind)
	}
	if input.DisplayName != nil {
		name, err := normalizeRequiredText(*input.DisplayName, "display_name", maxDisplayName)
		if err != nil {
			return Party{}, err
		}
		params.DisplayName = name
	}
	if input.FirstName != nil {
		params.FirstName = trimNullString(input.FirstName, maxNamePart)
	}
	if input.LastName != nil {
		params.LastName = trimNullString(input.LastName, maxNamePart)
	}
	if input.NationalCode != nil {
		params.NationalCode = trimNullString(input.NationalCode, maxNationalCode)
	}
	if input.LegalName != nil {
		params.LegalName = trimNullString(input.LegalName, maxLegalName)
	}
	if input.NationalID != nil {
		params.NationalID = trimNullString(input.NationalID, maxNationalCode)
	}
	if input.EconomicCode != nil {
		params.EconomicCode = trimNullString(input.EconomicCode, maxEconomicCode)
	}
	if input.Mobile != nil {
		mobile, err := normalizeOptionalMobile(input.Mobile)
		if err != nil {
			return Party{}, err
		}
		params.Mobile = mobile
	}
	if input.Email != nil {
		params.Email = trimNullString(input.Email, maxEmailLen)
	}
	if input.Description != nil {
		params.Description = trimNullString(input.Description, maxDescriptionLen)
	}
	if input.IsActive != nil {
		params.IsActive = *input.IsActive
	}
	if input.SetExtras {
		encoded, err := encodeExtras(input.Extras)
		if err != nil {
			return Party{}, invalidError(apierr.InvalidBody, "invalid extras object")
		}
		params.Extras = encoded
	}

	updatedRow, err := q.UpdatePartyRow(ctx, params)
	if err != nil {
		return Party{}, err
	}
	afterParty, err := mapPartyRow(updatedRow)
	if err != nil {
		return Party{}, err
	}

	newVersion, err := s.recordPartyUpdatedTx(ctx, tx, org, &input.ExpectedVersion, input.ActorSubject, beforeParty, afterParty, nil, false)
	if err != nil {
		return Party{}, mapRecorderErr(err)
	}
	afterParty.Version = newVersion

	items := []Party{afterParty}
	if err := hydratePartiesSubresourcesTx(ctx, tx, org, items, true, SiteScopeFilter{}); err != nil {
		return Party{}, err
	}
	if err := tx.Commit(); err != nil {
		return Party{}, err
	}
	return items[0], nil
}

// LinkMember explicitly links an organization party to an Orbit user_subject.
// It never infers links from phone or email.
func (s *PostgresStore) LinkMember(ctx context.Context, partyID uuid.UUID, subject, actor string) (Party, error) {
	subject = strings.TrimSpace(subject)
	if subject == "" || utf8.RuneCountInString(subject) > maxSubjectLen {
		return Party{}, invalidError(apierr.InvalidSubject, "subject must be 1 to 128 characters")
	}
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Party{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := s.queries.WithTx(tx)

	linked, err := linkPartySubjectTx(ctx, tx, q, s.recorder, org, partyID, subject, actor, "", "")
	if err != nil {
		return Party{}, err
	}
	items := []Party{linked}
	if err := hydratePartiesSubresourcesTx(ctx, tx, org, items, true, SiteScopeFilter{}); err != nil {
		return Party{}, err
	}
	if err := tx.Commit(); err != nil {
		return Party{}, err
	}
	return items[0], nil
}

func (s *PostgresStore) ValidateInviteParty(ctx context.Context, partyID uuid.UUID) error {
	org := orgID(ctx)
	row, err := s.queries.GetPartyRow(ctx, sqlcgen.GetPartyRowParams{OrgID: org, ID: partyID})
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if row.UserSubject.Valid && strings.TrimSpace(row.UserSubject.String) != "" {
		return conflictError(apierr.PartyAlreadyLinked, "party is already linked to a member")
	}
	return nil
}

func (s *PostgresStore) LinkAcceptedInviteParty(ctx context.Context, partyID uuid.UUID, subject, _, phone, email string) error {
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return invalidError(apierr.SubjectRequired, "subject is required")
	}
	var validPhone, validEmail string
	if p := strings.TrimSpace(phone); p != "" && mobilePattern.MatchString(p) {
		validPhone = p
	}
	if e := strings.TrimSpace(email); e != "" && utf8.RuneCountInString(e) <= maxEmailLen {
		validEmail = e
	}
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	q := s.queries.WithTx(tx)

	if _, err := linkPartySubjectTx(ctx, tx, q, s.recorder, org, partyID, subject, subject, validPhone, validEmail); err != nil {
		return err
	}
	return tx.Commit()
}

// EnsureMemberParty ensures a directly invited member (without party_id) has
// exactly one party in the organization with role staff. It matches ONLY by
// user_subject, never by phone or email.
func (s *PostgresStore) EnsureMemberParty(ctx context.Context, subject, displayName, phone, email string) (uuid.UUID, error) {
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return uuid.Nil, invalidError(apierr.SubjectRequired, "subject is required")
	}
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return uuid.Nil, err
	}
	defer func() { _ = tx.Rollback() }()
	q := s.queries.WithTx(tx)

	// Advisory lock keyed on (org, subject) prevents duplicate party creation
	// if two accepts race concurrently for the same member.
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext('party_member:' || $1 || ':' || $2))`, org.String(), subject); err != nil {
		return uuid.Nil, err
	}

	existing, err := q.GetPartyBySubject(ctx, sqlcgen.GetPartyBySubjectParams{
		OrgID:       org,
		UserSubject: sql.NullString{String: subject, Valid: true},
	})
	if err == nil {
		return existing.ID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, err
	}

	resolvedName := strings.TrimSpace(displayName)
	if resolvedName == "" {
		resolvedName = strings.TrimSpace(phone)
	}
	if resolvedName == "" {
		resolvedName = strings.TrimSpace(email)
	}
	if resolvedName == "" {
		resolvedName = subject
	}
	if utf8.RuneCountInString(resolvedName) > maxDisplayName {
		resolvedName = string([]rune(resolvedName)[:maxDisplayName])
	}

	var mobileNull sql.NullString
	if p := strings.TrimSpace(phone); p != "" && mobilePattern.MatchString(p) {
		mobileNull = sql.NullString{String: p, Valid: true}
	}
	var emailNull sql.NullString
	if e := strings.TrimSpace(email); e != "" && utf8.RuneCountInString(e) <= maxEmailLen {
		emailNull = sql.NullString{String: e, Valid: true}
	}

	id := uuid.New()
	inserted, err := q.InsertPartyRow(ctx, sqlcgen.InsertPartyRowParams{
		ID:               id,
		OrgID:            org,
		Kind:             string(KindPerson),
		DisplayName:      resolvedName,
		Mobile:           mobileNull,
		Email:            emailNull,
		UserSubject:      sql.NullString{String: subject, Valid: true},
		IsActive:         true,
		Extras:           []byte("{}"),
		CreatedBySubject: subject,
	})
	if err != nil {
		return uuid.Nil, err
	}
	if _, err := q.UpsertPartyRole(ctx, sqlcgen.UpsertPartyRoleParams{
		ID:      uuid.New(),
		OrgID:   org,
		PartyID: id,
		Role:    string(RoleStaff),
	}); err != nil {
		return uuid.Nil, err
	}
	party, err := mapPartyRow(inserted)
	if err != nil {
		return uuid.Nil, err
	}
	if err := s.recordPartyCreatedTx(ctx, tx, org, party, subject); err != nil {
		return uuid.Nil, err
	}
	if err := tx.Commit(); err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func (s *PostgresStore) PartyIDsBySubjects(ctx context.Context, subjects []string) (map[string]uuid.UUID, error) {
	out := make(map[string]uuid.UUID, len(subjects))
	if len(subjects) == 0 {
		return out, nil
	}
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := tx.QueryContext(ctx, `
		SELECT user_subject, id
		FROM parties.parties
		WHERE org_id = $1 AND user_subject = ANY($2::text[])`, org, subjects)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var subj string
		var id uuid.UUID
		if err := rows.Scan(&subj, &id); err != nil {
			return nil, err
		}
		out[subj] = id
	}
	return out, rows.Err()
}

func linkPartySubjectTx(ctx context.Context, tx *sql.Tx, q *sqlcgen.Queries, recorder *revisions.Recorder, org, partyID uuid.UUID, subject, actor, phone, email string) (Party, error) {
	currentRow, err := q.GetPartyRowForUpdate(ctx, sqlcgen.GetPartyRowForUpdateParams{OrgID: org, ID: partyID})
	if errors.Is(err, sql.ErrNoRows) {
		return Party{}, ErrNotFound
	}
	if err != nil {
		return Party{}, err
	}
	if currentRow.UserSubject.Valid && strings.TrimSpace(currentRow.UserSubject.String) != "" {
		if currentRow.UserSubject.String == subject {
			return mapPartyRow(currentRow)
		}
		return Party{}, conflictError(apierr.PartyAlreadyLinked, "party is already linked to another member")
	}

	other, err := q.GetPartyBySubject(ctx, sqlcgen.GetPartyBySubjectParams{
		OrgID:       org,
		UserSubject: sql.NullString{String: subject, Valid: true},
	})
	if err == nil && other.ID != partyID {
		return Party{}, conflictError(apierr.PartySubjectAlreadyLinked, "member is already linked to another party")
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Party{}, err
	}

	beforeParty, err := mapPartyRow(currentRow)
	if err != nil {
		return Party{}, err
	}
	updatedRow, err := q.SetPartyUserSubject(ctx, sqlcgen.SetPartyUserSubjectParams{
		OrgID:       org,
		ID:          partyID,
		UserSubject: sql.NullString{String: subject, Valid: true},
	})
	if err != nil {
		return Party{}, err
	}
	// Fill missing mobile/email before recording the revision so the revision
	// snapshot and changes match the stored row and no DB error is lost.
	if phone != "" || email != "" {
		if err := tx.QueryRowContext(ctx, `
			UPDATE parties.parties
			SET mobile = COALESCE(mobile, NULLIF($3, '')),
				email = COALESCE(email, NULLIF($4, '')),
				updated_at = now()
			WHERE org_id = $1 AND id = $2
			RETURNING mobile, email`,
			org, partyID, phone, email,
		).Scan(&updatedRow.Mobile, &updatedRow.Email); err != nil {
			return Party{}, err
		}
	}
	afterParty, err := mapPartyRow(updatedRow)
	if err != nil {
		return Party{}, err
	}
	res, err := recorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:    org,
		EntityID: partyID,
		Action:   revisions.ActionUpdated,
		Actor:    actor,
		Before:   partySnapshot(beforeParty),
		After:    partySnapshot(afterParty),
		Details:  map[string]any{"event": "member_linked", "user_subject": subject},
	})
	if err != nil {
		return Party{}, err
	}
	afterParty.Version = res.Version
	return afterParty, nil
}

// MergeParties merges sourceID into targetID, copying roles, active payment
// details (by insert+deactivate), engagements, and deactivating sourceID.
func (s *PostgresStore) MergeParties(ctx context.Context, targetID uuid.UUID, input MergePartyInput) (Party, error) {
	if input.SourcePartyID == uuid.Nil || targetID == uuid.Nil {
		return Party{}, invalidError(apierr.InvalidID, "source_party_id and target id are required")
	}
	if input.SourcePartyID == targetID {
		return Party{}, conflictError(apierr.PartyMergeConflict, "cannot merge a party into itself")
	}
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Party{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := s.queries.WithTx(tx)

	// Lock in deterministic UUID order to prevent deadlocks.
	firstID, secondID := targetID, input.SourcePartyID
	if firstID.String() > secondID.String() {
		firstID, secondID = secondID, firstID
	}
	if _, err := q.GetPartyRowForUpdate(ctx, sqlcgen.GetPartyRowForUpdateParams{OrgID: org, ID: firstID}); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Party{}, ErrNotFound
		}
		return Party{}, err
	}
	if _, err := q.GetPartyRowForUpdate(ctx, sqlcgen.GetPartyRowForUpdateParams{OrgID: org, ID: secondID}); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Party{}, ErrNotFound
		}
		return Party{}, err
	}

	targetRow, err := q.GetPartyRow(ctx, sqlcgen.GetPartyRowParams{OrgID: org, ID: targetID})
	if err != nil {
		return Party{}, err
	}
	sourceRow, err := q.GetPartyRow(ctx, sqlcgen.GetPartyRowParams{OrgID: org, ID: input.SourcePartyID})
	if err != nil {
		return Party{}, err
	}
	if targetRow.UserSubject.Valid && sourceRow.UserSubject.Valid && targetRow.UserSubject.String != sourceRow.UserSubject.String {
		return Party{}, conflictError(apierr.PartyMergeConflict, "cannot merge two parties linked to different members")
	}

	beforeTarget, err := mapPartyRow(targetRow)
	if err != nil {
		return Party{}, err
	}
	beforeSource, err := mapPartyRow(sourceRow)
	if err != nil {
		return Party{}, err
	}

	// Copy missing roles.
	sourceRoles, err := q.ListPartyRolesByParty(ctx, sqlcgen.ListPartyRolesByPartyParams{OrgID: org, PartyID: input.SourcePartyID})
	if err != nil {
		return Party{}, err
	}
	for _, r := range sourceRoles {
		if _, err := q.UpsertPartyRole(ctx, sqlcgen.UpsertPartyRoleParams{
			ID: uuid.New(), OrgID: org, PartyID: targetID, Role: r.Role, Since: r.Since, Until: r.Until,
		}); err != nil {
			return Party{}, err
		}
	}

	// Copy active payment details to target as new rows and deactivate source rows.
	sourcePDs, err := q.ListPartyPaymentDetails(ctx, sqlcgen.ListPartyPaymentDetailsParams{
		OrgID: org, PartyID: input.SourcePartyID, IncludeInactive: false,
	})
	if err != nil {
		return Party{}, err
	}
	for _, pd := range sourcePDs {
		if _, err := q.DeactivatePartyPaymentDetail(ctx, sqlcgen.DeactivatePartyPaymentDetailParams{
			OrgID: org, PartyID: input.SourcePartyID, ID: pd.ID,
			DeactivatedBySubject: sql.NullString{String: input.ActorSubject, Valid: input.ActorSubject != ""},
		}); err != nil {
			return Party{}, err
		}
		if _, err := q.InsertPartyPaymentDetail(ctx, sqlcgen.InsertPartyPaymentDetailParams{
			ID: uuid.New(), OrgID: org, PartyID: targetID,
			Kind: pd.Kind, Value: pd.Value, BankCode: pd.BankCode, HolderName: pd.HolderName,
			IsDefault: false, CreatedBySubject: input.ActorSubject,
		}); err != nil {
			return Party{}, err
		}
	}

	// Move engagements to target party.
	if _, err := tx.ExecContext(ctx, `UPDATE parties.engagements SET party_id = $3, updated_at = now() WHERE org_id = $1 AND party_id = $2`, org, input.SourcePartyID, targetID); err != nil {
		return Party{}, err
	}

	// Deactivate source party (releasing user_subject first so target can take it).
	if err := q.DeactivatePartyRow(ctx, sqlcgen.DeactivatePartyRowParams{OrgID: org, ID: input.SourcePartyID}); err != nil {
		return Party{}, err
	}
	if !targetRow.UserSubject.Valid && sourceRow.UserSubject.Valid {
		targetRow, err = q.SetPartyUserSubject(ctx, sqlcgen.SetPartyUserSubjectParams{
			OrgID: org, ID: targetID, UserSubject: sourceRow.UserSubject,
		})
		if err != nil {
			return Party{}, err
		}
	}

	afterTarget, err := mapPartyRow(targetRow)
	if err != nil {
		return Party{}, err
	}
	afterSource := beforeSource
	afterSource.IsActive = false
	afterSource.UserSubject = nil

	if _, err := s.recordPartyUpdatedTx(ctx, tx, org, nil, input.ActorSubject, beforeSource, afterSource, map[string]any{
		"event": "merged_into", "target_party_id": targetID.String(),
	}, true); err != nil {
		return Party{}, err
	}
	newTargetVer, err := s.recordPartyUpdatedTx(ctx, tx, org, nil, input.ActorSubject, beforeTarget, afterTarget, map[string]any{
		"event": "merged_from", "source_party_id": input.SourcePartyID.String(),
	}, true)
	if err != nil {
		return Party{}, err
	}
	afterTarget.Version = newTargetVer

	items := []Party{afterTarget}
	if err := hydratePartiesSubresourcesTx(ctx, tx, org, items, true, SiteScopeFilter{}); err != nil {
		return Party{}, err
	}
	if err := tx.Commit(); err != nil {
		return Party{}, err
	}
	return items[0], nil
}

func (s *PostgresStore) AddRole(ctx context.Context, partyID uuid.UUID, input RoleInput, actor string) (PartyRoleRecord, error) {
	if !ValidPartyRole(input.Role) {
		return PartyRoleRecord{}, invalidError(apierr.PartyInvalidRole, "invalid party role")
	}
	since, until, err := parseRoleDates(input.Since, input.Until)
	if err != nil {
		return PartyRoleRecord{}, err
	}
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return PartyRoleRecord{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := s.queries.WithTx(tx)

	partyRow, err := q.GetPartyRowForUpdate(ctx, sqlcgen.GetPartyRowForUpdateParams{OrgID: org, ID: partyID})
	if errors.Is(err, sql.ErrNoRows) {
		return PartyRoleRecord{}, ErrNotFound
	}
	if err != nil {
		return PartyRoleRecord{}, err
	}
	row, err := q.UpsertPartyRole(ctx, sqlcgen.UpsertPartyRoleParams{
		ID: uuid.New(), OrgID: org, PartyID: partyID, Role: string(input.Role), Since: since, Until: until,
	})
	if err != nil {
		return PartyRoleRecord{}, err
	}
	p, err := mapPartyRow(partyRow)
	if err != nil {
		return PartyRoleRecord{}, err
	}
	if _, err := s.recordPartyUpdatedTx(ctx, tx, org, nil, actor, p, p, map[string]any{
		"event": "role_added", "role": string(input.Role),
	}, true); err != nil {
		return PartyRoleRecord{}, err
	}
	if err := tx.Commit(); err != nil {
		return PartyRoleRecord{}, err
	}
	return mapPartyRoleRow(row), nil
}

func (s *PostgresStore) RemoveRole(ctx context.Context, partyID uuid.UUID, role PartyRole, actor string) error {
	if !ValidPartyRole(role) {
		return invalidError(apierr.PartyInvalidRole, "invalid party role")
	}
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	q := s.queries.WithTx(tx)

	partyRow, err := q.GetPartyRowForUpdate(ctx, sqlcgen.GetPartyRowForUpdateParams{OrgID: org, ID: partyID})
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	affected, err := q.DeletePartyRole(ctx, sqlcgen.DeletePartyRoleParams{OrgID: org, PartyID: partyID, Role: string(role)})
	if err != nil {
		return err
	}
	if affected > 0 {
		p, err := mapPartyRow(partyRow)
		if err != nil {
			return err
		}
		if _, err := s.recordPartyUpdatedTx(ctx, tx, org, nil, actor, p, p, map[string]any{
			"event": "role_removed", "role": string(role),
		}, true); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *PostgresStore) ListPaymentDetails(ctx context.Context, partyID uuid.UUID, includeInactive bool) ([]PaymentDetail, error) {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := loadPartyTx(ctx, tx, org, partyID); err != nil {
		return nil, err
	}
	rows, err := s.queries.WithTx(tx).ListPartyPaymentDetails(ctx, sqlcgen.ListPartyPaymentDetailsParams{
		OrgID: org, PartyID: partyID, IncludeInactive: includeInactive,
	})
	if err != nil {
		return nil, err
	}
	out := make([]PaymentDetail, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapPaymentDetailRow(r))
	}
	return out, nil
}

func (s *PostgresStore) AddPaymentDetail(ctx context.Context, partyID uuid.UUID, input PaymentDetailInput) (PaymentDetail, error) {
	if err := validatePaymentDetailInput(input); err != nil {
		return PaymentDetail{}, err
	}
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return PaymentDetail{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := s.queries.WithTx(tx)

	partyRow, err := q.GetPartyRowForUpdate(ctx, sqlcgen.GetPartyRowForUpdateParams{OrgID: org, ID: partyID})
	if errors.Is(err, sql.ErrNoRows) {
		return PaymentDetail{}, ErrNotFound
	}
	if err != nil {
		return PaymentDetail{}, err
	}
	row, err := insertPaymentDetailTx(ctx, q, org, partyID, input)
	if err != nil {
		return PaymentDetail{}, err
	}
	detail := mapPaymentDetailRow(row)
	p, err := mapPartyRow(partyRow)
	if err != nil {
		return PaymentDetail{}, err
	}
	if _, err := s.recordPartyUpdatedTx(ctx, tx, org, nil, input.ActorSubject, p, p, map[string]any{
		"event": "payment_detail_added",
		"payment_detail": map[string]any{
			"id": detail.ID.String(), "kind": string(detail.Kind), "value": detail.Value,
		},
	}, true); err != nil {
		return PaymentDetail{}, err
	}
	if err := tx.Commit(); err != nil {
		return PaymentDetail{}, err
	}
	return detail, nil
}

// ReplacePaymentDetail edits a payment detail immutably: it deactivates the old
// row and inserts a new row in the same transaction.
func (s *PostgresStore) ReplacePaymentDetail(ctx context.Context, partyID, detailID uuid.UUID, input PaymentDetailInput) (PaymentDetail, error) {
	if err := validatePaymentDetailInput(input); err != nil {
		return PaymentDetail{}, err
	}
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return PaymentDetail{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := s.queries.WithTx(tx)

	partyRow, err := q.GetPartyRowForUpdate(ctx, sqlcgen.GetPartyRowForUpdateParams{OrgID: org, ID: partyID})
	if errors.Is(err, sql.ErrNoRows) {
		return PaymentDetail{}, ErrNotFound
	}
	if err != nil {
		return PaymentDetail{}, err
	}
	oldRow, err := q.GetPartyPaymentDetailForUpdate(ctx, sqlcgen.GetPartyPaymentDetailForUpdateParams{
		OrgID: org, PartyID: partyID, ID: detailID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return PaymentDetail{}, ErrPaymentDetailNotFound
	}
	if err != nil {
		return PaymentDetail{}, err
	}
	if !oldRow.IsActive {
		return PaymentDetail{}, ErrPaymentDetailInactive
	}
	affected, err := q.DeactivatePartyPaymentDetail(ctx, sqlcgen.DeactivatePartyPaymentDetailParams{
		OrgID: org, PartyID: partyID, ID: detailID,
		DeactivatedBySubject: sql.NullString{String: input.ActorSubject, Valid: input.ActorSubject != ""},
	})
	if err != nil {
		return PaymentDetail{}, err
	}
	if affected == 0 {
		return PaymentDetail{}, ErrPaymentDetailInactive
	}
	newRow, err := insertPaymentDetailTx(ctx, q, org, partyID, input)
	if err != nil {
		return PaymentDetail{}, err
	}
	detail := mapPaymentDetailRow(newRow)
	p, err := mapPartyRow(partyRow)
	if err != nil {
		return PaymentDetail{}, err
	}
	if _, err := s.recordPartyUpdatedTx(ctx, tx, org, nil, input.ActorSubject, p, p, map[string]any{
		"event": "payment_detail_replaced",
		"previous": map[string]any{
			"id": oldRow.ID.String(), "kind": oldRow.Kind, "value": oldRow.Value,
		},
		"replacement": map[string]any{
			"id": detail.ID.String(), "kind": string(detail.Kind), "value": detail.Value,
		},
	}, true); err != nil {
		return PaymentDetail{}, err
	}
	if err := tx.Commit(); err != nil {
		return PaymentDetail{}, err
	}
	return detail, nil
}

func (s *PostgresStore) DeactivatePaymentDetail(ctx context.Context, partyID, detailID uuid.UUID, actor string) error {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	q := s.queries.WithTx(tx)

	partyRow, err := q.GetPartyRowForUpdate(ctx, sqlcgen.GetPartyRowForUpdateParams{OrgID: org, ID: partyID})
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	oldRow, err := q.GetPartyPaymentDetailForUpdate(ctx, sqlcgen.GetPartyPaymentDetailForUpdateParams{
		OrgID: org, PartyID: partyID, ID: detailID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return ErrPaymentDetailNotFound
	}
	if err != nil {
		return err
	}
	if !oldRow.IsActive {
		return ErrPaymentDetailInactive
	}
	if _, err := q.DeactivatePartyPaymentDetail(ctx, sqlcgen.DeactivatePartyPaymentDetailParams{
		OrgID: org, PartyID: partyID, ID: detailID,
		DeactivatedBySubject: sql.NullString{String: actor, Valid: actor != ""},
	}); err != nil {
		return err
	}
	p, err := mapPartyRow(partyRow)
	if err != nil {
		return err
	}
	if _, err := s.recordPartyUpdatedTx(ctx, tx, org, nil, actor, p, p, map[string]any{
		"event": "payment_detail_deactivated",
		"payment_detail": map[string]any{
			"id": oldRow.ID.String(), "kind": oldRow.Kind, "value": oldRow.Value,
		},
	}, true); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *PostgresStore) ListEngagements(ctx context.Context, partyID uuid.UUID, scope SiteScopeFilter, includeInactive bool) ([]Engagement, error) {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := loadPartyTx(ctx, tx, org, partyID); err != nil {
		return nil, err
	}
	rows, err := s.queries.WithTx(tx).ListPartyEngagements(ctx, sqlcgen.ListPartyEngagementsParams{
		OrgID: org, PartyID: partyID, IncludeInactive: includeInactive,
	})
	if err != nil {
		return nil, err
	}
	out := make([]Engagement, 0, len(rows))
	for _, r := range rows {
		eg := mapEngagementRow(r)
		if !engagementVisibleInScope(eg, scope) {
			continue
		}
		out = append(out, eg)
	}
	return out, nil
}

func (s *PostgresStore) GetEngagement(ctx context.Context, partyID, engagementID uuid.UUID) (Engagement, error) {
	org := orgID(ctx)
	row, err := s.queries.GetPartyEngagement(ctx, sqlcgen.GetPartyEngagementParams{
		OrgID: org, PartyID: partyID, ID: engagementID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Engagement{}, ErrEngagementNotFound
	}
	if err != nil {
		return Engagement{}, err
	}
	return mapEngagementRow(row), nil
}

func (s *PostgresStore) AddEngagement(ctx context.Context, partyID uuid.UUID, input EngagementInput) (Engagement, error) {
	if err := s.validateEngagementInput(ctx, input); err != nil {
		return Engagement{}, err
	}
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Engagement{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := s.queries.WithTx(tx)

	partyRow, err := q.GetPartyRowForUpdate(ctx, sqlcgen.GetPartyRowForUpdateParams{OrgID: org, ID: partyID})
	if errors.Is(err, sql.ErrNoRows) {
		return Engagement{}, ErrNotFound
	}
	if err != nil {
		return Engagement{}, err
	}
	row, err := insertEngagementTx(ctx, q, org, partyID, input)
	if err != nil {
		return Engagement{}, err
	}
	eg := mapEngagementRow(row)
	p, err := mapPartyRow(partyRow)
	if err != nil {
		return Engagement{}, err
	}
	if _, err := s.recordPartyUpdatedTx(ctx, tx, org, nil, input.ActorSubject, p, p, map[string]any{
		"event": "engagement_added", "engagement_id": eg.ID.String(), "type": string(eg.Type),
	}, true); err != nil {
		return Engagement{}, err
	}
	if err := tx.Commit(); err != nil {
		return Engagement{}, err
	}
	return eg, nil
}

func (s *PostgresStore) UpdateEngagement(ctx context.Context, partyID, engagementID uuid.UUID, input UpdateEngagementInput) (Engagement, error) {
	if input.Type != nil && !ValidEngagementType(*input.Type) {
		return Engagement{}, invalidError(apierr.PartyInvalidEngagementType, "invalid engagement type")
	}
	if input.SetSiteID && input.SiteID != nil && *input.SiteID != uuid.Nil && s.sites != nil {
		exists, err := s.sites.StructureSiteExists(ctx, *input.SiteID)
		if err != nil {
			return Engagement{}, err
		}
		if !exists {
			return Engagement{}, ErrSiteNotFound
		}
	}

	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Engagement{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := s.queries.WithTx(tx)

	partyRow, err := q.GetPartyRowForUpdate(ctx, sqlcgen.GetPartyRowForUpdateParams{OrgID: org, ID: partyID})
	if errors.Is(err, sql.ErrNoRows) {
		return Engagement{}, ErrNotFound
	}
	if err != nil {
		return Engagement{}, err
	}
	current, err := q.GetPartyEngagementForUpdate(ctx, sqlcgen.GetPartyEngagementForUpdateParams{
		OrgID: org, PartyID: partyID, ID: engagementID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Engagement{}, ErrEngagementNotFound
	}
	if err != nil {
		return Engagement{}, err
	}

	params := sqlcgen.UpdatePartyEngagementParams{
		OrgID:           org,
		PartyID:         partyID,
		ID:              engagementID,
		SiteID:          current.SiteID,
		Type:            current.Type,
		Label:           current.Label,
		Position:        current.Position,
		StartsOn:        current.StartsOn,
		EndsOn:          current.EndsOn,
		Insured:         current.Insured,
		InsuranceNumber: current.InsuranceNumber,
		IsActive:        current.IsActive,
	}
	if input.SetSiteID {
		if input.SiteID == nil || *input.SiteID == uuid.Nil {
			params.SiteID = uuid.NullUUID{}
		} else {
			params.SiteID = uuid.NullUUID{UUID: *input.SiteID, Valid: true}
		}
	}
	if input.Type != nil {
		params.Type = string(*input.Type)
	}
	if input.Label != nil {
		params.Label = trimNullString(input.Label, maxLabelLen)
	}
	if input.Position != nil {
		params.Position = trimNullString(input.Position, maxLabelLen)
	}
	if input.StartsOn != nil {
		d, err := parseOptionalDate(input.StartsOn)
		if err != nil {
			return Engagement{}, err
		}
		params.StartsOn = d
	}
	if input.EndsOn != nil {
		d, err := parseOptionalDate(input.EndsOn)
		if err != nil {
			return Engagement{}, err
		}
		params.EndsOn = d
	}
	if params.StartsOn.Valid && params.EndsOn.Valid && params.EndsOn.Time.Before(params.StartsOn.Time) {
		return Engagement{}, invalidError(apierr.InvalidDateRange, "ends_on cannot precede starts_on")
	}
	if input.Insured != nil {
		params.Insured = *input.Insured
	}
	if input.InsuranceNumber != nil {
		params.InsuranceNumber = trimNullString(input.InsuranceNumber, maxInsuranceLen)
	}
	if input.IsActive != nil {
		params.IsActive = *input.IsActive
	}

	updated, err := q.UpdatePartyEngagement(ctx, params)
	if err != nil {
		return Engagement{}, err
	}
	eg := mapEngagementRow(updated)
	p, err := mapPartyRow(partyRow)
	if err != nil {
		return Engagement{}, err
	}
	if _, err := s.recordPartyUpdatedTx(ctx, tx, org, nil, input.ActorSubject, p, p, map[string]any{
		"event": "engagement_updated", "engagement_id": eg.ID.String(), "type": string(eg.Type),
	}, true); err != nil {
		return Engagement{}, err
	}
	if err := tx.Commit(); err != nil {
		return Engagement{}, err
	}
	return eg, nil
}

// SyncProviderPartyTx mirrors /api/v1/providers writes into parties with the
// same ID and role supplier inside the caller's transaction during the
// one-release alias window.
func (s *PostgresStore) SyncProviderPartyTx(ctx context.Context, tx *sql.Tx, id uuid.UUID, name string, description, phone *string, isActive bool, actor string) error {
	if tx == nil {
		return sql.ErrTxDone
	}
	org := orgID(ctx)
	q := s.queries.WithTx(tx)

	mobile := sql.NullString{}
	if phone != nil && strings.TrimSpace(*phone) != "" {
		mobile = sql.NullString{String: strings.TrimSpace(*phone), Valid: true}
	}
	desc := trimNullString(description, maxDescriptionLen)

	existing, err := q.GetPartyRowForUpdate(ctx, sqlcgen.GetPartyRowForUpdateParams{OrgID: org, ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		inserted, err := q.InsertPartyRow(ctx, sqlcgen.InsertPartyRowParams{
			ID:               id,
			OrgID:            org,
			Kind:             string(KindOrganization),
			DisplayName:      strings.TrimSpace(name),
			Mobile:           mobile,
			Description:      desc,
			IsActive:         isActive,
			Extras:           []byte("{}"),
			CreatedBySubject: actor,
		})
		if err != nil {
			return err
		}
		if _, err := q.UpsertPartyRole(ctx, sqlcgen.UpsertPartyRoleParams{
			ID: uuid.New(), OrgID: org, PartyID: id, Role: string(RoleSupplier),
		}); err != nil {
			return err
		}
		p, err := mapPartyRow(inserted)
		if err != nil {
			return err
		}
		return s.recordPartyCreatedTx(ctx, tx, org, p, actor)
	}
	if err != nil {
		return err
	}

	before, err := mapPartyRow(existing)
	if err != nil {
		return err
	}
	updated, err := q.UpdatePartyRow(ctx, sqlcgen.UpdatePartyRowParams{
		OrgID:        org,
		ID:           id,
		Kind:         existing.Kind,
		DisplayName:  strings.TrimSpace(name),
		FirstName:    existing.FirstName,
		LastName:     existing.LastName,
		NationalCode: existing.NationalCode,
		LegalName:    existing.LegalName,
		NationalID:   existing.NationalID,
		EconomicCode: existing.EconomicCode,
		Mobile:       mobile,
		Email:        existing.Email,
		Description:  desc,
		IsActive:     isActive,
		Extras:       existing.Extras,
	})
	if err != nil {
		return err
	}
	after, err := mapPartyRow(updated)
	if err != nil {
		return err
	}
	_, err = s.recordPartyUpdatedTx(ctx, tx, org, nil, actor, before, after, nil, false)
	return err
}

// PartyExists reports whether id exists in the caller's organization.
func (s *PostgresStore) PartyExists(ctx context.Context, id uuid.UUID) (bool, error) {
	var exists bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM parties.parties WHERE org_id = $1 AND id = $2)`, orgID(ctx), id).Scan(&exists)
	return exists, err
}

// PartyNames returns display_name keyed by party id for the caller's organization.
func (s *PostgresStore) PartyNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	out := make(map[uuid.UUID]string)
	if len(ids) == 0 {
		return out, nil
	}
	seen := make(map[uuid.UUID]struct{}, len(ids))
	uniq := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if id == uuid.Nil {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		uniq = append(uniq, id)
	}
	if len(uniq) == 0 {
		return out, nil
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, display_name
		FROM parties.parties
		WHERE org_id = $1 AND id = ANY($2::uuid[])`,
		orgID(ctx), uniq)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var (
			id   uuid.UUID
			name string
		)
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out[id] = name
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// SearchPartyIDs returns organization party IDs whose display_name matches
// query via search_norm, including inactive parties referenced on records.
func (s *PostgresStore) SearchPartyIDs(ctx context.Context, query string) ([]uuid.UUID, error) {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return nil, nil
	}
	return s.queries.SearchPartyIDs(ctx, sqlcgen.SearchPartyIDsParams{
		OrgID:  orgID(ctx),
		Search: likeEscaped(trimmed),
	})
}

// PartyRoles returns party roles keyed by party id for the caller's organization.
func (s *PostgresStore) PartyRoles(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID][]PartyRole, error) {
	out := make(map[uuid.UUID][]PartyRole)
	if len(ids) == 0 {
		return out, nil
	}
	seen := make(map[uuid.UUID]struct{}, len(ids))
	uniq := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if id == uuid.Nil {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		uniq = append(uniq, id)
	}
	if len(uniq) == 0 {
		return out, nil
	}
	csvIDs := make([]string, 0, len(uniq))
	for _, id := range uniq {
		csvIDs = append(csvIDs, id.String())
	}
	rows, err := s.queries.ListPartyRolesByPartyIDs(ctx, sqlcgen.ListPartyRolesByPartyIDsParams{
		OrgID:       orgID(ctx),
		PartyIdsCsv: strings.Join(csvIDs, ","),
	})
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.PartyID] = append(out[row.PartyID], PartyRole(row.Role))
	}
	return out, nil
}

// PartyPaymentDetailBelongsToParty reports whether detailID exists for partyID
// in the caller's organization.
func (s *PostgresStore) PartyPaymentDetailBelongsToParty(ctx context.Context, partyID, detailID uuid.UUID) (bool, error) {
	var exists bool
	err := s.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM parties.party_payment_details
			WHERE org_id = $1 AND party_id = $2 AND id = $3
		)`,
		orgID(ctx), partyID, detailID,
	).Scan(&exists)
	return exists, err
}

// EnsureAccountHolderPartyTx ensures a party exists for holderName inside the
// caller's transaction without duplicating an existing holder party or
// auto-linking any user_subject, returning the resolved party ID.
func (s *PostgresStore) EnsureAccountHolderPartyTx(ctx context.Context, tx *sql.Tx, holderName, actor string) (uuid.UUID, error) {
	if tx == nil {
		return uuid.Nil, sql.ErrTxDone
	}
	trimmed := strings.TrimSpace(holderName)
	if trimmed == "" {
		return uuid.Nil, nil
	}
	org := orgID(ctx)

	var existingID uuid.UUID
	err := tx.QueryRowContext(ctx, `
		SELECT id FROM parties.parties WHERE org_id = $1 AND btrim(display_name) = $2
		ORDER BY created_at, id LIMIT 1`,
		org, trimmed).Scan(&existingID)
	if err == nil {
		return existingID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, err
	}
	id := uuid.New()
	inserted, err := s.queries.WithTx(tx).InsertPartyRow(ctx, sqlcgen.InsertPartyRowParams{
		ID:               id,
		OrgID:            org,
		Kind:             string(KindPerson),
		DisplayName:      trimmed,
		IsActive:         true,
		Extras:           []byte("{}"),
		CreatedBySubject: actor,
	})
	if err != nil {
		return uuid.Nil, err
	}
	p, err := mapPartyRow(inserted)
	if err != nil {
		return uuid.Nil, err
	}
	if err := s.recordPartyCreatedTx(ctx, tx, org, p, actor); err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

const partySelectColumns = `SELECT p.id, p.org_id, p.kind, p.display_name, p.first_name, p.last_name,
	p.national_code, p.legal_name, p.national_id, p.economic_code, p.mobile, p.email, p.description,
	p.user_subject, p.is_active, p.version, p.extras, p.created_by_subject, p.created_at, p.updated_at`

func loadPartyTx(ctx context.Context, tx *sql.Tx, org, id uuid.UUID) (Party, error) {
	items, err := queryPartiesTx(ctx, tx, partySelectColumns+` FROM parties.parties p WHERE p.org_id = $1 AND p.id = $2`, org, id)
	if err != nil {
		return Party{}, err
	}
	if len(items) == 0 {
		return Party{}, ErrNotFound
	}
	return items[0], nil
}

func queryPartiesTx(ctx context.Context, tx *sql.Tx, query string, args ...any) ([]Party, error) {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]Party, 0)
	for rows.Next() {
		var r sqlcgen.PartiesParty
		if err := rows.Scan(
			&r.ID, &r.OrgID, &r.Kind, &r.DisplayName, &r.FirstName, &r.LastName,
			&r.NationalCode, &r.LegalName, &r.NationalID, &r.EconomicCode, &r.Mobile, &r.Email, &r.Description,
			&r.UserSubject, &r.IsActive, &r.Version, &r.Extras, &r.CreatedBySubject, &r.CreatedAt, &r.UpdatedAt,
		); err != nil {
			return nil, err
		}
		p, err := mapPartyRow(r)
		if err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

func hydratePartiesSubresourcesTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, items []Party, includeEngagements bool, engScope SiteScopeFilter) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, len(items))
	byID := make(map[uuid.UUID]int, len(items))
	for i := range items {
		ids[i] = items[i].ID
		byID[items[i].ID] = i
	}

	roleRows, err := tx.QueryContext(ctx, `
		SELECT id, org_id, party_id, role, since, until, created_at
		FROM parties.party_roles
		WHERE org_id = $1 AND party_id = ANY($2::uuid[])
		ORDER BY created_at ASC, role ASC`, org, ids)
	if err != nil {
		return err
	}
	defer func() { _ = roleRows.Close() }()
	for roleRows.Next() {
		var r sqlcgen.PartiesPartyRole
		if err := roleRows.Scan(&r.ID, &r.OrgID, &r.PartyID, &r.Role, &r.Since, &r.Until, &r.CreatedAt); err != nil {
			return err
		}
		if idx, ok := byID[r.PartyID]; ok {
			items[idx].Roles = append(items[idx].Roles, mapPartyRoleRow(r))
		}
	}
	if err := roleRows.Err(); err != nil {
		return err
	}

	pdRows, err := tx.QueryContext(ctx, `
		SELECT id, org_id, party_id, kind, value, bank_code, holder_name,
		       is_default, is_active, deactivated_at, deactivated_by_subject,
		       created_by_subject, created_at
		FROM parties.party_payment_details
		WHERE org_id = $1 AND party_id = ANY($2::uuid[]) AND is_active = TRUE
		ORDER BY is_default DESC, created_at DESC, id DESC`, org, ids)
	if err != nil {
		return err
	}
	defer func() { _ = pdRows.Close() }()
	for pdRows.Next() {
		var r sqlcgen.PartiesPartyPaymentDetail
		if err := pdRows.Scan(
			&r.ID, &r.OrgID, &r.PartyID, &r.Kind, &r.Value, &r.BankCode, &r.HolderName,
			&r.IsDefault, &r.IsActive, &r.DeactivatedAt, &r.DeactivatedBySubject,
			&r.CreatedBySubject, &r.CreatedAt,
		); err != nil {
			return err
		}
		if idx, ok := byID[r.PartyID]; ok {
			items[idx].PaymentDetails = append(items[idx].PaymentDetails, mapPaymentDetailRow(r))
		}
	}
	if err := pdRows.Err(); err != nil {
		return err
	}

	if !includeEngagements {
		return nil
	}
	egRows, err := tx.QueryContext(ctx, `
		SELECT id, org_id, party_id, site_id, type, label, position,
		       starts_on, ends_on, insured, insurance_number, is_active, created_at, updated_at
		FROM parties.engagements
		WHERE org_id = $1 AND party_id = ANY($2::uuid[])
		ORDER BY is_active DESC, created_at DESC, id DESC`, org, ids)
	if err != nil {
		return err
	}
	defer func() { _ = egRows.Close() }()
	for egRows.Next() {
		var r sqlcgen.PartiesEngagement
		if err := egRows.Scan(
			&r.ID, &r.OrgID, &r.PartyID, &r.SiteID, &r.Type, &r.Label, &r.Position,
			&r.StartsOn, &r.EndsOn, &r.Insured, &r.InsuranceNumber, &r.IsActive, &r.CreatedAt, &r.UpdatedAt,
		); err != nil {
			return err
		}
		eg := mapEngagementRow(r)
		if !engagementVisibleInScope(eg, engScope) {
			continue
		}
		if idx, ok := byID[r.PartyID]; ok {
			items[idx].Engagements = append(items[idx].Engagements, eg)
		}
	}
	return egRows.Err()
}

func engagementVisibleInScope(eg Engagement, scope SiteScopeFilter) bool {
	if !scope.Restrict {
		return true
	}
	if eg.SiteID == nil {
		return false
	}
	for _, allowed := range scope.SiteIDs {
		if allowed == *eg.SiteID {
			return true
		}
	}
	return false
}

func insertPaymentDetailTx(ctx context.Context, q *sqlcgen.Queries, org, partyID uuid.UUID, input PaymentDetailInput) (sqlcgen.PartiesPartyPaymentDetail, error) {
	id := uuid.New()
	if input.ID != nil && *input.ID != uuid.Nil {
		id = *input.ID
	}
	return q.InsertPartyPaymentDetail(ctx, sqlcgen.InsertPartyPaymentDetailParams{
		ID:               id,
		OrgID:            org,
		PartyID:          partyID,
		Kind:             string(input.Kind),
		Value:            strings.TrimSpace(input.Value),
		BankCode:         trimNullString(input.BankCode, maxBankCodeLen),
		HolderName:       trimNullString(input.HolderName, maxDisplayName),
		IsDefault:        input.IsDefault,
		CreatedBySubject: strings.TrimSpace(input.ActorSubject),
	})
}

func insertEngagementTx(ctx context.Context, q *sqlcgen.Queries, org, partyID uuid.UUID, input EngagementInput) (sqlcgen.PartiesEngagement, error) {
	startsOn, endsOn, err := parseRoleDates(input.StartsOn, input.EndsOn)
	if err != nil {
		return sqlcgen.PartiesEngagement{}, err
	}
	var siteNull uuid.NullUUID
	if input.SiteID != nil && *input.SiteID != uuid.Nil {
		siteNull = uuid.NullUUID{UUID: *input.SiteID, Valid: true}
	}
	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}
	return q.InsertPartyEngagement(ctx, sqlcgen.InsertPartyEngagementParams{
		ID:              uuid.New(),
		OrgID:           org,
		PartyID:         partyID,
		SiteID:          siteNull,
		Type:            string(input.Type),
		Label:           trimNullString(input.Label, maxLabelLen),
		Position:        trimNullString(input.Position, maxLabelLen),
		StartsOn:        startsOn,
		EndsOn:          endsOn,
		Insured:         input.Insured,
		InsuranceNumber: trimNullString(input.InsuranceNumber, maxInsuranceLen),
		IsActive:        isActive,
	})
}

func (s *PostgresStore) validateEngagementInput(ctx context.Context, input EngagementInput) error {
	if !ValidEngagementType(input.Type) {
		return invalidError(apierr.PartyInvalidEngagementType, "invalid engagement type")
	}
	if _, _, err := parseRoleDates(input.StartsOn, input.EndsOn); err != nil {
		return err
	}
	if input.SiteID != nil && *input.SiteID != uuid.Nil && s.sites != nil {
		exists, err := s.sites.StructureSiteExists(ctx, *input.SiteID)
		if err != nil {
			return err
		}
		if !exists {
			return ErrSiteNotFound
		}
	}
	return nil
}

func validatePaymentDetailInput(input PaymentDetailInput) error {
	if !ValidPaymentDetailKind(input.Kind) {
		return invalidError(apierr.PartyInvalidPaymentKind, "kind must be card, iban or account")
	}
	trimmed := strings.TrimSpace(input.Value)
	if trimmed == "" || utf8.RuneCountInString(trimmed) > maxPaymentValueLen {
		return invalidError(apierr.InvalidRequest, "payment detail value must be 1 to 64 characters")
	}
	return nil
}

func mapPartyRow(r sqlcgen.PartiesParty) (Party, error) {
	var extras map[string]any
	if len(r.Extras) > 0 && string(r.Extras) != "{}" {
		if err := json.Unmarshal(r.Extras, &extras); err != nil {
			return Party{}, err
		}
	}
	return Party{
		ID:           r.ID,
		Kind:         PartyKind(r.Kind),
		DisplayName:  r.DisplayName,
		FirstName:    nullStringPtr(r.FirstName),
		LastName:     nullStringPtr(r.LastName),
		NationalCode: nullStringPtr(r.NationalCode),
		LegalName:    nullStringPtr(r.LegalName),
		NationalID:   nullStringPtr(r.NationalID),
		EconomicCode: nullStringPtr(r.EconomicCode),
		Mobile:       nullStringPtr(r.Mobile),
		Email:        nullStringPtr(r.Email),
		Description:  nullStringPtr(r.Description),
		UserSubject:  nullStringPtr(r.UserSubject),
		IsActive:     r.IsActive,
		Version:      int(r.Version),
		Extras:       extras,
		CreatedAt:    r.CreatedAt,
		UpdatedAt:    r.UpdatedAt,
	}, nil
}

func mapPartyRoleRow(r sqlcgen.PartiesPartyRole) PartyRoleRecord {
	return PartyRoleRecord{
		ID:        r.ID,
		PartyID:   r.PartyID,
		Role:      PartyRole(r.Role),
		Since:     nullDatePtr(r.Since),
		Until:     nullDatePtr(r.Until),
		CreatedAt: r.CreatedAt,
	}
}

func mapPaymentDetailRow(r sqlcgen.PartiesPartyPaymentDetail) PaymentDetail {
	var deactivatedAt *time.Time
	if r.DeactivatedAt.Valid {
		t := r.DeactivatedAt.Time
		deactivatedAt = &t
	}
	return PaymentDetail{
		ID:                   r.ID,
		PartyID:              r.PartyID,
		Kind:                 PaymentDetailKind(r.Kind),
		Value:                r.Value,
		BankCode:             nullStringPtr(r.BankCode),
		HolderName:           nullStringPtr(r.HolderName),
		IsDefault:            r.IsDefault,
		IsActive:             r.IsActive,
		DeactivatedAt:        deactivatedAt,
		DeactivatedBySubject: nullStringPtr(r.DeactivatedBySubject),
		CreatedAt:            r.CreatedAt,
	}
}

func mapEngagementRow(r sqlcgen.PartiesEngagement) Engagement {
	var siteID *uuid.UUID
	if r.SiteID.Valid {
		id := r.SiteID.UUID
		siteID = &id
	}
	return Engagement{
		ID:              r.ID,
		PartyID:         r.PartyID,
		SiteID:          siteID,
		Type:            EngagementType(r.Type),
		Label:           nullStringPtr(r.Label),
		Position:        nullStringPtr(r.Position),
		StartsOn:        nullDatePtr(r.StartsOn),
		EndsOn:          nullDatePtr(r.EndsOn),
		Insured:         r.Insured,
		InsuranceNumber: nullStringPtr(r.InsuranceNumber),
		IsActive:        r.IsActive,
		CreatedAt:       r.CreatedAt,
		UpdatedAt:       r.UpdatedAt,
	}
}

func mapRecorderErr(err error) error {
	var conflict *revisions.VersionConflictError
	switch {
	case errors.As(err, &conflict):
		return ErrVersionConflict
	case errors.Is(err, revisions.ErrEntityNotFound):
		return ErrNotFound
	default:
		return err
	}
}

func normalizeRequiredText(raw, field string, limit int) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", invalidError(apierr.NameRequired, field+" is required")
	}
	if utf8.RuneCountInString(trimmed) > limit {
		return "", invalidError(apierr.InvalidName, fmt.Sprintf("%s must be at most %d characters", field, limit))
	}
	return trimmed, nil
}

func normalizeOptionalMobile(raw *string) (sql.NullString, error) {
	if raw == nil {
		return sql.NullString{}, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return sql.NullString{}, nil
	}
	if !mobilePattern.MatchString(trimmed) {
		return sql.NullString{}, invalidError(apierr.InvalidRequest, "mobile may contain only digits, +, spaces and dashes, at most 32 characters")
	}
	return sql.NullString{String: trimmed, Valid: true}, nil
}

func trimNullString(raw *string, limit int) sql.NullString {
	if raw == nil {
		return sql.NullString{}
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return sql.NullString{}
	}
	if utf8.RuneCountInString(trimmed) > limit {
		trimmed = string([]rune(trimmed)[:limit])
	}
	return sql.NullString{String: trimmed, Valid: true}
}

func nullStringPtr(ns sql.NullString) *string {
	if !ns.Valid || ns.String == "" {
		return nil
	}
	v := ns.String
	return &v
}

func nullDatePtr(nt sql.NullTime) *string {
	if !nt.Valid {
		return nil
	}
	v := nt.Time.UTC().Format("2006-01-02")
	return &v
}

func parseOptionalDate(raw *string) (sql.NullTime, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return sql.NullTime{}, nil
	}
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*raw))
	if err != nil {
		return sql.NullTime{}, invalidError(apierr.InvalidDate, "date must be YYYY-MM-DD")
	}
	return sql.NullTime{Time: parsed, Valid: true}, nil
}

func parseRoleDates(sinceRaw, untilRaw *string) (sql.NullTime, sql.NullTime, error) {
	since, err := parseOptionalDate(sinceRaw)
	if err != nil {
		return sql.NullTime{}, sql.NullTime{}, err
	}
	until, err := parseOptionalDate(untilRaw)
	if err != nil {
		return sql.NullTime{}, sql.NullTime{}, err
	}
	if since.Valid && until.Valid && until.Time.Before(since.Time) {
		return sql.NullTime{}, sql.NullTime{}, invalidError(apierr.InvalidDateRange, "end date cannot precede start date")
	}
	return since, until, nil
}

func encodeExtras(extras map[string]any) ([]byte, error) {
	if len(extras) == 0 {
		return []byte("{}"), nil
	}
	return json.Marshal(extras)
}

func likeEscaped(term string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(term)
}

// SupplierOption is one active supplier party as a picker sees it: the id and
// the display name only. No identifier, payment detail or contact field leaves
// this method, so a caller without parties.sensitive.read can pick by name.
type SupplierOption struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// SupplierOptions lists the organization's active suppliers whose display name
// contains query (case-insensitive; empty matches all), ordered by name. limit
// bounds the answer; the caller clamps it.
func (s *PostgresStore) SupplierOptions(ctx context.Context, query string, limit int) ([]SupplierOption, error) {
	pattern := "%"
	if q := strings.TrimSpace(query); q != "" {
		replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
		pattern = "%" + replacer.Replace(q) + "%"
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT DISTINCT p.id, p.display_name
		FROM parties.parties p
		JOIN parties.party_roles r ON r.org_id = p.org_id AND r.party_id = p.id AND r.role = 'supplier'
		CROSS JOIN LATERAL (SELECT (now() AT TIME ZONE 'Asia/Tehran')::date AS today) t
		WHERE p.org_id = $1 AND p.is_active
		  AND (r.until IS NULL OR r.until >= t.today)
		  AND p.display_name ILIKE $2
		ORDER BY p.display_name, p.id
		LIMIT $3`, orgID(ctx), pattern, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make([]SupplierOption, 0)
	for rows.Next() {
		var option SupplierOption
		if err := rows.Scan(&option.ID, &option.Name); err != nil {
			return nil, err
		}
		out = append(out, option)
	}
	return out, rows.Err()
}
