// Package gateway sends the Falak API's calls to the Orbit Auth gateway. Every
// module that calls the gateway uses Request, so the client IP, trace and
// request headers are the same for sign-in, invitations, members and staff.
package gateway

import (
	"bytes"
	"fmt"
	"net/http"
	"net/netip"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/platform/observability"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

// Request sends one call to the gateway. An empty authorization value sends no
// Authorization header. The body is sent as JSON.
func Request(c fiber.Ctx, client *http.Client, gatewayURL, method, path string, body []byte, authorization string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(c.Context(), method, gatewayURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create Orbit Auth request: %w", err)
	}
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	// The gateway buckets auth classes per client IP. Without this header every
	// Falak user shares the API container's bucket. c.IP() already applies
	// TRUST_PRIVATE_PROXIES (internal/app/router.go): it reads the client address
	// from X-Forwarded-For only for loopback and private peers, and Caddy
	// overwrites that header. The gateway believes this value only when Falak's
	// address is in its RATE_LIMIT_TRUSTED_PROXIES. The incoming chain is not
	// copied, so a client cannot add hops, and a non-IP value is left unset.
	if ip := c.IP(); ip != "" {
		if _, err := netip.ParseAddr(ip); err == nil {
			req.Header.Set(fiber.HeaderXForwardedFor, ip)
		}
	}
	if authorization != "" {
		req.Header.Set(fiber.HeaderAuthorization, authorization)
	}
	otel.GetTextMapPropagator().Inject(c.Context(), propagation.HeaderCarrier(req.Header))
	if requestID := observability.RequestID(c.Context()); requestID != "" {
		req.Header.Set("X-Request-ID", requestID)
	}
	return client.Do(req)
}
