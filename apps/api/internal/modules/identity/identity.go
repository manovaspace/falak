package identity

import (
	"context"
	"slices"
	"strings"
	"sync"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
	orbit "github.com/manovaspace/orbit-kit/observability"
)

type Principal struct {
	Subject string
	OrgID   uuid.UUID
	Roles   []authorization.Role
}

// AuthorizationPrincipal is the organization-scoped form the shared
// authorization package reads.
func (p Principal) AuthorizationPrincipal() authorization.Principal {
	return authorization.Principal{Subject: p.Subject, OrgID: p.OrgID.String()}
}

// Checker answers one scoped permission question. The in-process authorizer
// and the HTTP identity client both satisfy it.
type Checker interface {
	Check(ctx context.Context, principal authorization.Principal, permission authorization.Permission, resource authorization.Resource) (authorization.Decision, error)
}

// ScopeFunc builds the resource scopes for one request. A nil result checks
// the permission organization-wide.
type ScopeFunc func(fiber.Ctx) []authorization.Scope

// LocationValidator answers whether a location belongs to the request's
// organization. The composition root supplies it; identity never reads another
// module's tables. A nil validator makes scoped assignment unavailable.
type LocationValidator interface {
	LocationExists(ctx context.Context, id uuid.UUID) (bool, error)
}

// SiteValidator answers whether a site belongs to the request's organization.
// The composition root supplies it; identity never reads structure tables. A
// nil validator makes site-scoped assignment unavailable.
type SiteValidator interface {
	SiteExists(ctx context.Context, id uuid.UUID) (bool, error)
}

// ScopeContainmentLookup resolves the site-to-location hierarchy (org ⊃ site ⊃
// location) for scoped authorization checks, list filters, and grant
// delegation without coupling identity to structure or inventory tables.
type ScopeContainmentLookup interface {
	LocationSite(ctx context.Context, locationID uuid.UUID) (uuid.UUID, bool, error)
	LocationsBySite(ctx context.Context, siteID uuid.UUID) ([]uuid.UUID, error)
}

// authorizationContext carries the scoped authorizer and principal attached by
// the authentication middleware. It is request-scoped.
type authorizationContext struct {
	authorizer authorization.Authorizer
	principal  authorization.Principal
}

type authorizationContextKey struct{}

func withAuthorization(ctx context.Context, authorizer authorization.Authorizer, principal authorization.Principal) context.Context {
	if authorizer == nil {
		return ctx
	}
	return context.WithValue(ctx, authorizationContextKey{}, authorizationContext{authorizer: authorizer, principal: principal})
}

// WithAuthorization attaches the scoped authorizer and caller principal to ctx
// for internal ports and service-to-service handlers (such as
// /internal/refs/describe) that execute outside the public auth middleware.
func WithAuthorization(ctx context.Context, authorizer authorization.Authorizer, principal authorization.Principal) context.Context {
	return withAuthorization(ctx, authorizer, principal)
}

func authorizationFromContext(ctx context.Context) (authorization.Authorizer, authorization.Principal, bool) {
	if ctx == nil {
		return nil, authorization.Principal{}, false
	}
	value, ok := ctx.Value(authorizationContextKey{}).(authorizationContext)
	if !ok || value.authorizer == nil {
		return nil, authorization.Principal{}, false
	}
	return value.authorizer, value.principal, true
}

type roleStoreContextKey struct{}

func withRoleStore(ctx context.Context, store AccessStore) context.Context {
	if store == nil {
		return ctx
	}
	return context.WithValue(ctx, roleStoreContextKey{}, store)
}

func roleStoreFromContext(ctx context.Context) AccessStore {
	if ctx == nil {
		return nil
	}
	store, _ := ctx.Value(roleStoreContextKey{}).(AccessStore)
	return store
}

// HasAuthorization reports whether ctx carries an attached authorizer and
// non-empty caller principal (for fail-closed internal ports such as Describer).
func HasAuthorization(ctx context.Context) bool {
	_, principal, ok := authorizationFromContext(ctx)
	return ok && principal.Subject != "" && principal.OrgID != ""
}

type rolesContextKey struct{}

func withRoles(ctx context.Context, roles []authorization.Role) context.Context {
	if len(roles) == 0 {
		return ctx
	}
	return context.WithValue(ctx, rolesContextKey{}, roles)
}

func rolesFromContext(ctx context.Context) []authorization.Role {
	if ctx == nil {
		return nil
	}
	roles, _ := ctx.Value(rolesContextKey{}).([]authorization.Role)
	return roles
}

// ContextIsOrganizationOwner reports whether the caller attached to ctx holds
// the organization-wide owner role.
func ContextIsOrganizationOwner(ctx context.Context) bool {
	if !HasAuthorization(ctx) {
		return false
	}
	if !slices.Contains(rolesFromContext(ctx), RoleOwner) {
		return false
	}
	allowed, err := ContextHasPermission(ctx, PermUsersAdminsManage)
	return err == nil && allowed
}

// ContextSubject returns the authenticated caller subject attached to ctx, or
// "" when no authorization context is present.
func ContextSubject(ctx context.Context) string {
	_, principal, ok := authorizationFromContext(ctx)
	if !ok {
		return ""
	}
	return principal.Subject
}

// ContextHasPermission reports whether the caller principal attached to ctx
// holds perm on every given scope (or organization-wide when scopes is empty).
// It fails closed (false, nil) when no authorizer or principal is present on ctx.
func ContextHasPermission(ctx context.Context, perm authorization.Permission, scopes ...authorization.Scope) (bool, error) {
	authorizer, principal, ok := authorizationFromContext(ctx)
	if !ok || principal.Subject == "" || principal.OrgID == "" {
		return false, nil
	}
	if len(scopes) == 0 {
		decision, err := authorizer.Check(ctx, principal, perm, authorization.Resource{
			OrgID: principal.OrgID,
		})
		if err != nil {
			return false, err
		}
		return decision.Allowed, nil
	}
	for _, scope := range scopes {
		decision, err := authorizer.Check(ctx, principal, perm, authorization.Resource{
			OrgID:  principal.OrgID,
			Scopes: []authorization.Scope{scope},
		})
		if err != nil {
			return false, err
		}
		if !decision.Allowed {
			return false, nil
		}
	}
	return true, nil
}

// AllowedLocations lists the locations where the request principal holds
// permission, or reports that it is held organization-wide. Callers use it to
// filter one list query instead of asking Check for every row. Fails closed
// (false, [], nil) when ctx carries no authorization context.
func AllowedLocations(ctx context.Context, permission authorization.Permission) (bool, []string, error) {
	authorizer, principal, ok := authorizationFromContext(ctx)
	if !ok {
		return false, []string{}, nil
	}
	return authorizer.AllowedScopes(ctx, principal, permission, "location")
}

// AllowedSites lists the sites where the request principal holds permission, or
// reports that it is held organization-wide. Callers use it to filter list,
// export, draft, and summary queries instead of asking Check for every row.
// Fails closed (false, [], nil) when ctx carries no authorization context.
func AllowedSites(ctx context.Context, permission authorization.Permission) (bool, []string, error) {
	authorizer, principal, ok := authorizationFromContext(ctx)
	if !ok {
		return false, []string{}, nil
	}
	return authorizer.AllowedScopes(ctx, principal, permission, string(ScopeSite))
}

// RoleReader is the narrow identity port the authenticator needs. A module
// running beside identity passes the store; a module running as its own service
// passes the identity client instead.
type RoleReader interface {
	Roles(ctx context.Context, subject string) ([]authorization.Role, error)
}

// ProvisioningChecker reports whether the active organization has been
// provisioned by the product. The authenticator runs it after tenancy.RequireOrg
// and before any role or permission check, so an unprovisioned organization
// answers 403 org_not_provisioned (ADR-045 D11).
type ProvisioningChecker interface {
	Provisioned(ctx context.Context, orgID uuid.UUID) (bool, error)
}

type Repository struct {
	Store AccessStore
	Roles RoleReader
	// Modules returns the enabled module keys for the active organization.
	// When nil, GET /iam/permissions returns every module.
	Modules ModuleLister
	// SwitchableModules lists the entitlement-gated module keys. When Modules
	// is set, permissions belonging to a switchable module are hidden unless
	// that module is enabled for the active organization.
	SwitchableModules []string
	// Locations validates location-scoped role assignments against the
	// inventory module's locations without reading its tables directly.
	Locations LocationValidator
	// Sites validates site-scoped role assignments against the structure
	// module's sites without reading its tables directly.
	Sites SiteValidator
	// ScopeContainment resolves location->site containment when delegating
	// location grants from a site-scoped granter.
	ScopeContainment ScopeContainmentLookup
	// Notifier delivers access-request notifications through the notifications
	// module port without coupling identity to notifications SQL (ADR-052).
	Notifier AccessRequestNotifier
	// Members answers whether a grant's subject is an active member of the
	// organization in Orbit Auth. A nil port refuses every grant.
	Members MembershipPort
	// Parties resolves member subjects to party IDs for offboarding petty-cash custody checks.
	Parties PartyLinker
	// Offboarding collects and hands over open member responsibilities across modules (ADR-052).
	Offboarding OffboardingPorts
	// Evaluating scoped authorization rules when resolving scope containment.
	Authorizer authorization.Authorizer
	// Evaluator is the legacy static evaluator. The scoped Authorizer is the
	// path route checks use; the evaluator remains for the session response
	// and for callers that have not been rewired yet.
	Evaluator *authorization.Evaluator //nolint:staticcheck // orbit-auth v0.3.0 deprecates Evaluator for compatibility.
	// MCPAudit serves GET /iam/mcp-audit when wired in the identity service.
	MCPAudit MCPAuditReader
}

// PermissionRecorder collects every permission key registered on HTTP routes
// so startup validation can verify that none are missing from the catalog.
type PermissionRecorder struct {
	mu   sync.Mutex
	seen map[authorization.Permission]struct{}
}

// Record notes permissions registered on a route middleware.
func (r *PermissionRecorder) Record(permissions ...authorization.Permission) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.seen == nil {
		r.seen = make(map[authorization.Permission]struct{})
	}
	for _, permission := range permissions {
		if permission == "" {
			continue
		}
		r.seen[permission] = struct{}{}
	}
}

// Permissions returns the sorted, deduplicated set of recorded permissions.
func (r *PermissionRecorder) Permissions() []authorization.Permission {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	result := make([]authorization.Permission, 0, len(r.seen))
	for permission := range r.seen {
		result = append(result, permission)
	}
	return result
}

func (r Repository) roles(ctx context.Context, subject string) ([]authorization.Role, error) {
	if r.Roles != nil {
		return r.Roles.Roles(ctx, subject)
	}
	return r.Store.Roles(ctx, subject)
}

// AccessTokenVerifier parses an Orbit access token. The remote verifier
// satisfies it; tests supply a fake that counts the calls.
type AccessTokenVerifier interface {
	ParseAccessToken(raw string) (*orbittoken.AccessClaims, error)
}

type Authenticator struct {
	Verifier   AccessTokenVerifier
	Repository Repository
	// Authorizer is the scoped v2 checker. When nil, the legacy Evaluator
	// fallback keeps older call sites and tests working unchanged.
	Authorizer authorization.Authorizer
	Evaluator  *authorization.Evaluator //nolint:staticcheck // orbit-auth v0.3.0 deprecates Evaluator for compatibility.
	// FallbackOrg maps a token without an org claim to this organization. The
	// zero value means no fallback: a missing org claim is a 403 org_required.
	FallbackOrg uuid.UUID
	// RequireOrgClaim disables the fallback and makes a missing org claim a
	// 403 org_required. Set it from TENANCY_FALLBACK=off.
	RequireOrgClaim bool
	// Provisioning gates an organization that Orbit Auth created but Falak has
	// not seeded yet. nil is permissive and exists for route contract tests.
	Provisioning ProvisioningChecker
	// States enforces the Orbit lifecycle on every authenticated request: a
	// disabled account, a suspended organization, a suspended or removed
	// membership. It is read on each request and never cached. nil is
	// permissive and exists for unit tests; every process wires it.
	States AccessStates
	// UsedPermissions records permissions passed to route middlewares during
	// router registration for startup catalog verification.
	UsedPermissions *PermissionRecorder
}

func (a Authenticator) tenancyOptions() []tenancy.Option {
	if a.RequireOrgClaim || a.FallbackOrg == uuid.Nil {
		return nil
	}
	return []tenancy.Option{tenancy.WithFallbackOrg(a.FallbackOrg)}
}

func (a Authenticator) Middleware(permission authorization.Permission) fiber.Handler {
	return a.MiddlewareAny(permission)
}

// MiddlewareVerified checks only that the request carries a valid Orbit access
// token. Organization listing and selection use it because a signed-in account
// may have no active organization claim yet and must still reach Orbit Auth. It
// deliberately runs no tenancy, provisioning, role or entitlement gate.
func (a Authenticator) MiddlewareVerified() fiber.Handler {
	return func(c fiber.Ctx) error {
		value := strings.TrimSpace(c.Get(fiber.HeaderAuthorization))
		if !strings.HasPrefix(value, "Bearer ") {
			return apierr.New(fiber.StatusUnauthorized, apierr.AuthenticationRequired, "authentication required")
		}
		claims, err := a.Verifier.ParseAccessToken(strings.TrimPrefix(value, "Bearer "))
		if err != nil {
			return apierr.New(fiber.StatusUnauthorized, apierr.InvalidToken, "invalid or expired access token")
		}
		// Delegated OAuth 2.1 tokens are bound to an external resource (such as
		// https://mcp.falak.<env>) and carry aud/conn_id claims; refuse them on
		// Falak's first-party browser/API endpoints.
		if isDelegatedOAuthClaims(claims) {
			return apierr.New(fiber.StatusUnauthorized, apierr.InvalidToken, "invalid or expired access token")
		}
		if err := a.refuseDisabledAccount(c, claims.Subject); err != nil {
			return err
		}
		c.SetContext(middleware.WithSubject(c.Context(), claims.Subject))
		orbit.AnnotateSpan(c.Context())
		return c.Next()
	}
}

// refuseDisabledAccount answers 401 invalid_token, the answer of an invalid token,
// when the Orbit account is disabled. It is the only lifecycle check the
// verified-only routes make: they run without an active organization.
func (a Authenticator) refuseDisabledAccount(c fiber.Ctx, subject string) error {
	if a.States == nil {
		return nil
	}
	account, err := a.States.AccountState(c.Context(), subject)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check Falak access")
	}
	if account == AccountDisabled {
		return apierr.New(fiber.StatusUnauthorized, apierr.InvalidToken, "invalid or expired access token")
	}
	return nil
}

func (a Authenticator) MiddlewareAny(permissions ...authorization.Permission) fiber.Handler {
	return a.middleware(nil, permissions...)
}

// MiddlewareScoped checks one permission against the scopes ScopeFunc builds
// from the request.
func (a Authenticator) MiddlewareScoped(scopes ScopeFunc, permission authorization.Permission) fiber.Handler {
	return a.middleware(scopes, permission)
}

// MiddlewareAnyScoped is the any-of form of MiddlewareScoped.
func (a Authenticator) MiddlewareAnyScoped(scopes ScopeFunc, permissions ...authorization.Permission) fiber.Handler {
	return a.middleware(scopes, permissions...)
}

func (a Authenticator) middleware(scopes ScopeFunc, permissions ...authorization.Permission) fiber.Handler {
	return a.serve(scopes, "", false, permissions...)
}

// MiddlewareAllScoped requires the permission on every scope the request
// names. A transfer therefore needs it on both its source and destination,
// unlike MiddlewareScoped, where one matching scope grants the resource.
func (a Authenticator) MiddlewareAllScoped(scopes ScopeFunc, permission authorization.Permission) fiber.Handler {
	return a.serve(scopes, "", true, permission)
}

// MiddlewareAnyScopedAcrossLocations checks the permission organization-wide
// first and then, when the request names no location, accepts a scoped grant at
// any location. Handlers use AllowedLocations to narrow the rows to those
// locations. Write routes must not use it.
func (a Authenticator) MiddlewareAnyScopedAcrossLocations(scopes ScopeFunc, permissions ...authorization.Permission) fiber.Handler {
	return a.serve(scopes, string(ScopeLocation), false, permissions...)
}

// MiddlewareAnyScopedAcrossSites checks the permission organization-wide first
// and then, when the request names no site scope, accepts a scoped grant at
// any site. Handlers narrow lists via AllowedSites and enforce exact record/target
// site permissions via HasPermissionOn / SiteScope.
func (a Authenticator) MiddlewareAnyScopedAcrossSites(scopes ScopeFunc, permissions ...authorization.Permission) fiber.Handler {
	return a.serve(scopes, string(ScopeSite), false, permissions...)
}

func (a Authenticator) serve(scopes ScopeFunc, acrossScopeType string, everyScope bool, permissions ...authorization.Permission) fiber.Handler {
	a.UsedPermissions.Record(permissions...)
	return func(c fiber.Ctx) error {
		auth, done, err := a.authenticate(c, strings.TrimSpace(c.Get("Authorization")))
		if done || err != nil {
			return err
		}
		return a.authorize(c, auth, scopes, acrossScopeType, everyScope, permissions...)
	}
}

// authenticatedRequest is the authentication result of one request. The first
// middleware pass on a request stores it on the request context. Later passes
// on the same request reuse it and run only their own permission check.
type authenticatedRequest struct {
	subject       string
	orgID         uuid.UUID
	roles         []authorization.Role
	authorization string
}

// authenticatedRequestKey is unexported, so only this package reads or writes
// the stored result. Nothing a client sends can set it.
type authenticatedRequestKey struct{}

// authenticate verifies the bearer token, the organization, provisioning and
// the roles. It reuses the result an earlier pass on the same request stored,
// when the Authorization header value is unchanged. done reports that the
// response is already written and the chain must stop.
func (a Authenticator) authenticate(c fiber.Ctx, value string) (auth authenticatedRequest, done bool, err error) {
	if prior, ok := c.Context().Value(authenticatedRequestKey{}).(authenticatedRequest); ok && prior.authorization == value {
		return prior, false, nil
	}
	if !strings.HasPrefix(value, "Bearer ") {
		return authenticatedRequest{}, false, apierr.New(fiber.StatusUnauthorized, apierr.AuthenticationRequired, "authentication required")
	}
	claims, err := a.Verifier.ParseAccessToken(strings.TrimPrefix(value, "Bearer "))
	if err != nil {
		return authenticatedRequest{}, false, apierr.New(fiber.StatusUnauthorized, apierr.InvalidToken, "invalid or expired access token")
	}
	if isDelegatedOAuthClaims(claims) {
		return authenticatedRequest{}, false, apierr.New(fiber.StatusUnauthorized, apierr.InvalidToken, "invalid or expired access token")
	}
	if err := middleware.RequireOrg(c, *claims, a.tenancyOptions()...); err != nil {
		return authenticatedRequest{}, false, err
	}
	orgID := tenancy.MustOrg(c.Context())
	// The tenant and the authenticated subject are now known. Put the
	// subject on the request context for RequestAttrs and re-apply the
	// registered attributes to the span opened before authentication.
	subject := claims.Subject
	c.SetContext(middleware.WithSubject(c.Context(), subject))
	orbit.AnnotateSpan(c.Context())
	if a.Provisioning != nil {
		provisioned, err := a.Provisioning.Provisioned(c.Context(), orgID)
		if err != nil {
			return authenticatedRequest{}, false, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check organization provisioning")
		}
		if !provisioned {
			return authenticatedRequest{}, true, middleware.RespondError(c, fiber.StatusForbidden, apierr.OrgNotProvisioned, "organization is not provisioned")
		}
	}
	if a.States != nil {
		state, err := a.States.AccessState(c.Context(), orgID, subject)
		if err != nil {
			return authenticatedRequest{}, false, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check Falak access")
		}
		switch {
		case state.Account == AccountDisabled:
			return authenticatedRequest{}, false, apierr.New(fiber.StatusUnauthorized, apierr.InvalidToken, "invalid or expired access token")
		case state.Org == OrgSuspended:
			return authenticatedRequest{}, true, middleware.RespondError(c, fiber.StatusForbidden, apierr.OrgSuspended, "organization is suspended")
		case state.Membership == MembershipSuspended:
			return authenticatedRequest{}, true, middleware.RespondError(c, fiber.StatusForbidden, apierr.MembershipSuspended, "membership is suspended")
		case state.Membership == MembershipRemoved:
			return authenticatedRequest{}, true, middleware.RespondError(c, fiber.StatusForbidden, apierr.MembershipRemoved, "not a member of this organization")
		}
	}
	// Role and assignment reads are cached for this request only.
	c.SetContext(withAuthorizationCache(c.Context()))

	roles, err := a.Repository.roles(c.Context(), subject)
	if err != nil {
		return authenticatedRequest{}, false, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to resolve Falak access")
	}
	auth = authenticatedRequest{subject: subject, orgID: orgID, roles: roles, authorization: value}
	c.SetContext(context.WithValue(c.Context(), authenticatedRequestKey{}, auth))
	return auth, false, nil
}

// authorize runs one pass's permission check against the authenticated request
// and attaches the principal to the request.
func (a Authenticator) authorize(c fiber.Ctx, auth authenticatedRequest, scopes ScopeFunc, acrossScopeType string, everyScope bool, permissions ...authorization.Permission) error {
	if err := a.setCapabilitiesHeader(c, auth); err != nil {
		return err
	}
	subject, orgID, roles := auth.subject, auth.orgID, auth.roles
	if a.Repository.Store != nil {
		c.Locals("role_store", a.Repository.Store)
		c.SetContext(withRoleStore(c.Context(), a.Repository.Store))
	}
	if a.Authorizer == nil && len(roles) == 0 && requiresPermission(permissions) {
		missingPerm := firstNonEmptyPermission(permissions...)
		fixableBy := fixableByFromStoreOrFallback(c.Context(), a.Repository.Store, missingPerm)
		return apierr.NewForbidden(apierr.AccessNotAssigned, "Falak access has not been assigned", "forbidden", string(missingPerm), fixableBy)
	}

	principal := authorization.Principal{Subject: subject, OrgID: orgID.String()}
	allowed := !requiresPermission(permissions)
	var checkedScopes []authorization.Scope
	if !allowed {
		resource := authorization.Resource{OrgID: orgID.String()}
		if scopes != nil {
			resource.Scopes = scopes(c)
		}
		checkedScopes = resource.Scopes
		for _, permission := range permissions {
			if permission == "" {
				allowed = true
				break
			}
			if everyScope && len(resource.Scopes) > 0 {
				allowed = true
				for _, scope := range resource.Scopes {
					decision, err := a.check(c.Context(), principal, permission, authorization.Resource{
						OrgID:  resource.OrgID,
						Scopes: []authorization.Scope{scope},
					})
					if err != nil {
						return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check Falak access")
					}
					if !decision.Allowed {
						allowed = false
						break
					}
				}
				if allowed {
					break
				}
				continue
			}
			decision, err := a.check(c.Context(), principal, permission, resource)
			if err != nil {
				return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check Falak access")
			}
			if decision.Allowed {
				allowed = true
				break
			}
		}
		if !allowed && acrossScopeType != "" && len(resource.Scopes) == 0 && a.Authorizer != nil {
			for _, permission := range permissions {
				all, ids, err := a.Authorizer.AllowedScopes(c.Context(), principal, permission, acrossScopeType)
				if err != nil {
					return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check Falak access")
				}
				if all || len(ids) > 0 {
					allowed = true
					break
				}
			}
		}
	}
	if !allowed {
		missingPerm := firstNonEmptyPermission(permissions...)
		reason := "forbidden"
		if len(checkedScopes) > 0 && a.Authorizer != nil {
			if held, matchedPerm := holdsAnyPermissionAnywhere(c.Context(), a.Authorizer, principal, permissions...); held {
				reason = "scope"
				if matchedPerm != "" {
					missingPerm = matchedPerm
				}
			}
		}
		fixableBy := fixableByFromStoreOrFallback(c.Context(), a.Repository.Store, missingPerm)
		if len(roles) == 0 && requiresPermission(permissions) && !a.hasAnyAssignment(c.Context(), subject) {
			return apierr.NewForbidden(apierr.AccessNotAssigned, "Falak access has not been assigned", reason, string(missingPerm), fixableBy)
		}
		return apierr.NewForbidden(apierr.Forbidden, "insufficient permission", reason, string(missingPerm), fixableBy)
	}

	c.Locals("principal", Principal{Subject: subject, OrgID: orgID, Roles: roles})
	if a.Authorizer != nil {
		c.Locals("checker", a.Authorizer)
		c.SetContext(withRoles(withAuthorization(c.Context(), a.Authorizer, principal), roles))
	}
	if a.Evaluator != nil {
		c.Locals("evaluator", a.Evaluator)
	}
	return c.Next()
}

func (a Authenticator) check(ctx context.Context, principal authorization.Principal, permission authorization.Permission, resource authorization.Resource) (authorization.Decision, error) {
	if a.Authorizer != nil {
		return a.Authorizer.Check(ctx, principal, permission, resource)
	}
	// Legacy fallback: evaluate the static role map, organization-wide.
	roles, err := a.Repository.roles(ctx, principal.Subject)
	if err != nil {
		return authorization.Decision{}, err
	}
	allowed := false
	if a.Evaluator != nil {
		allowed = a.Evaluator.Allows(roles, permission) //nolint:staticcheck // fallback for callers not yet on the scoped Authorizer.
	}
	return authorization.Decision{Allowed: allowed, Reason: "legacy"}, nil
}

func (a Authenticator) hasAnyAssignment(ctx context.Context, subject string) bool {
	if a.Repository.Store == nil {
		return false
	}
	entries, err := a.Repository.Store.ListRoleAssignmentEntries(ctx, subject)
	return err == nil && len(entries) > 0
}

func requiresPermission(permissions []authorization.Permission) bool {
	for _, permission := range permissions {
		if permission != "" {
			return true
		}
	}
	return false
}

// Subject reads the authenticated subject attached by Middleware.
func Subject(c fiber.Ctx) string {
	principal, _ := c.Locals("principal").(Principal)
	return principal.Subject
}

func isDelegatedOAuthClaims(claims *orbittoken.AccessClaims) bool {
	return claims != nil && (len(claims.Audience) > 0 || strings.TrimSpace(claims.ConnectionID) != "")
}

// CheckMCPUse enforces PermSettingsMCPUse for OAuth 2.1 consent issuance on an
// organization where lifecycle checks already succeeded.
func (a Authenticator) CheckMCPUse(ctx context.Context, subject string, orgID uuid.UUID) error {
	if subject == "" || orgID == uuid.Nil {
		return apierr.New(fiber.StatusUnauthorized, apierr.AuthenticationRequired, "authentication required")
	}
	principal := authorization.Principal{Subject: subject, OrgID: orgID.String()}
	decision, err := a.check(ctx, principal, PermSettingsMCPUse, authorization.Resource{OrgID: orgID.String()})
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check Falak access")
	}
	if !decision.Allowed {
		fixableBy := fixableByFromStoreOrFallback(ctx, a.Repository.Store, PermSettingsMCPUse)
		return apierr.NewForbidden(apierr.Forbidden, "insufficient permission", "forbidden", string(PermSettingsMCPUse), fixableBy)
	}
	return nil
}

func PrincipalFromCtx(c fiber.Ctx) Principal {
	if c == nil {
		return Principal{}
	}
	principal, _ := c.Locals("principal").(Principal)
	return principal
}

//nolint:staticcheck // orbit-auth v0.3.0 deprecates Evaluator for compatibility.
func EvaluatorFromCtx(c fiber.Ctx) *authorization.Evaluator {
	if c == nil {
		return nil
	}
	evaluator, _ := c.Locals("evaluator").(*authorization.Evaluator)
	return evaluator
}

// CheckerFromCtx returns the scoped checker attached by the middleware.
func CheckerFromCtx(c fiber.Ctx) Checker {
	if c == nil {
		return nil
	}
	checker, _ := c.Locals("checker").(Checker)
	return checker
}

// HasPermission reports whether the caller holds permission organization-wide.
func HasPermission(c fiber.Ctx, perm authorization.Permission) bool {
	return HasPermissionOn(c, perm)
}

// IsOrganizationOwner reports whether the authenticated caller holds the
// organization-wide owner role (Money §18.7 owner-only checks).
func IsOrganizationOwner(c fiber.Ctx) bool {
	if c == nil {
		return false
	}
	principal := PrincipalFromCtx(c)
	return slices.Contains(principal.Roles, RoleOwner) && HasPermission(c, PermUsersAdminsManage)
}

// HasPermissionOn reports whether the caller holds permission on every scope
// passed. An empty scope list checks the whole organization. Fails closed when
// c is nil or no scoped checker/authorization context is attached.
func HasPermissionOn(c fiber.Ctx, perm authorization.Permission, scopes ...authorization.Scope) bool {
	if c == nil {
		return false
	}
	if checker := CheckerFromCtx(c); checker != nil {
		principal := PrincipalFromCtx(c)
		decision, err := checker.Check(c.Context(), principal.AuthorizationPrincipal(), perm, authorization.Resource{
			OrgID:  principal.OrgID.String(),
			Scopes: scopes,
		})
		return err == nil && decision.Allowed
	}
	allowed, err := ContextHasPermission(c.Context(), perm, scopes...)
	return err == nil && allowed
}

// HasPermissionOnEvery reports whether the caller holds the permission on every
// scope it names. An empty list checks the whole organization.
func HasPermissionOnEvery(c fiber.Ctx, perm authorization.Permission, scopes ...authorization.Scope) bool {
	if len(scopes) == 0 {
		return HasPermission(c, perm)
	}
	for _, scope := range scopes {
		if !HasPermissionOn(c, perm, scope) {
			return false
		}
	}
	return true
}

// LocationScope is the authorization scope of one storage location.
func LocationScope(locationID string) authorization.Scope {
	return authorization.Scope{Type: "location", ID: locationID}
}

// LocationScopes reads the location id a request already carries as its
// location_id query parameter or :locationID path parameter. F07's scoped
// assignments use it without touching the handlers.
func LocationScopes(c fiber.Ctx) []authorization.Scope {
	var scopes []authorization.Scope
	for _, id := range []string{
		strings.TrimSpace(c.Query("location_id")),
		strings.TrimSpace(c.Params("locationID")),
		strings.TrimSpace(c.Params("location_id")),
	} {
		if id == "" {
			continue
		}
		scopes = append(scopes, LocationScope(id))
	}
	return scopes
}

// SiteScope is the authorization scope of one organization site.
func SiteScope(siteID string) authorization.Scope {
	return authorization.Scope{Type: string(ScopeSite), ID: siteID}
}

// SiteScopes reads the site id a request carries as its site_id query parameter
// or :siteID/:site_id path parameter.
func SiteScopes(c fiber.Ctx) []authorization.Scope {
	var scopes []authorization.Scope
	for _, id := range []string{
		strings.TrimSpace(c.Query("site_id")),
		strings.TrimSpace(c.Params("siteID")),
		strings.TrimSpace(c.Params("site_id")),
	} {
		if id == "" {
			continue
		}
		scopes = append(scopes, SiteScope(id))
	}
	return scopes
}
