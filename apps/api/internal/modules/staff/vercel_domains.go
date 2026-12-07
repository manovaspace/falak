package staff

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultVercelAPIBase = "https://api.vercel.com"

// DomainProvisioner registers a tenant's public hostname on the edge hosting
// provider so a per-host HTTP-01 TLS certificate is issued automatically.
type DomainProvisioner interface {
	EnsureTenantDomain(ctx context.Context, host string) error
}

// VercelDomainClient registers tenant hostnames on a Vercel project via
// POST /v10/projects/{idOrName}/domains.
type VercelDomainClient struct {
	Token     string
	ProjectID string
	TeamID    string
	BaseURL   string
	Client    *http.Client
}

// EnsureTenantDomain attaches host to the configured Vercel project. A 409
// response (domain already attached) is treated as idempotent success.
func (v VercelDomainClient) EnsureTenantDomain(ctx context.Context, host string) error {
	host = strings.TrimSpace(host)
	if host == "" {
		return fmt.Errorf("vercel domain host is required")
	}
	if strings.TrimSpace(v.Token) == "" || strings.TrimSpace(v.ProjectID) == "" {
		return fmt.Errorf("vercel token and project id are required")
	}
	base := strings.TrimRight(strings.TrimSpace(v.BaseURL), "/")
	if base == "" {
		base = defaultVercelAPIBase
	}
	endpoint := fmt.Sprintf("%s/v10/projects/%s/domains", base, url.PathEscape(v.ProjectID))
	if teamID := strings.TrimSpace(v.TeamID); teamID != "" {
		endpoint += "?teamId=" + url.QueryEscape(teamID)
	}

	payload, err := json.Marshal(struct {
		Name string `json:"name"`
	}{Name: host})
	if err != nil {
		return fmt.Errorf("marshal vercel domain payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build vercel domain request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+v.Token)
	req.Header.Set("Content-Type", "application/json")

	client := v.Client
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("vercel add domain %s: %w", host, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated || resp.StatusCode == http.StatusConflict {
		return nil
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	return fmt.Errorf("vercel add domain %s: status %d: %s", host, resp.StatusCode, strings.TrimSpace(string(body)))
}
