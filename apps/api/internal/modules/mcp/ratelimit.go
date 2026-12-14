package mcp

import (
	"context"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// RateLimitDecision describes whether a request is allowed inside its window.
type RateLimitDecision struct {
	Allowed    bool
	Remaining  int
	RetryAfter time.Duration
}

// RateLimiter bounds per-key request volume across fixed windows.
type RateLimiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (RateLimitDecision, error)
}

// MemoryRateLimiter enforces in-process fixed-window rate limits for tests and
// deployments without Redis.
type MemoryRateLimiter struct {
	mu      sync.Mutex
	now     func() time.Time
	buckets map[string]memoryBucket
}

type memoryBucket struct {
	count   int
	resetAt time.Time
}

// NewMemoryRateLimiter builds an in-memory fixed-window limiter.
func NewMemoryRateLimiter() *MemoryRateLimiter {
	return &MemoryRateLimiter{
		now:     time.Now,
		buckets: make(map[string]memoryBucket),
	}
}

// Allow checks and increments the bucket for key.
func (l *MemoryRateLimiter) Allow(_ context.Context, key string, limit int, window time.Duration) (RateLimitDecision, error) {
	if limit <= 0 || window <= 0 {
		return RateLimitDecision{Allowed: true, Remaining: limit}, nil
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
		return RateLimitDecision{Allowed: true, Remaining: max(0, limit-1)}, nil
	}
	if b.count >= limit {
		retry := b.resetAt.Sub(now)
		if retry < time.Second {
			retry = time.Second
		}
		return RateLimitDecision{Allowed: false, Remaining: 0, RetryAfter: retry}, nil
	}
	b.count++
	l.buckets[key] = b
	return RateLimitDecision{Allowed: true, Remaining: max(0, limit-b.count)}, nil
}

// RedisRateLimiter enforces shared Redis-backed fixed-window rate limits.
type RedisRateLimiter struct {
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

// NewRedisRateLimiter creates a Redis rate limiter targeting addr.
func NewRedisRateLimiter(addr string) *RedisRateLimiter {
	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		DialTimeout:  2 * time.Second,
		ReadTimeout:  2 * time.Second,
		WriteTimeout: 2 * time.Second,
	})
	return &RedisRateLimiter{client: client, prefix: "falak:mcp:rl:"}
}

// Close closes the underlying Redis connection pool.
func (l *RedisRateLimiter) Close() error {
	if l == nil || l.client == nil {
		return nil
	}
	return l.client.Close()
}

// Allow increments the Redis counter atomically and returns the remaining budget.
func (l *RedisRateLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (RateLimitDecision, error) {
	if limit <= 0 || window <= 0 {
		return RateLimitDecision{Allowed: true, Remaining: limit}, nil
	}
	res, err := redisWindowScript.Run(ctx, l.client, []string{l.prefix + key}, window.Milliseconds()).Result()
	if err != nil {
		return RateLimitDecision{}, err
	}
	vals, ok := res.([]any)
	if !ok || len(vals) != 2 {
		return RateLimitDecision{Allowed: true}, nil
	}
	count, _ := vals[0].(int64)
	ttlMS, _ := vals[1].(int64)
	if count > int64(limit) {
		retry := time.Duration(ttlMS) * time.Millisecond
		if retry < time.Second {
			retry = time.Second
		}
		return RateLimitDecision{Allowed: false, Remaining: 0, RetryAfter: retry}, nil
	}
	return RateLimitDecision{Allowed: true, Remaining: max(0, limit-int(count))}, nil
}
