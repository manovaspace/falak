package identity

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v3"
)

// forwardedForGateway is a fake Orbit Auth gateway that records the
// X-Forwarded-For values of every request it receives.
type forwardedForGateway struct {
	server *httptest.Server
	mu     sync.Mutex
	seen   [][]string
}

func newForwardedForGateway(t *testing.T) *forwardedForGateway {
	t.Helper()
	gateway := &forwardedForGateway{}
	gateway.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gateway.mu.Lock()
		gateway.seen = append(gateway.seen, r.Header.Values(fiber.HeaderXForwardedFor))
		gateway.mu.Unlock()
		w.Header().Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"error":"invalid credentials"}`)
	}))
	t.Cleanup(gateway.server.Close)
	return gateway
}

// lastForwardedFor returns the X-Forwarded-For values of the most recent request.
func (g *forwardedForGateway) lastForwardedFor(t *testing.T) []string {
	t.Helper()
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.seen) == 0 {
		t.Fatal("gateway received no request")
	}
	return g.seen[len(g.seen)-1]
}

func assertForwardedFor(t *testing.T, got []string, want string) {
	t.Helper()
	if len(got) != 1 || got[0] != want {
		t.Fatalf("gateway X-Forwarded-For = %q, want exactly [%q]", got, want)
	}
}

const forwardedForLoginBody = `{"identifier":"ali@example.com","password":"x"}`

func TestGatewayReceivesResolvedClientIP(t *testing.T) {
	t.Run("in-memory peer is the client address", func(t *testing.T) {
		gateway := newForwardedForGateway(t)
		app := limitApp(t, gateway.server.URL, AuthLimits{}, false)
		postLimited(t, app, "/api/v1/auth/login", forwardedForLoginBody, nil)
		// app.Test uses a 0.0.0.0 peer and TRUST_PRIVATE_PROXIES is off.
		assertForwardedFor(t, gateway.lastForwardedFor(t), "0.0.0.0")
	})

	t.Run("client header is not forwarded when peer is not trusted", func(t *testing.T) {
		gateway := newForwardedForGateway(t)
		app := limitApp(t, gateway.server.URL, AuthLimits{}, false)
		postLimited(t, app, "/api/v1/auth/login", forwardedForLoginBody, map[string]string{
			fiber.HeaderXForwardedFor: "6.6.6.6",
		})
		assertForwardedFor(t, gateway.lastForwardedFor(t), "0.0.0.0")
	})

	t.Run("trusted peer forwards one resolved client address", func(t *testing.T) {
		gateway := newForwardedForGateway(t)
		baseURL := loopbackServer(t, limitApp(t, gateway.server.URL, AuthLimits{}, true))
		postOverHTTP(t, baseURL, "/api/v1/auth/login", forwardedForLoginBody, "203.0.113.10")
		// The raw chain is not appended: exactly the resolved client address.
		assertForwardedFor(t, gateway.lastForwardedFor(t), "203.0.113.10")
	})
}
