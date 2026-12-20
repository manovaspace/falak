package discrepancies

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/businessday"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// PostgresStore persists discrepancy records, references, and tolerances in PostgreSQL.
type PostgresStore struct {
	db       *sql.DB
	notifier Notifier
	resolver RecipientResolver
	applier  ResolutionApplier
}

// NewPostgresStore constructs a PostgresStore backed by db.
func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

// WithNotifications wires the notification and recipient resolution ports (ADR-052).
func (s *PostgresStore) WithNotifications(notifier Notifier, resolver RecipientResolver) *PostgresStore {
	s.notifier = notifier
	s.resolver = resolver
	return s
}

// WithResolutionApplier wires the source-module hook that runs inside Resolve
// and Dismiss, before commit.
func (s *PostgresStore) WithResolutionApplier(applier ResolutionApplier) *PostgresStore {
	s.applier = applier
	return s
}

// applyResolution runs the source-module hook inside the caller's transaction.
func (s *PostgresStore) applyResolution(ctx context.Context, tx *sql.Tx, d Discrepancy, kind string, note *string, actor string) error {
	if s.applier == nil {
		return nil
	}
	return s.applier.ApplyResolutionTx(ctx, tx, ResolutionEffect{Discrepancy: d, ResolutionKind: kind, Note: note, Actor: actor})
}

// Open creates a new open discrepancy inside its own transaction and emits
// notifications post-commit.
func (s *PostgresStore) Open(ctx context.Context, input OpenInput) (Discrepancy, error) {
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Discrepancy{}, err
	}
	defer func() { _ = tx.Rollback() }()

	created, err := s.openTx(ctx, tx, input)
	if err != nil {
		return Discrepancy{}, err
	}
	if err := tx.Commit(); err != nil {
		return Discrepancy{}, err
	}
	titleKey := "notifications.discrepancy.opened"
	if created.AssigneeSubject != nil && *created.AssigneeSubject != "" {
		titleKey = "notifications.discrepancy.assigned"
	}
	if _, err := s.notifyDiscrepancy(ctx, created, "discrepancy_opened", titleKey, false, nil); err != nil {
		return Discrepancy{}, err
	}
	return created, nil
}

// OpenTx creates a new open discrepancy inside an existing transaction and
// emits notifications on the same transaction so rollbacks leave no phantoms.
func (s *PostgresStore) OpenTx(ctx context.Context, tx *sql.Tx, input OpenInput) (Discrepancy, error) {
	created, err := s.openTx(ctx, tx, input)
	if err != nil {
		return Discrepancy{}, err
	}
	titleKey := "notifications.discrepancy.opened"
	if created.AssigneeSubject != nil && *created.AssigneeSubject != "" {
		titleKey = "notifications.discrepancy.assigned"
	}
	if _, err := s.notifyDiscrepancy(database.WithTx(ctx, tx), created, "discrepancy_opened", titleKey, false, nil); err != nil {
		return Discrepancy{}, err
	}
	return created, nil
}

func (s *PostgresStore) openTx(ctx context.Context, tx *sql.Tx, input OpenInput) (Discrepancy, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return Discrepancy{}, tenancy.ErrOrgRequired
	}
	if tx == nil {
		return Discrepancy{}, fmt.Errorf("%w: transaction is required", ErrInvalid)
	}
	if !ValidKind(input.Kind) {
		return Discrepancy{}, ErrInvalidKind
	}
	if input.SiteID != nil && *input.SiteID == uuid.Nil {
		return Discrepancy{}, fmt.Errorf("%w: site_id must not be nil UUID", ErrInvalid)
	}
	if len(input.SourceRefs) == 0 {
		return Discrepancy{}, fmt.Errorf("%w: at least one source ref is required", ErrInvalid)
	}
	if err := refs.ValidateMany(input.SourceRefs); err != nil {
		return Discrepancy{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	unit := strings.TrimSpace(input.Unit)
	if unit == "" || len(unit) > 32 {
		return Discrepancy{}, fmt.Errorf("%w: unit must be 1 to 32 characters", ErrInvalid)
	}
	if _, err := parseDecimalRat("expected", input.Expected); err != nil {
		return Discrepancy{}, err
	}
	if _, err := parseDecimalRat("actual", input.Actual); err != nil {
		return Discrepancy{}, err
	}
	diffStr := strings.TrimSpace(input.Difference)
	if diffStr == "" {
		computed, err := computeDifference(input.Expected, input.Actual)
		if err != nil {
			return Discrepancy{}, err
		}
		diffStr = computed
	} else if _, err := parseDecimalRat("difference", diffStr); err != nil {
		return Discrepancy{}, err
	}

	assignedRole := strings.TrimSpace(input.AssignedRole)
	if assignedRole == "" {
		assignedRole = DefaultOwnerRole(input.Kind)
	}
	if assignedRole == "" || len(assignedRole) > 64 {
		return Discrepancy{}, fmt.Errorf("%w: assigned_role must be 1 to 64 characters", ErrInvalid)
	}

	detectedAt := time.Now().UTC()
	if input.DetectedAt != nil && !input.DetectedAt.IsZero() {
		detectedAt = input.DetectedAt.UTC()
	}

	q := sqlcgen.New(tx)
	id := uuid.New()
	row, err := q.InsertDiscrepancy(ctx, sqlcgen.InsertDiscrepancyParams{
		ID:              id,
		OrgID:           orgID,
		SiteID:          nullUUIDFromPtr(input.SiteID),
		Kind:            string(input.Kind),
		Expected:        strings.TrimSpace(input.Expected),
		Actual:          strings.TrimSpace(input.Actual),
		Difference:      diffStr,
		Unit:            unit,
		DetectedAt:      detectedAt,
		AssignedRole:    assignedRole,
		AssigneeSubject: nullStringFromPtr(input.AssigneeSubject),
		DueOn:           nullDateFromPtr(input.DueOn),
	})
	if err != nil {
		return Discrepancy{}, err
	}

	for _, ref := range input.SourceRefs {
		if err := q.InsertDiscrepancyRef(ctx, sqlcgen.InsertDiscrepancyRefParams{
			ID:            uuid.New(),
			OrgID:         orgID,
			DiscrepancyID: id,
			RefRole:       "source",
			Module:        ref.Module,
			Type:          ref.Type,
			RecordID:      ref.ID,
			Version:       ref.Version,
		}); err != nil {
			return Discrepancy{}, err
		}
	}

	if _, err := q.InsertDiscrepancyHistory(ctx, sqlcgen.InsertDiscrepancyHistoryParams{
		ID:                 uuid.New(),
		OrgID:              orgID,
		DiscrepancyID:      id,
		EventKind:          string(HistoryEventOpened),
		NewAssignedRole:    sql.NullString{String: assignedRole, Valid: true},
		NewAssigneeSubject: nullStringFromPtr(input.AssigneeSubject),
		NewDueOn:           nullDateFromPtr(input.DueOn),
		Note:               nullStringFromPtr(input.Note),
	}); err != nil {
		return Discrepancy{}, err
	}

	out := discrepancyFromRow(
		row.ID, row.OrgID, row.SiteID, row.Kind, row.Status,
		row.Expected, row.Actual, row.Difference, row.Unit,
		row.DetectedAt, row.AssignedRole, row.AssigneeSubject, row.DueOn,
		row.ResolutionKind, row.ResolutionNote, row.ResolvedBySubject, row.ResolvedAt,
		row.CreatedAt, row.UpdatedAt,
	)
	out.SourceRefs = append([]refs.Ref(nil), input.SourceRefs...)
	out.ResultingRefs = []refs.Ref{}
	return out, nil
}

// CloseBySource resolves all currently open discrepancies matching source inside its own transaction.
func (s *PostgresStore) CloseBySource(ctx context.Context, source refs.Ref, closingRef refs.Ref, actor, note string) (int, error) {
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	closed, err := s.CloseBySourceTx(ctx, tx, source, closingRef, actor, note)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return closed, nil
}

// DismissBySource dismisses every open discrepancy whose source is source, with reason. It is the
// close for a source that no longer exists (a bill line an edit removed, #676), so no resulting
// reference is named. Purchase kinds change no source fact, so no resolution applier runs. It is
// idempotent: a record already closed is left alone.
func (s *PostgresStore) DismissBySource(ctx context.Context, source refs.Ref, actor, reason string) (int, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return 0, tenancy.ErrOrgRequired
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return 0, ErrDismissReasonRequired
	}
	if len(reason) > 2000 {
		return 0, fmt.Errorf("%w: reason must be at most 2000 characters", ErrInvalid)
	}
	if err := source.Validate(); err != nil {
		return 0, fmt.Errorf("%w: source: %v", ErrInvalid, err)
	}

	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	q := sqlcgen.New(tx)
	ids, err := q.OpenDiscrepancyIDsBySourceForUpdate(ctx, sqlcgen.OpenDiscrepancyIDsBySourceForUpdateParams{
		OrgID:    orgID,
		Module:   source.Module,
		Type:     source.Type,
		RecordID: source.ID,
	})
	if err != nil {
		return 0, err
	}
	actorNull := nullStringFromTrimmed(actor)
	reasonNull := sql.NullString{String: reason, Valid: true}
	dismissed := 0
	for _, id := range ids {
		if _, err := q.DismissDiscrepancy(ctx, sqlcgen.DismissDiscrepancyParams{
			OrgID:             orgID,
			ID:                id,
			ResolutionNote:    reasonNull,
			ResolvedBySubject: actorNull,
		}); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}
			return 0, err
		}
		if _, err := q.InsertDiscrepancyHistory(ctx, sqlcgen.InsertDiscrepancyHistoryParams{
			ID:             uuid.New(),
			OrgID:          orgID,
			DiscrepancyID:  id,
			EventKind:      string(HistoryEventDismissed),
			ActorSubject:   actorNull,
			ResolutionKind: sql.NullString{String: string(ResolutionDismissed), Valid: true},
			Note:           reasonNull,
		}); err != nil {
			return 0, err
		}
		dismissed++
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return dismissed, nil
}

// CloseBySourceTx resolves all currently open discrepancies matching source inside tx and is idempotent.
func (s *PostgresStore) CloseBySourceTx(ctx context.Context, tx *sql.Tx, source refs.Ref, closingRef refs.Ref, actor, note string) (int, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return 0, tenancy.ErrOrgRequired
	}
	if tx == nil {
		return 0, fmt.Errorf("%w: transaction is required", ErrInvalid)
	}
	if err := source.Validate(); err != nil {
		return 0, fmt.Errorf("%w: source: %v", ErrInvalid, err)
	}
	if err := closingRef.Validate(); err != nil {
		return 0, fmt.Errorf("%w: closingRef: %v", ErrInvalid, err)
	}

	q := sqlcgen.New(tx)
	ids, err := q.OpenDiscrepancyIDsBySourceForUpdate(ctx, sqlcgen.OpenDiscrepancyIDsBySourceForUpdateParams{
		OrgID:    orgID,
		Module:   source.Module,
		Type:     source.Type,
		RecordID: source.ID,
	})
	if err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, nil
	}

	noteNull := nullStringFromTrimmed(note)
	actorNull := nullStringFromTrimmed(actor)
	closed := 0
	for _, discID := range ids {
		affected, err := q.CloseDiscrepancyByID(ctx, sqlcgen.CloseDiscrepancyByIDParams{
			OrgID:             orgID,
			ID:                discID,
			ResolutionNote:    noteNull,
			ResolvedBySubject: actorNull,
		})
		if err != nil {
			return 0, err
		}
		if affected == 0 {
			continue
		}
		if err := q.InsertDiscrepancyRef(ctx, sqlcgen.InsertDiscrepancyRefParams{
			ID:            uuid.New(),
			OrgID:         orgID,
			DiscrepancyID: discID,
			RefRole:       "resulting",
			Module:        closingRef.Module,
			Type:          closingRef.Type,
			RecordID:      closingRef.ID,
			Version:       closingRef.Version,
		}); err != nil {
			return 0, err
		}
		if _, err := q.InsertDiscrepancyHistory(ctx, sqlcgen.InsertDiscrepancyHistoryParams{
			ID:             uuid.New(),
			OrgID:          orgID,
			DiscrepancyID:  discID,
			EventKind:      string(HistoryEventAutoClosed),
			ActorSubject:   actorNull,
			ResolutionKind: sql.NullString{String: "auto_closed", Valid: true},
			Note:           noteNull,
		}); err != nil {
			return 0, err
		}
		closed++
	}
	return closed, nil
}

// Resolve transitions an open discrepancy to resolved (or dismissed when
// resolution_kind is "dismissed") using the fixed resolution list (Decision 14).
func (s *PostgresStore) Resolve(ctx context.Context, id uuid.UUID, input ResolveInput) (Discrepancy, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return Discrepancy{}, tenancy.ErrOrgRequired
	}
	if id == uuid.Nil {
		return Discrepancy{}, fmt.Errorf("%w: id is required", ErrInvalid)
	}
	kind, err := ParseResolutionKind(input.ResolutionKind)
	if err != nil {
		return Discrepancy{}, err
	}
	noteNull := nullStringFromPtr(input.ResolutionNote)
	if RequiresResolutionNote(kind) && !noteNull.Valid {
		return Discrepancy{}, ErrResolutionNoteRequired
	}
	if err := refs.ValidateMany(input.ResultingRefs); err != nil {
		return Discrepancy{}, fmt.Errorf("%w: resulting_refs: %v", ErrInvalid, err)
	}

	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Discrepancy{}, err
	}
	defer func() { _ = tx.Rollback() }()

	q := sqlcgen.New(tx)
	current, err := q.GetDiscrepancyForUpdate(ctx, sqlcgen.GetDiscrepancyForUpdateParams{
		OrgID: orgID,
		ID:    id,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Discrepancy{}, ErrNotFound
		}
		return Discrepancy{}, err
	}
	if current.Status != string(StatusOpen) {
		return Discrepancy{}, ErrAlreadyClosed
	}
	if kind == ResolutionExplained && IsVarianceKind(Kind(current.Kind)) && !noteNull.Valid {
		// Accepting a quantity or price variance is a decision, so it needs a note (issue 622).
		return Discrepancy{}, ErrResolutionNoteRequired
	}

	actorNull := nullStringFromTrimmed(input.ActorSubject)
	var out Discrepancy
	eventKind := HistoryEventResolved
	if kind == ResolutionDismissed {
		eventKind = HistoryEventDismissed
		updated, err := q.DismissDiscrepancy(ctx, sqlcgen.DismissDiscrepancyParams{
			OrgID:             orgID,
			ID:                id,
			ResolutionNote:    noteNull,
			ResolvedBySubject: actorNull,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return Discrepancy{}, ErrAlreadyClosed
			}
			return Discrepancy{}, err
		}
		out = discrepancyFromRow(
			updated.ID, updated.OrgID, updated.SiteID, updated.Kind, updated.Status,
			updated.Expected, updated.Actual, updated.Difference, updated.Unit,
			updated.DetectedAt, updated.AssignedRole, updated.AssigneeSubject, updated.DueOn,
			updated.ResolutionKind, updated.ResolutionNote, updated.ResolvedBySubject, updated.ResolvedAt,
			updated.CreatedAt, updated.UpdatedAt,
		)
	} else {
		updated, err := q.ResolveDiscrepancy(ctx, sqlcgen.ResolveDiscrepancyParams{
			OrgID:             orgID,
			ID:                id,
			ResolutionKind:    sql.NullString{String: string(kind), Valid: true},
			ResolutionNote:    noteNull,
			ResolvedBySubject: actorNull,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return Discrepancy{}, ErrAlreadyClosed
			}
			return Discrepancy{}, err
		}
		out = discrepancyFromRow(
			updated.ID, updated.OrgID, updated.SiteID, updated.Kind, updated.Status,
			updated.Expected, updated.Actual, updated.Difference, updated.Unit,
			updated.DetectedAt, updated.AssignedRole, updated.AssigneeSubject, updated.DueOn,
			updated.ResolutionKind, updated.ResolutionNote, updated.ResolvedBySubject, updated.ResolvedAt,
			updated.CreatedAt, updated.UpdatedAt,
		)
	}

	for _, ref := range input.ResultingRefs {
		if err := q.InsertDiscrepancyRef(ctx, sqlcgen.InsertDiscrepancyRefParams{
			ID:            uuid.New(),
			OrgID:         orgID,
			DiscrepancyID: id,
			RefRole:       "resulting",
			Module:        ref.Module,
			Type:          ref.Type,
			RecordID:      ref.ID,
			Version:       ref.Version,
		}); err != nil {
			return Discrepancy{}, err
		}
	}

	if _, err := q.InsertDiscrepancyHistory(ctx, sqlcgen.InsertDiscrepancyHistoryParams{
		ID:             uuid.New(),
		OrgID:          orgID,
		DiscrepancyID:  id,
		EventKind:      string(eventKind),
		ActorSubject:   actorNull,
		ResolutionKind: sql.NullString{String: string(kind), Valid: true},
		Note:           noteNull,
	}); err != nil {
		return Discrepancy{}, err
	}

	items := []Discrepancy{out}
	if err := hydrateRefsTx(ctx, q, orgID, items); err != nil {
		return Discrepancy{}, err
	}
	if err := s.applyResolution(ctx, tx, items[0], string(kind), input.ResolutionNote, input.ActorSubject); err != nil {
		return Discrepancy{}, err
	}
	if err := tx.Commit(); err != nil {
		return Discrepancy{}, err
	}
	return items[0], nil
}

// Dismiss transitions an open discrepancy to dismissed with a required reason.
func (s *PostgresStore) Dismiss(ctx context.Context, id uuid.UUID, input DismissInput) (Discrepancy, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return Discrepancy{}, tenancy.ErrOrgRequired
	}
	if id == uuid.Nil {
		return Discrepancy{}, fmt.Errorf("%w: id is required", ErrInvalid)
	}
	reason := strings.TrimSpace(input.Reason)
	if reason == "" {
		return Discrepancy{}, ErrDismissReasonRequired
	}
	if len(reason) > 2000 {
		return Discrepancy{}, fmt.Errorf("%w: reason must be at most 2000 characters", ErrInvalid)
	}

	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Discrepancy{}, err
	}
	defer func() { _ = tx.Rollback() }()

	q := sqlcgen.New(tx)
	current, err := q.GetDiscrepancyForUpdate(ctx, sqlcgen.GetDiscrepancyForUpdateParams{
		OrgID: orgID,
		ID:    id,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Discrepancy{}, ErrNotFound
		}
		return Discrepancy{}, err
	}
	if current.Status != string(StatusOpen) {
		return Discrepancy{}, ErrAlreadyClosed
	}

	actorNull := nullStringFromTrimmed(input.ActorSubject)
	reasonNull := sql.NullString{String: reason, Valid: true}
	updated, err := q.DismissDiscrepancy(ctx, sqlcgen.DismissDiscrepancyParams{
		OrgID:             orgID,
		ID:                id,
		ResolutionNote:    reasonNull,
		ResolvedBySubject: actorNull,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Discrepancy{}, ErrAlreadyClosed
		}
		return Discrepancy{}, err
	}

	if _, err := q.InsertDiscrepancyHistory(ctx, sqlcgen.InsertDiscrepancyHistoryParams{
		ID:             uuid.New(),
		OrgID:          orgID,
		DiscrepancyID:  id,
		EventKind:      string(HistoryEventDismissed),
		ActorSubject:   actorNull,
		ResolutionKind: sql.NullString{String: string(ResolutionDismissed), Valid: true},
		Note:           reasonNull,
	}); err != nil {
		return Discrepancy{}, err
	}

	out := discrepancyFromRow(
		updated.ID, updated.OrgID, updated.SiteID, updated.Kind, updated.Status,
		updated.Expected, updated.Actual, updated.Difference, updated.Unit,
		updated.DetectedAt, updated.AssignedRole, updated.AssigneeSubject, updated.DueOn,
		updated.ResolutionKind, updated.ResolutionNote, updated.ResolvedBySubject, updated.ResolvedAt,
		updated.CreatedAt, updated.UpdatedAt,
	)
	items := []Discrepancy{out}
	if err := hydrateRefsTx(ctx, q, orgID, items); err != nil {
		return Discrepancy{}, err
	}
	if err := s.applyResolution(ctx, tx, items[0], string(ResolutionDismissed), &reason, input.ActorSubject); err != nil {
		return Discrepancy{}, err
	}
	if err := tx.Commit(); err != nil {
		return Discrepancy{}, err
	}
	return items[0], nil
}

// Reassign updates the assigned role, assignee subject, and/or due_on of an
// open discrepancy, records history entries for changes, and notifies when the
// assignment changes.
func (s *PostgresStore) Reassign(ctx context.Context, id uuid.UUID, input ReassignInput) (Discrepancy, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return Discrepancy{}, tenancy.ErrOrgRequired
	}
	if id == uuid.Nil {
		return Discrepancy{}, fmt.Errorf("%w: id is required", ErrInvalid)
	}
	if input.AssignedRole == nil && input.AssigneeSubject == nil && !input.ClearAssignee && input.DueOn == nil && !input.ClearDueOn {
		return Discrepancy{}, fmt.Errorf("%w: at least one field to update is required", ErrInvalid)
	}

	var assignedRole sql.NullString
	if input.AssignedRole != nil {
		role := strings.TrimSpace(*input.AssignedRole)
		if role == "" || len(role) > 64 {
			return Discrepancy{}, fmt.Errorf("%w: assigned_role must be 1 to 64 characters", ErrInvalid)
		}
		assignedRole = sql.NullString{String: role, Valid: true}
	}

	clearAssignee := input.ClearAssignee
	var assigneeSubject sql.NullString
	if !clearAssignee && input.AssigneeSubject != nil {
		subj := strings.TrimSpace(*input.AssigneeSubject)
		if subj == "" {
			clearAssignee = true
		} else {
			assigneeSubject = sql.NullString{String: subj, Valid: true}
		}
	} else if !clearAssignee && input.AssignedRole != nil && input.AssigneeSubject == nil {
		// Reassigning to a role clears any prior individual assignee unless a new one is given.
		clearAssignee = true
	}

	clearDueOn := input.ClearDueOn
	var dueOn sql.NullTime
	if !clearDueOn && input.DueOn != nil {
		raw := strings.TrimSpace(*input.DueOn)
		if raw == "" {
			clearDueOn = true
		} else {
			parsed, err := time.Parse("2006-01-02", raw)
			if err != nil {
				return Discrepancy{}, ErrInvalidDueOn
			}
			dueOn = sql.NullTime{Time: time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, time.UTC), Valid: true}
		}
	}

	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Discrepancy{}, err
	}
	defer func() { _ = tx.Rollback() }()

	q := sqlcgen.New(tx)
	current, err := q.GetDiscrepancyForUpdate(ctx, sqlcgen.GetDiscrepancyForUpdateParams{
		OrgID: orgID,
		ID:    id,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Discrepancy{}, ErrNotFound
		}
		return Discrepancy{}, err
	}
	if current.Status != string(StatusOpen) {
		return Discrepancy{}, ErrAlreadyClosed
	}

	updated, err := q.ReassignDiscrepancy(ctx, sqlcgen.ReassignDiscrepancyParams{
		OrgID:           orgID,
		ID:              id,
		AssignedRole:    assignedRole,
		ClearAssignee:   clearAssignee,
		AssigneeSubject: assigneeSubject,
		ClearDueOn:      clearDueOn,
		DueOn:           dueOn,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Discrepancy{}, ErrAlreadyClosed
		}
		return Discrepancy{}, err
	}

	actorNull := nullStringFromTrimmed(input.ActorSubject)
	assignmentChanged := updated.AssignedRole != current.AssignedRole || !nullStringsEqual(updated.AssigneeSubject, current.AssigneeSubject)
	dueOnChanged := !nullDatesEqual(updated.DueOn, current.DueOn)

	if assignmentChanged {
		if _, err := q.InsertDiscrepancyHistory(ctx, sqlcgen.InsertDiscrepancyHistoryParams{
			ID:                      uuid.New(),
			OrgID:                   orgID,
			DiscrepancyID:           id,
			EventKind:               string(HistoryEventReassigned),
			ActorSubject:            actorNull,
			PreviousAssignedRole:    sql.NullString{String: current.AssignedRole, Valid: true},
			NewAssignedRole:         sql.NullString{String: updated.AssignedRole, Valid: true},
			PreviousAssigneeSubject: current.AssigneeSubject,
			NewAssigneeSubject:      updated.AssigneeSubject,
		}); err != nil {
			return Discrepancy{}, err
		}
	}

	if dueOnChanged {
		if _, err := q.InsertDiscrepancyHistory(ctx, sqlcgen.InsertDiscrepancyHistoryParams{
			ID:            uuid.New(),
			OrgID:         orgID,
			DiscrepancyID: id,
			EventKind:     string(HistoryEventDueOnChanged),
			ActorSubject:  actorNull,
			PreviousDueOn: current.DueOn,
			NewDueOn:      updated.DueOn,
		}); err != nil {
			return Discrepancy{}, err
		}
	}

	out := discrepancyFromRow(
		updated.ID, updated.OrgID, updated.SiteID, updated.Kind, updated.Status,
		updated.Expected, updated.Actual, updated.Difference, updated.Unit,
		updated.DetectedAt, updated.AssignedRole, updated.AssigneeSubject, updated.DueOn,
		updated.ResolutionKind, updated.ResolutionNote, updated.ResolvedBySubject, updated.ResolvedAt,
		updated.CreatedAt, updated.UpdatedAt,
	)
	items := []Discrepancy{out}
	if err := hydrateRefsTx(ctx, q, orgID, items); err != nil {
		return Discrepancy{}, err
	}
	if err := tx.Commit(); err != nil {
		return Discrepancy{}, err
	}
	if assignmentChanged {
		if _, err := s.notifyDiscrepancy(ctx, items[0], "discrepancy_assigned", "notifications.discrepancy.assigned", true, nil); err != nil {
			return Discrepancy{}, err
		}
	}
	return items[0], nil
}

// NotifyOverdue scans open discrepancies past their due_on date in Tehran
// business time across every organization from orgs (or ctx's org when orgs is nil)
// and emits idempotent daily notifications keyed by (discrepancy_id, runDate).
func (s *PostgresStore) NotifyOverdue(ctx context.Context, orgs OrgLister, asOf time.Time) (int, error) {
	if s.notifier == nil || s.resolver == nil {
		return 0, nil
	}
	var orgIDs []uuid.UUID
	if orgs != nil {
		var err error
		orgIDs, err = orgs.ListOrgIDs(ctx)
		if err != nil {
			return 0, err
		}
	} else if org, ok := tenancy.OrgFrom(ctx); ok {
		orgIDs = []uuid.UUID{org}
	}
	total := 0
	for _, orgID := range orgIDs {
		if orgID == uuid.Nil {
			continue
		}
		sent, err := s.notifyOverdueOrg(ctx, orgID, asOf)
		if err != nil {
			return total, err
		}
		total += sent
	}
	return total, nil
}

func (s *PostgresStore) notifyOverdueOrg(ctx context.Context, orgID uuid.UUID, asOf time.Time) (int, error) {
	orgCtx := tenancy.WithOrg(ctx, orgID)
	runDate := asOf.In(businessday.TehranLocation()).Format("2006-01-02")
	runDateTime, err := time.Parse("2006-01-02", runDate)
	if err != nil {
		return 0, err
	}

	tx, err := database.BeginTx(orgCtx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return 0, err
	}
	rows, err := sqlcgen.New(tx).ListOverdueOpenDiscrepancies(orgCtx, sqlcgen.ListOverdueOpenDiscrepanciesParams{
		OrgID:   orgID,
		RunDate: runDateTime,
	})
	_ = tx.Rollback()
	if err != nil {
		return 0, err
	}

	total := 0
	for _, r := range rows {
		d := discrepancyFromRow(
			r.ID, r.OrgID, r.SiteID, r.Kind, r.Status,
			r.Expected, r.Actual, r.Difference, r.Unit,
			r.DetectedAt, r.AssignedRole, r.AssigneeSubject, r.DueOn,
			r.ResolutionKind, r.ResolutionNote, r.ResolvedBySubject, r.ResolvedAt,
			r.CreatedAt, r.UpdatedAt,
		)
		dedupKey := fmt.Sprintf("discrepancy_overdue:%s:%s", d.ID, runDate)
		sent, err := s.notifyDiscrepancy(orgCtx, d, "discrepancy_overdue", "notifications.discrepancy.overdue", false, &dedupKey)
		if err != nil {
			return total, err
		}
		total += sent
	}
	return total, nil
}

func (s *PostgresStore) notifyDiscrepancy(ctx context.Context, d Discrepancy, kind, titleKey string, preferRole bool, dedupKey *string) (int, error) {
	if s.notifier == nil || s.resolver == nil {
		return 0, nil
	}
	recipients, err := s.resolveRecipients(ctx, d, preferRole)
	if err != nil {
		return 0, err
	}
	if len(recipients) == 0 {
		return 0, nil
	}
	params := map[string]any{
		"discrepancy_id":   d.ID.String(),
		"discrepancy_kind": string(d.Kind),
		"assigned_role":    d.AssignedRole,
		"difference":       d.Difference,
		"unit":             d.Unit,
	}
	if d.SiteID != nil {
		params["site_id"] = d.SiteID.String()
	}
	if d.AssigneeSubject != nil {
		params["assignee_subject"] = *d.AssigneeSubject
	}
	if d.DueOn != nil {
		params["due_on"] = *d.DueOn
	}
	return s.notifier.Notify(ctx, NotificationInput{
		RecipientSubjects: recipients,
		Kind:              kind,
		TitleKey:          titleKey,
		Params:            params,
		Link:              &refs.Ref{Module: "discrepancies", Type: "discrepancy", ID: d.ID},
		DedupKey:          dedupKey,
	})
}

func (s *PostgresStore) resolveRecipients(ctx context.Context, d Discrepancy, preferRole bool) ([]string, error) {
	if d.AssigneeSubject != nil && strings.TrimSpace(*d.AssigneeSubject) != "" {
		subj := strings.TrimSpace(*d.AssigneeSubject)
		active, err := s.resolver.SubjectActive(ctx, subj)
		if err != nil || !active {
			return nil, err
		}
		return []string{subj}, nil
	}
	if preferRole {
		return s.resolver.ResolveRoleHolders(ctx, d.AssignedRole, d.SiteID)
	}
	return s.resolver.ResolveResolvers(ctx, d.SiteID)
}

// Get loads one discrepancy and its source and resulting refs.
func (s *PostgresStore) Get(ctx context.Context, id uuid.UUID) (Discrepancy, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return Discrepancy{}, tenancy.ErrOrgRequired
	}
	if id == uuid.Nil {
		return Discrepancy{}, ErrNotFound
	}
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Discrepancy{}, err
	}
	defer func() { _ = tx.Rollback() }()

	q := sqlcgen.New(tx)
	row, err := q.GetDiscrepancy(ctx, sqlcgen.GetDiscrepancyParams{
		OrgID: orgID,
		ID:    id,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Discrepancy{}, ErrNotFound
		}
		return Discrepancy{}, err
	}
	items := []Discrepancy{discrepancyFromRow(
		row.ID, row.OrgID, row.SiteID, row.Kind, row.Status,
		row.Expected, row.Actual, row.Difference, row.Unit,
		row.DetectedAt, row.AssignedRole, row.AssigneeSubject, row.DueOn,
		row.ResolutionKind, row.ResolutionNote, row.ResolvedBySubject, row.ResolvedAt,
		row.CreatedAt, row.UpdatedAt,
	)}
	if err := hydrateRefsTx(ctx, q, orgID, items); err != nil {
		return Discrepancy{}, err
	}
	return items[0], nil
}

// StatusesByIDs returns only status and resolution_kind for the requested
// discrepancy IDs in the caller's organization without exposing notes, actors,
// or refs across module boundaries (ADR-052).
func (s *PostgresStore) StatusesByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]DiscrepancyStatusSummary, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return nil, tenancy.ErrOrgRequired
	}
	parts := make([]string, 0, len(ids))
	seen := make(map[uuid.UUID]struct{}, len(ids))
	for _, id := range ids {
		if id == uuid.Nil {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		parts = append(parts, id.String())
	}
	out := make(map[uuid.UUID]DiscrepancyStatusSummary, len(parts))
	if len(parts) == 0 {
		return out, nil
	}

	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := sqlcgen.New(tx).ListDiscrepancyStatusesByIDs(ctx, sqlcgen.ListDiscrepancyStatusesByIDsParams{
		OrgID:  orgID,
		IdsCsv: strings.Join(parts, ","),
	})
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		summary := DiscrepancyStatusSummary{Status: Status(r.Status)}
		if r.ResolutionKind.Valid {
			v := r.ResolutionKind.String
			summary.ResolutionKind = &v
		}
		out[r.ID] = summary
	}
	return out, nil
}

// DiscrepanciesBySourceRecords returns discrepancy IDs linked as source refs to
// any of recordIDs for (module, recordType) in the caller's organization.
func (s *PostgresStore) DiscrepanciesBySourceRecords(ctx context.Context, module, recordType string, recordIDs []uuid.UUID) ([]SourceRecordDiscrepancy, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return nil, tenancy.ErrOrgRequired
	}
	parts := make([]string, 0, len(recordIDs))
	seen := make(map[uuid.UUID]struct{}, len(recordIDs))
	for _, id := range recordIDs {
		if id == uuid.Nil {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		parts = append(parts, id.String())
	}
	if len(parts) == 0 {
		return []SourceRecordDiscrepancy{}, nil
	}

	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := sqlcgen.New(tx).ListDiscrepanciesBySourceRecords(ctx, sqlcgen.ListDiscrepanciesBySourceRecordsParams{
		OrgID:        orgID,
		Module:       strings.TrimSpace(module),
		Type:         strings.TrimSpace(recordType),
		RecordIdsCsv: strings.Join(parts, ","),
	})
	if err != nil {
		return nil, err
	}
	out := make([]SourceRecordDiscrepancy, 0, len(rows))
	for _, r := range rows {
		out = append(out, SourceRecordDiscrepancy{
			DiscrepancyID:  r.ID,
			SourceRecordID: r.SourceRecordID,
			SourceVersion:  r.SourceVersion,
		})
	}
	return out, nil
}

// List returns filtered, paginated discrepancies scoped to the caller's sites.
func (s *PostgresStore) List(ctx context.Context, filter ListFilter) ([]Discrepancy, int, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return nil, 0, tenancy.ErrOrgRequired
	}
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 {
		pageSize = pagination.DefaultPageSize
	}
	if pageSize > pagination.MaxPageSize {
		pageSize = pagination.MaxPageSize
	}

	where, args := buildListWhere(orgID, filter)
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var total int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM discrepancies.discrepancies d`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	listArgs := append(append([]any{}, args...), pageSize, offset)
	query := `SELECT d.id, d.org_id, d.site_id, d.kind, d.status,
		d.expected::text, d.actual::text, d.difference::text, d.unit,
		d.detected_at, d.assigned_role, d.assignee_subject, d.due_on,
		d.resolution_kind, d.resolution_note, d.resolved_by_subject, d.resolved_at,
		d.created_at, d.updated_at
		FROM discrepancies.discrepancies d` + where +
		fmt.Sprintf(` ORDER BY %s LIMIT $%d OFFSET $%d`, orderByClause(filter.Sort), len(listArgs)-1, len(listArgs))

	rows, err := tx.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]Discrepancy, 0)
	for rows.Next() {
		var (
			id, rOrgID                        uuid.UUID
			siteID                            uuid.NullUUID
			kind, status, exp, act, diff, u   string
			detectedAt, createdAt, updatedAt  time.Time
			assignedRole                      string
			assignee, resKind, resNote, resBy sql.NullString
			dueOn, resAt                      sql.NullTime
		)
		if err := rows.Scan(
			&id, &rOrgID, &siteID, &kind, &status,
			&exp, &act, &diff, &u,
			&detectedAt, &assignedRole, &assignee, &dueOn,
			&resKind, &resNote, &resBy, &resAt,
			&createdAt, &updatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, discrepancyFromRow(
			id, rOrgID, siteID, kind, status,
			exp, act, diff, u,
			detectedAt, assignedRole, assignee, dueOn,
			resKind, resNote, resBy, resAt,
			createdAt, updatedAt,
		))
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if err := hydrateRefsTx(ctx, sqlcgen.New(tx), orgID, items); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// ListHistory returns chronological audit entries for discrepancyID in the caller's org.
func (s *PostgresStore) ListHistory(ctx context.Context, discrepancyID uuid.UUID) ([]HistoryEntry, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return nil, tenancy.ErrOrgRequired
	}
	if discrepancyID == uuid.Nil {
		return nil, ErrNotFound
	}
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	q := sqlcgen.New(tx)
	if _, err := q.GetDiscrepancy(ctx, sqlcgen.GetDiscrepancyParams{
		OrgID: orgID,
		ID:    discrepancyID,
	}); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	rows, err := q.ListDiscrepancyHistory(ctx, sqlcgen.ListDiscrepancyHistoryParams{
		OrgID:         orgID,
		DiscrepancyID: discrepancyID,
	})
	if err != nil {
		return nil, err
	}
	out := make([]HistoryEntry, 0, len(rows))
	for _, r := range rows {
		out = append(out, historyEntryFromRow(r))
	}
	return out, nil
}

// Summary returns open discrepancy counts per module and site within the caller's site scope.
func (s *PostgresStore) Summary(ctx context.Context, siteID *uuid.UUID, scope SiteScopeFilter) (Summary, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return Summary{}, tenancy.ErrOrgRequired
	}
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Summary{}, err
	}
	defer func() { _ = tx.Rollback() }()

	q := sqlcgen.New(tx)
	restrict, csv := siteScopeQueryArgs(scope)
	nullSite := nullUUIDFromPtr(siteID)

	totals, err := q.SummaryOpenTotals(ctx, sqlcgen.SummaryOpenTotalsParams{
		OrgID:           orgID,
		SiteID:          nullSite,
		RestrictSites:   restrict,
		AllowedSitesCsv: csv,
	})
	if err != nil {
		return Summary{}, err
	}

	modRows, err := q.SummaryOpenByModule(ctx, sqlcgen.SummaryOpenByModuleParams{
		OrgID:           orgID,
		SiteID:          nullSite,
		RestrictSites:   restrict,
		AllowedSitesCsv: csv,
	})
	if err != nil {
		return Summary{}, err
	}
	byModule := make([]ModuleSummaryCount, 0, len(modRows))
	for _, r := range modRows {
		byModule = append(byModule, ModuleSummaryCount{
			Module:    r.Module,
			OpenCount: int(r.OpenCount),
		})
	}

	siteRows, err := q.SummaryOpenBySite(ctx, sqlcgen.SummaryOpenBySiteParams{
		OrgID:           orgID,
		SiteID:          nullSite,
		RestrictSites:   restrict,
		AllowedSitesCsv: csv,
	})
	if err != nil {
		return Summary{}, err
	}
	bySite := make([]SiteSummaryCount, 0, len(siteRows))
	for _, r := range siteRows {
		var sid *uuid.UUID
		if r.SiteID.Valid {
			v := r.SiteID.UUID
			sid = &v
		}
		bySite = append(bySite, SiteSummaryCount{
			SiteID:    sid,
			OpenCount: int(r.OpenCount),
		})
	}

	return Summary{
		TotalOpen:    int(totals.TotalOpen),
		OverdueCount: int(totals.OverdueCount),
		ByModule:     byModule,
		BySite:       bySite,
	}, nil
}

// UpsertTolerance creates or updates the tolerance rule for an item or category.
func (s *PostgresStore) UpsertTolerance(ctx context.Context, tol Tolerance) (Tolerance, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return Tolerance{}, tenancy.ErrOrgRequired
	}
	targetType := strings.TrimSpace(tol.TargetType)
	if targetType != "item" && targetType != "category" {
		return Tolerance{}, fmt.Errorf("%w: target_type must be item or category", ErrInvalid)
	}
	if tol.TargetID == uuid.Nil {
		return Tolerance{}, fmt.Errorf("%w: target_id is required", ErrInvalid)
	}
	var pct sql.NullString
	if tol.Percent != nil {
		if _, err := parseNonNegativeRat("percent", *tol.Percent); err != nil {
			return Tolerance{}, err
		}
		pct = sql.NullString{String: strings.TrimSpace(*tol.Percent), Valid: true}
	}
	var absAmt sql.NullString
	if tol.AbsoluteAmount != nil {
		if _, err := parseNonNegativeRat("absolute_amount", *tol.AbsoluteAmount); err != nil {
			return Tolerance{}, err
		}
		absAmt = sql.NullString{String: strings.TrimSpace(*tol.AbsoluteAmount), Valid: true}
	}
	var unit sql.NullString
	if tol.Unit != nil && strings.TrimSpace(*tol.Unit) != "" {
		trimmed := strings.TrimSpace(*tol.Unit)
		if len(trimmed) > 32 {
			return Tolerance{}, fmt.Errorf("%w: unit must be at most 32 characters", ErrInvalid)
		}
		unit = sql.NullString{String: trimmed, Valid: true}
	}
	if !pct.Valid && (!absAmt.Valid || !unit.Valid) {
		return Tolerance{}, fmt.Errorf("%w: percent or (absolute_amount and unit) is required", ErrInvalid)
	}
	if absAmt.Valid && !unit.Valid {
		return Tolerance{}, fmt.Errorf("%w: unit is required when absolute_amount is set", ErrInvalid)
	}

	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Tolerance{}, err
	}
	defer func() { _ = tx.Rollback() }()

	row, err := sqlcgen.New(tx).UpsertTolerance(ctx, sqlcgen.UpsertToleranceParams{
		ID:             uuid.New(),
		OrgID:          orgID,
		TargetType:     targetType,
		TargetID:       tol.TargetID,
		Percent:        pct,
		AbsoluteAmount: absAmt,
		Unit:           unit,
	})
	if err != nil {
		return Tolerance{}, err
	}
	if err := tx.Commit(); err != nil {
		return Tolerance{}, err
	}
	return toleranceFromRow(row.ID, row.TargetType, row.TargetID, row.Percent, row.AbsoluteAmount, row.Unit, row.CreatedAt, row.UpdatedAt), nil
}

// GetTolerance fetches the tolerance rule for an item or category.
func (s *PostgresStore) GetTolerance(ctx context.Context, targetType string, targetID uuid.UUID) (Tolerance, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return Tolerance{}, tenancy.ErrOrgRequired
	}
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Tolerance{}, err
	}
	defer func() { _ = tx.Rollback() }()

	row, err := sqlcgen.New(tx).GetTolerance(ctx, sqlcgen.GetToleranceParams{
		OrgID:      orgID,
		TargetType: strings.TrimSpace(targetType),
		TargetID:   targetID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Tolerance{}, ErrNotFound
		}
		return Tolerance{}, err
	}
	return toleranceFromRow(row.ID, row.TargetType, row.TargetID, row.Percent, row.AbsoluteAmount, row.Unit, row.CreatedAt, row.UpdatedAt), nil
}

func buildListWhere(orgID uuid.UUID, filter ListFilter) (string, []any) {
	clauses := []string{"d.org_id = $1"}
	args := []any{orgID}

	next := func(val any) string {
		args = append(args, val)
		return "$" + strconv.Itoa(len(args))
	}

	if filter.Status != nil {
		clauses = append(clauses, "d.status = "+next(string(*filter.Status)))
	}
	if filter.Kind != nil {
		clauses = append(clauses, "d.kind = "+next(string(*filter.Kind)))
	}
	if filter.SiteID != nil {
		clauses = append(clauses, "d.site_id = "+next(*filter.SiteID))
	}
	if filter.Module != nil && strings.TrimSpace(*filter.Module) != "" {
		mod := strings.TrimSpace(*filter.Module)
		if mod == SourceModuleInventory {
			clauses = append(clauses, "(d.kind IN ('quantity_short', 'quantity_over') OR EXISTS (SELECT 1 FROM discrepancies.discrepancy_refs dr WHERE dr.org_id = d.org_id AND dr.discrepancy_id = d.id AND dr.ref_role = 'source' AND dr.module = "+next(mod)+"))")
		} else {
			clauses = append(clauses, "EXISTS (SELECT 1 FROM discrepancies.discrepancy_refs dr WHERE dr.org_id = d.org_id AND dr.discrepancy_id = d.id AND dr.ref_role = 'source' AND dr.module = "+next(mod)+")")
		}
	}
	if filter.Assignee != nil && strings.TrimSpace(*filter.Assignee) != "" {
		clauses = append(clauses, "d.assignee_subject = "+next(strings.TrimSpace(*filter.Assignee)))
	}
	if filter.Due != nil {
		clauses = append(clauses, "d.due_on = "+next(filter.Due.Format("2006-01-02"))+"::date")
	}
	if filter.DueBefore != nil {
		clauses = append(clauses, "d.due_on IS NOT NULL AND d.due_on <= "+next(filter.DueBefore.Format("2006-01-02"))+"::date")
	}
	if filter.From != nil {
		clauses = append(clauses, "d.created_at >= "+next(*filter.From))
	}
	if filter.To != nil {
		clauses = append(clauses, "d.created_at < "+next(*filter.To))
	}
	if filter.Overdue || filter.DuePreset == DuePresetOverdue {
		clauses = append(clauses, "d.status = 'open' AND d.due_on IS NOT NULL AND d.due_on < (now() AT TIME ZONE 'Asia/Tehran')::date")
	} else {
		switch filter.DuePreset {
		case DuePresetDueToday:
			clauses = append(clauses, "d.due_on = (now() AT TIME ZONE 'Asia/Tehran')::date")
		case DuePresetUpcoming:
			clauses = append(clauses, "d.due_on IS NOT NULL AND d.due_on > (now() AT TIME ZONE 'Asia/Tehran')::date")
		}
	}
	if q := strings.TrimSpace(filter.Search); q != "" {
		term := next(likeEscaped(q))
		norm := "search_norm(" + term + ")"
		like := "'%' || " + norm + " || '%'"
		rawLike := "'%' || " + term + " || '%'"
		clauses = append(clauses, "("+
			"search_norm(d.kind) LIKE "+like+
			" OR search_norm(d.unit) LIKE "+like+
			" OR search_norm(d.assigned_role) LIKE "+like+
			" OR search_norm(COALESCE(d.assignee_subject, '')) LIKE "+like+
			" OR search_norm(COALESCE(d.resolution_kind, '')) LIKE "+like+
			" OR search_norm(COALESCE(d.resolution_note, '')) LIKE "+like+
			" OR d.expected::text ILIKE "+rawLike+
			" OR d.actual::text ILIKE "+rawLike+
			" OR d.difference::text ILIKE "+rawLike+
			" OR d.id::text ILIKE "+rawLike+
			" OR EXISTS (SELECT 1 FROM discrepancies.discrepancy_refs dr WHERE dr.org_id = d.org_id AND dr.discrepancy_id = d.id AND (search_norm(dr.module) LIKE "+like+" OR search_norm(dr.type) LIKE "+like+" OR dr.record_id::text ILIKE "+rawLike+"))"+
			")")
	}
	if filter.SiteScope.Restrict {
		ids := filter.SiteScope.SiteIDs
		if ids == nil {
			ids = []uuid.UUID{}
		}
		clauses = append(clauses, "d.site_id = ANY("+next(ids)+"::uuid[])")
	}

	return " WHERE " + strings.Join(clauses, " AND "), args
}

func hydrateRefsTx(ctx context.Context, q *sqlcgen.Queries, orgID uuid.UUID, items []Discrepancy) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]string, len(items))
	byID := make(map[uuid.UUID]int, len(items))
	for i := range items {
		items[i].SourceRefs = []refs.Ref{}
		items[i].ResultingRefs = []refs.Ref{}
		ids[i] = items[i].ID.String()
		byID[items[i].ID] = i
	}
	rows, err := q.ListDiscrepancyRefsByDiscrepancyIDs(ctx, sqlcgen.ListDiscrepancyRefsByDiscrepancyIDsParams{
		OrgID:  orgID,
		IdsCsv: strings.Join(ids, ","),
	})
	if err != nil {
		return err
	}
	for _, r := range rows {
		idx, ok := byID[r.DiscrepancyID]
		if !ok {
			continue
		}
		ref := refs.Ref{
			Module:  r.Module,
			Type:    r.Type,
			ID:      r.RecordID,
			Version: r.Version,
		}
		switch r.RefRole {
		case "source":
			items[idx].SourceRefs = append(items[idx].SourceRefs, ref)
		case "resulting":
			items[idx].ResultingRefs = append(items[idx].ResultingRefs, ref)
		}
	}
	return nil
}

func discrepancyFromRow(
	id, orgID uuid.UUID,
	siteID uuid.NullUUID,
	kind, status string,
	expected, actual, difference, unit string,
	detectedAt time.Time,
	assignedRole string,
	assignee sql.NullString,
	dueOn sql.NullTime,
	resKind, resNote, resBy sql.NullString,
	resAt sql.NullTime,
	createdAt, updatedAt time.Time,
) Discrepancy {
	d := Discrepancy{
		ID:             id,
		OrgID:          orgID,
		Kind:           Kind(kind),
		Status:         Status(status),
		Expected:       expected,
		Actual:         actual,
		Difference:     difference,
		Unit:           unit,
		DetectedAt:     detectedAt.UTC(),
		AssignedRole:   assignedRole,
		SourceRefs:     []refs.Ref{},
		ResultingRefs:  []refs.Ref{},
		AllowedActions: []string{},
		CreatedAt:      createdAt.UTC(),
		UpdatedAt:      updatedAt.UTC(),
	}
	if siteID.Valid {
		v := siteID.UUID
		d.SiteID = &v
	}
	if assignee.Valid {
		v := assignee.String
		d.AssigneeSubject = &v
	}
	if dueOn.Valid {
		v := dueOn.Time.Format("2006-01-02")
		d.DueOn = &v
	}
	if resKind.Valid {
		v := resKind.String
		d.ResolutionKind = &v
	}
	if resNote.Valid {
		v := resNote.String
		d.ResolutionNote = &v
	}
	if resBy.Valid {
		v := resBy.String
		d.ResolvedBySubject = &v
	}
	if resAt.Valid {
		v := resAt.Time.UTC()
		d.ResolvedAt = &v
	}
	return d
}

func toleranceFromRow(
	id uuid.UUID,
	targetType string,
	targetID uuid.UUID,
	percent, absAmount string,
	unit sql.NullString,
	createdAt, updatedAt time.Time,
) Tolerance {
	t := Tolerance{
		ID:         id,
		TargetType: targetType,
		TargetID:   targetID,
		CreatedAt:  createdAt.UTC(),
		UpdatedAt:  updatedAt.UTC(),
	}
	if percent != "" {
		v := percent
		t.Percent = &v
	}
	if absAmount != "" {
		v := absAmount
		t.AbsoluteAmount = &v
	}
	if unit.Valid {
		v := unit.String
		t.Unit = &v
	}
	return t
}

func siteScopeQueryArgs(scope SiteScopeFilter) (bool, string) {
	if !scope.Restrict {
		return false, ""
	}
	parts := make([]string, 0, len(scope.SiteIDs))
	for _, id := range scope.SiteIDs {
		if id != uuid.Nil {
			parts = append(parts, id.String())
		}
	}
	return true, strings.Join(parts, ",")
}

func nullUUIDFromPtr(id *uuid.UUID) uuid.NullUUID {
	if id == nil || *id == uuid.Nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: *id, Valid: true}
}

func nullStringFromPtr(s *string) sql.NullString {
	if s == nil {
		return sql.NullString{}
	}
	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: trimmed, Valid: true}
}

func nullStringFromTrimmed(s string) sql.NullString {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: trimmed, Valid: true}
}

func nullDateFromPtr(t *time.Time) sql.NullTime {
	if t == nil || t.IsZero() {
		return sql.NullTime{}
	}
	d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	return sql.NullTime{Time: d, Valid: true}
}

func likeEscaped(value string) string {
	return strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(value)
}

func orderByClause(sort string) string {
	switch sort {
	case SortNewest:
		return "d.detected_at DESC, d.id DESC"
	case SortDueAsc:
		return "d.due_on ASC NULLS LAST, d.detected_at ASC, d.id ASC"
	case SortDifferenceDesc:
		return "ABS(d.difference) DESC, d.detected_at ASC, d.id ASC"
	default:
		return "d.detected_at ASC, d.id ASC"
	}
}

func nullStringsEqual(a, b sql.NullString) bool {
	if a.Valid != b.Valid {
		return false
	}
	return !a.Valid || a.String == b.String
}

func nullDatesEqual(a, b sql.NullTime) bool {
	if a.Valid != b.Valid {
		return false
	}
	if !a.Valid {
		return true
	}
	return a.Time.Format("2006-01-02") == b.Time.Format("2006-01-02")
}

func historyEntryFromRow(r sqlcgen.ListDiscrepancyHistoryRow) HistoryEntry {
	entry := HistoryEntry{
		ID:            r.ID,
		OrgID:         r.OrgID,
		DiscrepancyID: r.DiscrepancyID,
		EventKind:     HistoryEventKind(r.EventKind),
		CreatedAt:     r.CreatedAt.UTC(),
	}
	if r.ActorSubject.Valid {
		v := r.ActorSubject.String
		entry.ActorSubject = &v
	}
	if r.PreviousAssignedRole.Valid {
		v := r.PreviousAssignedRole.String
		entry.PreviousAssignedRole = &v
	}
	if r.NewAssignedRole.Valid {
		v := r.NewAssignedRole.String
		entry.NewAssignedRole = &v
	}
	if r.PreviousAssigneeSubject.Valid {
		v := r.PreviousAssigneeSubject.String
		entry.PreviousAssigneeSubject = &v
	}
	if r.NewAssigneeSubject.Valid {
		v := r.NewAssigneeSubject.String
		entry.NewAssigneeSubject = &v
	}
	if r.PreviousDueOn.Valid {
		v := r.PreviousDueOn.Time.Format("2006-01-02")
		entry.PreviousDueOn = &v
	}
	if r.NewDueOn.Valid {
		v := r.NewDueOn.Time.Format("2006-01-02")
		entry.NewDueOn = &v
	}
	if r.ResolutionKind.Valid {
		v := r.ResolutionKind.String
		entry.ResolutionKind = &v
	}
	if r.Note.Valid {
		v := r.Note.String
		entry.Note = &v
	}
	return entry
}
