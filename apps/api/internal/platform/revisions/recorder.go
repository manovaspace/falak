package revisions

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	// ErrVersionConflict reports an expected_version that does not match the
	// entity's locked version. Callers map it to HTTP 409.
	ErrVersionConflict = errors.New("record version conflict")
	// ErrEntityNotFound reports an entity missing in the organization or
	// excluded by status (for example, a draft).
	ErrEntityNotFound = errors.New("record not found")
	// ErrTerminalState reports a write attempted on a record in a terminal
	// state (such as void).
	ErrTerminalState = errors.New("record is in a terminal state")
	// ErrInvalidConfig reports a Recorder configured with invalid SQL names.
	ErrInvalidConfig = errors.New("invalid revision recorder configuration")
)

// VersionConflictError details a stale optimistic-concurrency write.
type VersionConflictError struct {
	Expected int
	Current  int
}

func (e *VersionConflictError) Error() string {
	return fmt.Sprintf("version conflict: expected %d, current %d", e.Expected, e.Current)
}

func (e *VersionConflictError) Unwrap() error {
	return ErrVersionConflict
}

// HTTPStatus returns HTTP 409 Conflict for optimistic-concurrency mismatches.
func (e *VersionConflictError) HTTPStatus() int {
	return http.StatusConflict
}

// Config names the module-owned entity and revision tables a Recorder writes.
// Every table and column name must be a plain lowercase SQL identifier.
type Config struct {
	// EntityTable is the qualified entity table, e.g. "expenses.expenses".
	EntityTable string
	// RevisionTable is the qualified companion table, e.g. "expenses.expense_revisions".
	RevisionTable string
	// EntityIDColumn is the entity foreign-key column on RevisionTable, e.g. "expense_id".
	EntityIDColumn string
	// VersionColumn defaults to "version".
	VersionColumn string
	// CreatedAtColumn defaults to "created_at".
	CreatedAtColumn string
	// BaselineActorColumn is the column on EntityTable used as the actor when
	// synthesizing a baseline revision 1 for pre-history rows. When empty, the
	// current write's Actor is used.
	BaselineActorColumn string
	// StatusColumn optionally names a status column on EntityTable (e.g. "record_status").
	StatusColumn string
	// ExcludedStatuses lists status values treated as ErrEntityNotFound (e.g. "draft").
	ExcludedStatuses []string
	// TerminalStatuses lists status values treated as ErrTerminalState (e.g. "void").
	TerminalStatuses []string
}

// Recorder manages optimistic locking, diff computation, revision insertion,
// and version bumping inside a caller's database transaction.
type Recorder struct {
	entityTable         string
	revisionTable       string
	entityIDColumn      string
	versionColumn       string
	createdAtColumn     string
	baselineActorColumn string
	statusColumn        string
	excludedStatuses    map[string]struct{}
	terminalStatuses    map[string]struct{}
}

var identPattern = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)

func validateIdent(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if !identPattern.MatchString(trimmed) {
		return "", fmt.Errorf("%w: invalid identifier %q", ErrInvalidConfig, name)
	}
	return trimmed, nil
}

func validateQualifiedTable(name string) (string, error) {
	parts := strings.Split(strings.TrimSpace(name), ".")
	if len(parts) != 2 {
		return "", fmt.Errorf("%w: table %q must be schema.table", ErrInvalidConfig, name)
	}
	schema, err := validateIdent(parts[0])
	if err != nil {
		return "", err
	}
	table, err := validateIdent(parts[1])
	if err != nil {
		return "", err
	}
	return schema + "." + table, nil
}

// NewRecorder validates cfg and returns a reusable Recorder for one entity type.
func NewRecorder(cfg Config) (*Recorder, error) {
	entityTable, err := validateQualifiedTable(cfg.EntityTable)
	if err != nil {
		return nil, err
	}
	revisionTable, err := validateQualifiedTable(cfg.RevisionTable)
	if err != nil {
		return nil, err
	}
	entityIDCol, err := validateIdent(cfg.EntityIDColumn)
	if err != nil {
		return nil, err
	}
	versionCol := "version"
	if strings.TrimSpace(cfg.VersionColumn) != "" {
		if versionCol, err = validateIdent(cfg.VersionColumn); err != nil {
			return nil, err
		}
	}
	createdAtCol := "created_at"
	if strings.TrimSpace(cfg.CreatedAtColumn) != "" {
		if createdAtCol, err = validateIdent(cfg.CreatedAtColumn); err != nil {
			return nil, err
		}
	}
	var baselineActorCol string
	if strings.TrimSpace(cfg.BaselineActorColumn) != "" {
		if baselineActorCol, err = validateIdent(cfg.BaselineActorColumn); err != nil {
			return nil, err
		}
	}
	var statusCol string
	if strings.TrimSpace(cfg.StatusColumn) != "" {
		if statusCol, err = validateIdent(cfg.StatusColumn); err != nil {
			return nil, err
		}
	}
	excluded := make(map[string]struct{}, len(cfg.ExcludedStatuses))
	for _, s := range cfg.ExcludedStatuses {
		if s != "" {
			excluded[s] = struct{}{}
		}
	}
	terminal := make(map[string]struct{}, len(cfg.TerminalStatuses))
	for _, s := range cfg.TerminalStatuses {
		if s != "" {
			terminal[s] = struct{}{}
		}
	}
	return &Recorder{
		entityTable:         entityTable,
		revisionTable:       revisionTable,
		entityIDColumn:      entityIDCol,
		versionColumn:       versionCol,
		createdAtColumn:     createdAtCol,
		baselineActorColumn: baselineActorCol,
		statusColumn:        statusCol,
		excludedStatuses:    excluded,
		terminalStatuses:    terminal,
	}, nil
}

// LockedRow holds the locked entity's current version and baseline metadata.
type LockedRow struct {
	Version       int
	BaselineActor string
	CreatedAt     time.Time
	Status        string
}

// Lock acquires a FOR UPDATE lock on the entity row inside tx, enforces status
// rules, and checks expectedVersion when non-nil.
func (r *Recorder) Lock(ctx context.Context, tx *sql.Tx, orgID, entityID uuid.UUID, expectedVersion *int) (LockedRow, error) {
	if tx == nil {
		return LockedRow{}, errors.New("revisions: tx is required")
	}
	actorExpr := "''::text"
	if r.baselineActorColumn != "" {
		actorExpr = "COALESCE(" + r.baselineActorColumn + "::text, '')"
	}
	statusExpr := "''::text"
	if r.statusColumn != "" {
		statusExpr = "COALESCE(" + r.statusColumn + "::text, '')"
	}
	query := fmt.Sprintf(
		`SELECT %s, %s, %s, %s FROM %s WHERE org_id=$1 AND id=$2 FOR UPDATE`,
		r.versionColumn, actorExpr, r.createdAtColumn, statusExpr, r.entityTable,
	)
	var row LockedRow
	err := tx.QueryRowContext(ctx, query, orgID, entityID).Scan(&row.Version, &row.BaselineActor, &row.CreatedAt, &row.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return LockedRow{}, ErrEntityNotFound
	}
	if err != nil {
		return LockedRow{}, err
	}
	if _, excluded := r.excludedStatuses[row.Status]; excluded {
		return LockedRow{}, ErrEntityNotFound
	}
	if _, terminal := r.terminalStatuses[row.Status]; terminal {
		return LockedRow{}, ErrTerminalState
	}
	if expectedVersion != nil && *expectedVersion != row.Version {
		return LockedRow{}, &VersionConflictError{Expected: *expectedVersion, Current: row.Version}
	}
	return row, nil
}

// RecordInput describes one revision write inside an open transaction.
type RecordInput struct {
	OrgID           uuid.UUID
	EntityID        uuid.UUID
	ExpectedVersion *int
	Action          string
	Actor           string
	RestoredFrom    *int
	Details         map[string]any
	Before          map[string]any
	After           map[string]any
	// RecordUnchanged forces inserting a revision even when Diff(Before, After)
	// is empty (used for created, voided, payment_recorded, payment_voided).
	RecordUnchanged bool
}

// RecordResult reports the version after Record and whether a revision row was appended.
type RecordResult struct {
	Version int
	Changed bool
	Changes []Change
}

// Record acquires the entity lock inside tx, checks expected_version (returning
// *VersionConflictError on mismatch without modifying anything), computes Diff,
// appends the revision row (plus a baseline revision 1 for pre-history rows),
// and bumps version on the entity table.
func (r *Recorder) Record(ctx context.Context, tx *sql.Tx, in RecordInput) (RecordResult, error) {
	locked, err := r.Lock(ctx, tx, in.OrgID, in.EntityID, in.ExpectedVersion)
	if err != nil {
		return RecordResult{}, err
	}

	var changes []Change
	if in.Action != ActionCreated && in.Before != nil && in.After != nil {
		changes = Diff(in.Before, in.After)
	}
	if !in.RecordUnchanged && len(changes) == 0 {
		return RecordResult{Version: locked.Version, Changed: false}, nil
	}

	countQuery := fmt.Sprintf(
		`SELECT count(*) FROM %s WHERE org_id=$1 AND %s=$2`,
		r.revisionTable, r.entityIDColumn,
	)
	var rows int
	if err := tx.QueryRowContext(ctx, countQuery, in.OrgID, in.EntityID).Scan(&rows); err != nil {
		return RecordResult{}, err
	}

	if rows == 0 && in.Action == ActionCreated {
		createdAt := locked.CreatedAt
		if err := r.insertRow(ctx, tx, in.OrgID, in.EntityID, revisionInsert{
			Revision:  1,
			Action:    ActionCreated,
			Actor:     in.Actor,
			CreatedAt: &createdAt,
			Details:   in.Details,
			Snapshot:  in.After,
		}); err != nil {
			return RecordResult{}, err
		}
		if locked.Version != 1 {
			if err := r.setVersion(ctx, tx, in.OrgID, in.EntityID, 1); err != nil {
				return RecordResult{}, err
			}
		}
		return RecordResult{Version: 1, Changed: true, Changes: []Change{}}, nil
	}

	if rows == 0 {
		baselineActor := locked.BaselineActor
		if strings.TrimSpace(baselineActor) == "" {
			baselineActor = in.Actor
		}
		baselineTime := locked.CreatedAt
		baselineSnapshot := in.Before
		if baselineSnapshot == nil {
			baselineSnapshot = in.After
		}
		if err := r.insertRow(ctx, tx, in.OrgID, in.EntityID, revisionInsert{
			Revision:  1,
			Action:    ActionCreated,
			Actor:     baselineActor,
			CreatedAt: &baselineTime,
			Snapshot:  baselineSnapshot,
		}); err != nil {
			return RecordResult{}, err
		}
	}

	next := locked.Version + 1
	parent := locked.Version
	if err := r.insertRow(ctx, tx, in.OrgID, in.EntityID, revisionInsert{
		Revision:     next,
		Parent:       &parent,
		RestoredFrom: in.RestoredFrom,
		Action:       in.Action,
		Actor:        in.Actor,
		Changes:      changes,
		Details:      in.Details,
		Snapshot:     in.After,
	}); err != nil {
		return RecordResult{}, err
	}
	if err := r.setVersion(ctx, tx, in.OrgID, in.EntityID, next); err != nil {
		return RecordResult{}, err
	}
	return RecordResult{Version: next, Changed: true, Changes: changes}, nil
}

type revisionInsert struct {
	Revision     int
	Parent       *int
	RestoredFrom *int
	Action       string
	Actor        string
	CreatedAt    *time.Time
	Changes      []Change
	Details      map[string]any
	Snapshot     map[string]any
}

func (r *Recorder) insertRow(ctx context.Context, tx *sql.Tx, orgID, entityID uuid.UUID, row revisionInsert) error {
	snapshotMap := row.Snapshot
	if snapshotMap == nil {
		snapshotMap = map[string]any{}
	}
	snapshot, err := json.Marshal(snapshotMap)
	if err != nil {
		return err
	}
	changes := row.Changes
	if changes == nil {
		changes = []Change{}
	}
	changesJSON, err := json.Marshal(changes)
	if err != nil {
		return err
	}
	var details sql.NullString
	if row.Details != nil {
		encoded, err := json.Marshal(row.Details)
		if err != nil {
			return err
		}
		details = sql.NullString{String: string(encoded), Valid: true}
	}
	var createdAt sql.NullTime
	if row.CreatedAt != nil {
		createdAt = sql.NullTime{Time: *row.CreatedAt, Valid: true}
	}
	stmt := fmt.Sprintf(
		`INSERT INTO %s(id,org_id,%s,revision,parent_revision,restored_from,action,actor_subject,created_at,snapshot,changes,details) VALUES($1,$2,$3,$4,$5,$6,$7,$8,COALESCE($9,now()),$10,$11,$12)`,
		r.revisionTable, r.entityIDColumn,
	)
	_, err = tx.ExecContext(ctx, stmt,
		uuid.New(), orgID, entityID, row.Revision, optionalInt(row.Parent), optionalInt(row.RestoredFrom),
		row.Action, row.Actor, createdAt, string(snapshot), string(changesJSON), details,
	)
	return err
}

func (r *Recorder) setVersion(ctx context.Context, tx *sql.Tx, orgID, entityID uuid.UUID, version int) error {
	stmt := fmt.Sprintf(
		`UPDATE %s SET %s=$3 WHERE org_id=$1 AND id=$2`,
		r.entityTable, r.versionColumn,
	)
	_, err := tx.ExecContext(ctx, stmt, orgID, entityID, version)
	return err
}

func optionalInt(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}
