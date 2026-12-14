package identity

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// ActiveSubjectAssignment is one active, non-expired role assignment for an
// active member in the organization, joined with their Falak display name.
type ActiveSubjectAssignment struct {
	AssignmentEntry
	DisplayName string
}

// MemberAccessStatus summarizes one member's identity status in the active
// organization for access review answers.
type MemberAccessStatus struct {
	DisplayName string
	Status      string
}

// AccessReviewStore is an optional extension of AccessStore used by the access
// review endpoints to query active assignments across the organization.
type AccessReviewStore interface {
	ListActiveOrgAssignments(ctx context.Context) ([]ActiveSubjectAssignment, error)
	ListActiveSubjectAssignments(ctx context.Context, subject string) ([]ActiveSubjectAssignment, error)
	MemberAccessStatus(ctx context.Context, subject string) (MemberAccessStatus, error)
}

// AccessReviewPermissionResponse answers "who can do X".
type AccessReviewPermissionResponse struct {
	Permission string                      `json:"permission"`
	Scope      *AssignmentScope            `json:"scope,omitempty"`
	Members    []AccessReviewPermissionRow `json:"members"`
}

// AccessReviewPermissionRow is one active grant providing the reviewed permission.
type AccessReviewPermissionRow struct {
	Subject     string           `json:"subject"`
	DisplayName string           `json:"display_name,omitempty"`
	Role        string           `json:"role"`
	RoleName    string           `json:"role_name,omitempty"`
	SourceType  string           `json:"source_type"`
	Source      string           `json:"source"`
	Scope       *AssignmentScope `json:"scope,omitempty"`
	ExpiresAt   *time.Time       `json:"expires_at,omitempty"`
	ViaImplies  bool             `json:"via_implies,omitempty"`
}

// AccessReviewMemberResponse answers "what can Y do".
type AccessReviewMemberResponse struct {
	Subject     string                    `json:"subject"`
	DisplayName string                    `json:"display_name,omitempty"`
	Status      string                    `json:"status"`
	Permissions []AccessReviewMemberGrant `json:"permissions"`
}

// AccessReviewMemberGrant is one effective permission held by the reviewed member.
type AccessReviewMemberGrant struct {
	Permission          string           `json:"permission"`
	Scope               *AssignmentScope `json:"scope,omitempty"`
	Role                string           `json:"role"`
	RoleName            string           `json:"role_name,omitempty"`
	SourceType          string           `json:"source_type"`
	Source              string           `json:"source"`
	ExpiresAt           *time.Time       `json:"expires_at,omitempty"`
	MaxAmountMinorUnits *int64           `json:"max_amount_minor_units,omitempty"`
	ViaImplies          bool             `json:"via_implies,omitempty"`
}

const activeOrgAssignmentsSQL = `
	SELECT ra.id, ra.subject, COALESCE(u.display_name, ''),
	       ra.role_key, ra.scope_type, ra.scope_id, ra.expires_at, ra.max_amount_minor_units, ra.max_amount_source
	FROM identity.role_assignments ra
	LEFT JOIN identity.access_subjects u
	  ON u.org_id = ra.org_id AND u.subject_id = ra.subject
	WHERE ra.org_id = $1
	  AND ($2::text = '' OR ra.subject = $2)
	  AND (ra.expires_at IS NULL OR ra.expires_at > $3::timestamptz)
	  AND NOT EXISTS (
	    SELECT 1 FROM identity.membership_states ms
	    WHERE ms.org_id = ra.org_id AND ms.subject = ra.subject AND ms.status <> 'active')
	  AND NOT EXISTS (
	    SELECT 1 FROM identity.account_states acct
	    WHERE acct.subject = ra.subject AND acct.status = 'disabled')
	ORDER BY ra.subject, ra.role_key, ra.scope_type, ra.scope_id`

// ListActiveOrgAssignments returns every active, non-expired assignment in the
// caller's organization for active members.
func (s *PostgresAccessStore) ListActiveOrgAssignments(ctx context.Context) ([]ActiveSubjectAssignment, error) {
	return s.listActiveAssignments(ctx, "")
}

// ListActiveSubjectAssignments returns every active, non-expired assignment for
// one subject in the caller's organization when the member is active.
func (s *PostgresAccessStore) ListActiveSubjectAssignments(ctx context.Context, subject string) ([]ActiveSubjectAssignment, error) {
	return s.listActiveAssignments(ctx, subject)
}

func (s *PostgresAccessStore) listActiveAssignments(ctx context.Context, subject string) ([]ActiveSubjectAssignment, error) {
	var out []ActiveSubjectAssignment
	err := s.inOrgRead(ctx, func(tx *sql.Tx) error {
		defaults, err := defaultsTx(ctx, tx, orgID(ctx))
		if err != nil {
			return err
		}
		rows, err := tx.QueryContext(ctx, activeOrgAssignmentsSQL, orgID(ctx), subject, s.now())
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var row ActiveSubjectAssignment
			var exp sql.NullTime
			var maxAmt sql.NullString
			if err := rows.Scan(&row.ID, &row.Subject, &row.DisplayName, &row.Role, &row.ScopeType, &row.ScopeID, &exp, &maxAmt, &row.MaxAmountSource); err != nil {
				return err
			}
			row.ExpiresAt = ptrFromNullTime(exp)
			row.MaxAmountMinorUnits = row.effectiveMaxAmount(defaults)
			out = append(out, row)
		}
		return rows.Err()
	})
	return out, err
}

// MemberAccessStatus returns the display name and effective lifecycle status
// ("active", "suspended", "removed", "disabled") of one subject in the org.
func (s *PostgresAccessStore) MemberAccessStatus(ctx context.Context, subject string) (MemberAccessStatus, error) {
	var result MemberAccessStatus
	err := s.inOrgRead(ctx, func(tx *sql.Tx) error {
		var displayName, membershipStatus, accountStatus string
		if err := tx.QueryRowContext(ctx, `
			SELECT
			  COALESCE((SELECT u.display_name FROM identity.access_subjects u WHERE u.org_id = $1 AND u.subject_id = $2), ''),
			  COALESCE((SELECT ms.status FROM identity.membership_states ms WHERE ms.org_id = $1 AND ms.subject = $2), 'active'),
			  COALESCE((SELECT acct.status FROM identity.account_states acct WHERE acct.subject = $2), 'active')`,
			orgID(ctx), subject,
		).Scan(&displayName, &membershipStatus, &accountStatus); err != nil {
			return err
		}
		status := "active"
		if accountStatus == AccountDisabled {
			status = AccountDisabled
		} else if membershipStatus != MembershipActive {
			status = membershipStatus
		}
		result = MemberAccessStatus{DisplayName: displayName, Status: status}
		return nil
	})
	return result, err
}

// ReviewPermission answers "who can do X" (GET /api/v1/iam/review/permissions/:permission).
func (r Repository) ReviewPermission(c fiber.Ctx) error {
	reviewStore, ok := r.Store.(AccessReviewStore)
	if !ok {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "access review store is unavailable")
	}
	rawPerm := strings.TrimSpace(c.Params("permission"))
	perm := CanonicalPermission(authorization.Permission(rawPerm))
	catalog, err := NewCatalog()
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load permission catalog")
	}
	if !catalog.Has(perm) {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.UnknownPermission, "permission is not in the catalog")
	}

	filter, allSites, allowedSiteSet, err := r.parseReviewScopeAndCaller(c)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}

	roles, err := r.Store.ListRoleDefinitions(c.Context())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load roles")
	}
	assignments, err := reviewStore.ListActiveOrgAssignments(c.Context())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load role assignments")
	}

	impliesByKey := catalogImpliesMap(catalog)
	type roleGrantMatch struct {
		name       string
		grants     bool
		viaImplies bool
	}
	roleMatch := make(map[string]roleGrantMatch, len(roles))
	for _, role := range roles {
		direct, via := roleGrantsPermission(impliesByKey, role.Permissions, perm)
		roleMatch[role.Key] = roleGrantMatch{
			name:       role.Name,
			grants:     direct || via,
			viaImplies: !direct && via,
		}
	}

	rows := make([]AccessReviewPermissionRow, 0)
	for _, entry := range assignments {
		match, exists := roleMatch[entry.Role]
		if !exists || !match.grants {
			continue
		}
		if !r.reviewAssignmentMatchesFilter(c.Context(), PrincipalFromCtx(c).OrgID.String(), entry.AssignmentEntry, filter, allSites, allowedSiteSet, true) {
			continue
		}
		rows = append(rows, AccessReviewPermissionRow{
			Subject:     entry.Subject,
			DisplayName: entry.DisplayName,
			Role:        entry.Role,
			RoleName:    match.name,
			SourceType:  "role",
			Source:      entry.Role,
			Scope:       assignmentScopePtr(entry.ScopeType, entry.ScopeID),
			ExpiresAt:   entry.ExpiresAt,
			ViaImplies:  match.viaImplies,
		})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Subject != rows[j].Subject {
			return rows[i].Subject < rows[j].Subject
		}
		if rows[i].Role != rows[j].Role {
			return rows[i].Role < rows[j].Role
		}
		return compareScopes(rows[i].Scope, rows[j].Scope)
	})

	resp := AccessReviewPermissionResponse{
		Permission: string(perm),
		Scope:      filter.scopePtr(),
		Members:    rows,
	}
	if wantsCSV(c) {
		return sendReviewPermissionCSV(c, resp)
	}
	return c.JSON(resp)
}

// ReviewMember answers "what can Y do" (GET /api/v1/iam/review/members/:subject).
func (r Repository) ReviewMember(c fiber.Ctx) error {
	reviewStore, ok := r.Store.(AccessReviewStore)
	if !ok {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "access review store is unavailable")
	}
	subject := strings.TrimSpace(c.Params("subject"))
	if subject == "" || len(subject) > 128 {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidSubject, "subject is required and must be at most 128 characters")
	}

	filter, allSites, allowedSiteSet, err := r.parseReviewScopeAndCaller(c)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}

	statusInfo, err := reviewStore.MemberAccessStatus(c.Context(), subject)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load member status")
	}
	roles, err := r.Store.ListRoleDefinitions(c.Context())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load roles")
	}
	var assignments []ActiveSubjectAssignment
	if statusInfo.Status == "active" {
		assignments, err = reviewStore.ListActiveSubjectAssignments(c.Context(), subject)
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load member assignments")
		}
	}

	catalog, err := NewCatalog()
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load permission catalog")
	}
	impliesByKey := catalogImpliesMap(catalog)
	specs := registeredSpecsByKey()
	roleByKey := make(map[string]RoleDefinition, len(roles))
	for _, role := range roles {
		roleByKey[role.Key] = role
	}

	grants := make([]AccessReviewMemberGrant, 0)
	orgIDStr := PrincipalFromCtx(c).OrgID.String()
	for _, entry := range assignments {
		if !r.reviewAssignmentMatchesFilter(c.Context(), orgIDStr, entry.AssignmentEntry, filter, allSites, allowedSiteSet, false) {
			continue
		}
		role, exists := roleByKey[entry.Role]
		if !exists {
			continue
		}
		expanded := expandRolePermissionsForReview(catalog, impliesByKey, role.Permissions)
		for _, item := range expanded {
			var maxAmt *int64
			if spec, ok := specs[item.perm]; ok && spec.SupportsAmountLimit && entry.MaxAmountMinorUnits != nil {
				v := *entry.MaxAmountMinorUnits
				maxAmt = &v
			}
			grants = append(grants, AccessReviewMemberGrant{
				Permission:          string(item.perm),
				Scope:               assignmentScopePtr(entry.ScopeType, entry.ScopeID),
				Role:                entry.Role,
				RoleName:            role.Name,
				SourceType:          "role",
				Source:              entry.Role,
				ExpiresAt:           entry.ExpiresAt,
				MaxAmountMinorUnits: maxAmt,
				ViaImplies:          item.viaImplies,
			})
		}
	}

	sort.Slice(grants, func(i, j int) bool {
		if grants[i].Permission != grants[j].Permission {
			return grants[i].Permission < grants[j].Permission
		}
		if grants[i].Role != grants[j].Role {
			return grants[i].Role < grants[j].Role
		}
		return compareScopes(grants[i].Scope, grants[j].Scope)
	})

	resp := AccessReviewMemberResponse{
		Subject:     subject,
		DisplayName: statusInfo.DisplayName,
		Status:      statusInfo.Status,
		Permissions: grants,
	}
	if wantsCSV(c) {
		return sendReviewMemberCSV(c, resp)
	}
	return c.JSON(resp)
}

type reviewScopeFilter struct {
	scopeType    string
	scopeID      string
	parentSiteID uuid.UUID
}

func (f reviewScopeFilter) scopePtr() *AssignmentScope {
	if f.scopeType == "" {
		return nil
	}
	return &AssignmentScope{Type: f.scopeType, ID: f.scopeID}
}

func (r Repository) parseReviewScopeAndCaller(c fiber.Ctx) (reviewScopeFilter, bool, map[string]bool, error) {
	scopeType := strings.TrimSpace(c.Query("scope_type"))
	scopeID := strings.TrimSpace(c.Query("scope_id"))
	var filter reviewScopeFilter
	if scopeType != "" || scopeID != "" {
		if scopeType == "" {
			return reviewScopeFilter{}, false, nil, &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.InvalidScope, Message: "scope_type is required when scope_id is set"}
		}
		if scopeType == string(ScopeOrg) {
			if scopeID != "" {
				return reviewScopeFilter{}, false, nil, &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.InvalidScope, Message: "org scope must not carry scope_id"}
			}
			filter.scopeType = string(ScopeOrg)
		} else {
			normType, normID, err := r.validateAssignmentScope(c.Context(), &AssignmentScope{Type: scopeType, ID: scopeID})
			if err != nil {
				return reviewScopeFilter{}, false, nil, err
			}
			filter.scopeType = normType
			filter.scopeID = normID
			if normType == string(ScopeLocation) && r.ScopeContainment != nil {
				if locID, parseErr := uuid.Parse(normID); parseErr == nil && locID != uuid.Nil {
					siteID, found, err := resolveLocationSite(c.Context(), r.ScopeContainment, PrincipalFromCtx(c).OrgID.String(), locID)
					if err != nil {
						return reviewScopeFilter{}, false, nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check scope containment")
					}
					if found {
						filter.parentSiteID = siteID
					}
				}
			}
		}
	}

	allSites, allowedSites, err := AllowedSites(c.Context(), PermIAMReviewRead)
	if err != nil {
		return reviewScopeFilter{}, false, nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to resolve access review scope")
	}
	allowedSiteSet := make(map[string]bool, len(allowedSites))
	for _, id := range allowedSites {
		allowedSiteSet[id] = true
	}

	if !allSites {
		fixable := ContextFixableByRoles(c.Context(), PermIAMReviewRead)
		switch filter.scopeType {
		case string(ScopeOrg):
			return reviewScopeFilter{}, false, nil, forbiddenFixable("insufficient permission to review organization-wide access", fixable)
		case string(ScopeSite):
			if !allowedSiteSet[filter.scopeID] {
				return reviewScopeFilter{}, false, nil, forbiddenFixable("insufficient permission to review access for this site", fixable)
			}
		case string(ScopeLocation):
			if filter.parentSiteID == uuid.Nil || !allowedSiteSet[filter.parentSiteID.String()] {
				return reviewScopeFilter{}, false, nil, forbiddenFixable("insufficient permission to review access for this location", fixable)
			}
		}
	}

	return filter, allSites, allowedSiteSet, nil
}

func (r Repository) reviewAssignmentMatchesFilter(
	ctx context.Context,
	orgID string,
	entry AssignmentEntry,
	filter reviewScopeFilter,
	allSites bool,
	allowedSiteSet map[string]bool,
	includeOrgWhenUnfiltered bool,
) bool {
	if filter.scopeType != "" {
		switch filter.scopeType {
		case string(ScopeOrg):
			return entry.ScopeType == ""
		case string(ScopeSite):
			return entry.ScopeType == "" || (entry.ScopeType == string(ScopeSite) && entry.ScopeID == filter.scopeID)
		case string(ScopeLocation):
			if entry.ScopeType == "" {
				return true
			}
			if entry.ScopeType == string(ScopeLocation) && entry.ScopeID == filter.scopeID {
				return true
			}
			return entry.ScopeType == string(ScopeSite) && filter.parentSiteID != uuid.Nil && entry.ScopeID == filter.parentSiteID.String()
		default:
			return false
		}
	}

	if allSites {
		return true
	}
	switch entry.ScopeType {
	case "":
		return includeOrgWhenUnfiltered
	case string(ScopeSite):
		return allowedSiteSet[entry.ScopeID]
	case string(ScopeLocation):
		if r.ScopeContainment == nil {
			return false
		}
		locID, err := uuid.Parse(entry.ScopeID)
		if err != nil || locID == uuid.Nil {
			return false
		}
		siteID, found, err := resolveLocationSite(ctx, r.ScopeContainment, orgID, locID)
		return err == nil && found && allowedSiteSet[siteID.String()]
	default:
		return false
	}
}

type expandedPermission struct {
	perm       authorization.Permission
	viaImplies bool
}

func expandRolePermissionsForReview(catalog *authorization.Catalog, impliesByKey map[authorization.Permission][]authorization.Permission, raw []authorization.Permission) []expandedPermission {
	state := make(map[authorization.Permission]bool, len(raw)*2) // false=direct, true=viaImplies
	for _, r := range raw {
		p := CanonicalPermission(r)
		if !catalog.Has(p) {
			continue
		}
		state[p] = false
	}
	for _, r := range raw {
		p := CanonicalPermission(r)
		if !catalog.Has(p) {
			continue
		}
		for _, imp := range impliesByKey[p] {
			cImp := CanonicalPermission(imp)
			if !catalog.Has(cImp) {
				continue
			}
			if _, already := state[cImp]; !already {
				state[cImp] = true
			}
		}
	}
	out := make([]expandedPermission, 0, len(state))
	for p, via := range state {
		out = append(out, expandedPermission{perm: p, viaImplies: via})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].perm < out[j].perm })
	return out
}

func roleGrantsPermission(impliesByKey map[authorization.Permission][]authorization.Permission, perms []authorization.Permission, target authorization.Permission) (direct bool, viaImplies bool) {
	for _, raw := range perms {
		p := CanonicalPermission(raw)
		if p == target {
			return true, false
		}
		for _, imp := range impliesByKey[p] {
			if CanonicalPermission(imp) == target {
				viaImplies = true
			}
		}
	}
	return false, viaImplies
}

func assignmentScopePtr(scopeType, scopeID string) *AssignmentScope {
	if scopeType == "" {
		return nil
	}
	return &AssignmentScope{Type: scopeType, ID: scopeID}
}

func compareScopes(a, b *AssignmentScope) bool {
	var aType, aID, bType, bID string
	if a != nil {
		aType, aID = a.Type, a.ID
	}
	if b != nil {
		bType, bID = b.Type, b.ID
	}
	if aType != bType {
		return aType < bType
	}
	return aID < bID
}

func wantsCSV(c fiber.Ctx) bool {
	if strings.EqualFold(strings.TrimSpace(c.Query("format")), "csv") {
		return true
	}
	accept := strings.ToLower(c.Get(fiber.HeaderAccept))
	return strings.Contains(accept, "text/csv")
}

func sendReviewPermissionCSV(c fiber.Ctx, resp AccessReviewPermissionResponse) error {
	var buf bytes.Buffer
	buf.WriteString("\xef\xbb\xbf")
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{
		"permission", "subject", "display_name", "scope_type", "scope_id",
		"source_type", "source", "role_name", "via_implies", "expires_at",
	})
	for _, row := range resp.Members {
		scopeType, scopeID := csvScope(row.Scope)
		_ = w.Write([]string{
			reviewCSVCell(resp.Permission),
			reviewCSVCell(row.Subject),
			reviewCSVCell(row.DisplayName),
			reviewCSVCell(scopeType),
			reviewCSVCell(scopeID),
			reviewCSVCell(row.SourceType),
			reviewCSVCell(row.Source),
			reviewCSVCell(row.RoleName),
			reviewCSVCell(strconv.FormatBool(row.ViaImplies)),
			reviewCSVCell(formatOptionalTime(row.ExpiresAt)),
		})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to encode access review CSV")
	}
	c.Set(fiber.HeaderContentType, "text/csv; charset=utf-8")
	c.Set("Content-Disposition", `attachment; filename="access-review-permission.csv"`)
	return c.Send(buf.Bytes())
}

func sendReviewMemberCSV(c fiber.Ctx, resp AccessReviewMemberResponse) error {
	var buf bytes.Buffer
	buf.WriteString("\xef\xbb\xbf")
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{
		"subject", "display_name", "status", "permission", "scope_type", "scope_id",
		"source_type", "source", "role_name", "via_implies", "expires_at", "max_amount_minor_units",
	})
	for _, grant := range resp.Permissions {
		scopeType, scopeID := csvScope(grant.Scope)
		maxAmt := ""
		if grant.MaxAmountMinorUnits != nil {
			maxAmt = strconv.FormatInt(*grant.MaxAmountMinorUnits, 10)
		}
		_ = w.Write([]string{
			reviewCSVCell(resp.Subject),
			reviewCSVCell(resp.DisplayName),
			reviewCSVCell(resp.Status),
			reviewCSVCell(grant.Permission),
			reviewCSVCell(scopeType),
			reviewCSVCell(scopeID),
			reviewCSVCell(grant.SourceType),
			reviewCSVCell(grant.Source),
			reviewCSVCell(grant.RoleName),
			reviewCSVCell(strconv.FormatBool(grant.ViaImplies)),
			reviewCSVCell(formatOptionalTime(grant.ExpiresAt)),
			reviewCSVCell(maxAmt),
		})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to encode access review CSV")
	}
	c.Set(fiber.HeaderContentType, "text/csv; charset=utf-8")
	c.Set("Content-Disposition", `attachment; filename="access-review-member.csv"`)
	return c.Send(buf.Bytes())
}

func csvScope(scope *AssignmentScope) (string, string) {
	if scope == nil || scope.Type == "" {
		return string(ScopeOrg), ""
	}
	return scope.Type, scope.ID
}

func formatOptionalTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func reviewCSVCell(value string) string {
	if value == "" {
		return ""
	}
	switch value[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + value
	default:
		return value
	}
}

func forbiddenFixable(message string, fixableBy []string) error {
	return &middleware.Failure{
		Status:  fiber.StatusForbidden,
		Code:    apierr.Forbidden,
		Message: message,
		Details: map[string]any{"fixable_by": fixableBy},
	}
}

func escalationFixable(roles []RoleDefinition, roleKey string) error {
	perm := PermIAMAssignmentsManage
	if privilegedRole(roles, roleKey) {
		perm = PermUsersAdminsManage
	}
	catalog, _ := NewCatalog()
	fixable := FixableByRolesForPermission(roles, catalog, perm)
	if len(fixable) == 0 {
		if perm == PermUsersAdminsManage {
			fixable = []string{string(RoleOwner)}
		} else {
			fixable = []string{string(RoleOwner), string(RoleAdmin)}
		}
	}
	return &middleware.Failure{
		Status:  fiber.StatusForbidden,
		Code:    apierr.RoleEscalation,
		Message: "escalation",
		Details: map[string]any{"fixable_by": fixable},
	}
}

func permissionsRequireAuditReason(perms []authorization.Permission) bool {
	specs := registeredSpecsByKey()
	for _, raw := range perms {
		perm := CanonicalPermission(raw)
		spec, ok := specs[perm]
		if !ok {
			continue
		}
		if spec.Risk == RiskHigh || spec.Risk == RiskCritical {
			return true
		}
		for _, imp := range spec.Implies {
			if impSpec, ok := specs[CanonicalPermission(imp)]; ok {
				if impSpec.Risk == RiskHigh || impSpec.Risk == RiskCritical {
					return true
				}
			}
		}
	}
	return false
}

func roleRequiresAuditReason(roles []RoleDefinition, roleKey string) bool {
	role, found := findRoleDefinition(roles, roleKey)
	if !found {
		return false
	}
	return permissionsRequireAuditReason(role.Permissions)
}

func normalizeAuditReason(raw string, required bool) (string, error) {
	reason := strings.TrimSpace(raw)
	if required && reason == "" {
		return "", &middleware.Failure{
			Status:  fiber.StatusBadRequest,
			Code:    apierr.ReasonRequired,
			Message: "reason is required for high or critical permission changes",
		}
	}
	if len([]rune(reason)) > 500 {
		return "", &middleware.Failure{
			Status:  fiber.StatusBadRequest,
			Code:    apierr.InvalidRequest,
			Message: fmt.Sprintf("reason must be at most %d characters", 500),
		}
	}
	return reason, nil
}
