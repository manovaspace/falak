package mcp

import (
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

// InternalDispatcher executes strictly read-only GET requests against Falak's
// in-process Fiber HTTP router on behalf of an already-authorized MCP caller.
type InternalDispatcher struct {
	App      *fiber.App
	Verifier *InternalAccessVerifier
}

// CallContext identifies the authorized principal and OAuth client for internal dispatch.
type CallContext struct {
	Subject  string
	OrgID    uuid.UUID
	ClientID string
}

// GetJSON executes one GET /api/v1/... request against App, returning status code,
// parsed JSON body (or raw error), and refusal payload when upstream rejects.
func (d *InternalDispatcher) GetJSON(_ context.Context, caller CallContext, pathAndQuery string) (int, any, *RefusalPayload, error) {
	if d == nil || d.App == nil || d.Verifier == nil {
		return http.StatusServiceUnavailable, nil, &RefusalPayload{
			Code:    "service_unavailable",
			Message: "Falak internal API router is unavailable",
		}, nil
	}
	if !strings.HasPrefix(pathAndQuery, "/api/v1/") {
		return http.StatusForbidden, nil, &RefusalPayload{
			Code:    "forbidden",
			Reason:  "read_only_cap",
			Message: "route is outside allowed read-only API prefix",
		}, nil
	}
	nonce, cleanup, err := d.Verifier.registerCall(caller.Subject, caller.OrgID)
	if err != nil {
		return http.StatusInternalServerError, nil, nil, err
	}
	defer cleanup()

	req := httptest.NewRequest(http.MethodGet, pathAndQuery, nil)
	req.Header.Set(fiber.HeaderAuthorization, "Bearer "+nonce)
	req.Header.Set("X-Falak-Channel", "mcp:"+caller.ClientID)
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
