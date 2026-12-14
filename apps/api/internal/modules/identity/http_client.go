package identity

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/platform/observability"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

// Sentinel errors shared by every identity client strategy. The in-process
// strategy returns store errors directly; the HTTP strategy maps transport and
// status failures onto these values so callers handle both the same way.
var (
	// ErrUnauthorized means the identity service rejected the internal token.
	ErrUnauthorized = errors.New("identity service rejected the internal token")
	// ErrNotFound means the identity service has no row for the request.
	ErrNotFound = errors.New("identity service record not found")
	// ErrRejected means the identity service rejected the request as invalid.
	ErrRejected = errors.New("identity service rejected the request")
	// ErrUnavailable means the identity service could not be reached or failed.
	ErrUnavailable = errors.New("identity service unavailable")
)

// HTTPClient is the HTTP strategy of the identity client port. It talks to the
// identity service's internal API, authenticated by a shared bearer token. The
// token is read from the environment by the process entrypoint; this type never
// reads configuration itself.
type HTTPClient struct {
	BaseURL string
	Token   string
	Client  *http.Client
	// Retries bounds the extra attempts made for idempotent reads. Zero means
	// one attempt.
	Retries int
	// RetryDelay is the base linear backoff between retries.
	RetryDelay time.Duration
}

// NewHTTPClient returns an HTTP identity client with a bounded timeout and two
// retries for idempotent reads.
func NewHTTPClient(baseURL, token string, client *http.Client) *HTTPClient {
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	return &HTTPClient{
		BaseURL:    strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		Token:      token,
		Client:     client,
		Retries:    2,
		RetryDelay: 50 * time.Millisecond,
	}
}

// Roles returns the current Falak roles for one verified Orbit subject.
func (c *HTTPClient) Roles(ctx context.Context, subject string) ([]authorization.Role, error) {
	var response struct {
		Roles []string `json:"roles"`
	}
	query := url.Values{"subject": {subject}}
	if err := c.do(ctx, http.MethodGet, "/internal/identity/v1/roles", query, nil, &response, true); err != nil {
		return nil, err
	}
	roles := make([]authorization.Role, 0, len(response.Roles))
	for _, role := range response.Roles {
		roles = append(roles, authorization.Role(role))
	}
	return roles, nil
}

// Check answers one scoped permission question through the identity service's
// internal API. The request carries the caller's organization in X-Org-ID.
func (c *HTTPClient) Check(ctx context.Context, principal authorization.Principal, permission authorization.Permission, resource authorization.Resource) (authorization.Decision, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return authorization.Decision{}, tenancy.ErrOrgRequired
	}
	if principal.OrgID != "" && principal.OrgID != orgID.String() {
		return authorization.Decision{Allowed: false, Reason: "org_mismatch"}, nil
	}
	scopes := make([]struct {
		Type string `json:"type"`
		ID   string `json:"id"`
	}, 0, len(resource.Scopes))
	for _, scope := range resource.Scopes {
		scopes = append(scopes, struct {
			Type string `json:"type"`
			ID   string `json:"id"`
		}{Type: scope.Type, ID: scope.ID})
	}
	body := struct {
		Subject    string `json:"subject"`
		Permission string `json:"permission"`
		Scopes     []struct {
			Type string `json:"type"`
			ID   string `json:"id"`
		} `json:"scopes"`
	}{Subject: principal.Subject, Permission: string(permission), Scopes: scopes}
	var response struct {
		Allowed bool   `json:"allowed"`
		Reason  string `json:"reason"`
	}
	if err := c.do(ctx, http.MethodPost, "/internal/identity/v1/check", nil, body, &response, true); err != nil {
		return authorization.Decision{}, err
	}
	return authorization.Decision{Allowed: response.Allowed, Reason: response.Reason}, nil
}

// ResolveMaxAmountLimit resolves the effective amount limit through the
// identity service's internal API.
func (c *HTTPClient) ResolveMaxAmountLimit(ctx context.Context, principal authorization.Principal, permission authorization.Permission, resource authorization.Resource) (bool, bool, *big.Int, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return false, false, nil, tenancy.ErrOrgRequired
	}
	if principal.OrgID != "" && principal.OrgID != orgID.String() {
		return false, false, nil, nil
	}
	scopes := make([]struct {
		Type string `json:"type"`
		ID   string `json:"id"`
	}, 0, len(resource.Scopes))
	for _, scope := range resource.Scopes {
		scopes = append(scopes, struct {
			Type string `json:"type"`
			ID   string `json:"id"`
		}{Type: scope.Type, ID: scope.ID})
	}
	body := struct {
		Subject    string `json:"subject"`
		Permission string `json:"permission"`
		Scopes     []struct {
			Type string `json:"type"`
			ID   string `json:"id"`
		} `json:"scopes"`
	}{Subject: principal.Subject, Permission: string(permission), Scopes: scopes}
	var response struct {
		Allowed         bool    `json:"allowed"`
		Unlimited       bool    `json:"unlimited"`
		LimitMinorUnits *string `json:"limit_minor_units"`
	}
	if err := c.do(ctx, http.MethodPost, "/internal/identity/v1/amount-limit", nil, body, &response, true); err != nil {
		return false, false, nil, err
	}
	var limit *big.Int
	if response.LimitMinorUnits != nil {
		if parsed, ok := new(big.Int).SetString(strings.TrimSpace(*response.LimitMinorUnits), 10); ok {
			limit = parsed
		}
	}
	return response.Allowed, response.Unlimited, limit, nil
}

// AllowedScopes lists the scopes where a principal holds a permission through
// the identity service's internal API.
func (c *HTTPClient) AllowedScopes(ctx context.Context, principal authorization.Principal, permission authorization.Permission, scopeType string) (bool, []string, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return false, nil, tenancy.ErrOrgRequired
	}
	if principal.OrgID != "" && principal.OrgID != orgID.String() {
		return false, nil, nil
	}
	if scopeType == "" || len(scopeType) > 64 {
		return false, nil, fmt.Errorf("%w: invalid scope type", ErrRejected)
	}
	body := struct {
		Subject    string `json:"subject"`
		Permission string `json:"permission"`
		ScopeType  string `json:"scope_type"`
	}{Subject: principal.Subject, Permission: string(permission), ScopeType: scopeType}
	var response struct {
		All bool     `json:"all"`
		IDs []string `json:"ids"`
	}
	if err := c.do(ctx, http.MethodPost, "/internal/identity/v1/allowed-scopes", nil, body, &response, true); err != nil {
		return false, nil, err
	}
	if response.IDs == nil {
		response.IDs = []string{}
	}
	return response.All, response.IDs, nil
}

// CapabilityManifest resolves the member's capability manifest through the
// identity service's internal API.
func (c *HTTPClient) CapabilityManifest(ctx context.Context, principal authorization.Principal, enabledModules, switchableModules []string) (CapabilityManifest, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return CapabilityManifest{}, tenancy.ErrOrgRequired
	}
	if principal.OrgID != "" && principal.OrgID != orgID.String() {
		return emptyManifest(orgID.String(), enabledModules), nil
	}
	body := struct {
		Subject           string   `json:"subject"`
		Modules           []string `json:"modules"`
		SwitchableModules []string `json:"switchable_modules,omitempty"`
	}{
		Subject:           principal.Subject,
		Modules:           enabledModules,
		SwitchableModules: switchableModules,
	}
	var manifest CapabilityManifest
	if err := c.do(ctx, http.MethodPost, "/internal/identity/v1/capabilities", nil, body, &manifest, true); err != nil {
		return CapabilityManifest{}, err
	}
	if manifest.Modules == nil {
		manifest.Modules = []string{}
	}
	if manifest.Permissions == nil {
		manifest.Permissions = make(map[string]PermissionCapability)
	}
	if manifest.Fields == nil {
		manifest.Fields = make(map[string]string)
	}
	return manifest, nil
}

// AllowedLocations is the list-filter companion to Check. It reads the
// principal the authentication middleware attached to the request context.
func (c *HTTPClient) AllowedLocations(ctx context.Context, permission authorization.Permission) (bool, []string, error) {
	_, principal, ok := authorizationFromContext(ctx)
	if !ok {
		return false, []string{}, nil
	}
	return c.AllowedScopes(ctx, principal, permission, "location")
}

// AllowedSites is the list-filter companion to Check for site-scoped modules.
// It reads the principal the authentication middleware attached to the request
// context.
func (c *HTTPClient) AllowedSites(ctx context.Context, permission authorization.Permission) (bool, []string, error) {
	_, principal, ok := authorizationFromContext(ctx)
	if !ok {
		return false, []string{}, nil
	}
	return c.AllowedScopes(ctx, principal, permission, string(ScopeSite))
}

// DisplayName returns the self-reported display name, or "" when unset.
func (c *HTTPClient) DisplayName(ctx context.Context, subject string) (string, error) {
	var response struct {
		DisplayName string `json:"display_name"`
	}
	query := url.Values{"subject": {subject}}
	if err := c.do(ctx, http.MethodGet, "/internal/identity/v1/display-name", query, nil, &response, true); err != nil {
		return "", err
	}
	return response.DisplayName, nil
}

// DisplayNames resolves the names of several subjects. Duplicate and empty
// subjects are asked for once, matching the in-process strategy.
func (c *HTTPClient) DisplayNames(ctx context.Context, subjects []string) (map[string]string, error) {
	unique := make([]string, 0, len(subjects))
	seen := make(map[string]struct{}, len(subjects))
	for _, subject := range subjects {
		if subject == "" {
			continue
		}
		if _, ok := seen[subject]; ok {
			continue
		}
		seen[subject] = struct{}{}
		unique = append(unique, subject)
	}
	names := make(map[string]string, len(unique))
	if len(unique) == 0 {
		return names, nil
	}
	var response struct {
		Names map[string]string `json:"names"`
	}
	body := map[string][]string{"subjects": unique}
	if err := c.do(ctx, http.MethodPost, "/internal/identity/v1/display-names", nil, body, &response, true); err != nil {
		return nil, err
	}
	for _, subject := range unique {
		names[subject] = response.Names[subject]
	}
	return names, nil
}

// SetDisplayName stores a subject's display name through the identity service.
func (c *HTTPClient) SetDisplayName(ctx context.Context, subject, name string) error {
	query := url.Values{"subject": {subject}}
	body := map[string]string{"display_name": name}
	return c.do(ctx, http.MethodPut, "/internal/identity/v1/display-name", query, body, nil, false)
}

// SubjectsMatching returns subjects whose display name matches a LIKE pattern.
// Callers escape the pattern before calling.
func (c *HTTPClient) SubjectsMatching(ctx context.Context, pattern string) ([]string, error) {
	var response struct {
		Subjects []string `json:"subjects"`
	}
	query := url.Values{"pattern": {pattern}}
	if err := c.do(ctx, http.MethodGet, "/internal/identity/v1/subjects", query, nil, &response, true); err != nil {
		return nil, err
	}
	if response.Subjects == nil {
		response.Subjects = []string{}
	}
	return response.Subjects, nil
}

// do sends one request and retries idempotent reads on transport failures and
// retryable statuses. The context cancels both the request and the backoff.
func (c *HTTPClient) do(ctx context.Context, method, path string, query url.Values, body, out any, retry bool) error {
	if _, ok := tenancy.OrgFrom(ctx); !ok {
		return tenancy.ErrOrgRequired
	}
	var payload []byte
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("%w: encode request: %v", ErrRejected, err)
		}
		payload = encoded
	}
	attempts := 1
	if retry {
		attempts += c.Retries
	}
	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			delay := c.RetryDelay
			if delay <= 0 {
				delay = 50 * time.Millisecond
			}
			if err := wait(ctx, delay*time.Duration(attempt)); err != nil {
				return err
			}
		}
		status, err := c.attempt(ctx, method, path, query, payload, out)
		if err == nil {
			return nil
		}
		lastErr = err
		if !retry || !retryableStatus(status) || ctx.Err() != nil {
			return err
		}
	}
	return lastErr
}

// attempt performs one round trip. It returns a status even when it also
// returns an error so the caller can decide whether a retry helps.
func (c *HTTPClient) attempt(ctx context.Context, method, path string, query url.Values, payload []byte, out any) (int, error) {
	request, err := http.NewRequestWithContext(ctx, method, c.endpoint(path, query), bytes.NewReader(payload))
	if err != nil {
		return 0, fmt.Errorf("%w: create request: %v", ErrUnavailable, err)
	}
	request.Header.Set("Authorization", "Bearer "+c.Token)
	request.Header.Set("Accept", "application/json")
	if orgID, ok := tenancy.OrgFrom(ctx); ok {
		request.Header.Set(OrgIDHeader, orgID.String())
	}
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(request.Header))
	if requestID := observability.RequestID(ctx); requestID != "" {
		request.Header.Set("X-Request-ID", requestID)
	}
	client := c.Client
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	response, err := client.Do(request)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer func() { _ = response.Body.Close() }()
	switch {
	case response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden:
		return response.StatusCode, ErrUnauthorized
	case response.StatusCode == http.StatusNotFound:
		return response.StatusCode, ErrNotFound
	case response.StatusCode >= 200 && response.StatusCode < 300:
		if out == nil {
			return response.StatusCode, nil
		}
		if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(out); err != nil {
			return response.StatusCode, fmt.Errorf("%w: invalid JSON response", ErrUnavailable)
		}
		return response.StatusCode, nil
	case response.StatusCode >= 400 && response.StatusCode < 500:
		message := errorMessage(response)
		if message == "" {
			message = http.StatusText(response.StatusCode)
		}
		return response.StatusCode, fmt.Errorf("%w: %s", ErrRejected, message)
	default:
		return response.StatusCode, fmt.Errorf("%w: status %d", ErrUnavailable, response.StatusCode)
	}
}

func (c *HTTPClient) endpoint(path string, query url.Values) string {
	target := strings.TrimRight(c.BaseURL, "/") + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	return target
}

func errorMessage(response *http.Response) string {
	var envelope struct {
		Message string `json:"message"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 64<<10)).Decode(&envelope); err != nil {
		return ""
	}
	return envelope.Message
}

func retryableStatus(status int) bool {
	switch status {
	case 0, http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout, http.StatusTooManyRequests:
		return true
	default:
		return false
	}
}

func wait(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return fmt.Errorf("%w: %v", ErrUnavailable, ctx.Err())
	case <-timer.C:
		return nil
	}
}
