package tenantentry

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// ErrTenantNotFound means no organization holds or has held the slug, or the
// slug is not a valid one.
var ErrTenantNotFound = errors.New("tenant not found")

// Tenant is the public answer for one tenant host label.
type Tenant struct {
	OrgID uuid.UUID
	// Slug is the organization's current slug.
	Slug string
	Name string
	// Retired is true when the requested slug is no longer the current one, so
	// the edge can redirect to the current host.
	Retired bool
}

// Resolver maps a tenant host label to its organization.
type Resolver interface {
	Resolve(ctx context.Context, slug string) (Tenant, error)
}

// slugPattern is Orbit Auth's slug format: 3 to 30 lowercase letters, digits and
// hyphens, starting with a letter and ending with a letter or digit. It is
// checked here too so a malformed label never costs an upstream call.
var slugPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{1,28}[a-z0-9]$`)

// ValidSlug reports whether slug has the format of an Orbit Auth slug. It does
// not say the slug exists.
func ValidSlug(slug string) bool {
	return slugPattern.MatchString(slug) && !strings.Contains(slug, "--")
}

const (
	// positiveTTL bounds how long a resolved tenant is reused. A rename takes
	// effect within this time.
	positiveTTL = 30 * time.Second
	// negativeTTL is shorter, so a newly created organization becomes reachable
	// quickly after its host was first tried.
	negativeTTL = 5 * time.Second
	// maxEntries bounds the cache. Beyond it the cache is cleared rather than
	// grown, so a stream of random labels cannot exhaust memory.
	maxEntries = 4096
	maxBody    = 4 << 10
)

// GatewayResolver resolves slugs through the Orbit gateway's public tenant
// lookup and caches answers briefly, positive and negative, so the web edge's
// per-request lookups do not become one gateway call each.
type GatewayResolver struct {
	baseURL string
	client  *http.Client
	now     func() time.Time

	mu    sync.Mutex
	cache map[string]cacheEntry
}

type cacheEntry struct {
	tenant  Tenant
	missing bool
	expires time.Time
}

// NewGatewayResolver builds a resolver over the gateway base URL (the value of
// ORBIT_AUTH_GATEWAY_URL). A nil client gets a short timeout.
func NewGatewayResolver(baseURL string, client *http.Client) *GatewayResolver {
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Second}
	}
	return &GatewayResolver{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  client,
		now:     time.Now,
		cache:   make(map[string]cacheEntry),
	}
}

// Resolve returns the tenant for slug. An invalid slug and an unknown slug are
// the same ErrTenantNotFound; any other failure is returned as an error and is
// not cached, so a gateway outage is retried on the next request.
func (r *GatewayResolver) Resolve(ctx context.Context, slug string) (Tenant, error) {
	slug = strings.ToLower(strings.TrimSpace(slug))
	if !ValidSlug(slug) {
		return Tenant{}, ErrTenantNotFound
	}
	if entry, ok := r.cached(slug); ok {
		if entry.missing {
			return Tenant{}, ErrTenantNotFound
		}
		return entry.tenant, nil
	}

	tenant, err := r.fetch(ctx, slug)
	switch {
	case errors.Is(err, ErrTenantNotFound):
		r.store(slug, cacheEntry{missing: true, expires: r.now().Add(negativeTTL)})
		return Tenant{}, ErrTenantNotFound
	case err != nil:
		return Tenant{}, err
	}
	r.store(slug, cacheEntry{tenant: tenant, expires: r.now().Add(positiveTTL)})
	return tenant, nil
}

func (r *GatewayResolver) cached(slug string) (cacheEntry, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	entry, ok := r.cache[slug]
	if !ok || !r.now().Before(entry.expires) {
		delete(r.cache, slug)
		return cacheEntry{}, false
	}
	return entry, true
}

func (r *GatewayResolver) store(slug string, entry cacheEntry) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.cache) >= maxEntries {
		r.cache = make(map[string]cacheEntry)
	}
	r.cache[slug] = entry
}

func (r *GatewayResolver) fetch(ctx context.Context, slug string) (Tenant, error) {
	endpoint := r.baseURL + "/api/v1/public/tenants/" + url.PathEscape(slug)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Tenant{}, fmt.Errorf("build tenant lookup: %w", err)
	}
	request.Header.Set("Accept", "application/json")
	response, err := r.client.Do(request)
	if err != nil {
		return Tenant{}, fmt.Errorf("tenant lookup: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(response.Body, maxBody))
	if err != nil {
		return Tenant{}, fmt.Errorf("read tenant lookup: %w", err)
	}
	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return Tenant{}, ErrTenantNotFound
	default:
		return Tenant{}, fmt.Errorf("tenant lookup answered %d", response.StatusCode)
	}
	var decoded struct {
		OrgID   string `json:"org_id"`
		Slug    string `json:"slug"`
		Name    string `json:"name"`
		Retired bool   `json:"retired"`
	}
	if err := json.Unmarshal(body, &decoded); err != nil {
		return Tenant{}, fmt.Errorf("decode tenant lookup: %w", err)
	}
	orgID, err := uuid.Parse(decoded.OrgID)
	if err != nil || orgID == uuid.Nil || !ValidSlug(decoded.Slug) {
		return Tenant{}, errors.New("tenant lookup returned an invalid tenant")
	}
	return Tenant{OrgID: orgID, Slug: decoded.Slug, Name: decoded.Name, Retired: decoded.Retired}, nil
}
