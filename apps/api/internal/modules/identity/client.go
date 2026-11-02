package identity

import (
	"context"

	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// Client is the in-process strategy of the identity client port. Other modules
// declare the narrow method set they need and receive this type through wiring,
// so moving identity into its own service only replaces the adapter.
type Client struct {
	Store      AccessStore
	Authorizer Checker
}

// NewClient returns the in-process identity client over the identity store.
// Set Authorizer to serve scoped Check calls; the display-name methods work
// without it.
func NewClient(store AccessStore) *Client {
	return &Client{Store: store}
}

// NewAuthorizedClient returns the in-process identity client with a scoped
// checker for the routes that need authorization decisions.
func NewAuthorizedClient(store AccessStore, authorizer Checker) *Client {
	return &Client{Store: store, Authorizer: authorizer}
}

// Check answers one scoped permission question through the in-process
// authorizer.
func (c *Client) Check(ctx context.Context, principal authorization.Principal, permission authorization.Permission, resource authorization.Resource) (authorization.Decision, error) {
	if c.Authorizer == nil {
		return authorization.Decision{Allowed: false, Reason: "no_grant"}, nil
	}
	return c.Authorizer.Check(ctx, principal, permission, resource)
}

// Roles returns the current Fryto roles for one verified Orbit subject.
func (c *Client) Roles(ctx context.Context, subject string) ([]authorization.Role, error) {
	return c.Store.Roles(ctx, subject)
}

// DisplayName returns the self-reported display name, or "" when unset.
func (c *Client) DisplayName(ctx context.Context, subject string) (string, error) {
	return c.Store.DisplayName(ctx, subject)
}

// DisplayNames resolves the names of several subjects. Duplicate and empty
// subjects are asked for once.
func (c *Client) DisplayNames(ctx context.Context, subjects []string) (map[string]string, error) {
	names := make(map[string]string, len(subjects))
	seen := make(map[string]struct{}, len(subjects))
	for _, subject := range subjects {
		if subject == "" {
			continue
		}
		if _, ok := seen[subject]; ok {
			continue
		}
		seen[subject] = struct{}{}
		name, err := c.Store.DisplayName(ctx, subject)
		if err != nil {
			return nil, err
		}
		names[subject] = name
	}
	return names, nil
}

// SetDisplayName stores a subject's display name. It exists for the
// development seed, which otherwise has no way to name demo rows.
func (c *Client) SetDisplayName(ctx context.Context, subject, name string) error {
	return c.Store.SetDisplayName(ctx, subject, name)
}

// SubjectsMatching returns subjects whose display name matches a LIKE pattern.
// Callers escape the pattern before calling.
func (c *Client) SubjectsMatching(ctx context.Context, pattern string) ([]string, error) {
	return c.Store.SubjectsMatching(ctx, pattern)
}
