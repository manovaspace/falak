package staff

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrNoToken          = errors.New("authentication required")
	ErrInvalidToken     = errors.New("invalid or expired staff token")
	ErrTenantToken      = errors.New("tenant tokens are not allowed on staff routes")
	ErrStaffRoleMissing = errors.New("forbidden: staff role required")
	ErrWrongAudience    = errors.New("invalid token audience")
	ErrWrongIssuer      = errors.New("invalid token issuer")
	// ErrStaffAuthNotConfigured means the staff issuer or audience is empty.
	// Staff tokens are refused until both are set, so no token is accepted
	// without the issuer and audience checks.
	ErrStaffAuthNotConfigured = errors.New("staff issuer and audience must be configured")
)

type RealmAccess struct {
	Roles []string `json:"roles"`
}

// StaffClaims represents Keycloak staff token claims and guards against Orbit tenant tokens.
type StaffClaims struct {
	jwt.RegisteredClaims
	RealmAccess RealmAccess `json:"realm_access"`
	Roles       []string    `json:"roles"`
	Org         string      `json:"org"` // present in Orbit tenant tokens
	AMR         []string    `json:"amr"`
	ACR         string      `json:"acr"`
}

// HasMFA reports whether the Keycloak token carries an MFA authentication method
// (amr: otp, totp, mfa, hwk, swk) or MFA-level acr.
func (c *StaffClaims) HasMFA() bool {
	for _, m := range c.AMR {
		switch strings.ToLower(strings.TrimSpace(m)) {
		case "otp", "totp", "mfa", "hwk", "swk":
			return true
		}
	}
	acr := strings.ToLower(strings.TrimSpace(c.ACR))
	return acr == "mfa" || acr == "2fa" || acr == "aal2" || acr == "aal3"
}

func (c *StaffClaims) HasStaffRole() bool {
	for _, r := range c.RealmAccess.Roles {
		if r == "staff" {
			return true
		}
	}
	for _, r := range c.Roles {
		if r == "staff" {
			return true
		}
	}
	return false
}

// TokenVerifier defines the interface for validating staff JWTs.
type TokenVerifier interface {
	VerifyToken(tokenString string) (*StaffClaims, error)
}

// StaticKeyVerifier validates tokens against an in-memory RSA public key (ideal for tests and dev tokens).
type StaticKeyVerifier struct {
	Key *rsa.PublicKey
}

func (v *StaticKeyVerifier) VerifyToken(tokenString string) (*StaffClaims, error) {
	if v.Key == nil {
		return nil, errors.New("static key verifier has no public key")
	}
	claims := &StaffClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return v.Key, nil
	}, jwt.WithExpirationRequired(), jwt.WithValidMethods([]string{"RS256", "RS384", "RS512"}))
	if err != nil || !token.Valid {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

// jwkKey represents one key inside a standard JWKS response.
type jwkKey struct {
	Kid string `json:"kid"`
	Kty string `json:"kty"`
	Alg string `json:"alg"`
	N   string `json:"n"`
	E   string `json:"e"`
}

type jwksDocument struct {
	Keys []jwkKey `json:"keys"`
}

// RemoteJWKSVerifier fetches and caches RSA public keys from a remote JWKS URL.
type RemoteJWKSVerifier struct {
	url      string
	client   *http.Client
	ttl      time.Duration
	mu       sync.RWMutex
	keys     map[string]*rsa.PublicKey
	cachedAt time.Time
}

func NewRemoteJWKSVerifier(jwksURL string, ttl time.Duration) *RemoteJWKSVerifier {
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	return &RemoteJWKSVerifier{
		url:    jwksURL,
		client: &http.Client{Timeout: 10 * time.Second},
		ttl:    ttl,
		keys:   make(map[string]*rsa.PublicKey),
	}
}

func (v *RemoteJWKSVerifier) parseJWK(k jwkKey) (*rsa.PublicKey, error) {
	if k.Kty != "RSA" {
		return nil, fmt.Errorf("unsupported key type: %s", k.Kty)
	}
	nBytes, err := base64.RawURLEncoding.DecodeString(k.N)
	if err != nil {
		return nil, fmt.Errorf("decode modulus: %w", err)
	}
	eBytes, err := base64.RawURLEncoding.DecodeString(k.E)
	if err != nil {
		return nil, fmt.Errorf("decode exponent: %w", err)
	}
	eInt := 0
	for _, b := range eBytes {
		eInt = (eInt << 8) | int(b)
	}
	return &rsa.PublicKey{
		N: new(big.Int).SetBytes(nBytes),
		E: eInt,
	}, nil
}

func (v *RemoteJWKSVerifier) refreshKeys() error {
	req, err := http.NewRequest(http.MethodGet, v.url, nil)
	if err != nil {
		return err
	}
	resp, err := v.client.Do(req)
	if err != nil {
		return fmt.Errorf("fetch JWKS: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("JWKS endpoint returned status %d", resp.StatusCode)
	}
	var doc jwksDocument
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return fmt.Errorf("decode JWKS document: %w", err)
	}
	newKeys := make(map[string]*rsa.PublicKey, len(doc.Keys))
	for _, k := range doc.Keys {
		pk, err := v.parseJWK(k)
		if err == nil {
			newKeys[k.Kid] = pk
		}
	}
	v.mu.Lock()
	v.keys = newKeys
	v.cachedAt = time.Now()
	v.mu.Unlock()
	return nil
}

func (v *RemoteJWKSVerifier) VerifyToken(tokenString string) (*StaffClaims, error) {
	v.mu.RLock()
	needRefresh := len(v.keys) == 0 || time.Since(v.cachedAt) > v.ttl
	v.mu.RUnlock()

	if needRefresh {
		if err := v.refreshKeys(); err != nil && len(v.keys) == 0 {
			return nil, fmt.Errorf("refresh staff keys: %w", err)
		}
	}

	claims := &StaffClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		kid, _ := token.Header["kid"].(string)
		v.mu.RLock()
		key, ok := v.keys[kid]
		v.mu.RUnlock()
		if !ok {
			// Try one refresh if kid was not found
			if err := v.refreshKeys(); err == nil {
				v.mu.RLock()
				key, ok = v.keys[kid]
				v.mu.RUnlock()
			}
		}
		if !ok || key == nil {
			return nil, fmt.Errorf("unknown key ID %q", kid)
		}
		return key, nil
	}, jwt.WithExpirationRequired())
	if err != nil || !token.Valid {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

// StaffAuthenticator checks token claims against configured issuer, audience, and staff role.
type StaffAuthenticator struct {
	Verifier TokenVerifier
	Issuer   string
	Audience string
}

func (a *StaffAuthenticator) Authenticate(tokenString string) (string, error) {
	subject, _, err := a.AuthenticateWithClaims(tokenString)
	return subject, err
}

func (a *StaffAuthenticator) AuthenticateWithClaims(tokenString string) (string, *StaffClaims, error) {
	if strings.TrimSpace(tokenString) == "" {
		return "", nil, ErrNoToken
	}
	if a.Verifier == nil {
		return "", nil, errors.New("staff authenticator has no verifier configured")
	}
	claims, err := a.Verifier.VerifyToken(tokenString)
	if err != nil {
		return "", nil, err
	}
	// Rejects Orbit tenant tokens (carrying org claim)
	if claims.Org != "" {
		return "", nil, ErrTenantToken
	}
	if a.Issuer == "" || a.Audience == "" {
		return "", nil, ErrStaffAuthNotConfigured
	}
	if claims.Issuer != a.Issuer {
		return "", nil, ErrWrongIssuer
	}
	audMatched := false
	for _, aud := range claims.Audience {
		if aud == a.Audience {
			audMatched = true
			break
		}
	}
	if !audMatched {
		return "", nil, ErrWrongAudience
	}
	if !claims.HasStaffRole() {
		return "", nil, ErrStaffRoleMissing
	}
	subject := claims.Subject
	if subject == "" {
		subject = "unknown"
	}
	return "staff:" + subject, claims, nil
}

type staffContextKey struct{}
type staffMFAContextKey struct{}

func WithStaffSubject(ctx context.Context, subject string) context.Context {
	return context.WithValue(ctx, staffContextKey{}, subject)
}

func StaffSubjectFrom(ctx context.Context) (string, bool) {
	s, ok := ctx.Value(staffContextKey{}).(string)
	return s, ok
}

func WithStaffMFA(ctx context.Context, hasMFA bool) context.Context {
	return context.WithValue(ctx, staffMFAContextKey{}, hasMFA)
}

func StaffMFAFrom(ctx context.Context) bool {
	v, _ := ctx.Value(staffMFAContextKey{}).(bool)
	return v
}
