package versioning

import (
	"os"
	"strings"

	"github.com/gofiber/fiber/v3"
)

// Set at link time with -ldflags -X (see scripts/build-demo-dist.sh and apps/api/Dockerfile).
var (
	releaseVersion = "0.0.0-dev"
	buildCommit    = "local"
	buildTimestamp = ""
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
	version := strings.TrimSpace(os.Getenv("API_VERSION"))
	if version == "" {
		version = releaseVersion
	}
	buildID := strings.TrimSpace(os.Getenv("BUILD_ID"))
	if buildID == "" {
		buildID = buildCommit
	}
	if buildID == "" {
		buildID = "local"
	}
	builtAt := strings.TrimSpace(os.Getenv("BUILD_TIME"))
	if builtAt == "" {
		builtAt = buildTimestamp
	}
	env := os.Getenv("NODE_ENV")
	if env == "" {
		env = os.Getenv("DEPLOY_ENV")
	}
	if env == "" {
		env = os.Getenv("DEPLOYMENT_ENVIRONMENT")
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
	return func(c fiber.Ctx) error {
		c.Set("X-API-Version", identity.Version)
		c.Set("X-Build-Id", identity.BuildID)
		return c.Next()
	}
}

func RegisterRoutes(app *fiber.App, identity VersionIdentity) {
	handler := func(c fiber.Ctx) error {
		return c.JSON(identity)
	}
	app.Get("/meta/version", handler)
	app.Get("/api/v1/meta/version", handler)
}
