package receipts

import "context"

// Identity is the receipts module's narrow view of identity. Receipts keep a
// plain subject id on every row; display names are resolved through this port
// so receipts never read identity tables. The in-process strategy is
// identity.NewClient; the HTTP strategy is identity.HTTPClient.
type Identity interface {
	DisplayNames(ctx context.Context, subjects []string) (map[string]string, error)
}

// SubjectWriter lets the development seed name its demo subject without
// writing identity tables from the receipts module.
type SubjectWriter interface {
	SetDisplayName(ctx context.Context, subject, name string) error
}
