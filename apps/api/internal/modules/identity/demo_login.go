package identity

import (
	"encoding/json"
	"sort"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

// DemoAccount is one demo sign-in account. The password stays on the server:
// the browser names only a role, and the API signs in with these credentials.
// Demo environments only; DEMO_FAST_LOGIN_ACCOUNTS is refused in production.
type DemoAccount struct {
	Identifier string
	Password   string
}

// demoLoginRequest is the body of POST /auth/demo-login. org_id is optional.
type demoLoginRequest struct {
	Role  string `json:"role"`
	OrgID string `json:"org_id"`
}

// demoAccounts answers GET /auth/demo-accounts with the configured role names,
// sorted. Identifiers and passwords are never returned.
func (h AuthHandler) demoAccounts(c fiber.Ctx) error {
	roles := make([]string, 0, len(h.DemoLogin))
	for role := range h.DemoLogin {
		roles = append(roles, role)
	}
	sort.Strings(roles)
	accounts := make([]struct {
		Role string `json:"role"`
	}, 0, len(roles))
	for _, role := range roles {
		accounts = append(accounts, struct {
			Role string `json:"role"`
		}{Role: role})
	}
	return c.JSON(fiber.Map{"accounts": accounts})
}

// demoLogin signs in with the configured account for the requested role. An
// unknown or missing role answers the same generic 401 as a failed sign-in, and
// never reaches Orbit Auth. Otherwise it behaves like POST /auth/login: the
// upstream credentials are sent to Orbit Auth, and the tokens are bound and
// answered the same way. Nothing from the body or the account is logged.
func (h AuthHandler) demoLogin(c fiber.Ctx) error {
	var request demoLoginRequest
	if err := json.Unmarshal(c.Body(), &request); err != nil {
		return demoLoginUnauthorized()
	}
	account, ok := h.DemoLogin[strings.TrimSpace(request.Role)]
	if !ok {
		return demoLoginUnauthorized()
	}
	requested := trimOrgID(request.OrgID)
	body, err := json.Marshal(map[string]string{"identifier": account.Identifier, "password": account.Password})
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to sign in")
	}
	tokens, err := h.upstreamTokens(c, "/api/v1/auth/login", body)
	if err != nil {
		return err
	}
	return h.completeTokenResponse(c, h.bindOrg(c, tokens, requested))
}

func demoLoginUnauthorized() error {
	return apierr.New(fiber.StatusUnauthorized, apierr.AuthenticationRequired, "invalid demo sign-in")
}

// trimOrgID returns the trimmed organization id, or "" when it is blank or
// longer than 128 characters, as splitOrgID does for sign-in bodies.
func trimOrgID(orgID string) string {
	trimmed := strings.TrimSpace(orgID)
	if trimmed == "" || len(trimmed) > 128 {
		return ""
	}
	return trimmed
}
