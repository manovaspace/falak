package identity

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/observability"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/pagination"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

const refreshCookie = "fryto_refresh"

type AuthHandler struct {
	GatewayURL    string
	Client        *http.Client
	CookieSecure  bool
	Authenticator Authenticator
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresAt    string `json:"expires_at"`
}

func (h AuthHandler) Register(app fiber.Router) {
	app.Post("/auth/otp/request", h.requestOTP)
	app.Post("/auth/otp/verify", h.verifyOTP)
	app.Post("/auth/login", h.login)
	app.Post("/auth/refresh", h.refresh)
	app.Post("/auth/logout", h.logout)
	app.Get("/auth/session", h.Authenticator.Middleware(""), h.session)
	app.Put("/auth/profile", h.Authenticator.Middleware(""), h.updateProfile)
}

func (h AuthHandler) requestOTP(c fiber.Ctx) error {
	return h.proxy(c, "/api/v1/auth/otp/request")
}

func (h AuthHandler) verifyOTP(c fiber.Ctx) error {
	return h.proxyTokens(c, "/api/v1/auth/otp/verify")
}

func (h AuthHandler) login(c fiber.Ctx) error {
	return h.proxyTokens(c, "/api/v1/auth/login")
}

func (h AuthHandler) refresh(c fiber.Ctx) error {
	cookie := c.Cookies(refreshCookie)
	if cookie == "" {
		return fiber.NewError(fiber.StatusUnauthorized, "session expired")
	}
	body, _ := json.Marshal(map[string]string{"refresh_token": cookie})
	return h.forwardTokens(c, "/api/v1/auth/token/refresh", body)
}

func (h AuthHandler) logout(c fiber.Ctx) error {
	c.Cookie(&fiber.Cookie{Name: refreshCookie, Value: "", Path: "/api/v1", HTTPOnly: true, Secure: h.CookieSecure, SameSite: "Strict", MaxAge: -1})
	return c.SendStatus(fiber.StatusNoContent)
}

func (h AuthHandler) session(c fiber.Ctx) error {
	principal, _ := c.Locals("principal").(Principal)
	if err := h.Authenticator.Repository.Store.TouchSubject(c.Context(), principal.Subject); err != nil {
		return fiber.NewError(500, "unable to record Fryto account")
	}
	displayName, err := h.Authenticator.Repository.Store.DisplayName(c.Context(), principal.Subject)
	if err != nil {
		return fiber.NewError(500, "unable to load Fryto account")
	}
	permissions := h.Authenticator.Evaluator.Permissions(principal.Roles) //nolint:staticcheck // orbit-auth v0.3.0 deprecates Evaluator; the scoped Authorizer migration is a later task.
	permissionStrings := make([]string, len(permissions))
	for i, permission := range permissions {
		permissionStrings[i] = string(permission)
	}
	roleStrings := make([]string, len(principal.Roles))
	for i, role := range principal.Roles {
		roleStrings[i] = string(role)
	}
	return c.JSON(fiber.Map{"subject": principal.Subject, "display_name": displayName, "roles": roleStrings, "permissions": permissionStrings})
}

// normalizeDisplayName trims the name and collapses runs of whitespace.
func normalizeDisplayName(raw string) (string, error) {
	name := strings.Join(strings.Fields(raw), " ")
	if name == "" || len([]rune(name)) > 120 {
		return "", fiber.NewError(400, "display_name must be 1 to 120 characters")
	}
	return name, nil
}

// UpdateAccountDisplayName lets a Fryto admin name another account. As with
// role changes, only a developer can rename an Admin or Developer account.
func (r Repository) UpdateAccountDisplayName(c fiber.Ctx) error {
	var request struct {
		DisplayName string `json:"display_name"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return fiber.NewError(400, "display_name is required")
	}
	name, err := normalizeDisplayName(request.DisplayName)
	if err != nil {
		return err
	}
	subject := strings.TrimSpace(c.Params("subject"))
	if subject == "" || len(subject) > 128 {
		return fiber.NewError(400, "invalid subject")
	}
	canManageAdmins := false
	principal := PrincipalFromCtx(c)
	if r.Evaluator != nil {
		canManageAdmins = r.Evaluator.Allows(principal.Roles, PermUsersAdminsManage) //nolint:staticcheck // scoped Authorizer migration is a later task.
	} else {
		canManageAdmins = HasPermission(c, PermUsersAdminsManage)
	}
	ctx := c.Context()
	if !canManageAdmins {
		targetIsAdmin, err := r.Store.SubjectIsAdmin(ctx, subject)
		if err != nil {
			return fiber.NewError(500, "unable to save display name")
		}
		if targetIsAdmin {
			return fiber.NewError(fiber.StatusForbidden, "cannot rename admin or developer accounts")
		}
	}
	found, err := r.Store.UpdateDisplayName(ctx, subject, name)
	if err != nil {
		return fiber.NewError(500, "unable to save display name")
	}
	if !found {
		return fiber.NewError(404, "account not found")
	}
	return c.JSON(fiber.Map{"subject": subject, "display_name": name})
}

// updateProfile lets any signed-in account, including one still waiting for a
// Fryto role, set the name shown on its profile and in shared history.
func (h AuthHandler) updateProfile(c fiber.Ctx) error {
	var request struct {
		DisplayName string `json:"display_name"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return fiber.NewError(400, "display_name is required")
	}
	name, err := normalizeDisplayName(request.DisplayName)
	if err != nil {
		return err
	}
	principal, _ := c.Locals("principal").(Principal)
	if err := h.Authenticator.Repository.Store.SetDisplayName(c.Context(), principal.Subject, name); err != nil {
		return fiber.NewError(500, "unable to save display name")
	}
	return c.JSON(fiber.Map{"display_name": name})
}

func (h AuthHandler) proxy(c fiber.Ctx, path string) error {
	response, err := h.request(c, path, c.Body())
	if err != nil {
		return fiber.NewError(fiber.StatusBadGateway, "Orbit Auth is unavailable")
	}
	defer func() { _ = response.Body.Close() }()
	body, _ := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	c.Set(fiber.HeaderContentType, response.Header.Get(fiber.HeaderContentType))
	return c.Status(response.StatusCode).Send(body)
}

func (h AuthHandler) proxyTokens(c fiber.Ctx, path string) error {
	return h.forwardTokens(c, path, c.Body())
}

func (h AuthHandler) forwardTokens(c fiber.Ctx, path string, body []byte) error {
	response, err := h.request(c, path, body)
	if err != nil {
		return fiber.NewError(fiber.StatusBadGateway, "Orbit Auth is unavailable")
	}
	defer func() { _ = response.Body.Close() }()
	var tokens tokenResponse
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		responseBody, _ := io.ReadAll(io.LimitReader(response.Body, 1<<20))
		var upstream map[string]any
		if json.Unmarshal(responseBody, &upstream) == nil {
			message, _ := upstream["error"].(string)
			if message != "" {
				return fiber.NewError(response.StatusCode, message)
			}
		}
		return fiber.NewError(response.StatusCode, "authentication failed")
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&tokens); err != nil {
		return fiber.NewError(fiber.StatusBadGateway, "invalid Orbit Auth response")
	}
	if tokens.AccessToken == "" || tokens.RefreshToken == "" {
		return fiber.NewError(fiber.StatusBadGateway, "Orbit Auth returned incomplete session tokens")
	}
	c.Cookie(&fiber.Cookie{Name: refreshCookie, Value: tokens.RefreshToken, Path: "/api/v1", HTTPOnly: true, Secure: h.CookieSecure, SameSite: "Strict", Expires: time.Now().Add(30 * 24 * time.Hour)})
	return c.JSON(fiber.Map{"access_token": tokens.AccessToken, "expires_at": tokens.ExpiresAt})
}

func (h AuthHandler) request(c fiber.Ctx, path string, body []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(c.Context(), http.MethodPost, h.GatewayURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create Orbit Auth request: %w", err)
	}
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	otel.GetTextMapPropagator().Inject(c.Context(), propagation.HeaderCarrier(req.Header))
	if requestID := observability.RequestID(c.Context()); requestID != "" {
		req.Header.Set("X-Request-ID", requestID)
	}
	return h.Client.Do(req)
}

type RoleAssignment struct {
	Subject     string    `json:"subject"`
	DisplayName string    `json:"display_name,omitempty"`
	Roles       []string  `json:"roles"`
	FirstSeen   time.Time `json:"first_seen_at"`
	LastSeen    time.Time `json:"last_seen_at"`
}

type AssignmentFilters struct {
	Q           string
	Role        string
	AccessState string
}

func assignmentFilters(c fiber.Ctx) (AssignmentFilters, error) {
	filter := AssignmentFilters{Q: strings.TrimSpace(c.Query("q")), Role: strings.TrimSpace(c.Query("role")), AccessState: strings.TrimSpace(c.Query("access_state"))}
	if len(filter.Q) > 200 {
		return AssignmentFilters{}, fiber.NewError(400, "q must be at most 200 characters")
	}
	switch filter.Role {
	case "", "developer", "admin", "supervisor", "staff":
	default:
		return AssignmentFilters{}, fiber.NewError(400, "role must be developer, admin, supervisor, or staff")
	}
	switch filter.AccessState {
	case "", "pending", "assigned":
	default:
		return AssignmentFilters{}, fiber.NewError(400, "access_state must be pending or assigned")
	}
	return filter, nil
}

func (r Repository) ListAssignments(c fiber.Ctx) error {
	page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return fiber.NewError(400, err.Error())
	}
	filter, err := assignmentFilters(c)
	if err != nil {
		return err
	}
	pattern := ""
	if filter.Q != "" {
		pattern = "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(filter.Q) + "%"
	}
	items, total, err := r.Store.ListAssignments(c.Context(), AssignmentQuery{
		Pattern: pattern, Role: filter.Role, AccessState: filter.AccessState,
		PageSize: page.PageSize, Offset: page.Offset(),
	})
	if err != nil {
		return fiber.NewError(500, "unable to list assignments")
	}
	return c.JSON(pagination.Result[RoleAssignment]{Items: items, Page: page.Page, PageSize: page.PageSize, Total: total})
}

func (r Repository) ReplaceAssignment(c fiber.Ctx) error {
	var request RoleAssignment
	if err := c.Bind().Body(&request); err != nil {
		return fiber.NewError(400, "invalid assignment body")
	}
	subject := strings.TrimSpace(c.Params("subject"))
	if subject == "" || len(subject) > 128 {
		return fiber.NewError(400, "invalid subject")
	}
	allowed := map[string]bool{
		"developer":  true,
		"admin":      true,
		"supervisor": true,
		"staff":      true,
	}
	unique := make(map[string]bool)
	for _, role := range request.Roles {
		if !allowed[role] {
			return fiber.NewError(400, "role must be developer, admin, supervisor, or staff")
		}
		unique[role] = true
	}

	canManageAdmins := false
	principal := PrincipalFromCtx(c)
	if r.Evaluator != nil {
		canManageAdmins = r.Evaluator.Allows(principal.Roles, PermUsersAdminsManage) //nolint:staticcheck // scoped Authorizer migration is a later task.
	} else {
		canManageAdmins = HasPermission(c, PermUsersAdminsManage)
	}

	if !canManageAdmins && (unique["admin"] || unique["developer"]) {
		return fiber.NewError(fiber.StatusForbidden, "cannot assign admin or developer role")
	}

	ctx := c.Context()
	roles := make([]string, 0, len(unique))
	for role := range unique {
		roles = append(roles, role)
	}
	if err := r.Store.ReplaceAssignment(ctx, ReplaceAssignmentInput{
		Subject: subject, Roles: roles, ActorSubject: Subject(c), CanManageAdmins: canManageAdmins,
	}); err != nil {
		switch {
		case errors.Is(err, ErrAssignmentTargetIsAdmin):
			return fiber.NewError(fiber.StatusForbidden, "cannot modify admin or developer role assignment")
		case errors.Is(err, ErrLastAdmin):
			return fiber.NewError(409, "at least one Fryto admin must remain assigned")
		default:
			return fiber.NewError(500, "unable to update role assignment")
		}
	}
	return c.JSON(fiber.Map{"subject": subject, "roles": request.Roles})
}
