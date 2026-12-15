package ratelimit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
)

func TestMemoryLimiterEnforcesWindowAndResets(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	lim := NewMemoryLimiter()
	lim.now = func() time.Time { return now }

	ctx := context.Background()
	d1, err := lim.Allow(ctx, "k1", 2, time.Minute)
	if err != nil || !d1.Allowed || d1.Remaining != 1 {
		t.Fatalf("first allow = %+v, err=%v", d1, err)
	}
	d2, err := lim.Allow(ctx, "k1", 2, time.Minute)
	if err != nil || !d2.Allowed || d2.Remaining != 0 {
		t.Fatalf("second allow = %+v, err=%v", d2, err)
	}
	d3, err := lim.Allow(ctx, "k1", 2, time.Minute)
	if err != nil || d3.Allowed || d3.RetryAfter < time.Second {
		t.Fatalf("third allow should deny: %+v, err=%v", d3, err)
	}

	now = now.Add(time.Minute)
	d4, err := lim.Allow(ctx, "k1", 2, time.Minute)
	if err != nil || !d4.Allowed || d4.Remaining != 1 {
		t.Fatalf("after window reset = %+v, err=%v", d4, err)
	}
}

func TestFiberMiddlewareEnforcesLimit(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	lim := NewMemoryLimiter()
	app.Get("/ping", FiberMiddleware(MiddlewareConfig{
		Limiter: lim,
		KeyFunc: func(c fiber.Ctx) string { return "ip:" + c.IP() },
		Limit:   1,
		Window:  time.Minute,
	}), func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusOK)
	})

	resp1, err := app.Test(httptest.NewRequest(http.MethodGet, "/ping", nil))
	if err != nil || resp1.StatusCode != http.StatusOK {
		t.Fatalf("first request status = %d, err=%v", resp1.StatusCode, err)
	}
	resp2, err := app.Test(httptest.NewRequest(http.MethodGet, "/ping", nil))
	if err != nil || resp2.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("second request status = %d, err=%v", resp2.StatusCode, err)
	}
	if resp2.Header.Get(fiber.HeaderRetryAfter) == "" {
		t.Fatal("expected Retry-After header on 429")
	}
}

func TestFiberMiddlewareSkipSuccessfulRequests(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	lim := NewMemoryLimiter()
	app.Post("/login", FiberMiddleware(MiddlewareConfig{
		Limiter:                lim,
		KeyFunc:                func(c fiber.Ctx) string { return "ip:" + c.IP() },
		Limit:                  2,
		Window:                 time.Minute,
		SkipSuccessfulRequests: true,
	}), func(c fiber.Ctx) error {
		if c.Query("fail") == "1" {
			return c.SendStatus(http.StatusUnauthorized)
		}
		return c.SendStatus(http.StatusOK)
	})

	// Successful requests do not consume budget.
	for i := range 3 {
		resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/login", nil))
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("success %d status = %d, err=%v", i, resp.StatusCode, err)
		}
	}
	// Two failures exhaust the budget.
	for i := range 2 {
		resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/login?fail=1", nil))
		if err != nil || resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("failure %d status = %d, err=%v", i, resp.StatusCode, err)
		}
	}
	// Third request is blocked with 429.
	resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/login?fail=1", nil))
	if err != nil || resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("blocked status = %d, err=%v", resp.StatusCode, err)
	}
}
