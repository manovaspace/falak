package config

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	// The demo runtime image is plain alpine without tzdata; embed the database so
	// time.LoadLocation("Asia/Tehran") keeps working in the static binaries.
	_ "time/tzdata"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

// AccessTokenVerifier verifies Orbit access tokens. *orbittoken.RemoteVerifier
// satisfies it, as does the local-dev lazy verifier when JWKS is unreachable
// at boot.
type AccessTokenVerifier interface {
	ParseAccessToken(raw string) (*orbittoken.AccessClaims, error)
}

// lazyRemoteVerifier defers JWKS initialization when Orbit Auth is unreachable
// at boot in local development. Protected routes fail closed until the JWKS
// endpoint becomes reachable, while non-auth routes like /healthz can still serve.
type lazyRemoteVerifier struct {
	jwksURL       string
	cacheLifetime time.Duration

	mu       sync.Mutex
	verifier *orbittoken.RemoteVerifier
}

func (v *lazyRemoteVerifier) ParseAccessToken(raw string) (*orbittoken.AccessClaims, error) {
	v.mu.Lock()
	verifier := v.verifier
	if verifier == nil {
		var err error
		verifier, err = orbittoken.NewRemoteVerifier(v.jwksURL, v.cacheLifetime)
		if err != nil {
			v.mu.Unlock()
			return nil, fmt.Errorf("orbit JWKS unavailable: %w", err)
		}
		v.verifier = verifier
	}
	v.mu.Unlock()
	return verifier.ParseAccessToken(raw)
}

type Config struct {
	DatabaseURL           string
	Port                  string
	AllowedOrigins        []string
	AuthGatewayURL        string
	AuthGRPCAddr          string
	JWTVerifier           AccessTokenVerifier
	S3Endpoint            string
	S3Region              string
	S3Bucket              string
	S3AccessKeyID         string
	S3SecretAccessKey     string
	ExpenseMaxBytes       int64
	CookieSecure          bool
	IdentityMode          string
	IdentityURL           string
	IdentityInternalToken string
	// DefaultOrgID is the organization from DEFAULT_ORG_ID. It is uuid.Nil
	// when unset: there is no built-in default tenant. It is required only
	// while TenancyFallback is on, and by the operator CLIs.
	DefaultOrgID uuid.UUID
	// TenancyFallback maps a token without an org claim to DefaultOrgID. It is
	// off unless TENANCY_FALLBACK=on, and is meant to be temporary.
	TenancyFallback bool
	// TrustPrivateProxies is TRUST_PRIVATE_PROXIES. When true, the client
	// address comes from X-Forwarded-For, but only for a direct peer that is a
	// loopback or private address (the shared Caddy). It is off unless set to
	// true, and must stay off when the API is reachable without that proxy.
	TrustPrivateProxies bool
	// DBMaxOpenConns is DB_MAX_OPEN_CONNS: the open-connection cap of this
	// process's PostgreSQL pool, 1 to 200, default 20.
	DBMaxOpenConns int
	// DBMaxIdleConns is DB_MAX_IDLE_CONNS: idle connections kept in the pool,
	// 0 to DBMaxOpenConns, default 5 capped at DBMaxOpenConns.
	DBMaxIdleConns int
	StaffJWKSURL   string
	StaffIssuer    string
	StaffAudience  string
	// BusTransport is BUS_TRANSPORT: inproc or nats. The provisioning consumer
	// does not start on inproc.
	BusTransport string
	// BusNATSURL is BUS_NATS_URL and is required when BusTransport is nats.
	BusNATSURL string
	// DefaultModules is the parsed DEFAULT_MODULES list an organization gets
	// when auth.org.created provisions it, limited to the modules its plan allows.
	DefaultModules []entitlements.Module
	// DefaultPlan is DEFAULT_PLAN: the plan key a newly provisioned organization
	// is subscribed to. It defaults to pilot and must exist and be active.
	DefaultPlan string
	// TenantURLTemplate is TENANT_URL_TEMPLATE: the URL of one tenant's host with
	// the literal {slug} placeholder, for example
	// https://{slug}.falak.demo.manova.space. Orbit Auth replaces {slug} with the
	// organization's slug. Empty turns the invitation accept link off.
	TenantURLTemplate string
	// GoogleRedirectURI is GOOGLE_REDIRECT_URI: the one fixed auth-host callback
	// Google returns to, for example
	// https://auth.falak.demo.manova.space/api/v1/sso/google/callback. Empty
	// turns Google sign-in off.
	GoogleRedirectURI string
	// DemoLoginAccounts is DEMO_FAST_LOGIN_ACCOUNTS: the demo sign-in account
	// for each role. Nil turns the demo fast sign-in off. It is refused in
	// production.
	DemoLoginAccounts map[string]identity.DemoAccount
	// RateFeedSource is RATE_FEED_SOURCE: tgju (default) or off.
	RateFeedSource string
	// RateFeedInterval is RATE_FEED_INTERVAL: default 30m, minimum 5m.
	RateFeedInterval time.Duration
	// RateFeedTGJUURL is RATE_FEED_TGJU_URL: default https://call1.tgju.org/ajax.json.
	RateFeedTGJUURL string
	// VercelToken, VercelProjectID and VercelTeamID configure automatic
	// per-host domain registration on Vercel when creating a tenant so Vercel
	// issues an HTTP-01 TLS certificate for <slug>.falak.<env>.
	VercelToken     string
	VercelProjectID string
	VercelTeamID    string
	MCPPort         string
	MCPResourceURL  string
	OAuthIssuerURL  string
	RedisAddr       string
}

// Load reads the configuration every deployed process needs.
func Load() (Config, error) {
	return load(true)
}

// LoadWithoutObjectStorage reads the same configuration but does not require
// the S3 settings a process that serves no expense files never uses.
func LoadWithoutObjectStorage() (Config, error) {
	return load(false)
}

func load(requireObjectStorage bool) (Config, error) {
	cfg := Config{
		DatabaseURL:           strings.TrimSpace(os.Getenv("DATABASE_URL")),
		Port:                  strings.TrimSpace(os.Getenv("PORT")),
		AuthGatewayURL:        strings.TrimRight(strings.TrimSpace(os.Getenv("ORBIT_AUTH_GATEWAY_URL")), "/"),
		AuthGRPCAddr:          strings.TrimSpace(os.Getenv("AUTH_GRPC_ADDR")),
		S3Endpoint:            strings.TrimRight(strings.TrimSpace(os.Getenv("S3_ENDPOINT")), "/"),
		S3Region:              strings.TrimSpace(os.Getenv("S3_REGION")),
		S3Bucket:              strings.TrimSpace(os.Getenv("S3_BUCKET")),
		S3AccessKeyID:         strings.TrimSpace(os.Getenv("S3_ACCESS_KEY_ID")),
		S3SecretAccessKey:     strings.TrimSpace(os.Getenv("S3_SECRET_ACCESS_KEY")),
		AllowedOrigins:        splitList(os.Getenv("CORS_ALLOWED_ORIGINS")),
		IdentityMode:          strings.ToLower(strings.TrimSpace(os.Getenv("IDENTITY_MODE"))),
		IdentityURL:           strings.TrimRight(strings.TrimSpace(os.Getenv("IDENTITY_URL")), "/"),
		IdentityInternalToken: strings.TrimSpace(os.Getenv("IDENTITY_INTERNAL_TOKEN")),
	}
	if cfg.IdentityMode == "" {
		cfg.IdentityMode = "inproc"
	}
	if cfg.IdentityMode != "inproc" && cfg.IdentityMode != "http" {
		return Config{}, fmt.Errorf("IDENTITY_MODE must be inproc or http")
	}
	if cfg.IdentityMode == "http" && (cfg.IdentityURL == "" || cfg.IdentityInternalToken == "") {
		return Config{}, fmt.Errorf("IDENTITY_URL and IDENTITY_INTERNAL_TOKEN are required when IDENTITY_MODE=http")
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.Port == "" {
		cfg.Port = "10101"
	}
	port, err := strconv.Atoi(cfg.Port)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("PORT must be an integer between 1 and 65535")
	}
	if cfg.AuthGatewayURL == "" {
		return Config{}, fmt.Errorf("ORBIT_AUTH_GATEWAY_URL is required")
	}
	if requireObjectStorage {
		if isLocalDeployment() && (cfg.S3Endpoint == "" || cfg.S3AccessKeyID == "" || cfg.S3SecretAccessKey == "") {
			// Local dev without S3 credentials: leave S3Endpoint empty so run.go
			// wires a disabled ObjectStore that fails on use instead of at boot.
			cfg.S3Endpoint = ""
		} else if cfg.S3Endpoint == "" || cfg.S3Bucket == "" || cfg.S3AccessKeyID == "" || cfg.S3SecretAccessKey == "" {
			return Config{}, fmt.Errorf("S3_ENDPOINT, S3_BUCKET, S3_ACCESS_KEY_ID, and S3_SECRET_ACCESS_KEY are required")
		}
		if deployment := deploymentEnvironment(); (deployment == "production" || deployment == "prod") && !strings.HasPrefix(strings.ToLower(cfg.S3Endpoint), "https://") {
			return Config{}, fmt.Errorf("S3_ENDPOINT must use HTTPS in production")
		}
	}
	if cfg.S3Region == "" {
		cfg.S3Region = "auto"
	}
	jwksURL := strings.TrimSpace(os.Getenv("ORBIT_JWKS_URL"))
	if jwksURL == "" {
		return Config{}, fmt.Errorf("ORBIT_JWKS_URL is required")
	}
	if deployment := deploymentEnvironment(); (deployment == "production" || deployment == "prod") && !strings.HasPrefix(strings.ToLower(jwksURL), "https://") {
		return Config{}, fmt.Errorf("ORBIT_JWKS_URL must use HTTPS in production")
	}
	verifier, err := orbittoken.NewRemoteVerifier(jwksURL, 5*time.Minute)
	if err != nil {
		if !isLocalDeployment() {
			return Config{}, fmt.Errorf("create Orbit JWT verifier: %w", err)
		}
		slog.Warn("Orbit JWKS unreachable in local mode; protected routes will fail closed until JWKS is reachable", "jwks_url", jwksURL, "error", err)
		cfg.JWTVerifier = &lazyRemoteVerifier{
			jwksURL:       jwksURL,
			cacheLifetime: 5 * time.Minute,
		}
	} else {
		cfg.JWTVerifier = verifier
	}
	cfg.StaffJWKSURL = strings.TrimSpace(os.Getenv("STAFF_JWKS_URL"))
	cfg.StaffIssuer = strings.TrimSpace(os.Getenv("STAFF_ISSUER"))
	cfg.StaffAudience = strings.TrimSpace(os.Getenv("STAFF_AUDIENCE"))
	if cfg.StaffJWKSURL != "" {
		if deployment := strings.ToLower(strings.TrimSpace(os.Getenv("DEPLOYMENT_ENVIRONMENT"))); (deployment == "production" || deployment == "prod") && !strings.HasPrefix(strings.ToLower(cfg.StaffJWKSURL), "https://") {
			return Config{}, fmt.Errorf("STAFF_JWKS_URL must use HTTPS in production")
		}
	}
	cfg.ExpenseMaxBytes = 10 << 20
	// RECEIPT_MAX_BYTES keeps its name: deployed environments already set it.
	if value := strings.TrimSpace(os.Getenv("RECEIPT_MAX_BYTES")); value != "" {
		maxBytes, parseErr := strconv.ParseInt(value, 10, 64)
		if parseErr != nil || maxBytes < 1 || maxBytes > 100<<20 {
			return Config{}, fmt.Errorf("RECEIPT_MAX_BYTES must be between 1 and 104857600")
		}
		cfg.ExpenseMaxBytes = maxBytes
	}
	cookieSecure := strings.ToLower(strings.TrimSpace(os.Getenv("COOKIE_SECURE")))
	cfg.CookieSecure = cookieSecure == "true" || (cookieSecure == "" && (strings.EqualFold(os.Getenv("DEPLOYMENT_ENVIRONMENT"), "production") || strings.EqualFold(os.Getenv("DEPLOYMENT_ENVIRONMENT"), "prod")))
	cfg.DefaultOrgID, err = OrganizationIDFromEnv()
	if err != nil {
		return Config{}, err
	}
	cfg.TenancyFallback, err = TenancyFallbackFromEnv()
	if err != nil {
		return Config{}, err
	}
	if cfg.TenancyFallback && cfg.DefaultOrgID == uuid.Nil {
		return Config{}, fmt.Errorf("TENANCY_FALLBACK=on requires DEFAULT_ORG_ID")
	}
	cfg.TrustPrivateProxies, err = TrustPrivateProxiesFromEnv()
	if err != nil {
		return Config{}, err
	}
	cfg.DBMaxOpenConns, cfg.DBMaxIdleConns, err = DBPoolFromEnv()
	if err != nil {
		return Config{}, err
	}
	cfg.BusTransport, cfg.BusNATSURL, err = BusFromEnv()
	if err != nil {
		return Config{}, err
	}
	cfg.DefaultModules, err = DefaultModulesFromEnv()
	if err != nil {
		return Config{}, err
	}
	cfg.DefaultPlan, err = DefaultPlanFromEnv()
	if err != nil {
		return Config{}, err
	}
	cfg.TenantURLTemplate, err = TenantURLTemplateFromEnv()
	if err != nil {
		return Config{}, err
	}
	cfg.GoogleRedirectURI, err = GoogleRedirectURIFromEnv()
	if err != nil {
		return Config{}, err
	}
	cfg.DemoLoginAccounts, err = DemoLoginAccountsFromEnv()
	if err != nil {
		return Config{}, err
	}
	cfg.RateFeedSource, cfg.RateFeedInterval, cfg.RateFeedTGJUURL, err = RateFeedFromEnv()
	if err != nil {
		return Config{}, err
	}
	cfg.VercelToken, cfg.VercelProjectID, cfg.VercelTeamID, err = VercelFromEnv()
	if err != nil {
		return Config{}, err
	}
	cfg.MCPPort = strings.TrimSpace(os.Getenv("MCP_PORT"))
	if cfg.MCPPort == "" {
		cfg.MCPPort = "10113"
	}
	if mcpPortNum, parseErr := strconv.Atoi(cfg.MCPPort); parseErr != nil || mcpPortNum < 1 || mcpPortNum > 65535 {
		return Config{}, fmt.Errorf("MCP_PORT must be an integer between 1 and 65535")
	}
	cfg.MCPResourceURL = strings.TrimRight(strings.TrimSpace(os.Getenv("MCP_RESOURCE_URL")), "/")
	if cfg.MCPResourceURL == "" {
		cfg.MCPResourceURL = "http://localhost:" + cfg.MCPPort + "/mcp"
	}
	cfg.OAuthIssuerURL = strings.TrimRight(strings.TrimSpace(os.Getenv("OAUTH_ISSUER_URL")), "/")
	if cfg.OAuthIssuerURL == "" {
		cfg.OAuthIssuerURL = "http://localhost:10033"
	}
	cfg.RedisAddr = strings.TrimSpace(os.Getenv("REDIS_ADDR"))
	return cfg, nil
}

// demoRolePattern is the shape of a demo role name in DEMO_FAST_LOGIN_ACCOUNTS.
var demoRolePattern = regexp.MustCompile(`^[a-z][a-z0-9-]{1,23}$`)

// DemoLoginAccountsFromEnv reads DEMO_FAST_LOGIN_ACCOUNTS, a JSON object that
// maps each role to its demo account, for example
// {"owner":{"identifier":"<phone>","password":"<password>"}}. Unset or blank is
// off. It is refused in production, and every error message omits the value,
// because the value holds passwords.
func DemoLoginAccountsFromEnv() (map[string]identity.DemoAccount, error) {
	raw := strings.TrimSpace(os.Getenv("DEMO_FAST_LOGIN_ACCOUNTS"))
	if raw == "" {
		return nil, nil
	}
	if deployment := strings.ToLower(strings.TrimSpace(os.Getenv("DEPLOYMENT_ENVIRONMENT"))); deployment == "production" || deployment == "prod" {
		return nil, fmt.Errorf("DEMO_FAST_LOGIN_ACCOUNTS must not be set in production")
	}
	const shape = "DEMO_FAST_LOGIN_ACCOUNTS must be a JSON object of role to {identifier, password}"
	var parsed map[string]struct {
		Identifier string `json:"identifier"`
		Password   string `json:"password"`
	}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return nil, fmt.Errorf("%s", shape)
	}
	if len(parsed) == 0 {
		return nil, fmt.Errorf("DEMO_FAST_LOGIN_ACCOUNTS must name at least one account")
	}
	roles := make([]string, 0, len(parsed))
	for role := range parsed {
		roles = append(roles, role)
	}
	sort.Strings(roles)
	accounts := make(map[string]identity.DemoAccount, len(parsed))
	for _, role := range roles {
		if !demoRolePattern.MatchString(role) {
			return nil, fmt.Errorf("DEMO_FAST_LOGIN_ACCOUNTS role names must match ^[a-z][a-z0-9-]{1,23}$")
		}
		account := parsed[role]
		identifier := strings.TrimSpace(account.Identifier)
		if identifier == "" || strings.TrimSpace(account.Password) == "" {
			return nil, fmt.Errorf("DEMO_FAST_LOGIN_ACCOUNTS every account needs a non-empty identifier and password")
		}
		accounts[role] = identity.DemoAccount{Identifier: identifier, Password: account.Password}
	}
	return accounts, nil
}

// GoogleRedirectURIFromEnv reads GOOGLE_REDIRECT_URI. Empty is off. A set value
// is an absolute URL with no query, fragment or userinfo, whose path is exactly
// /api/v1/sso/google/callback. It must use https, except on localhost and
// *.localhost hosts when DEPLOYMENT_ENVIRONMENT is local or test. Google accepts
// only exact redirect URIs, so the value is fixed per environment.
func GoogleRedirectURIFromEnv() (string, error) {
	raw := strings.TrimSpace(os.Getenv("GOOGLE_REDIRECT_URI"))
	if raw == "" {
		return "", nil
	}
	const message = "GOOGLE_REDIRECT_URI must be an absolute URL ending in /api/v1/sso/google/callback (https, http only for localhost in local or test deployments)"
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || parsed.Path != "/api/v1/sso/google/callback" || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.User != nil {
		return "", fmt.Errorf("%s", message)
	}
	hostname := strings.ToLower(parsed.Hostname())
	deployment := strings.ToLower(strings.TrimSpace(os.Getenv("DEPLOYMENT_ENVIRONMENT")))
	local := deployment == "local" || deployment == "test"
	switch {
	case parsed.Scheme == "https":
	case parsed.Scheme == "http" && local && (hostname == "localhost" || strings.HasSuffix(hostname, ".localhost")):
	default:
		return "", fmt.Errorf("%s", message)
	}
	return raw, nil
}

// TenantURLTemplateFromEnv reads TENANT_URL_TEMPLATE. Empty is off. A set value
// must contain the {slug} placeholder, use https, or http only for localhost and
// *.localhost hosts, and carry no path, query, fragment or userinfo. A trailing
// slash is removed. Orbit Auth refuses an accept_url whose host is not in its
// allow list, so the value is checked here at start-up as well.
func TenantURLTemplateFromEnv() (string, error) {
	raw := strings.TrimSpace(os.Getenv("TENANT_URL_TEMPLATE"))
	if raw == "" {
		return "", nil
	}
	const message = "TENANT_URL_TEMPLATE must be an https URL with {slug} in its host (http only for localhost)"
	if !strings.Contains(raw, "{slug}") {
		return "", fmt.Errorf("%s", message)
	}
	template := strings.TrimRight(raw, "/")
	// The placeholder is not a valid host character, so the probe fills it in.
	probe, err := url.Parse(strings.ReplaceAll(template, "{slug}", "tenant"))
	if err != nil || probe.Host == "" || probe.Path != "" || probe.RawQuery != "" || probe.Fragment != "" || probe.User != nil {
		return "", fmt.Errorf("%s", message)
	}
	hostname := strings.ToLower(probe.Hostname())
	switch {
	case probe.Scheme == "https":
	case probe.Scheme == "http" && (hostname == "localhost" || strings.HasSuffix(hostname, ".localhost")):
	default:
		return "", fmt.Errorf("%s", message)
	}
	return template, nil
}

// DefaultPlanFromEnv reads DEFAULT_PLAN, the plan key a newly provisioned
// organization is subscribed to. It defaults to pilot. A malformed key is a
// start-up error; whether the plan exists and is active is checked when an
// organization is provisioned.
func DefaultPlanFromEnv() (string, error) {
	raw := strings.TrimSpace(os.Getenv("DEFAULT_PLAN"))
	if raw == "" {
		raw = "pilot"
	}
	key, err := entitlements.ParsePlanKey(raw)
	if err != nil {
		return "", fmt.Errorf("DEFAULT_PLAN: %w", err)
	}
	return key, nil
}

// BusFromEnv reads BUS_TRANSPORT and BUS_NATS_URL. The default is the
// in-process transport, which does not carry events between services and
// therefore leaves provisioning disabled; nats requires its URL.
func BusFromEnv() (string, string, error) {
	transport := strings.ToLower(strings.TrimSpace(os.Getenv("BUS_TRANSPORT")))
	if transport == "" {
		transport = "inproc"
	}
	switch transport {
	case "inproc":
	case "nats":
		if strings.TrimSpace(os.Getenv("BUS_NATS_URL")) == "" {
			return "", "", fmt.Errorf("BUS_NATS_URL is required when BUS_TRANSPORT=nats")
		}
	default:
		return "", "", fmt.Errorf("BUS_TRANSPORT must be inproc or nats")
	}
	return transport, strings.TrimSpace(os.Getenv("BUS_NATS_URL")), nil
}

// DefaultModulesFromEnv reads DEFAULT_MODULES, the comma list of modules a
// newly provisioned organization receives. It defaults to inventory,finance;
// an unknown name is a start-up error so a typo never silently provisions an
// organization with no modules.
func DefaultModulesFromEnv() ([]entitlements.Module, error) {
	raw := strings.TrimSpace(os.Getenv("DEFAULT_MODULES"))
	if raw == "" {
		raw = "inventory,finance"
	}
	parts := splitList(raw)
	if len(parts) == 0 {
		return nil, fmt.Errorf("DEFAULT_MODULES must name at least one module")
	}
	modules := make([]entitlements.Module, 0, len(parts))
	seen := make(map[entitlements.Module]struct{}, len(parts))
	for _, part := range parts {
		module, err := entitlements.ParseModule(part)
		if err != nil {
			return nil, fmt.Errorf("DEFAULT_MODULES: %w", err)
		}
		if _, ok := seen[module]; ok {
			continue
		}
		seen[module] = struct{}{}
		modules = append(modules, module)
	}
	return modules, nil
}

// RequiredOrganizationIDFromEnv reads DEFAULT_ORG_ID for the operator commands
// that act on one organization (seed, assign-role, item-logos). Unset is an
// error: no command assumes a tenant.
func RequiredOrganizationIDFromEnv() (uuid.UUID, error) {
	orgID, err := OrganizationIDFromEnv()
	if err != nil {
		return uuid.Nil, err
	}
	if orgID == uuid.Nil {
		return uuid.Nil, fmt.Errorf("DEFAULT_ORG_ID is required")
	}
	return orgID, nil
}

// OrganizationIDFromEnv reads DEFAULT_ORG_ID. Unset returns uuid.Nil with no
// error; there is no built-in default organization. A set value must be a
// UUID.
func OrganizationIDFromEnv() (uuid.UUID, error) {
	raw := strings.TrimSpace(os.Getenv("DEFAULT_ORG_ID"))
	if raw == "" {
		return uuid.Nil, nil
	}
	orgID, err := uuid.Parse(raw)
	if err != nil || orgID == uuid.Nil {
		return uuid.Nil, fmt.Errorf("DEFAULT_ORG_ID must be a UUID")
	}
	return orgID, nil
}

// TenancyFallbackFromEnv reads TENANCY_FALLBACK. It defaults to off now that
// W01 sends the selected organization and every access token carries an org
// claim; `on` remains available as a temporary escape hatch.
func TenancyFallbackFromEnv() (bool, error) {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("TENANCY_FALLBACK"))) {
	case "", "off", "false", "0":
		return false, nil
	case "on", "true", "1":
		return true, nil
	default:
		return false, fmt.Errorf("TENANCY_FALLBACK must be on or off")
	}
}

// TrustPrivateProxiesFromEnv reads TRUST_PRIVATE_PROXIES. Unset or false is
// off; true turns it on. Any other value is a start-up error.
func TrustPrivateProxiesFromEnv() (bool, error) {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("TRUST_PRIVATE_PROXIES"))) {
	case "", "false":
		return false, nil
	case "true":
		return true, nil
	default:
		return false, fmt.Errorf("TRUST_PRIVATE_PROXIES must be true or false")
	}
}

// DBPoolFromEnv reads DB_MAX_OPEN_CONNS (1 to 200, default 20) and
// DB_MAX_IDLE_CONNS (0 to the open cap, default 5 capped at the open cap).
// Blank counts as unset; any other value that is not an integer in range is a
// start-up error.
func DBPoolFromEnv() (maxOpen, maxIdle int, err error) {
	maxOpen = 20
	if raw := strings.TrimSpace(os.Getenv("DB_MAX_OPEN_CONNS")); raw != "" {
		value, parseErr := strconv.Atoi(raw)
		if parseErr != nil || value < 1 || value > 200 {
			return 0, 0, fmt.Errorf("DB_MAX_OPEN_CONNS must be between 1 and 200")
		}
		maxOpen = value
	}
	maxIdle = min(5, maxOpen)
	if raw := strings.TrimSpace(os.Getenv("DB_MAX_IDLE_CONNS")); raw != "" {
		value, parseErr := strconv.Atoi(raw)
		if parseErr != nil || value < 0 || value > maxOpen {
			return 0, 0, fmt.Errorf("DB_MAX_IDLE_CONNS must be between 0 and DB_MAX_OPEN_CONNS")
		}
		maxIdle = value
	}
	return maxOpen, maxIdle, nil
}

func DatabaseURLFromEnv() (string, error) {
	value := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if value == "" {
		return "", fmt.Errorf("DATABASE_URL is required")
	}
	return value, nil
}

func splitList(value string) []string {
	var result []string
	for _, item := range strings.Split(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			result = append(result, item)
		}
	}
	return result
}

// DeploymentEnvironment returns the normalized DEPLOYMENT_ENVIRONMENT value.
func DeploymentEnvironment() string {
	return deploymentEnvironment()
}

func deploymentEnvironment() string {
	return strings.ToLower(strings.TrimSpace(os.Getenv("DEPLOYMENT_ENVIRONMENT")))
}

func isLocalDeployment() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("DEPLOYMENT_ENVIRONMENT")), "local")
}

// RateFeedFromEnv reads RATE_FEED_SOURCE (tgju or off, default tgju),
// RATE_FEED_INTERVAL (default 30m, minimum 5m), and RATE_FEED_TGJU_URL
// (default https://call1.tgju.org/ajax.json).
func RateFeedFromEnv() (source string, interval time.Duration, tgjuURL string, err error) {
	source = strings.ToLower(strings.TrimSpace(os.Getenv("RATE_FEED_SOURCE")))
	if source == "" {
		source = "tgju"
	}
	if source != "tgju" && source != "off" {
		return "", 0, "", fmt.Errorf("RATE_FEED_SOURCE must be tgju or off")
	}

	interval = 30 * time.Minute
	if raw := strings.TrimSpace(os.Getenv("RATE_FEED_INTERVAL")); raw != "" {
		parsed, parseErr := time.ParseDuration(raw)
		if parseErr != nil || parsed < 5*time.Minute {
			return "", 0, "", fmt.Errorf("RATE_FEED_INTERVAL must be a duration of at least 5m")
		}
		interval = parsed
	}

	tgjuURL = strings.TrimSpace(os.Getenv("RATE_FEED_TGJU_URL"))
	if tgjuURL == "" {
		tgjuURL = "https://call1.tgju.org/ajax.json"
	}
	parsedURL, parseErr := url.Parse(tgjuURL)
	if parseErr != nil || (parsedURL.Scheme != "https" && parsedURL.Scheme != "http") || parsedURL.Host == "" {
		return "", 0, "", fmt.Errorf("RATE_FEED_TGJU_URL must be a valid HTTP or HTTPS URL")
	}
	return source, interval, tgjuURL, nil
}

// VercelFromEnv reads VERCEL_TOKEN, VERCEL_PROJECT_ID and optional VERCEL_TEAM_ID.
// When both VERCEL_TOKEN and VERCEL_PROJECT_ID are empty, automatic domain
// registration is disabled. Setting one without the other is rejected.
func VercelFromEnv() (token, projectID, teamID string, err error) {
	token = strings.TrimSpace(os.Getenv("VERCEL_TOKEN"))
	projectID = strings.TrimSpace(os.Getenv("VERCEL_PROJECT_ID"))
	teamID = strings.TrimSpace(os.Getenv("VERCEL_TEAM_ID"))
	if (token == "") != (projectID == "") {
		return "", "", "", fmt.Errorf("VERCEL_TOKEN and VERCEL_PROJECT_ID must both be set when enabling Vercel domain registration")
	}
	return token, projectID, teamID, nil
}
