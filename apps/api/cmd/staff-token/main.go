// Command staff-token mints a test/dev Keycloak staff token for local development.
package main

import (
	"crypto/rand"
	"crypto/rsa"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/manovaspace/falak/apps/api/internal/modules/staff"
)

func main() {
	env := strings.ToLower(strings.TrimSpace(os.Getenv("DEPLOYMENT_ENVIRONMENT")))
	if env == "production" || env == "prod" {
		log.Fatal("cmd/staff-token cannot be used in production")
	}

	sub := flag.String("sub", "dev-staff-admin", "Staff subject ID")
	aud := flag.String("aud", "falak-console", "Token audience")
	iss := flag.String("iss", "https://auth.internal.manova.space", "Token issuer")
	flag.Parse()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		log.Fatalf("generate key: %v", err)
	}

	claims := staff.StaffClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   *sub,
			Issuer:    *iss,
			Audience:  jwt.ClaimStrings{*aud},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
		RealmAccess: staff.RealmAccess{Roles: []string{"staff"}},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = "dev-key"
	signed, err := token.SignedString(key)
	if err != nil {
		log.Fatalf("sign token: %v", err)
	}

	fmt.Println(signed)
}
