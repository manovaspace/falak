package ratelimit

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/redis/go-redis/v9"
)

// Decision describes whether a request is allowed inside its rate-limit window.
type Decision struct {
	Allowed    bool
	Remaining  int
	RetryAfter time.Duration
}

// Limiter bounds per-key request volume across fixed windows.
type Limiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (Decision, error)
}

// PeekLimiter checks whether a key is currently within its rate limit without
// incrementing its counter. Used when SkipSuccessfulRequests is enabled.
type PeekLimiter interface {
	Peek(ctx context.Context, key string, limit int, window time.Duration) (Decision, error)
}

// MemoryLimiter enforces in-process fixed-window rate limits for tests and
// single-instance deployments without Redis.
type MemoryLimiter struct {
	mu      sync.Mutex
	now     func() time.Time
	buckets map[string]memoryBucket
}

type memoryBucket struct {
	count   int
	resetAt time.Time
}

// NewMemoryLimiter builds an in-memory fixed-window rate limiter.
func NewMemoryLimiter() *MemoryLimiter {
	return &MemoryLimiter{
		now:     time.Now,
		buckets: make(map[string]memoryBucket),
	}
}

// Allow checks and increments the bucket for key.
func (l *MemoryLimiter) Allow(_ context.Context, key string, limit int, window time.Duration) (Decision, error) {
	if limit <= 0 || window <= 0 {
		return Decision{Allowed: true, Remaining: limit}, nil
	}
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.buckets) > 4096 {
		for k, b := range l.buckets {
			if !now.Before(b.resetAt) {
				delete(l.buckets, k)
			}
		}
	}

	b, ok := l.buckets[key]
	if !ok || !now.Before(b.resetAt) {
		l.buckets[key] = memoryBucket{count: 1, resetAt: now.Add(window)}
		return Decision{Allowed: true, Remaining: max(0, limit-1)}, nil
	}
	if b.count >= limit {
		retry := b.resetAt.Sub(now)
		if retry < time.Second {
			retry = time.Second
		}
		return Decision{Allowed: false, Remaining: 0, RetryAfter: retry}, nil
	}
	b.count++
	l.buckets[key] = b
	return Decision{Allowed: true, Remaining: max(0, limit-b.count)}, nil
}

// Peek reports whether key is currently under limit without incrementing it.
func (l *MemoryLimiter) Peek(_ context.Context, key string, limit int, window time.Duration) (Decision, error) {
	if limit <= 0 || window <= 0 {
		return Decision{Allowed: true, Remaining: limit}, nil
	}
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()

	b, ok := l.buckets[key]
	if !ok || !now.Before(b.resetAt) {
		return Decision{Allowed: true, Remaining: limit}, nil
	}
	if b.count >= limit {
		retry := b.resetAt.Sub(now)
		if retry < time.Second {
			retry = time.Second
		}
		return Decision{Allowed: false, Remaining: 0, RetryAfter: retry}, nil
	}
	return Decision{Allowed: true, Remaining: max(0, limit-b.count)}, nil
}

// RedisLimiter enforces shared Redis-backed fixed-window rate limits.
type RedisLimiter struct {
	client *redis.Client
	prefix string
}

var redisWindowScript = redis.NewScript(`
local current = redis.call("INCR", KEYS[1])
if current == 1 then
  redis.call("PEXPIRE", KEYS[1], ARGV[1])
end
local ttl = redis.call("PTTL", KEYS[1])
return {current, ttl}
`)

// NewRedisLimiter creates a Redis rate limiter targeting addr.
// Optional prefix overrides the default "falak:rl:" key namespace.
func NewRedisLimiter(addr string, prefix ...string) *RedisLimiter {
	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		DialTimeout:  2 * time.Second,
		ReadTimeout:  2 * time.Second,
		WriteTimeout: 2 * time.Second,
	})
	ns := "falak:rl:"
	if len(prefix) > 0 && strings.TrimSpace(prefix[0]) != "" {
		ns = strings.TrimSpace(prefix[0])
	}
	return &RedisLimiter{client: client, prefix: ns}
}

// Close closes the underlying Redis connection pool.
func (l *RedisLimiter) Close() error {
	if l == nil || l.client == nil {
		return nil
	}
	return l.client.Close()
}

// Allow increments the Redis counter atomically and returns the remaining budget.
func (l *RedisLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (Decision, error) {
	if limit <= 0 || window <= 0 {
		return Decision{Allowed: true, Remaining: limit}, nil
	}
	res, err := redisWindowScript.Run(ctx, l.client, []string{l.prefix + key}, window.Milliseconds()).Result()
	if err != nil {
		return Decision{}, err
	}
	vals, ok := res.([]any)
	if !ok || len(vals) != 2 {
		return Decision{Allowed: true}, nil
	}
	count, _ := vals[0].(int64)
	ttlMS, _ := vals[1].(int64)
	if count > int64(limit) {
		retry := time.Duration(ttlMS) * time.Millisecond
		if retry < time.Second {
			retry = time.Second
		}
		return Decision{Allowed: false, Remaining: 0, RetryAfter: retry}, nil
	}
	return Decision{Allowed: true, Remaining: max(0, limit-int(count))}, nil
}

var redisPeekScript = redis.NewScript(`
local current = tonumber(redis.call("GET", KEYS[1]) or "0")
local ttl = redis.call("PTTL", KEYS[1])
return {current, ttl}
`)

// Peek reports whether key is currently under limit without incrementing it.
func (l *RedisLimiter) Peek(ctx context.Context, key string, limit int, window time.Duration) (Decision, error) {
	if limit <= 0 || window <= 0 {
		return Decision{Allowed: true, Remaining: limit}, nil
	}
	res, err := redisPeekScript.Run(ctx, l.client, []string{l.prefix + key}).Result()
	if err != nil {
		return Decision{}, err
	}
	vals, ok := res.([]any)
	if !ok || len(vals) != 2 {
		return Decision{Allowed: true}, nil
	}
	count, _ := vals[0].(int64)
	ttlMS, _ := vals[1].(int64)
	if count >= int64(limit) {
		retry := time.Duration(ttlMS) * time.Millisecond
		if retry < time.Second {
			retry = time.Second
		}
		return Decision{Allowed: false, Remaining: 0, RetryAfter: retry}, nil
	}
	return Decision{Allowed: true, Remaining: max(0, limit-int(count))}, nil
}

// MiddlewareConfig configures FiberMiddleware for HTTP controllers.
type MiddlewareConfig struct {
	Limiter                Limiter
	KeyFunc                func(fiber.Ctx) string
	Limit                  int
	Window                 time.Duration
	Message                string
	SkipSuccessfulRequests bool
}

// FiberMiddleware enforces a shared Limiter on HTTP routes and responds with
// 429 rate_limited + Retry-After when the budget is exceeded.
func FiberMiddleware(cfg MiddlewareConfig) fiber.Handler {
	msg := strings.TrimSpace(cfg.Message)
	if msg == "" {
		msg = "too many requests; try again later"
	}
	return func(c fiber.Ctx) error {
		if cfg.Limiter == nil || cfg.KeyFunc == nil || cfg.Limit <= 0 || cfg.Window <= 0 {
			return c.Next()
		}
		key := strings.TrimSpace(cfg.KeyFunc(c))
		if key == "" {
			return c.Next()
		}
		if cfg.SkipSuccessfulRequests {
			if peeker, ok := cfg.Limiter.(PeekLimiter); ok {
				dec, err := peeker.Peek(c.Context(), key, cfg.Limit, cfg.Window)
				if err == nil && !dec.Allowed {
					c.Set(fiber.HeaderRetryAfter, strconv.Itoa(int(dec.RetryAfter.Seconds())))
					return apierr.New(fiber.StatusTooManyRequests, apierr.RateLimited, msg)
				}
			}
			err := c.Next()
			if err != nil || c.Response().StatusCode() >= fiber.StatusBadRequest {
				_, _ = cfg.Limiter.Allow(c.Context(), key, cfg.Limit, cfg.Window)
			}
			return err
		}
		dec, err := cfg.Limiter.Allow(c.Context(), key, cfg.Limit, cfg.Window)
		if err == nil && !dec.Allowed {
			c.Set(fiber.HeaderRetryAfter, strconv.Itoa(int(dec.RetryAfter.Seconds())))
			return apierr.New(fiber.StatusTooManyRequests, apierr.RateLimited, msg)
		}
		return c.Next()
	}
}
