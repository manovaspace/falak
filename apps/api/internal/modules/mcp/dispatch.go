package mcp

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

// InternalAccessVerifier combines a standard token verifier with ephemeral
// single-call nonces created by InternalDispatcher for verified MCP requests.
type InternalAccessVerifier struct {
	Base interface {
		ParseAccessToken(string) (*orbittoken.AccessClaims, error)
	}
	nonces sync.Map
}

// ParseAccessToken resolves an ephemeral MCP dispatch nonce before delegating
// normal first-party tokens to Base.
func (v *InternalAccessVerifier) ParseAccessToken(raw string) (*orbittoken.AccessClaims, error) {
	if claimsAny, ok := v.nonces.Load(raw); ok {
		claims := claimsAny.(orbittoken.AccessClaims)
		return &claims, nil
	}
	if v.Base == nil {
		return nil, errors.New("no verifier configured")
	}
	return v.Base.ParseAccessToken(raw)
}

func (v *InternalAccessVerifier) registerCall(subject string, orgID uuid.UUID) (string, func(), error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", nil, err
	}
	token := "mcp-int-" + hex.EncodeToString(buf)
	claims := orbittoken.AccessClaims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: subject},
		OrgID:            orgID.String(),
	}
	v.nonces.Store(token, claims)
	return token, func() { v.nonces.Delete(token) }, nil
}

// SystemInfo describes the running MCP service version and environment.
type SystemInfo struct {
	Service     string `json:"service"`
	Version     string `json:"version"`
	BuildID     string `json:"build_id,omitempty"`
	Environment string `json:"environment,omitempty"`
}

// InternalDispatcher executes strictly read-only GET requests against Falak's
// in-process Fiber HTTP router on behalf of an already-authorized MCP caller.
type InternalDispatcher struct {
	App               *fiber.App
	Verifier          *InternalAccessVerifier
	System            SystemInfo
	TenantURLTemplate string
	TenantSlug        func(ctx context.Context, orgID uuid.UUID) (string, error)
	TenantDisplayName func(ctx context.Context, orgID uuid.UUID) (string, error)
}

// TenantLabel returns a human-readable label for the organization (display name
// and/or slug) when resolvers are configured, or empty string otherwise.
func (d *InternalDispatcher) TenantLabel(ctx context.Context, orgID uuid.UUID) string {
	if d == nil || orgID == uuid.Nil {
		return ""
	}
	var slug, name string
	if d.TenantSlug != nil {
		if s, err := d.TenantSlug(ctx, orgID); err == nil {
			slug = strings.TrimSpace(s)
		}
	}
	if d.TenantDisplayName != nil {
		if n, err := d.TenantDisplayName(ctx, orgID); err == nil {
			name = strings.TrimSpace(n)
		}
	}
	switch {
	case name != "" && slug != "" && !strings.EqualFold(name, slug):
		return name + " (" + slug + ")"
	case name != "":
		return name
	default:
		return slug
	}
}

// TenantBaseURL resolves the tenant's web origin (e.g. https://<slug>.falak.<env>)
// when TenantURLTemplate and TenantSlug are configured.
func (d *InternalDispatcher) TenantBaseURL(ctx context.Context, orgID uuid.UUID) string {
	if d == nil || strings.TrimSpace(d.TenantURLTemplate) == "" || d.TenantSlug == nil {
		return ""
	}
	slug, err := d.TenantSlug(ctx, orgID)
	slug = strings.TrimSpace(slug)
	if err != nil || slug == "" {
		return ""
	}
	return strings.TrimRight(strings.ReplaceAll(strings.TrimSpace(d.TenantURLTemplate), "{slug}", slug), "/")
}

// CallContext identifies the authorized principal and OAuth client for internal dispatch.
type CallContext struct {
	Subject  string
	OrgID    uuid.UUID
	ClientID string
}

// GetJSON executes one GET /api/v1/... request against App, returning status code,
// parsed JSON body (or raw error), and refusal payload when upstream rejects.
// GetJSON dispatches a GET request through the internal API router.
func (d *InternalDispatcher) GetJSON(ctx context.Context, caller CallContext, pathAndQuery string) (int, any, *RefusalPayload, error) {
	return d.DoJSON(ctx, caller, http.MethodGet, pathAndQuery, nil)
}

// DoJSON dispatches an allowlisted internal API request through the in-process
// Fiber router using the caller's delegated subject and organization context.
func (d *InternalDispatcher) DoJSON(_ context.Context, caller CallContext, method, pathAndQuery string, payload any) (int, any, *RefusalPayload, error) {
	if d == nil || d.App == nil || d.Verifier == nil {
		return http.StatusServiceUnavailable, nil, &RefusalPayload{
			Code:    "service_unavailable",
			Message: "Falak internal API router is unavailable",
		}, nil
	}
	allowed := (method == http.MethodGet && strings.HasPrefix(pathAndQuery, "/api/v1/")) ||
		(method == http.MethodPost && pathAndQuery == "/api/v1/expenses/drafts")
	if !allowed {
		return http.StatusForbidden, nil, &RefusalPayload{
			Code:    "forbidden",
			Reason:  "route_not_allowed",
			Message: "route is outside allowed MCP API surface",
		}, nil
	}
	nonce, cleanup, err := d.Verifier.registerCall(caller.Subject, caller.OrgID)
	if err != nil {
		return http.StatusInternalServerError, nil, nil, err
	}
	defer cleanup()

	var bodyReader io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return http.StatusBadRequest, nil, &RefusalPayload{
				Code:    "invalid_body",
				Message: "unable to encode request payload",
			}, nil
		}
		bodyReader = bytes.NewReader(encoded)
	}
	req := httptest.NewRequest(method, pathAndQuery, bodyReader)
	req.Header.Set(fiber.HeaderAuthorization, "Bearer "+nonce)
	req.Header.Set("X-Falak-Channel", "mcp:"+caller.ClientID)
	if payload != nil {
		req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	}
	resp, err := d.App.Test(req)
	if err != nil {
		return http.StatusBadGateway, nil, nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return http.StatusBadGateway, nil, nil, err
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if len(raw) == 0 {
			return resp.StatusCode, map[string]any{}, nil, nil
		}
		var body any
		if err := json.Unmarshal(raw, &body); err != nil {
			return resp.StatusCode, map[string]any{"raw": string(raw)}, nil, nil
		}
		return resp.StatusCode, body, nil, nil
	}

	refusal := parseAPIErrorRefusal(resp.StatusCode, raw)
	return resp.StatusCode, nil, &refusal, nil
}

func parseAPIErrorRefusal(statusCode int, raw []byte) RefusalPayload {
	var flat struct {
		Error             string   `json:"error"`
		Message           string   `json:"message"`
		Reason            string   `json:"reason"`
		MissingPermission string   `json:"missing_permission"`
		FixableBy         []string `json:"fixable_by"`
		LimitMinorUnits   any      `json:"limit_minor_units"`
	}
	if err := json.Unmarshal(raw, &flat); err == nil && flat.Error != "" {
		return RefusalPayload{
			Code:              flat.Error,
			Reason:            flat.Reason,
			Message:           flat.Message,
			MissingPermission: flat.MissingPermission,
			FixableBy:         flat.FixableBy,
			LimitMinorUnits:   flat.LimitMinorUnits,
		}
	}
	return RefusalPayload{
		Code:    fmt.Sprintf("http_%d", statusCode),
		Message: strings.TrimSpace(string(raw)),
	}
}
