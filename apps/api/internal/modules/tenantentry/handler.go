package tenantentry

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/modules/branding"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/orbit-auth/tenancy"
)

const (
	// publicPath is the prefix of every route in this package.
	publicPath = "/api/v1/public/tenants/"
	// metadataCache lets the edge and browsers reuse an answer briefly. A
	// rename or a brand change shows up within this time.
	metadataCache = "public, max-age=30"
	// assetCache is the same for the images, which are also validated by ETag.
	assetCache = "public, max-age=300"
)

// Response is the public answer for one tenant host. It is deliberately small:
// the organization id, display name and current slug, whether the requested
// slug is a retired one, and the branding the sign-in page needs.
type Response struct {
	OrgID   string `json:"org_id"`
	Slug    string `json:"slug"`
	Name    string `json:"name"`
	Retired bool   `json:"retired"`
	// Branding has the same shape as GET /branding, with image URLs that need no
	// session.
	Branding branding.Response `json:"branding"`
}

// Handler serves the public tenant routes.
type Handler struct {
	// Resolver maps the slug to the organization. nil answers 503, which keeps
	// the route table complete for the route-table check.
	Resolver Resolver
	// Branding is Falak's own tenant branding.
	Branding *branding.Store
}

// RegisterRoutes mounts the public tenant routes on the versioned API group.
// None of them authenticates.
func (h Handler) RegisterRoutes(api fiber.Router) {
	api.Get("/public/tenants/:slug", h.tenant)
	api.Get("/public/tenants/:slug/logo", h.asset(branding.AssetLogo))
	api.Get("/public/tenants/:slug/icon", h.asset(branding.AssetIcon))
}

func (h Handler) tenant(c fiber.Ctx) error {
	resolved, err := h.resolve(c)
	if err != nil {
		return err
	}
	if h.Branding == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "tenant branding is unavailable")
	}
	record, err := h.Branding.Get(tenancy.WithOrg(c.Context(), resolved.OrgID))
	if err != nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "tenant branding is unavailable")
	}
	look := branding.ResponseFor(record)
	// The authenticated image routes need a session, which a sign-in page does
	// not have; point at the public ones, under the current slug.
	look.LogoURL, look.IconURL = nil, nil
	if record.LogoKey != nil {
		url := publicPath + resolved.Slug + "/logo"
		look.LogoURL = &url
	}
	if record.IconKey != nil {
		url := publicPath + resolved.Slug + "/icon"
		look.IconURL = &url
	}
	c.Set(fiber.HeaderCacheControl, metadataCache)
	return c.JSON(Response{
		OrgID:    resolved.OrgID.String(),
		Slug:     resolved.Slug,
		Name:     resolved.Name,
		Retired:  resolved.Retired,
		Branding: look,
	})
}

func (h Handler) asset(kind branding.AssetKind) fiber.Handler {
	return func(c fiber.Ctx) error {
		resolved, err := h.resolve(c)
		if err != nil {
			return err
		}
		c.SetContext(tenancy.WithOrg(c.Context(), resolved.OrgID))
		return branding.ServeAsset(c, h.Branding, kind, assetCache)
	}
}

// resolve reads the slug parameter and resolves it. An unknown or malformed slug
// is one 404; an upstream failure is a 503 with no detail.
func (h Handler) resolve(c fiber.Ctx) (Tenant, error) {
	if h.Resolver == nil {
		return Tenant{}, apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "tenant lookup is unavailable")
	}
	resolved, err := h.Resolver.Resolve(c.Context(), strings.TrimSpace(c.Params("slug")))
	switch {
	case errors.Is(err, ErrTenantNotFound):
		return Tenant{}, apierr.New(fiber.StatusNotFound, apierr.TenantNotFound, "tenant not found")
	case err != nil:
		return Tenant{}, apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "tenant lookup is unavailable")
	}
	return resolved, nil
}
