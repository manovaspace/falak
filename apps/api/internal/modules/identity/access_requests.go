package identity

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/iamaudit"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

const maxAccessRequestNoteRunes = 500

// AccessRequest represents one member's request for a permission (optionally at
// a specific site or location scope).
type AccessRequest struct {
	ID         uuid.UUID        `json:"id"`
	Subject    string           `json:"subject"`
	Permission string           `json:"permission"`
	Scope      *AssignmentScope `json:"scope,omitempty"`
	Note       string           `json:"note,omitempty"`
	Status     string           `json:"status"`
	CreatedAt  time.Time        `json:"created_at"`
}

// AccessRequestPage is the paginated response for GET /api/v1/iam/access-requests.
type AccessRequestPage struct {
	Items    []AccessRequest `json:"items"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
	Total    int             `json:"total"`
}

type accessRequestInput struct {
	Permission string           `json:"permission"`
	Scope      *AssignmentScope `json:"scope"`
	Note       string           `json:"note"`
}

// AccessRequestNotification describes an in-app notification emitted to
// eligible managers when a member requests access.
type AccessRequestNotification struct {
	RecipientSubjects []string
	Request           AccessRequest
}

// AccessRequestNotifier emits access-request notifications through the
// notifications module port without coupling identity to notifications SQL
// (ADR-052).
type AccessRequestNotifier interface {
	NotifyAccessRequest(ctx context.Context, input AccessRequestNotification) error
}

// AccessRequestStore persists and reads member access requests.
// *PostgresAccessStore implements it using identity.iam_audit (no extra table).
type AccessRequestStore interface {
	CreateAccessRequest(ctx context.Context, req AccessRequest) (AccessRequest, error)
	ListAccessRequests(ctx context.Context) ([]AccessRequest, error)
}

// CreateAccessRequest records an access.requested audit entry in
// identity.iam_audit for the organization in ctx.
func (s *PostgresAccessStore) CreateAccessRequest(ctx context.Context, req AccessRequest) (AccessRequest, error) {
	org := orgID(ctx)
	id := req.ID
	if id == uuid.Nil {
		id = uuid.New()
	}
	createdAt := req.CreatedAt
	if createdAt.IsZero() {
		createdAt = s.now()
	}
	stored := AccessRequest{
		ID:         id,
		Subject:    req.Subject,
		Permission: req.Permission,
		Scope:      req.Scope,
		Note:       req.Note,
		Status:     "pending",
		CreatedAt:  createdAt.UTC(),
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return AccessRequest{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := InsertAuditTx(ctx, tx, org, AuditEntry{
		ActorSubject: stored.Subject,
		Action:       iamaudit.ActionAccessRequested,
		TargetType:   "access_request",
		TargetID:     stored.ID.String(),
		After:        stored,
		Reason:       stored.Note,
	}); err != nil {
		return AccessRequest{}, err
	}
	if err := tx.Commit(); err != nil {
		return AccessRequest{}, err
	}
	return stored, nil
}

// ListAccessRequests returns access requests recorded in identity.iam_audit
// for the organization in ctx, newest first.
func (s *PostgresAccessStore) ListAccessRequests(ctx context.Context) ([]AccessRequest, error) {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, `
		SELECT actor_subject, target_id, after, reason, created_at
		FROM identity.iam_audit
		WHERE org_id = $1 AND action = $2
		ORDER BY created_at DESC, id DESC`,
		org, iamaudit.ActionAccessRequested,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]AccessRequest, 0)
	for rows.Next() {
		var (
			actorSubject string
			targetID     string
			afterRaw     []byte
			reason       string
			createdAt    time.Time
		)
		if err := rows.Scan(&actorSubject, &targetID, &afterRaw, &reason, &createdAt); err != nil {
			return nil, err
		}
		var req AccessRequest
		if len(afterRaw) > 0 {
			if err := json.Unmarshal(afterRaw, &req); err != nil {
				return nil, fmt.Errorf("decode access request %s: %w", targetID, err)
			}
		}
		if req.ID == uuid.Nil {
			if parsed, parseErr := uuid.Parse(targetID); parseErr == nil {
				req.ID = parsed
			}
		}
		if req.Subject == "" {
			req.Subject = actorSubject
		}
		if req.Note == "" {
			req.Note = reason
		}
		if req.Status == "" {
			req.Status = "pending"
		}
		if req.CreatedAt.IsZero() {
			req.CreatedAt = createdAt.UTC()
		}
		items = append(items, req)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

// CreateAccessRequest handles POST /api/v1/me/access-requests. Any active
// member may request a catalog permission (optionally scoped) and notify
// active, non-expired managers who hold iam.assignments.manage and can grant
// that permission on the requested scope.
func (r Repository) CreateAccessRequest(c fiber.Ctx) error {
	var input accessRequestInput
	if err := c.Bind().Body(&input); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidBody, "access request body is invalid")
	}
	rawPerm := strings.TrimSpace(input.Permission)
	if rawPerm == "" {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.PermissionRequired, "permission is required")
	}
	perm := CanonicalPermission(authorization.Permission(rawPerm))
	catalog, err := NewCatalog()
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load permission catalog")
	}
	if !catalog.Has(perm) {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.UnknownPermission, "unknown permission")
	}

	reqScope := input.Scope
	if reqScope != nil && strings.EqualFold(strings.TrimSpace(reqScope.Type), string(ScopeOrg)) && strings.TrimSpace(reqScope.ID) == "" {
		reqScope = nil
	}
	scopeType, scopeID, err := r.validateAssignmentScope(c.Context(), reqScope)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	if scopeType != "" {
		spec, ok := registeredSpecsByKey()[perm]
		if ok && !spec.SupportsScope(ScopeType(scopeType)) {
			return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidScope, fmt.Sprintf("permission %s cannot be requested at %s scope", perm, scopeType))
		}
	}

	note := strings.TrimSpace(input.Note)
	if utf8.RuneCountInString(note) > maxAccessRequestNoteRunes {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidReason, fmt.Sprintf("note must be at most %d characters", maxAccessRequestNoteRunes))
	}

	store, ok := r.Store.(AccessRequestStore)
	if !ok {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "access request storage unavailable")
	}

	var storedScope *AssignmentScope
	if scopeType != "" {
		storedScope = &AssignmentScope{Type: scopeType, ID: scopeID}
	}
	requester := Subject(c)
	created, err := store.CreateAccessRequest(c.Context(), AccessRequest{
		Subject:    requester,
		Permission: string(perm),
		Scope:      storedScope,
		Note:       note,
	})
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to record access request")
	}

	if r.Notifier != nil {
		recipients, err := r.eligibleManagersForAccessRequest(c.Context(), PrincipalFromCtx(c).OrgID, requester, catalog, perm, scopeType, scopeID)
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to resolve access request recipients")
		}
		if len(recipients) > 0 {
			if err := r.Notifier.NotifyAccessRequest(c.Context(), AccessRequestNotification{
				RecipientSubjects: recipients,
				Request:           created,
			}); err != nil {
				return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to notify access request managers")
			}
		}
	}

	return c.Status(fiber.StatusCreated).JSON(created)
}

// ListAccessRequests handles GET /api/v1/iam/access-requests. It returns only
// requests the calling manager is eligible to grant for the requested
// permission and scope.
func (r Repository) ListAccessRequests(c fiber.Ctx) error {
	pg, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidPagination, err.Error())
	}
	store, ok := r.Store.(AccessRequestStore)
	if !ok {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "access request storage unavailable")
	}

	all, err := store.ListAccessRequests(c.Context())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list access requests")
	}
	catalog, err := NewCatalog()
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load permission catalog")
	}
	roles, err := r.Store.ListRoleDefinitions(c.Context())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load roles")
	}
	callerEntries, err := r.Store.ListRoleAssignmentEntries(c.Context(), Subject(c))
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load caller assignments")
	}
	activeCaller := filterActiveAssignments(callerEntries, r.currentTime())
	rolePerms := rolePermissionsMap(roles)
	impliesByKey := catalogImpliesMap(catalog)
	orgIDStr := PrincipalFromCtx(c).OrgID.String()

	locationParentSites := make(map[string]uuid.UUID)
	visible := make([]AccessRequest, 0, len(all))
	for _, req := range all {
		scopeType, scopeID := "", ""
		if req.Scope != nil {
			scopeType = req.Scope.Type
			scopeID = req.Scope.ID
		}
		parentSiteID, err := r.parentSiteForScopeCached(c.Context(), orgIDStr, scopeType, scopeID, locationParentSites)
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check scope containment")
		}
		if subjectCanHandleAccessRequest(activeCaller, rolePerms, impliesByKey, authorization.Permission(req.Permission), scopeType, scopeID, parentSiteID) {
			visible = append(visible, req)
		}
	}

	total := len(visible)
	offset := pg.Offset()
	var pageItems []AccessRequest
	if offset >= total {
		pageItems = []AccessRequest{}
	} else {
		end := offset + pg.PageSize
		if end > total {
			end = total
		}
		pageItems = visible[offset:end]
	}

	return c.JSON(AccessRequestPage{
		Items:    pageItems,
		Page:     pg.Page,
		PageSize: pg.PageSize,
		Total:    total,
	})
}

func (r Repository) currentTime() time.Time {
	if pg, ok := r.Store.(*PostgresAccessStore); ok {
		return pg.now()
	}
	return time.Now().UTC()
}

func (r Repository) parentSiteForScope(ctx context.Context, orgID, scopeType, scopeID string) (uuid.UUID, error) {
	if scopeType != string(ScopeLocation) || r.ScopeContainment == nil {
		return uuid.Nil, nil
	}
	locID, err := uuid.Parse(scopeID)
	if err != nil || locID == uuid.Nil {
		return uuid.Nil, nil
	}
	siteID, ok, err := resolveLocationSite(ctx, r.ScopeContainment, orgID, locID)
	if err != nil {
		return uuid.Nil, err
	}
	if !ok {
		return uuid.Nil, nil
	}
	return siteID, nil
}

func (r Repository) parentSiteForScopeCached(ctx context.Context, orgID, scopeType, scopeID string, cache map[string]uuid.UUID) (uuid.UUID, error) {
	if scopeType != string(ScopeLocation) {
		return uuid.Nil, nil
	}
	if cached, ok := cache[scopeID]; ok {
		return cached, nil
	}
	siteID, err := r.parentSiteForScope(ctx, orgID, scopeType, scopeID)
	if err != nil {
		return uuid.Nil, err
	}
	cache[scopeID] = siteID
	return siteID, nil
}

func (r Repository) eligibleManagersForAccessRequest(
	ctx context.Context,
	orgID uuid.UUID,
	requester string,
	catalog *authorization.Catalog,
	perm authorization.Permission,
	scopeType, scopeID string,
) ([]string, error) {
	resolver, ok := r.Store.(RecipientResolver)
	if !ok {
		return nil, errors.New("identity store does not implement RecipientResolver")
	}
	parentSiteID, err := r.parentSiteForScope(ctx, orgID.String(), scopeType, scopeID)
	if err != nil {
		return nil, err
	}

	var lookupSite *uuid.UUID
	switch scopeType {
	case string(ScopeSite):
		if parsed, err := uuid.Parse(scopeID); err == nil && parsed != uuid.Nil {
			lookupSite = &parsed
		}
	case string(ScopeLocation):
		if parentSiteID != uuid.Nil {
			lookupSite = &parentSiteID
		}
	}

	candidates, err := resolver.ResolvePermissionSubjects(ctx, PermIAMAssignmentsManage, lookupSite)
	if err != nil {
		return nil, err
	}
	if len(candidates) == 0 {
		return nil, nil
	}
	roles, err := r.Store.ListRoleDefinitions(ctx)
	if err != nil {
		return nil, err
	}
	rolePerms := rolePermissionsMap(roles)
	impliesByKey := catalogImpliesMap(catalog)
	now := r.currentTime()

	recipients := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate == "" || candidate == requester {
			continue
		}
		entries, err := r.Store.ListRoleAssignmentEntries(ctx, candidate)
		if err != nil {
			return nil, err
		}
		active := filterActiveAssignments(entries, now)
		if subjectCanHandleAccessRequest(active, rolePerms, impliesByKey, perm, scopeType, scopeID, parentSiteID) {
			recipients = append(recipients, candidate)
		}
	}
	return recipients, nil
}

func filterActiveAssignments(entries []AssignmentEntry, now time.Time) []AssignmentEntry {
	active := make([]AssignmentEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.ExpiresAt != nil && !entry.ExpiresAt.After(now) {
			continue
		}
		active = append(active, entry)
	}
	return active
}

func rolePermissionsMap(roles []RoleDefinition) map[string][]authorization.Permission {
	out := make(map[string][]authorization.Permission, len(roles))
	for _, role := range roles {
		out[role.Key] = role.Permissions
	}
	return out
}

func subjectCanHandleAccessRequest(
	activeEntries []AssignmentEntry,
	rolePermsByKey map[string][]authorization.Permission,
	impliesByKey map[authorization.Permission][]authorization.Permission,
	perm authorization.Permission,
	scopeType, scopeID string,
	parentSiteID uuid.UUID,
) bool {
	perm = CanonicalPermission(perm)
	canAssign := false
	holdsPerm := false
	holdsAdminsManage := !privilegedPermission(perm)
	for _, entry := range activeEntries {
		perms := rolePermsByKey[entry.Role]
		if !holdsAdminsManage && entry.ScopeType == "" && rolePermsGrant(impliesByKey, perms, PermUsersAdminsManage) {
			holdsAdminsManage = true
		}
		if !assignmentScopeCovers(entry, scopeType, scopeID, parentSiteID) {
			continue
		}
		if rolePermsGrant(impliesByKey, perms, PermIAMAssignmentsManage) {
			canAssign = true
		}
		if rolePermsGrant(impliesByKey, perms, perm) {
			holdsPerm = true
		}
	}
	return canAssign && holdsPerm && holdsAdminsManage
}
