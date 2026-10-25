package config

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"time"

	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type Config struct {
	DatabaseURL       string
	Port              string
	AllowedOrigins    []string
	AuthGatewayURL    string
	JWTVerifier       *orbittoken.RemoteVerifier
	S3Endpoint        string
	S3Region          string
	S3Bucket          string
	S3AccessKeyID     string
	S3SecretAccessKey string
	ReceiptMaxBytes   int64
	CookieSecure      bool
}

func Load() (Config, error) {
	cfg := Config{
		DatabaseURL:       strings.TrimSpace(os.Getenv("DATABASE_URL")),
		Port:              strings.TrimSpace(os.Getenv("PORT")),
		AuthGatewayURL:    strings.TrimRight(strings.TrimSpace(os.Getenv("ORBIT_AUTH_GATEWAY_URL")), "/"),
		S3Endpoint:        strings.TrimRight(strings.TrimSpace(os.Getenv("S3_ENDPOINT")), "/"),
		S3Region:          strings.TrimSpace(os.Getenv("S3_REGION")),
		S3Bucket:          strings.TrimSpace(os.Getenv("S3_BUCKET")),
		S3AccessKeyID:     strings.TrimSpace(os.Getenv("S3_ACCESS_KEY_ID")),
		S3SecretAccessKey: strings.TrimSpace(os.Getenv("S3_SECRET_ACCESS_KEY")),
		AllowedOrigins:    splitList(os.Getenv("CORS_ALLOWED_ORIGINS")),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.Port == "" {
		cfg.Port = "16000"
	}
	port, err := strconv.Atoi(cfg.Port)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("PORT must be an integer between 1 and 65535")
	}
	if cfg.AuthGatewayURL == "" {
		return Config{}, fmt.Errorf("ORBIT_AUTH_GATEWAY_URL is required")
	}
	if cfg.S3Endpoint == "" || cfg.S3Bucket == "" || cfg.S3AccessKeyID == "" || cfg.S3SecretAccessKey == "" {
		return Config{}, fmt.Errorf("S3_ENDPOINT, S3_BUCKET, S3_ACCESS_KEY_ID, and S3_SECRET_ACCESS_KEY are required")
	}
	if deployment := strings.ToLower(strings.TrimSpace(os.Getenv("DEPLOYMENT_ENVIRONMENT"))); (deployment == "production" || deployment == "prod") && !strings.HasPrefix(strings.ToLower(cfg.S3Endpoint), "https://") {
		return Config{}, fmt.Errorf("S3_ENDPOINT must use HTTPS in production")
	}
	if cfg.S3Region == "" {
		cfg.S3Region = "auto"
	}
	jwksURL := strings.TrimSpace(os.Getenv("ORBIT_JWKS_URL"))
	if jwksURL == "" {
		return Config{}, fmt.Errorf("ORBIT_JWKS_URL is required")
	}
	if deployment := strings.ToLower(strings.TrimSpace(os.Getenv("DEPLOYMENT_ENVIRONMENT"))); (deployment == "production" || deployment == "prod") && !strings.HasPrefix(strings.ToLower(jwksURL), "https://") {
		return Config{}, fmt.Errorf("ORBIT_JWKS_URL must use HTTPS in production")
	}
	cfg.JWTVerifier, err = orbittoken.NewRemoteVerifier(jwksURL, 5*time.Minute)
	if err != nil {
		deployment := strings.ToLower(strings.TrimSpace(os.Getenv("DEPLOYMENT_ENVIRONMENT")))
		if deployment == "development" || deployment == "dev" || deployment == "" {
			devKey, keyErr := rsa.GenerateKey(rand.Reader, 2048)
			if keyErr != nil {
				return Config{}, fmt.Errorf("fetch Orbit JWKS failed: %w (and failed to generate dev key: %v)", err, keyErr)
			}
			keySet := orbittoken.KeySet{"orbit-dev-1": &devKey.PublicKey}
			devJWKSServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(keySet.Document())
			}))
			cfg.JWTVerifier, err = orbittoken.NewRemoteVerifier(devJWKSServer.URL, 5*time.Minute)
			if err != nil {
				devJWKSServer.Close()
				return Config{}, fmt.Errorf("fetch Orbit JWKS failed: %w", err)
			}
		} else {
			return Config{}, err
		}
	}
	cfg.ReceiptMaxBytes = 10 << 20
	if value := strings.TrimSpace(os.Getenv("RECEIPT_MAX_BYTES")); value != "" {
		maxBytes, parseErr := strconv.ParseInt(value, 10, 64)
		if parseErr != nil || maxBytes < 1 || maxBytes > 100<<20 {
			return Config{}, fmt.Errorf("RECEIPT_MAX_BYTES must be between 1 and 104857600")
		}
		cfg.ReceiptMaxBytes = maxBytes
	}
	cookieSecure := strings.ToLower(strings.TrimSpace(os.Getenv("COOKIE_SECURE")))
	cfg.CookieSecure = cookieSecure == "true" || (cookieSecure == "" && (strings.EqualFold(os.Getenv("DEPLOYMENT_ENVIRONMENT"), "production") || strings.EqualFold(os.Getenv("DEPLOYMENT_ENVIRONMENT"), "prod")))
	return cfg, nil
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
