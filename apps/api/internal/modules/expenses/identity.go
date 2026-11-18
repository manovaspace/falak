package expenses

import "context"

// Identity is the expenses module's narrow view of identity. Expenses keep a
// plain subject id on every row; display names are resolved through this port
// so expenses never read identity tables. The in-process strategy is
// identity.NewClient; the HTTP strategy is identity.HTTPClient.
type Identity interface {
	DisplayNames(ctx context.Context, subjects []string) (map[string]string, error)
}

// SubjectWriter lets the development seed name its demo subject without
// writing identity tables from the expenses module.
type SubjectWriter interface {
	SetDisplayName(ctx context.Context, subject, name string) error
}
