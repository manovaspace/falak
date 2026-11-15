package staff_test

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/manovaspace/falak/apps/api/internal/modules/staff"
)

func generateTestRSAKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}
	return key
}

func signStaffToken(t *testing.T, key *rsa.PrivateKey, claims staff.StaffClaims) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = "test-key"
	signed, err := token.SignedString(key)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return signed
}

func TestStaffAuthMiddleware(t *testing.T) {
	key := generateTestRSAKey(t)
	verifier := &staff.StaticKeyVerifier{Key: &key.PublicKey}
	authenticator := &staff.StaffAuthenticator{
		Verifier: verifier,
		Issuer:   "https://auth.example.com",
		Audience: "falak-console",
	}

	app := fiber.New()
	var capturedStaff string
	app.Get("/staff/test", staff.StaffAuth(authenticator), func(c fiber.Ctx) error {
		capturedStaff, _ = staff.StaffSubjectFrom(c.Context())
		return c.SendString("ok")
	})

	t.Run("no token returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/staff/test", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", resp.StatusCode)
		}
	})

	t.Run("tenant token with org claim returns 401", func(t *testing.T) {
		token := signStaffToken(t, key, staff.StaffClaims{
			RegisteredClaims: jwt.RegisteredClaims{
				Subject:   "user-1",
				Issuer:    "https://auth.example.com",
				Audience:  jwt.ClaimStrings{"falak-console"},
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			},
			RealmAccess: staff.RealmAccess{Roles: []string{"staff"}},
			Org:         "461c9ad2-afef-4f6c-810c-0a828a51c23f",
		})
		req := httptest.NewRequest(http.MethodGet, "/staff/test", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", resp.StatusCode)
		}
	})

	t.Run("token without staff role returns 403", func(t *testing.T) {
		token := signStaffToken(t, key, staff.StaffClaims{
			RegisteredClaims: jwt.RegisteredClaims{
				Subject:   "user-2",
				Issuer:    "https://auth.example.com",
				Audience:  jwt.ClaimStrings{"falak-console"},
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			},
			RealmAccess: staff.RealmAccess{Roles: []string{"user"}},
		})
		req := httptest.NewRequest(http.MethodGet, "/staff/test", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", resp.StatusCode)
		}
	})

	t.Run("expired token returns 401", func(t *testing.T) {
		token := signStaffToken(t, key, staff.StaffClaims{
			RegisteredClaims: jwt.RegisteredClaims{
				Subject:   "user-3",
				Issuer:    "https://auth.example.com",
				Audience:  jwt.ClaimStrings{"falak-console"},
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
			},
			RealmAccess: staff.RealmAccess{Roles: []string{"staff"}},
		})
		req := httptest.NewRequest(http.MethodGet, "/staff/test", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", resp.StatusCode)
		}
	})

	t.Run("wrong audience returns 401", func(t *testing.T) {
		token := signStaffToken(t, key, staff.StaffClaims{
			RegisteredClaims: jwt.RegisteredClaims{
				Subject:   "user-4",
				Issuer:    "https://auth.example.com",
				Audience:  jwt.ClaimStrings{"other-audience"},
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			},
			RealmAccess: staff.RealmAccess{Roles: []string{"staff"}},
		})
		req := httptest.NewRequest(http.MethodGet, "/staff/test", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", resp.StatusCode)
		}
	})

	t.Run("valid staff token returns 200 and sets staff actor", func(t *testing.T) {
		token := signStaffToken(t, key, staff.StaffClaims{
			RegisteredClaims: jwt.RegisteredClaims{
				Subject:   "alice-staff",
				Issuer:    "https://auth.example.com",
				Audience:  jwt.ClaimStrings{"falak-console"},
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			},
			RealmAccess: staff.RealmAccess{Roles: []string{"staff"}},
		})
		req := httptest.NewRequest(http.MethodGet, "/staff/test", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		if capturedStaff != "staff:alice-staff" {
			t.Fatalf("captured staff = %q, want 'staff:alice-staff'", capturedStaff)
		}
	})
}

func TestStaticKeyVerifierRejectsTokenWithoutExpiry(t *testing.T) {
	key := generateTestRSAKey(t)
	verifier := &staff.StaticKeyVerifier{Key: &key.PublicKey}
	token := signStaffToken(t, key, staff.StaffClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:  "user-no-exp",
			Issuer:   "https://auth.example.com",
			Audience: jwt.ClaimStrings{"falak-console"},
		},
		RealmAccess: staff.RealmAccess{Roles: []string{"staff"}},
	})
	if _, err := verifier.VerifyToken(token); err == nil {
		t.Fatal("VerifyToken() accepted a token without exp")
	}
}

// TestStaffRefusalKeepsEnvelopeFields checks that a refusal rendered through
// middleware.RespondError still carries the envelope fields clients read.
func TestStaffRefusalKeepsEnvelopeFields(t *testing.T) {
	app := fiber.New()
	app.Get("/staff/test", staff.StaffAuth(nil), func(c fiber.Ctx) error {
		return c.SendString("ok")
	})
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/staff/test", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", resp.StatusCode)
	}
	var envelope map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	if envelope["statusCode"] != float64(http.StatusUnauthorized) {
		t.Fatalf("statusCode = %v, want 401", envelope["statusCode"])
	}
	if envelope["error"] != "authentication_required" {
		t.Fatalf("error = %v, want authentication_required", envelope["error"])
	}
	if envelope["message"] != "staff authentication required" {
		t.Fatalf("message = %v, want staff authentication required", envelope["message"])
	}
	if requestID, _ := envelope["requestId"].(string); requestID == "" {
		t.Fatal("requestId is empty")
	}
}
