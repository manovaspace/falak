package staff

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultVercelAPIBase = "https://api.vercel.com"

// Stable error codes of a tenant domain registration. The staff API answers
// them as domain.error_code. They never change, so the console can match them.
const (
	domainErrInvalidHost   = "invalid_host"
	domainErrRequestFailed = "vercel_request_failed"
	domainErrConflict      = "vercel_conflict"
	domainErrNotRegistered = "not_registered"
)

// DomainError is a failed Vercel domain call. Code is the error_code that the
// staff API answers with. Detail holds Vercel's answer for the logs only; it
// never reaches a response or an audit row.
type DomainError struct {
	Code   string
	Detail string
}

func (e *DomainError) Error() string {
	return "vercel domain " + e.Code + ": " + e.Detail
}

// DomainProvisioner registers a tenant's public hostname on the edge hosting
// provider so a per-host HTTP-01 TLS certificate is issued automatically.
type DomainProvisioner interface {
	// EnsureTenantDomain attaches host to the project. It is idempotent.
	EnsureTenantDomain(ctx context.Context, host string) error
	// TenantDomainAttached reports whether host is attached to the project.
	TenantDomainAttached(ctx context.Context, host string) (bool, error)
}

// VercelDomainClient registers tenant hostnames on a Vercel project via
// POST /v10/projects/{idOrName}/domains and reads them via
// GET /v9/projects/{idOrName}/domains/{domain}.
type VercelDomainClient struct {
	Token     string
	ProjectID string
	TeamID    string
	BaseURL   string
	Client    *http.Client
}

// EnsureTenantDomain attaches host to the configured Vercel project. A 409 is
// success only when the domain is already attached to this project. Vercel also
// answers 409 when another project owns the domain, and that is a conflict.
func (v VercelDomainClient) EnsureTenantDomain(ctx context.Context, host string) error {
	host = strings.TrimSpace(host)
	if host == "" {
		return fmt.Errorf("vercel domain host is required")
	}
	endpoint, err := v.projectURL("/v10/projects/" + url.PathEscape(v.ProjectID) + "/domains")
	if err != nil {
		return err
	}

	payload, err := json.Marshal(struct {
		Name string `json:"name"`
	}{Name: host})
	if err != nil {
		return fmt.Errorf("marshal vercel domain payload: %w", err)
	}

	resp, err := v.send(ctx, http.MethodPost, endpoint, payload)
	if err != nil {
		return &DomainError{Code: domainErrRequestFailed, Detail: fmt.Sprintf("add %s: %v", host, err)}
	}
	defer func() { _ = resp.Body.Close() }()

	switch resp.StatusCode {
	case http.StatusOK, http.StatusCreated:
		return nil
	case http.StatusConflict:
		attached, err := v.TenantDomainAttached(ctx, host)
		if err != nil {
			return err
		}
		if attached {
			return nil
		}
		return &DomainError{Code: domainErrConflict, Detail: fmt.Sprintf("add %s: assigned to another project", host)}
	default:
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return &DomainError{Code: domainErrRequestFailed, Detail: fmt.Sprintf("add %s: status %d: %s", host, resp.StatusCode, strings.TrimSpace(string(body)))}
	}
}

// TenantDomainAttached reports whether host is attached to the configured
// project. A 404 means not attached.
func (v VercelDomainClient) TenantDomainAttached(ctx context.Context, host string) (bool, error) {
	host = strings.TrimSpace(host)
	if host == "" {
		return false, fmt.Errorf("vercel domain host is required")
	}
	endpoint, err := v.projectURL("/v9/projects/" + url.PathEscape(v.ProjectID) + "/domains/" + url.PathEscape(host))
	if err != nil {
		return false, err
	}
	resp, err := v.send(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return false, &DomainError{Code: domainErrRequestFailed, Detail: fmt.Sprintf("get %s: %v", host, err)}
	}
	defer func() { _ = resp.Body.Close() }()

	switch resp.StatusCode {
	case http.StatusOK:
		return true, nil
	case http.StatusNotFound:
		return false, nil
	default:
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return false, &DomainError{Code: domainErrRequestFailed, Detail: fmt.Sprintf("get %s: status %d: %s", host, resp.StatusCode, strings.TrimSpace(string(body)))}
	}
}

// projectURL builds the API URL of apiPath on the configured base. apiPath is
// the path below the base, with the project id already escaped.
func (v VercelDomainClient) projectURL(apiPath string) (string, error) {
	if strings.TrimSpace(v.Token) == "" || strings.TrimSpace(v.ProjectID) == "" {
		return "", fmt.Errorf("vercel token and project id are required")
	}
	base := strings.TrimRight(strings.TrimSpace(v.BaseURL), "/")
	if base == "" {
		base = defaultVercelAPIBase
	}
	endpoint := base + apiPath
	if teamID := strings.TrimSpace(v.TeamID); teamID != "" {
		endpoint += "?teamId=" + url.QueryEscape(teamID)
	}
	return endpoint, nil
}

// send performs one authenticated call. The caller closes the response body.
func (v VercelDomainClient) send(ctx context.Context, method, endpoint string, payload []byte) (*http.Response, error) {
	var body io.Reader
	if payload != nil {
		body = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, fmt.Errorf("build vercel domain request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+v.Token)
	req.Header.Set("Content-Type", "application/json")

	client := v.Client
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	return client.Do(req)
}

// domainErrorCode maps a registration error to its error_code. Any error that is
// not a DomainError is a request failure.
func domainErrorCode(err error) string {
	var domainErr *DomainError
	if errors.As(err, &domainErr) {
		return domainErr.Code
	}
	return domainErrRequestFailed
}
