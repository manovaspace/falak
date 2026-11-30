package refs

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/observability"
	"github.com/manovaspace/orbit-auth/tenancy"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

const (
	// InternalDescribePath is the split-process HTTP endpoint each module
	// mounts for batch cross-module reference summaries.
	InternalDescribePath = "/internal/refs/describe"
	// OrgIDHeader carries the caller's active organization UUID on internal
	// service-to-service requests.
	OrgIDHeader = "X-Org-ID"
	// CallerSubjectHeader carries the caller's verified Orbit subject so
	// remote describers enforce record and field authorization as the caller.
	CallerSubjectHeader = "X-Caller-Subject"
)

// HTTPClient is the split-process HTTP strategy for Describer. It calls a
// remote module's /internal/refs/describe endpoint using the shared internal
// bearer token while forwarding X-Org-ID and X-Caller-Subject from ctx.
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

// NewHTTPClient returns an HTTP Describer client with a bounded timeout and
// two retries for idempotent reads.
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

// DescribeMany sends one batch request to /internal/refs/describe and returns
// sanitized summaries aligned 1:1 with targetRefs.
func (c *HTTPClient) DescribeMany(ctx context.Context, targetRefs []Ref) ([]Summary, error) {
	if err := ValidateMany(targetRefs); err != nil {
		return nil, err
	}
	if len(targetRefs) == 0 {
		return []Summary{}, nil
	}
	if _, ok := tenancy.OrgFrom(ctx); !ok {
		return nil, tenancy.ErrOrgRequired
	}
	body := struct {
		Refs []Ref `json:"refs"`
	}{Refs: targetRefs}
	var response struct {
		Summaries []Summary `json:"summaries"`
	}
	if err := c.do(ctx, body, &response); err != nil {
		return nil, err
	}
	if len(response.Summaries) != len(targetRefs) {
		return nil, fmt.Errorf("%w: describe returned %d summaries for %d refs", ErrUnavailable, len(response.Summaries), len(targetRefs))
	}
	out := make([]Summary, len(response.Summaries))
	for i, s := range response.Summaries {
		if s.Ref == (Ref{}) {
			s.Ref = targetRefs[i]
		}
		out[i] = SanitizeSummary(s)
	}
	return out, nil
}

func (c *HTTPClient) do(ctx context.Context, body, out any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("%w: encode request: %v", ErrRejected, err)
	}
	attempts := 1 + max(c.Retries, 0)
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
		status, err := c.attempt(ctx, payload, out)
		if err == nil {
			return nil
		}
		lastErr = err
		if !retryableStatus(status) || ctx.Err() != nil {
			return err
		}
	}
	return lastErr
}

func (c *HTTPClient) attempt(ctx context.Context, payload []byte, out any) (int, error) {
	endpoint := strings.TrimRight(c.BaseURL, "/") + InternalDescribePath
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return 0, fmt.Errorf("%w: create request: %v", ErrUnavailable, err)
	}
	request.Header.Set("Authorization", "Bearer "+c.Token)
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Content-Type", "application/json")
	if orgID, ok := tenancy.OrgFrom(ctx); ok {
		request.Header.Set(OrgIDHeader, orgID.String())
	}
	if subject := strings.TrimSpace(middleware.SubjectFromContext(ctx)); subject != "" {
		request.Header.Set(CallerSubjectHeader, subject)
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
		if err := json.NewDecoder(io.LimitReader(response.Body, 4<<20)).Decode(out); err != nil {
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
