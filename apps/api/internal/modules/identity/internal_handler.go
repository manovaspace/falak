package identity

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// OrgIDHeader carries the caller's organization on the internal identity API.
const OrgIDHeader = "X-Org-ID"

// InternalAccess is the narrow identity store the internal API needs. The
// Postgres access store satisfies it. The internal surface exposes only the
// reads and the display-name write other services need; role administration
// stays on the public routes.
type InternalAccess interface {
	Roles(ctx context.Context, subject string) ([]authorization.Role, error)
	DisplayName(ctx context.Context, subject string) (string, error)
	SetDisplayName(ctx context.Context, subject, name string) error
	SubjectsMatching(ctx context.Context, pattern string) ([]string, error)
}

// InternalHandler serves the service-to-service identity API. Every route is
// authenticated by the shared internal bearer token; a deployment never
// publishes this group at the public edge.
type InternalHandler struct {
	Store      InternalAccess
	Authorizer authorization.Authorizer
}

// Register mounts the internal API under /internal/identity/v1.
func (h InternalHandler) Register(app fiber.Router, token string) {
	group := app.Group("/internal/identity/v1", internalTokenMiddleware(token), internalOrgMiddleware())
	group.Get("/roles", h.roles)
	group.Post("/check", h.check)
	group.Post("/allowed-scopes", h.allowedScopes)
	group.Get("/display-name", h.displayName)
	group.Put("/display-name", h.setDisplayName)
	group.Post("/display-names", h.displayNames)
	group.Get("/subjects", h.subjectsMatching)
}

// check evaluates one scoped permission question for another service. The
// organization comes from X-Org-ID, never from the request body.
func (h InternalHandler) check(c fiber.Ctx) error {
	var request struct {
		Subject    string `json:"subject"`
		Permission string `json:"permission"`
		Scopes     []struct {
			Type string `json:"type"`
			ID   string `json:"id"`
		} `json:"scopes"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid check body")
	}
	subject := strings.TrimSpace(request.Subject)
	if subject == "" || len(subject) > 128 {
		return fiber.NewError(fiber.StatusBadRequest, "subject is required and must be at most 128 characters")
	}
	permission := authorization.Permission(strings.TrimSpace(request.Permission))
	if permission == "" {
		return fiber.NewError(fiber.StatusBadRequest, "permission is required")
	}
	if len(request.Scopes) > 32 {
		return fiber.NewError(fiber.StatusBadRequest, "scopes must contain at most 32 entries")
	}
	resource := authorization.Resource{OrgID: tenancy.MustOrg(c.Context()).String()}
	for _, scope := range request.Scopes {
		if scope.Type == "" || len(scope.Type) > 64 {
			return fiber.NewError(fiber.StatusBadRequest, "scope type is required and must be at most 64 characters")
		}
		if scope.ID == "" || len(scope.ID) > 128 {
			return fiber.NewError(fiber.StatusBadRequest, "scope id is required and must be at most 128 characters")
		}
		resource.Scopes = append(resource.Scopes, authorization.Scope{Type: scope.Type, ID: scope.ID})
	}
	if h.Authorizer == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "authorization is not configured")
	}
	decision, err := h.Authorizer.Check(c.Context(), authorization.Principal{Subject: subject, OrgID: resource.OrgID}, permission, resource)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "unable to check identity access")
	}
	return c.JSON(fiber.Map{"allowed": decision.Allowed, "reason": decision.Reason})
}

// allowedScopes lists the locations where a subject holds a permission. It is
// the bulk companion to check for list endpoints, so a module filters one query
// instead of checking every row.
func (h InternalHandler) allowedScopes(c fiber.Ctx) error {
	var request struct {
		Subject    string `json:"subject"`
		Permission string `json:"permission"`
		ScopeType  string `json:"scope_type"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid allowed-scopes body")
	}
	subject := strings.TrimSpace(request.Subject)
	if subject == "" || len(subject) > 128 {
		return fiber.NewError(fiber.StatusBadRequest, "subject is required and must be at most 128 characters")
	}
	permission := authorization.Permission(strings.TrimSpace(request.Permission))
	if permission == "" {
		return fiber.NewError(fiber.StatusBadRequest, "permission is required")
	}
	scopeType := strings.TrimSpace(request.ScopeType)
	if scopeType == "" || len(scopeType) > 64 {
		return fiber.NewError(fiber.StatusBadRequest, "scope_type is required and must be at most 64 characters")
	}
	if h.Authorizer == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "authorization is not configured")
	}
	principal := authorization.Principal{Subject: subject, OrgID: tenancy.MustOrg(c.Context()).String()}
	all, ids, err := h.Authorizer.AllowedScopes(c.Context(), principal, permission, scopeType)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "unable to check identity access")
	}
	if ids == nil {
		ids = []string{}
	}
	return c.JSON(fiber.Map{"all": all, "ids": ids})
}

func (h InternalHandler) roles(c fiber.Ctx) error {
	subject, err := internalSubject(c)
	if err != nil {
		return err
	}
	roles, err := h.Store.Roles(c.Context(), subject)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "unable to read identity roles")
	}
	result := make([]string, len(roles))
	for index, role := range roles {
		result[index] = string(role)
	}
	return c.JSON(fiber.Map{"subject": subject, "roles": result})
}

func (h InternalHandler) displayName(c fiber.Ctx) error {
	subject, err := internalSubject(c)
	if err != nil {
		return err
	}
	name, err := h.Store.DisplayName(c.Context(), subject)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "unable to read identity display name")
	}
	return c.JSON(fiber.Map{"subject": subject, "display_name": name})
}

func (h InternalHandler) setDisplayName(c fiber.Ctx) error {
	subject, err := internalSubject(c)
	if err != nil {
		return err
	}
	var request struct {
		DisplayName string `json:"display_name"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "display_name is required")
	}
	name, err := normalizeDisplayName(request.DisplayName)
	if err != nil {
		return err
	}
	if err := h.Store.SetDisplayName(c.Context(), subject, name); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "unable to save identity display name")
	}
	return c.JSON(fiber.Map{"subject": subject, "display_name": name})
}

func (h InternalHandler) displayNames(c fiber.Ctx) error {
	var request struct {
		Subjects []string `json:"subjects"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "subjects is required")
	}
	if len(request.Subjects) > 1000 {
		return fiber.NewError(fiber.StatusBadRequest, "subjects must contain at most 1000 entries")
	}
	names := make(map[string]string, len(request.Subjects))
	for _, subject := range request.Subjects {
		if subject == "" {
			continue
		}
		if len(subject) > 128 {
			return fiber.NewError(fiber.StatusBadRequest, "subject must be at most 128 characters")
		}
		if _, done := names[subject]; done {
			continue
		}
		name, err := h.Store.DisplayName(c.Context(), subject)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "unable to read identity display names")
		}
		names[subject] = name
	}
	return c.JSON(fiber.Map{"names": names})
}

func (h InternalHandler) subjectsMatching(c fiber.Ctx) error {
	pattern := c.Query("pattern")
	if pattern == "" || len(pattern) > 500 {
		return fiber.NewError(fiber.StatusBadRequest, "pattern is required and must be at most 500 characters")
	}
	subjects, err := h.Store.SubjectsMatching(c.Context(), pattern)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "unable to search identity subjects")
	}
	if subjects == nil {
		subjects = []string{}
	}
	return c.JSON(fiber.Map{"subjects": subjects})
}

func internalSubject(c fiber.Ctx) (string, error) {
	subject := c.Query("subject")
	if subject == "" || len(subject) > 128 {
		return "", fiber.NewError(fiber.StatusBadRequest, "subject is required and must be at most 128 characters")
	}
	return subject, nil
}

// internalTokenMiddleware compares the presented bearer token in constant time.
// An empty configured token refuses every request instead of leaving the
// internal API open.
func internalTokenMiddleware(token string) fiber.Handler {
	expected := sha256.Sum256([]byte(token))
	return func(c fiber.Ctx) error {
		value := strings.TrimSpace(c.Get("Authorization"))
		const prefix = "Bearer "
		if token == "" || !strings.HasPrefix(value, prefix) {
			return fiber.NewError(fiber.StatusUnauthorized, "internal authentication required")
		}
		provided := sha256.Sum256([]byte(strings.TrimPrefix(value, prefix)))
		if subtle.ConstantTimeCompare(provided[:], expected[:]) != 1 {
			return fiber.NewError(fiber.StatusUnauthorized, "internal authentication required")
		}
		return c.Next()
	}
}

// internalOrgMiddleware requires the caller's organization and carries it in
// the request context for the store calls behind the internal API.
func internalOrgMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		raw := strings.TrimSpace(c.Get(OrgIDHeader))
		if raw == "" {
			return fiber.NewError(fiber.StatusBadRequest, OrgIDHeader+" is required")
		}
		orgID, err := uuid.Parse(raw)
		if err != nil || orgID == uuid.Nil {
			return fiber.NewError(fiber.StatusBadRequest, OrgIDHeader+" must be a UUID")
		}
		c.SetContext(withAuthorizationCache(tenancy.WithOrg(c.Context(), orgID)))
		return c.Next()
	}
}
