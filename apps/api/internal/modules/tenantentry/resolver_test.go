package tenantentry

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
)

const testOrg = "461c9ad2-afef-4f6c-810c-0a828a51c23f"

// gateway is a stand-in for the Orbit gateway's public tenant lookup.
func gateway(t *testing.T, calls *atomic.Int32, handler http.HandlerFunc) *GatewayResolver {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	return NewGatewayResolver(server.URL+"/", nil)
}

func okTenant(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if slug == "" {
		slug = r.URL.Path[len("/api/v1/public/tenants/"):]
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = fmt.Fprintf(w, `{"org_id":%q,"slug":"fryto","name":"Fryto","retired":%t}`, testOrg, slug != "fryto")
}

func TestValidSlug(t *testing.T) {
	for _, slug := range []string{"fryto", "acme-cafe", "a1b", "org-461c9ad2afef"} {
		if !ValidSlug(slug) {
			t.Errorf("ValidSlug(%q) = false", slug)
		}
	}
	for _, slug := range []string{"", "ab", "Fryto", "1abc", "abc-", "ab--cd", "a/b", "../etc", "a b", "فرایتو"} {
		if ValidSlug(slug) {
			t.Errorf("ValidSlug(%q) = true", slug)
		}
	}
}

func TestResolveReturnsTheTenantAndCachesIt(t *testing.T) {
	var calls atomic.Int32
	resolver := gateway(t, &calls, okTenant)

	first, err := resolver.Resolve(context.Background(), " Fryto ")
	if err != nil {
		t.Fatal(err)
	}
	want := Tenant{OrgID: uuid.MustParse(testOrg), Slug: "fryto", Name: "Fryto"}
	if first != want {
		t.Fatalf("tenant = %+v, want %+v", first, want)
	}
	if _, err := resolver.Resolve(context.Background(), "fryto"); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 1 {
		t.Fatalf("gateway calls = %d, want 1 (the second answer comes from the cache)", calls.Load())
	}

	retired, err := resolver.Resolve(context.Background(), "old-name")
	if err != nil || !retired.Retired || retired.Slug != "fryto" {
		t.Fatalf("retired tenant = %+v, %v; want the current slug with Retired", retired, err)
	}
}

func TestResolveCacheExpires(t *testing.T) {
	var calls atomic.Int32
	resolver := gateway(t, &calls, okTenant)
	now := time.Date(2026, 11, 7, 12, 0, 0, 0, time.UTC)
	resolver.now = func() time.Time { return now }

	for i := 0; i < 2; i++ {
		if _, err := resolver.Resolve(context.Background(), "fryto"); err != nil {
			t.Fatal(err)
		}
	}
	now = now.Add(positiveTTL + time.Second)
	if _, err := resolver.Resolve(context.Background(), "fryto"); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatalf("gateway calls = %d, want 2 (one before expiry, one after)", calls.Load())
	}
}

func TestResolveNotFoundIsCachedBrieflyAndMalformedSlugsNeverReachTheGateway(t *testing.T) {
	var calls atomic.Int32
	resolver := gateway(t, &calls, func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":"tenant not found"}`, http.StatusNotFound)
	})
	now := time.Date(2026, 11, 7, 12, 0, 0, 0, time.UTC)
	resolver.now = func() time.Time { return now }

	for i := 0; i < 3; i++ {
		if _, err := resolver.Resolve(context.Background(), "nobody"); !errors.Is(err, ErrTenantNotFound) {
			t.Fatalf("err = %v, want ErrTenantNotFound", err)
		}
	}
	if calls.Load() != 1 {
		t.Fatalf("gateway calls = %d, want 1 (negative answers are cached)", calls.Load())
	}
	now = now.Add(negativeTTL + time.Second)
	if _, err := resolver.Resolve(context.Background(), "nobody"); !errors.Is(err, ErrTenantNotFound) {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatalf("gateway calls = %d, want 2 (a new organization must become reachable within seconds)", calls.Load())
	}

	before := calls.Load()
	for _, slug := range []string{"", "A", "../etc/passwd", "a b", "x--y", "WWW "} {
		if _, err := resolver.Resolve(context.Background(), slug); !errors.Is(err, ErrTenantNotFound) {
			t.Fatalf("Resolve(%q) err = %v, want ErrTenantNotFound", slug, err)
		}
	}
	if calls.Load() != before+1 {
		t.Fatalf("malformed slugs reached the gateway: %d extra calls (only the valid-format %q may)", calls.Load()-before, "www")
	}
}

func TestResolveFailuresAreNotCachedAndHideDetail(t *testing.T) {
	var calls atomic.Int32
	mode := "error"
	resolver := gateway(t, &calls, func(w http.ResponseWriter, r *http.Request) {
		switch mode {
		case "error":
			http.Error(w, "boom", http.StatusBadGateway)
		case "garbage":
			_, _ = w.Write([]byte(`not json`))
		case "bad-org":
			_, _ = w.Write([]byte(`{"org_id":"nope","slug":"fryto","name":"x"}`))
		default:
			okTenant(w, r)
		}
	})

	for _, m := range []string{"error", "garbage", "bad-org"} {
		mode = m
		if _, err := resolver.Resolve(context.Background(), "fryto"); err == nil || errors.Is(err, ErrTenantNotFound) {
			t.Fatalf("mode %s: err = %v, want a plain upstream error", m, err)
		}
	}
	mode = "ok"
	if _, err := resolver.Resolve(context.Background(), "fryto"); err != nil {
		t.Fatalf("recovery after failures: %v (failures must not be cached)", err)
	}
}

func TestResolveCacheIsBounded(t *testing.T) {
	var calls atomic.Int32
	resolver := gateway(t, &calls, okTenant)
	for i := 0; i < maxEntries+10; i++ {
		resolver.store(fmt.Sprintf("slug-%d", i), cacheEntry{missing: true, expires: time.Now().Add(time.Hour)})
	}
	resolver.mu.Lock()
	defer resolver.mu.Unlock()
	if len(resolver.cache) > maxEntries {
		t.Fatalf("cache holds %d entries, want at most %d", len(resolver.cache), maxEntries)
	}
}
