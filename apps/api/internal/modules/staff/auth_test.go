package staff_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/manovaspace/falak/apps/api/internal/modules/staff"
)

func TestStaffAuthenticateClaimChecks(t *testing.T) {
	const issuer = "https://auth.example.com"
	const audience = "falak-console"
	key := generateTestRSAKey(t)
	verifier := &staff.StaticKeyVerifier{Key: &key.PublicKey}

	validToken := signStaffToken(t, key, staff.StaffClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "alice-staff",
			Issuer:    issuer,
			Audience:  jwt.ClaimStrings{audience},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
		RealmAccess: staff.RealmAccess{Roles: []string{"staff"}},
	})

	t.Run("empty issuer is rejected with ErrStaffAuthNotConfigured", func(t *testing.T) {
		auth := &staff.StaffAuthenticator{Verifier: verifier, Issuer: "", Audience: audience}
		_, err := auth.Authenticate(validToken)
		if !errors.Is(err, staff.ErrStaffAuthNotConfigured) {
			t.Fatalf("err = %v, want ErrStaffAuthNotConfigured", err)
		}
	})

	t.Run("empty audience is rejected with ErrStaffAuthNotConfigured", func(t *testing.T) {
		auth := &staff.StaffAuthenticator{Verifier: verifier, Issuer: issuer, Audience: ""}
		_, err := auth.Authenticate(validToken)
		if !errors.Is(err, staff.ErrStaffAuthNotConfigured) {
			t.Fatalf("err = %v, want ErrStaffAuthNotConfigured", err)
		}
	})

	t.Run("wrong issuer is rejected with ErrWrongIssuer", func(t *testing.T) {
		auth := &staff.StaffAuthenticator{Verifier: verifier, Issuer: "https://other.example.com", Audience: audience}
		_, err := auth.Authenticate(validToken)
		if !errors.Is(err, staff.ErrWrongIssuer) {
			t.Fatalf("err = %v, want ErrWrongIssuer", err)
		}
	})

	t.Run("wrong audience is rejected with ErrWrongAudience", func(t *testing.T) {
		auth := &staff.StaffAuthenticator{Verifier: verifier, Issuer: issuer, Audience: "other-audience"}
		_, err := auth.Authenticate(validToken)
		if !errors.Is(err, staff.ErrWrongAudience) {
			t.Fatalf("err = %v, want ErrWrongAudience", err)
		}
	})

	t.Run("correct token is accepted", func(t *testing.T) {
		auth := &staff.StaffAuthenticator{Verifier: verifier, Issuer: issuer, Audience: audience}
		actor, err := auth.Authenticate(validToken)
		if err != nil {
			t.Fatalf("Authenticate() error = %v", err)
		}
		if actor != "staff:alice-staff" {
			t.Fatalf("actor = %q, want staff:alice-staff", actor)
		}
	})
}

func TestStaffMiddlewareRefusesUnconfiguredAuthenticator(t *testing.T) {
	key := generateTestRSAKey(t)
	verifier := &staff.StaticKeyVerifier{Key: &key.PublicKey}
	token := signStaffToken(t, key, staff.StaffClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "alice-staff",
			Issuer:    "https://auth.example.com",
			Audience:  jwt.ClaimStrings{"falak-console"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
		RealmAccess: staff.RealmAccess{Roles: []string{"staff"}},
	})

	app := fiber.New()
	app.Get("/staff/test", staff.StaffAuth(&staff.StaffAuthenticator{Verifier: verifier, Issuer: "", Audience: "falak-console"}), func(c fiber.Ctx) error {
		return c.SendString("ok")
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
}
