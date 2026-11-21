package observability

import (
	"context"
	"log/slog"
	"sync"

	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbit "github.com/manovaspace/orbit-kit/observability"
)

var registerContextAttrsOnce sync.Once

// RequestAttrs contributes the tenant and authenticated caller to every log
// line and, through AnnotateSpan, to the active span. It returns nothing when
// the context carries no organization or subject, so log lines outside a
// request stay unchanged.
func RequestAttrs(ctx context.Context) []slog.Attr {
	attrs := tenancy.LogAttrs(ctx)
	if subject := middleware.SubjectFromContext(ctx); subject != "" {
		attrs = append(attrs, slog.String("subject", subject))
	}
	return attrs
}

// RegisterContextAttrs installs RequestAttrs once per process. It is called
// after the observability logger is configured in app.Run, which every cmd
// entrypoint uses.
func RegisterContextAttrs() {
	registerContextAttrsOnce.Do(func() {
		orbit.RegisterContextAttrs(RequestAttrs)
	})
}
