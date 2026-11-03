package middleware

import "context"

// subjectKey carries the verified Orbit subject on the request context. Only
// the opaque subject identifier is stored; never an email, token or profile.
type subjectKey struct{}

// WithSubject returns ctx carrying the authenticated subject. An empty subject
// leaves the context unchanged.
func WithSubject(ctx context.Context, subject string) context.Context {
	if subject == "" {
		return ctx
	}
	return context.WithValue(ctx, subjectKey{}, subject)
}

// SubjectFromContext returns the authenticated subject, or "" when the request
// has not passed authentication.
func SubjectFromContext(ctx context.Context) string {
	subject, _ := ctx.Value(subjectKey{}).(string)
	return subject
}
