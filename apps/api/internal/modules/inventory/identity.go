package inventory

import "context"

// Identity is the inventory module's narrow view of identity. Movements store a
// plain operator subject id; operator names come through this port so inventory
// never joins identity tables. The in-process strategy is identity.NewClient;
// the HTTP strategy is identity.HTTPClient.
type Identity interface {
	DisplayName(ctx context.Context, subject string) (string, error)
	DisplayNames(ctx context.Context, subjects []string) (map[string]string, error)
	SubjectsMatching(ctx context.Context, pattern string) ([]string, error)
}
