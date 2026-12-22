// Package observability adapts Orbit telemetry to Falak's Fiber boundary.
package observability

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	orbit "github.com/manovaspace/orbit-kit/observability"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

type requestIDKey struct{}

// RequestID returns the generated correlation ID carried to downstream adapters.
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

// Middleware bridges W3C trace context and logs only an allowlist of metadata.
// Handlers must use c.Context() when calling database/storage/HTTP adapters.
func Middleware(lifecycle ...context.Context) fiber.Handler {
	return func(c fiber.Ctx) error {
		started := time.Now()
		requestID := uuid.NewString()
		c.Locals("requestId", requestID)
		c.Set("X-Request-ID", requestID)

		// Copy only propagation headers; never attach request bodies, credentials,
		// query strings, literal paths, or arbitrary headers to telemetry.
		carrier := propagation.MapCarrier{
			"traceparent": c.Get("traceparent"),
			"tracestate":  c.Get("tracestate"),
		}
		// Snapshot fasthttp's cancellation channel: its RequestCtx is pooled.
		// Fiber v3's c.Context() is the user context, so the transport's
		// cancellation signal still comes from RequestCtx().
		parent, cancel := context.WithCancel(c.Context())
		stopRequest := context.AfterFunc(cancellationContext{done: c.RequestCtx().Done()}, cancel)
		stopLifecycle := func() bool { return false }
		if len(lifecycle) > 0 {
			stopLifecycle = context.AfterFunc(lifecycle[0], cancel)
		}
		cleanup := func() { stopRequest(); stopLifecycle(); cancel() }
		defer func() {
			// Stream(ctx, reader) owns cleanup after deferred transmission.
			if c.Response().BodyStream() == nil {
				cleanup()
			}
		}()

		ctx := otel.GetTextMapPropagator().Extract(parent, carrier)
		ctx = context.WithValue(ctx, requestIDKey{}, requestID)
		ctx = context.WithValue(ctx, streamCleanupKey{}, cleanup)
		ctx, span := orbit.Tracer().Start(ctx, "HTTP request", trace.WithSpanKind(trace.SpanKindServer))
		defer span.End()
		c.SetContext(ctx)

		err := c.Next()
		var handlerErr error
		if err != nil {
			// Fiber normally renders errors after middleware returns. Render here
			// so logs and spans observe the same status as the client.
			handlerErr = c.App().ErrorHandler(c, err)
			if handlerErr != nil {
				c.Status(fiber.StatusInternalServerError)
			}
		}
		status := c.Response().StatusCode()
		route := c.Route().Path
		if errors.Is(err, fiber.ErrNotFound) {
			route = "unmatched"
		}
		span.SetName(c.Method() + " " + route)
		span.SetAttributes(
			attribute.String("http.request.method", c.Method()),
			attribute.String("http.route", route),
			attribute.Int("http.response.status_code", status),
			attribute.String("correlation_id", requestID),
		)
		level := slog.LevelInfo
		if status >= 500 {
			level = slog.LevelError
			span.SetStatus(codes.Error, "HTTP server error")
		} else if status >= 400 {
			level = slog.LevelWarn
		}
		attrs := []any{
			"correlation_id", requestID, "http.request.method", c.Method(),
			"http.route", route, "http.response.status_code", status,
			"duration_ms", float64(time.Since(started)) / float64(time.Millisecond),
		}
		if status >= 400 {
			var failure *apierr.Failure
			if errors.As(err, &failure) && failure.Code != "" {
				code := string(failure.Code)
				attrs = append(attrs, "error_code", code)
				span.SetAttributes(attribute.String("error.code", code))
			}
		}
		orbit.Logger().Log(c.Context(), level, "HTTP request completed", attrs...)
		return handlerErr
	}
}

// cancellationContext retains the cancellation signal without retaining a pooled RequestCtx.
type cancellationContext struct{ done <-chan struct{} }

func (c cancellationContext) Deadline() (time.Time, bool) { return time.Time{}, false }
func (c cancellationContext) Done() <-chan struct{}       { return c.done }
func (c cancellationContext) Err() error {
	select {
	case <-c.done:
		return context.Canceled
	default:
		return nil
	}
}
func (c cancellationContext) Value(any) any { return nil }

type contextStream struct {
	io.Reader
	cleanup func()
}

func (s *contextStream) Close() error {
	defer s.cleanup()
	if closer, ok := s.Reader.(io.Closer); ok {
		return closer.Close()
	}
	return nil
}

type streamCleanupKey struct{}

// Stream keeps request cancellation forwarding alive through deferred transmission.
// The server closes the wrapper and its reader on completion or disconnect.
func Stream(ctx context.Context, reader io.Reader) io.ReadCloser {
	cleanup, _ := ctx.Value(streamCleanupKey{}).(func())
	if cleanup == nil {
		cleanup = func() {}
	}
	return &contextStream{Reader: reader, cleanup: cleanup}
}
