package itemlogos

import (
	"errors"
	"io"

	"github.com/gofiber/fiber/v2"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/storage"
)

// Handler serves logos to the browser. Logos are public catalog art, so the
// route needs no session; <img> requests cannot carry a bearer token anyway.
type Handler struct {
	Store Store
}

// RegisterRoutes mounts the read-only logo route on the versioned API group.
func (h Handler) RegisterRoutes(v1 fiber.Router) {
	v1.Get("/item-logos/:slug", h.get)
}

func (h Handler) get(c *fiber.Ctx) error {
	slug := c.Params("slug")
	if !ValidSlug(slug) {
		return fiber.NewError(fiber.StatusNotFound, "item logo not found")
	}
	body, err := h.Store.Open(c.UserContext(), slug)
	if errors.Is(err, storage.ErrNotFound) {
		return fiber.NewError(fiber.StatusNotFound, "item logo not found")
	}
	if err != nil {
		return fiber.NewError(fiber.StatusServiceUnavailable, "item logo unavailable")
	}
	// Read the logo before responding: a streamed body would be read after the
	// handler returns, when the storage reader is already closed.
	defer func() { _ = body.Close() }()
	data, err := io.ReadAll(io.LimitReader(body, MaxBytes+1))
	if err != nil || len(data) > MaxBytes {
		return fiber.NewError(fiber.StatusServiceUnavailable, "item logo unavailable")
	}
	c.Set(fiber.HeaderContentType, "image/svg+xml")
	c.Set(fiber.HeaderCacheControl, "public, max-age=3600")
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	return c.Send(data)
}
