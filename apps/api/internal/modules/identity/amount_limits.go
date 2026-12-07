package identity

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// Max amount sources. An explicit limit is the value stored on the assignment,
// NULL included (no limit). An org_default limit follows the organization's
// default for the role at check time.
const (
	MaxAmountSourceExplicit   = "explicit"
	MaxAmountSourceOrgDefault = "org_default"
)

// amountLimitRoles lists the role templates that have an amount limit concept.
// Only cashier today. Adding a role here also gives it a row in
// identity.role_amount_limits when it is seeded.
var amountLimitRoles = map[string]bool{
	string(RoleCashier): true,
}

// hasAmountLimitConcept reports whether roleKey has an amount limit concept.
func hasAmountLimitConcept(roleKey string) bool {
	return amountLimitRoles[roleKey]
}

// roleLimitDefaults maps a role key to its stored organization default. A role
// without a row is absent from the map. A present nil value is an explicit
// organization-wide "no limit".
type roleLimitDefaults map[string]*int64

// resolveEffectiveMaxAmount resolves the amount limit an assignment grants. The
// order is: the explicit value when the source is explicit (a nil value is no
// limit); the organization default when the role has a stored row; the code
// constant as the last resort. A nil result is no limit.
func resolveEffectiveMaxAmount(roleKey, source string, explicit *int64, defaults roleLimitDefaults) *int64 {
	if source != MaxAmountSourceOrgDefault {
		return cloneInt64Ptr(explicit)
	}
	if value, ok := defaults[roleKey]; ok {
		return cloneInt64Ptr(value)
	}
	return defaultMaxAmountForRole(roleKey)
}

// effectiveMaxAmount is the limit the assignment grants under defaults.
func (e AssignmentEntry) effectiveMaxAmount(defaults roleLimitDefaults) *int64 {
	return resolveEffectiveMaxAmount(e.Role, e.MaxAmountSource, e.MaxAmountMinorUnits, defaults)
}

// explicitMaxAmount is the value an explicit assignment carries. An inheriting
// assignment stores a snapshot of its effective limit; that snapshot is not an
// explicit value, so it is reported as absent.
func (e AssignmentEntry) explicitMaxAmount() *int64 {
	if e.MaxAmountSource == MaxAmountSourceOrgDefault {
		return nil
	}
	return cloneInt64Ptr(e.MaxAmountMinorUnits)
}

func cloneInt64Ptr(v *int64) *int64 {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}

// loadAmountLimitDefaults reads the organization defaults through store when it
// supports them. A store without the capability (test fakes) has no defaults,
// so every role falls back to the code constant.
func loadAmountLimitDefaults(ctx context.Context, store any, org uuid.UUID) (roleLimitDefaults, error) {
	if reader, ok := store.(interface {
		AmountLimitDefaults(ctx context.Context, org uuid.UUID) (roleLimitDefaults, error)
	}); ok {
		return reader.AmountLimitDefaults(ctx, org)
	}
	return roleLimitDefaults{}, nil
}

// AmountLimitDefaults returns the stored organization default of each role in
// org. A database error is returned, never read as "no limit".
func (s *PostgresAccessStore) AmountLimitDefaults(ctx context.Context, org uuid.UUID) (roleLimitDefaults, error) {
	rows, err := sqlcgen.New(s.db).ListRoleAmountLimits(tenancy.WithOrg(ctx, org), org)
	if err != nil {
		return nil, fmt.Errorf("read amount limit defaults: %w", err)
	}
	return defaultsFromRows(rows), nil
}

func defaultsFromRows(rows []sqlcgen.ListRoleAmountLimitsRow) roleLimitDefaults {
	defaults := make(roleLimitDefaults, len(rows))
	for _, row := range rows {
		defaults[row.RoleKey] = ptrFromNullInt64(row.MaxAmountMinorUnits)
	}
	return defaults
}

func ptrFromNullInt64(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}
	value := v.Int64
	return &value
}

// AmountLimitRow is one organization default as the IAM API returns it.
// MaxAmountMinorUnits is the effective default (nil is no limit); Stored is
// false when no row exists and the code constant applies.
type AmountLimitRow struct {
	Role                string `json:"role"`
	MaxAmountMinorUnits *int64 `json:"max_amount_minor_units"`
	Stored              bool   `json:"stored"`
}

// AmountLimitRows returns one row for each role that has an amount limit
// concept, in role order.
func (s *PostgresAccessStore) AmountLimitRows(ctx context.Context) ([]AmountLimitRow, error) {
	org := orgID(ctx)
	defaults, err := s.AmountLimitDefaults(ctx, org)
	if err != nil {
		return nil, err
	}
	return amountLimitRowsFor(defaults), nil
}

func amountLimitRowsFor(defaults roleLimitDefaults) []AmountLimitRow {
	roles := make([]string, 0, len(amountLimitRoles))
	for role := range amountLimitRoles {
		roles = append(roles, role)
	}
	sort.Strings(roles)
	rows := make([]AmountLimitRow, 0, len(roles))
	for _, role := range roles {
		value, stored := defaults[role]
		row := AmountLimitRow{Role: role, Stored: stored}
		if stored {
			row.MaxAmountMinorUnits = cloneInt64Ptr(value)
		} else {
			row.MaxAmountMinorUnits = defaultMaxAmountForRole(role)
		}
		rows = append(rows, row)
	}
	return rows
}

// amountLimitAudit is the before and after snapshot of an organization default.
type amountLimitAudit struct {
	Role                string `json:"role"`
	MaxAmountMinorUnits *int64 `json:"max_amount_minor_units"`
}

// SetAmountLimitDefault stores the organization default of one role and writes
// one amount_limit.updated audit row in the same transaction. The before value
// is the effective default before the write. Assignments that inherit the
// default follow the new value on their next check.
func (s *PostgresAccessStore) SetAmountLimitDefault(ctx context.Context, roleKey string, value *int64, actor string) error {
	if !hasAmountLimitConcept(roleKey) {
		return ErrAmountLimitNotSupported
	}
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockIAMTx(ctx, tx, org); err != nil {
		return err
	}
	queries := sqlcgen.New(tx)
	if _, err := queries.GetAuthorizationRole(ctx, sqlcgen.GetAuthorizationRoleParams{OrgID: org, Key: roleKey}); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrRoleNotFound
		}
		return err
	}
	rows, err := queries.ListRoleAmountLimits(ctx, org)
	if err != nil {
		return err
	}
	before := resolveEffectiveMaxAmount(roleKey, MaxAmountSourceOrgDefault, nil, defaultsFromRows(rows))
	if err := queries.UpsertRoleAmountLimit(ctx, sqlcgen.UpsertRoleAmountLimitParams{
		OrgID:               org,
		RoleKey:             roleKey,
		MaxAmountMinorUnits: nullInt64FromPtr(value),
		UpdatedBy:           actor,
	}); err != nil {
		return err
	}
	if err := InsertAuditTx(ctx, tx, org, AuditEntry{
		ActorSubject: actor,
		Action:       AuditActionAmountLimitUpdated,
		TargetType:   "amount_limit",
		TargetID:     roleKey,
		Before:       amountLimitAudit{Role: roleKey, MaxAmountMinorUnits: before},
		After:        amountLimitAudit{Role: roleKey, MaxAmountMinorUnits: cloneInt64Ptr(value)},
	}); err != nil {
		return err
	}
	return tx.Commit()
}

// seedAmountLimitDefaultsTx writes the code defaults for every role that has
// an amount limit concept in org. It never overwrites a stored row, so an
// owner's change survives every start-up and provisioning replay.
func seedAmountLimitDefaultsTx(ctx context.Context, tx *sql.Tx, org uuid.UUID) error {
	queries := sqlcgen.New(tx)
	for role := range amountLimitRoles {
		if err := queries.SeedRoleAmountLimit(ctx, sqlcgen.SeedRoleAmountLimitParams{
			OrgID:               org,
			RoleKey:             role,
			MaxAmountMinorUnits: nullInt64FromPtr(defaultMaxAmountForRole(role)),
			UpdatedBy:           "system:seed",
		}); err != nil {
			return fmt.Errorf("seed amount limit default for %s: %w", role, err)
		}
	}
	return nil
}

// snapshotInheritedLimitTx returns the effective limit an inheriting grant of
// roleKey stores at write time, read inside the caller's transaction.
func snapshotInheritedLimitTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, roleKey string) (*int64, error) {
	rows, err := sqlcgen.New(tx).ListRoleAmountLimits(ctx, org)
	if err != nil {
		return nil, err
	}
	return resolveEffectiveMaxAmount(roleKey, MaxAmountSourceOrgDefault, nil, defaultsFromRows(rows)), nil
}

func nullInt64FromPtr(v *int64) sql.NullInt64 {
	if v == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *v, Valid: true}
}

// limitForCreate decides the source and the explicit value of a new grant from
// the request. maxSet reports that the request carried max_amount_minor_units;
// a nil maxAmount with maxSet is an explicit no limit. A grant that omits the
// value inherits the organization default when its role has the concept.
func limitForCreate(roleKey string, maxSet bool, maxAmount *int64, source string) (string, *int64, error) {
	if err := validMaxAmountSource(source); err != nil {
		return "", nil, err
	}
	switch {
	case maxSet && source == MaxAmountSourceOrgDefault:
		return "", nil, errMaxAmountSourceConflict
	case maxSet:
		return MaxAmountSourceExplicit, maxAmount, nil
	case source == MaxAmountSourceExplicit:
		return "", nil, errMaxAmountRequiredForExplicit
	case source == MaxAmountSourceOrgDefault && !hasAmountLimitConcept(roleKey):
		return "", nil, errMaxAmountRoleHasNoLimit
	case hasAmountLimitConcept(roleKey):
		return MaxAmountSourceOrgDefault, nil, nil
	default:
		return MaxAmountSourceExplicit, nil, nil
	}
}

// limitForPatch decides the source and the explicit value of an assignment after
// a PATCH. setValue reports whether the stored value changes. An inheriting
// assignment becomes explicit when a value is sent; an explicit one returns to
// inheriting with max_amount_source org_default and no value.
func limitForPatch(current AssignmentEntry, setMax bool, maxAmount *int64, setSource bool, source string) (next string, nextValue *int64, setValue bool, err error) {
	if setSource {
		if err := validMaxAmountSource(source); err != nil {
			return "", nil, false, err
		}
	}
	switch {
	case setMax && setSource && source == MaxAmountSourceOrgDefault:
		return "", nil, false, errMaxAmountSourceConflict
	case setMax:
		return MaxAmountSourceExplicit, maxAmount, true, nil
	case setSource && source == MaxAmountSourceExplicit:
		if current.MaxAmountSource == MaxAmountSourceOrgDefault {
			return "", nil, false, errMaxAmountRequiredForExplicit
		}
		return MaxAmountSourceExplicit, nil, false, nil
	case setSource && source == MaxAmountSourceOrgDefault:
		if !hasAmountLimitConcept(current.Role) {
			return "", nil, false, errMaxAmountRoleHasNoLimit
		}
		return MaxAmountSourceOrgDefault, nil, true, nil
	default:
		return current.MaxAmountSource, nil, false, nil
	}
}

var (
	errMaxAmountSourceInvalid       = &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.InvalidAssignment, Message: "max_amount_source must be explicit or org_default"}
	errMaxAmountSourceConflict      = &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.InvalidAssignment, Message: "Do not send max_amount_minor_units with max_amount_source org_default."}
	errMaxAmountRequiredForExplicit = &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.InvalidAssignment, Message: "max_amount_minor_units is required when max_amount_source is explicit."}
	errMaxAmountRoleHasNoLimit      = &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.InvalidAssignment, Message: "This role has no amount limit."}
)

// ErrAmountLimitNotSupported is returned when an amount limit is set for a role
// without the concept.
var ErrAmountLimitNotSupported = errors.New("role has no amount limit")

func validMaxAmountSource(source string) error {
	switch source {
	case "", MaxAmountSourceExplicit, MaxAmountSourceOrgDefault:
		return nil
	}
	return errMaxAmountSourceInvalid
}

// inheritedLimitSource is the source of a grant that omits its limit: the
// organization default for a role with the concept, otherwise explicit (which
// stores no limit, as before the concept existed).
func inheritedLimitSource(roleKey string) string {
	if hasAmountLimitConcept(roleKey) {
		return MaxAmountSourceOrgDefault
	}
	return MaxAmountSourceExplicit
}

// insertLimitTx decides the source and the stored value of a new grant inside
// tx. An empty source with maxSet false inherits the organization default for
// a role with the concept; an empty source otherwise is explicit with value. An
// inheriting grant stores the effective limit read in tx, so a concurrent
// default change is serialised by the IAM lock the caller holds.
func insertLimitTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, roleKey, source string, maxSet bool, value *int64) (string, *int64, error) {
	if source == "" {
		if !maxSet && hasAmountLimitConcept(roleKey) {
			source = MaxAmountSourceOrgDefault
		} else {
			source = MaxAmountSourceExplicit
		}
	}
	if source == MaxAmountSourceOrgDefault {
		snapshot, err := snapshotInheritedLimitTx(ctx, tx, org, roleKey)
		if err != nil {
			return "", nil, err
		}
		return source, snapshot, nil
	}
	return source, value, nil
}

// parseStoredAmount reads a stored explicit limit. A NULL is no limit; a value
// that does not parse is an error, never no limit.
func parseStoredAmount(v sql.NullString) (*int64, error) {
	if !v.Valid {
		return nil, nil
	}
	n, err := strconv.ParseInt(strings.TrimSpace(v.String), 10, 64)
	if err != nil {
		return nil, fmt.Errorf("parse stored amount limit %q: %w", v.String, err)
	}
	return &n, nil
}

// defaultsTx reads the organization defaults inside the caller's transaction.
func defaultsTx(ctx context.Context, tx *sql.Tx, org uuid.UUID) (roleLimitDefaults, error) {
	rows, err := sqlcgen.New(tx).ListRoleAmountLimits(ctx, org)
	if err != nil {
		return nil, err
	}
	return defaultsFromRows(rows), nil
}
