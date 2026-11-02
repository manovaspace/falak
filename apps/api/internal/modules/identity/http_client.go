package identity

import (
	"context"
	"errors"
	"net/http"

	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// ErrNotImplemented is returned by the HTTP strategy until the identity service
// exposes its internal HTTP surface. The in-process strategy is the only one
// wired today; this type exists so the port has both strategies named.
var ErrNotImplemented = errors.New("identity HTTP client is not implemented yet")

// HTTPClient is the placeholder HTTP strategy of the identity client port. It
// holds the configuration the next step needs but performs no request; building
// the identity HTTP server and this client's request/response mapping is the
// next delivery, not this one.
type HTTPClient struct {
	BaseURL string
	Client  *http.Client
}

// Roles is the HTTP strategy stub.
func (c *HTTPClient) Roles(context.Context, string) ([]authorization.Role, error) {
	return nil, ErrNotImplemented
}

// DisplayName is the HTTP strategy stub.
func (c *HTTPClient) DisplayName(context.Context, string) (string, error) {
	return "", ErrNotImplemented
}

// DisplayNames is the HTTP strategy stub.
func (c *HTTPClient) DisplayNames(context.Context, []string) (map[string]string, error) {
	return nil, ErrNotImplemented
}

// SetDisplayName is the HTTP strategy stub.
func (c *HTTPClient) SetDisplayName(context.Context, string, string) error {
	return ErrNotImplemented
}

// SubjectsMatching is the HTTP strategy stub.
func (c *HTTPClient) SubjectsMatching(context.Context, string) ([]string, error) {
	return nil, ErrNotImplemented
}
