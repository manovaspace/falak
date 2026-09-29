package versioning

import (
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
)

type VersionIdentity struct {
	Service         string `json:"service"`
	Version         string `json:"version"`
	BuildID         string `json:"buildId"`
	BuiltAt         string `json:"builtAt"`
	Environment     string `json:"environment"`
	ContractVersion string `json:"contractVersion"`
}

func GetCurrentIdentity() VersionIdentity {
	version := os.Getenv("API_VERSION")
	if version == "" {
		version = "1.0.0"
	}
	buildID := os.Getenv("BUILD_ID")
	if buildID == "" {
		buildID = "local"
	}
	builtAt := os.Getenv("BUILD_TIME")
	if builtAt == "" {
		builtAt = time.Now().UTC().Format(time.RFC3339)
	}
	env := os.Getenv("NODE_ENV")
	if env == "" {
		env = os.Getenv("DEPLOY_ENV")
	}
	if env == "" {
		env = "development"
	}

	return VersionIdentity{
		Service:         "api",
		Version:         version,
		BuildID:         buildID,
		BuiltAt:         builtAt,
		Environment:     env,
		ContractVersion: "v1",
	}
}

func Middleware(identity VersionIdentity) fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("X-API-Version", identity.Version)
		c.Set("X-Build-Id", identity.BuildID)
		return c.Next()
	}
}

func RegisterRoutes(app *fiber.App, identity VersionIdentity) {
	handler := func(c *fiber.Ctx) error {
		return c.JSON(identity)
	}
	app.Get("/meta/version", handler)
	app.Get("/api/v1/meta/version", handler)
}
