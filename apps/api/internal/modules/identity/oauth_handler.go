package identity

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/iamaudit"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// IAMAuditRecorder persists append-only identity.iam_audit rows for OAuth connection lifecycle events.
type IAMAuditRecorder interface {
	RecordIAMAudit(ctx context.Context, orgID uuid.UUID, entry iamaudit.Entry) error
}

// RecordIAMAudit writes one org-scoped iam_audit row inside an RLS-bound transaction.
func (s *PostgresAccessStore) RecordIAMAudit(ctx context.Context, orgID uuid.UUID, entry iamaudit.Entry) error {
	if s == nil || s.db == nil {
		return nil
	}
	tx, err := database.BeginTx(tenancy.WithOrg(ctx, orgID), s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := iamaudit.InsertTx(ctx, tx, orgID, entry); err != nil {
		return err
	}
	return tx.Commit()
}

func (h AuthHandler) registerOAuth(app fiber.Router) {
	app.Post("/oauth/clients/resolve", h.Authenticator.MiddlewareVerified(), h.oauthResolveClient)
	app.Post("/oauth/codes", h.Authenticator.MiddlewareVerified(), h.oauthCreateCode)
	app.Get("/oauth/connections", h.Authenticator.Middleware(""), h.oauthListConnections)
	app.Delete("/oauth/connections/:connection_id", h.Authenticator.Middleware(""), h.oauthRevokeConnection)
}

func (h AuthHandler) oauthResolveClient(c fiber.Ctx) error {
	var body map[string]any
	if err := json.Unmarshal(c.Body(), &body); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "invalid request body")
	}
	clientID, _ := body["client_id"].(string)
	if strings.TrimSpace(clientID) == "" {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "client_id is required")
	}
	response, err := h.requestWith(c, http.MethodPost, "/api/v1/oauth/clients/resolve", c.Body(), true)
	if err != nil {
		return apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "Orbit Auth is unavailable")
	}
	defer func() { _ = response.Body.Close() }()
	noStoreNoReferrer(c)
	return forwardOAuthGatewayResponse(c, response, "oauth client not found")
}

func (h AuthHandler) oauthCreateCode(c fiber.Ctx) error {
	subject := middleware.SubjectFromContext(c.Context())
	if subject == "" {
		return apierr.New(fiber.StatusUnauthorized, apierr.AuthenticationRequired, "authentication required")
	}
	var req struct {
		OrgID               string   `json:"org_id"`
		ClientID            string   `json:"client_id"`
		RedirectURI         string   `json:"redirect_uri"`
		Resource            string   `json:"resource"`
		Scopes              []string `json:"scopes"`
		CodeChallenge       string   `json:"code_challenge"`
		CodeChallengeMethod string   `json:"code_challenge_method"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "invalid request body")
	}
	orgID, err := uuid.Parse(strings.TrimSpace(req.OrgID))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidOrgID, "valid org_id is required")
	}
	if strings.TrimSpace(req.ClientID) == "" || strings.TrimSpace(req.RedirectURI) == "" || strings.TrimSpace(req.CodeChallenge) == "" {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "client_id, redirect_uri, and code_challenge are required")
	}

	orgCtx := tenancy.WithOrg(c.Context(), orgID)
	if h.Authenticator.Provisioning != nil {
		provisioned, provErr := h.Authenticator.Provisioning.Provisioned(orgCtx, orgID)
		if provErr != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check organization provisioning")
		}
		if !provisioned {
			return apierr.New(fiber.StatusForbidden, apierr.OrgNotProvisioned, "organization is not provisioned")
		}
	}
	if h.Authenticator.States != nil {
		state, stErr := h.Authenticator.States.AccessState(orgCtx, orgID, subject)
		if stErr != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check Falak access")
		}
		switch {
		case state.Account == AccountDisabled:
			return apierr.New(fiber.StatusUnauthorized, apierr.InvalidToken, "invalid or expired access token")
		case state.Org == OrgSuspended:
			return apierr.New(fiber.StatusForbidden, apierr.OrgSuspended, "organization is suspended")
		case state.Membership == MembershipSuspended:
			return apierr.New(fiber.StatusForbidden, apierr.MembershipSuspended, "membership is suspended")
		case state.Membership == MembershipRemoved:
			return apierr.New(fiber.StatusForbidden, apierr.MembershipRemoved, "not a member of this organization")
		}
	}
	if h.MCPAllowance != nil {
		if err := h.MCPAllowance(orgCtx, subject, orgID); err != nil {
			return err
		}
	}

	response, err := h.requestWith(c, http.MethodPost, "/api/v1/oauth/codes", c.Body(), true)
	if err != nil {
		return apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "Orbit Auth is unavailable")
	}
	defer func() { _ = response.Body.Close() }()
	noStoreNoReferrer(c)
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return gatewayStatusError(response.StatusCode, "unable to authorize OAuth client")
	}
	raw, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "invalid Orbit Auth response")
	}
	var created struct {
		ConnectionID string   `json:"connection_id"`
		ClientName   string   `json:"client_name"`
		Scopes       []string `json:"scopes"`
	}
	_ = json.Unmarshal(raw, &created)
	if created.ConnectionID != "" && h.Audit != nil {
		if auditErr := h.Audit.RecordIAMAudit(orgCtx, orgID, iamaudit.Entry{
			ActorSubject: subject,
			Action:       AuditActionMCPCreated,
			TargetType:   "oauth_connection",
			TargetID:     created.ConnectionID,
			After: map[string]any{
				"client_id":   strings.TrimSpace(req.ClientID),
				"client_name": created.ClientName,
				"scopes":      created.Scopes,
			},
		}); auditErr != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to record connection audit")
		}
	}
	if ct := response.Header.Get(fiber.HeaderContentType); ct != "" {
		c.Set(fiber.HeaderContentType, ct)
	}
	return c.Status(response.StatusCode).Send(raw)
}

func (h AuthHandler) oauthListConnections(c fiber.Ctx) error {
	principal := PrincipalFromCtx(c)
	query := url.Values{}
	query.Set("org_id", principal.OrgID.String())
	if strings.TrimSpace(c.Query("scope")) == "org" {
		allowed, permErr := ContextHasPermission(c.Context(), PermIAMRolesRead)
		if permErr != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check permission")
		}
		if !allowed {
			return ContextForbiddenError(c.Context(), PermIAMRolesRead)
		}
		if userID := strings.TrimSpace(c.Query("user_id")); userID != "" {
			query.Set("user_id", userID)
		}
	} else {
		query.Set("user_id", principal.Subject)
	}
	response, err := h.requestWith(c, http.MethodGet, "/api/v1/oauth/connections?"+query.Encode(), nil, true)
	if err != nil {
		return apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "Orbit Auth is unavailable")
	}
	defer func() { _ = response.Body.Close() }()
	noStoreNoReferrer(c)
	return forwardOAuthGatewayResponse(c, response, "oauth connections not found")
}

func (h AuthHandler) oauthRevokeConnection(c fiber.Ctx) error {
	principal := PrincipalFromCtx(c)
	connID := strings.TrimSpace(c.Params("connection_id"))
	if _, err := uuid.Parse(connID); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "invalid connection_id")
	}
	targetUserID, err := h.lookupOrgConnectionOwner(c, principal.OrgID, connID)
	if err != nil {
		return err
	}
	if targetUserID != principal.Subject {
		ctx := c.Context()
		canSuspend, permErr := ContextHasPermission(ctx, PermIAMMembersSuspend)
		if permErr != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check permission")
		}
		canManage, permErr := ContextHasPermission(ctx, PermIAMAssignmentsManage)
		if permErr != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check permission")
		}
		if !canSuspend && !canManage {
			return ContextForbiddenError(ctx, PermIAMMembersSuspend)
		}
		if err := h.requireCanActOnConnectionOwner(c, principal.OrgID, targetUserID); err != nil {
			return err
		}
	}
	reason := strings.TrimSpace(c.Query("reason"))
	if reason == "" {
		reason = "revoked"
	}
	query := url.Values{}
	query.Set("org_id", principal.OrgID.String())
	query.Set("reason", reason)
	path := "/api/v1/oauth/connections/" + url.PathEscape(connID) + "?" + query.Encode()
	response, err := h.requestWith(c, http.MethodDelete, path, nil, true)
	if err != nil {
		return apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "Orbit Auth is unavailable")
	}
	defer func() { _ = response.Body.Close() }()
	noStoreNoReferrer(c)
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return gatewayStatusError(response.StatusCode, "oauth connection not found")
	}
	if h.Audit != nil {
		orgCtx := tenancy.WithOrg(c.Context(), principal.OrgID)
		if err := h.Audit.RecordIAMAudit(orgCtx, principal.OrgID, iamaudit.Entry{
			ActorSubject: principal.Subject,
			Action:       AuditActionMCPRevoked,
			TargetType:   "oauth_connection",
			TargetID:     connID,
			Reason:       reason,
		}); err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to record connection audit")
		}
	}
	return forwardOAuthGatewayResponse(c, response, "oauth connection not found")
}

func (h AuthHandler) lookupOrgConnectionOwner(c fiber.Ctx, orgID uuid.UUID, connID string) (string, error) {
	query := url.Values{}
	query.Set("org_id", orgID.String())
	resp, err := h.requestWith(c, http.MethodGet, "/api/v1/oauth/connections?"+query.Encode(), nil, true)
	if err != nil {
		return "", apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "Orbit Auth is unavailable")
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", gatewayStatusError(resp.StatusCode, "oauth connection not found")
	}
	var payload struct {
		Connections []struct {
			ID     string `json:"id"`
			UserID string `json:"user_id"`
		} `json:"connections"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&payload); err != nil {
		return "", apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "invalid Orbit Auth response")
	}
	for _, conn := range payload.Connections {
		if conn.ID == connID {
			return conn.UserID, nil
		}
	}
	return "", apierr.New(fiber.StatusNotFound, apierr.NotFound, "oauth connection not found")
}

func (h AuthHandler) requireCanActOnConnectionOwner(c fiber.Ctx, orgID uuid.UUID, targetUserID string) error {
	if h.Authenticator.Repository.Store == nil && h.Authenticator.Repository.Roles == nil {
		return nil
	}
	orgCtx := tenancy.WithOrg(c.Context(), orgID)
	roles, err := h.Authenticator.Repository.roles(orgCtx, targetUserID)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to inspect member roles")
	}
	for _, r := range roles {
		switch r {
		case RoleDeveloper:
			return apierr.NewForbidden(apierr.AdminAssignmentForbidden, "cannot manage developer assistant connections", "forbidden", string(PermUsersAdminsManage), nil)
		case RoleOwner, RoleAdmin:
			allowed, permErr := ContextHasPermission(c.Context(), PermUsersAdminsManage)
			if permErr != nil {
				return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check permission")
			}
			if !allowed {
				return apierr.NewForbidden(apierr.AdminAssignmentForbidden, "insufficient privilege to revoke admin or owner connection", "forbidden", string(PermUsersAdminsManage), []string{string(RoleOwner)})
			}
		}
	}
	return nil
}

func forwardOAuthGatewayResponse(c fiber.Ctx, response *http.Response, notFoundMsg string) error {
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return gatewayStatusError(response.StatusCode, notFoundMsg)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return apierr.New(fiber.StatusBadGateway, apierr.UpstreamUnavailable, "invalid Orbit Auth response")
	}
	if ct := response.Header.Get(fiber.HeaderContentType); ct != "" {
		c.Set(fiber.HeaderContentType, ct)
	}
	return c.Status(response.StatusCode).Send(body)
}
