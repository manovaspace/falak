package branding

import (
	"errors"
	"io"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

const (
	// LogoPath is the authenticated URL the API serves an organization's logo
	// from. The full /api/v1 prefix keeps the value usable as an image source.
	LogoPath = "/api/v1/branding/logo"
	// IconPath is the authenticated URL the API serves an organization's icon
	// from.
	IconPath = "/api/v1/branding/icon"
)

// Response is the branding shape shared by GET /branding and /auth/session.
type Response struct {
	DisplayName       *string `json:"display_name"`
	Primary           *string `json:"primary"`
	Accent            *string `json:"accent"`
	PrimaryForeground *string `json:"primary_foreground"`
	LogoURL           *string `json:"logo_url"`
	IconURL           *string `json:"icon_url"`
}

// Handler serves the tenant branding routes.
type Handler struct {
	Store *Store
	Auth  identity.Authenticator
}

// RegisterRoutes mounts the branding routes on the versioned API group. Every
// route requires an authenticated member of the active organization; writes
// additionally require settings.branding.manage.
func (h Handler) RegisterRoutes(api fiber.Router) {
	api.Get("/branding", h.Auth.Middleware(""), h.get)
	api.Put("/branding", h.Auth.Middleware(identity.PermSettingsBrandingManage), h.update)
	api.Get("/branding/logo", h.Auth.Middleware(""), h.asset(AssetLogo))
	api.Put("/branding/logo", h.Auth.Middleware(identity.PermSettingsBrandingManage), h.putAsset(AssetLogo))
	api.Delete("/branding/logo", h.Auth.Middleware(identity.PermSettingsBrandingManage), h.deleteAsset(AssetLogo))
	api.Get("/branding/icon", h.Auth.Middleware(""), h.asset(AssetIcon))
	api.Put("/branding/icon", h.Auth.Middleware(identity.PermSettingsBrandingManage), h.putAsset(AssetIcon))
	api.Delete("/branding/icon", h.Auth.Middleware(identity.PermSettingsBrandingManage), h.deleteAsset(AssetIcon))
}

func (h Handler) get(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "branding is unavailable")
	}
	record, err := h.Store.Get(c.Context())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load branding")
	}
	return c.JSON(ResponseFor(record))
}

func (h Handler) update(c fiber.Ctx) error {
	if h.Store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "branding is unavailable")
	}
	var request struct {
		DisplayName *string `json:"display_name"`
		Primary     *string `json:"primary"`
		Accent      *string `json:"accent"`
		Seed        *struct {
			Primary *string `json:"primary"`
		} `json:"seed"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidBranding, "branding body is invalid")
	}
	rawPrimary := request.Primary
	if (rawPrimary == nil || strings.TrimSpace(*rawPrimary) == "") && request.Seed != nil {
		rawPrimary = request.Seed.Primary
	}
	if rawPrimary == nil || strings.TrimSpace(*rawPrimary) == "" {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.PrimaryRequired, "primary is required")
	}
	displayName, err := normalizeDisplayName(request.DisplayName)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidDisplayName, err.Error())
	}
	palette, err := BuildPalette(*rawPrimary, request.Accent)
	if err != nil {
		return paletteError(c, err)
	}
	actor := identity.Subject(c)
	record, err := h.Store.Update(c.Context(), UpdateInput{
		DisplayName:       displayName,
		PrimaryColor:      palette.Primary,
		AccentColor:       palette.Accent,
		PrimaryForeground: palette.PrimaryForeground,
		UpdatedBy:         actor,
	})
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to save branding")
	}
	return c.JSON(ResponseFor(record))
}

func (h Handler) putAsset(kind AssetKind) fiber.Handler {
	return func(c fiber.Ctx) error {
		if h.Store == nil {
			return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "branding is unavailable")
		}
		data, err := readUpload(c, kind.MaxBytes())
		if err != nil {
			return middleware.RespondFailure(c, err)
		}
		actor := identity.Subject(c)
		record, err := h.Store.PutAsset(c.Context(), kind, data, actor)
		if err != nil {
			var assetErr *AssetError
			if errors.As(err, &assetErr) {
				return middleware.RespondError(c, assetErr.Status, assetErr.Code, assetErr.Message)
			}
			return assetStoreError(c, err, "unable to save branding image")
		}
		return c.JSON(ResponseFor(record))
	}
}

func (h Handler) deleteAsset(kind AssetKind) fiber.Handler {
	return func(c fiber.Ctx) error {
		if h.Store == nil {
			return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "branding is unavailable")
		}
		actor := identity.Subject(c)
		record, err := h.Store.DeleteAsset(c.Context(), kind, actor)
		if err != nil {
			return assetStoreError(c, err, "unable to reset branding image")
		}
		return c.JSON(ResponseFor(record))
	}
}

func assetStoreError(c fiber.Ctx, err error, message string) error {
	var limit *planlimits.LimitError
	if errors.As(err, &limit) {
		return c.Status(fiber.StatusForbidden).JSON(limit.ResponseBody())
	}
	if errors.Is(err, storageobjects.ErrUninitialized) || errors.Is(err, storageobjects.ErrInProgress) ||
		errors.Is(err, storageobjects.ErrQuarantined) {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "branding storage is unavailable")
	}
	return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, message)
}

func (h Handler) asset(kind AssetKind) fiber.Handler {
	return func(c fiber.Ctx) error {
		return ServeAsset(c, h.Store, kind, "private, max-age=300")
	}
}

// ServeAsset streams the organization's logo or icon from the tenant in the
// request context, with a strong ETag, nosniff and, for SVG, a CSP that blocks
// scripts. cacheControl is "private, ..." for the authenticated routes and
// "public, ..." for the pre-sign-in routes, whose images are shown on the sign-in
// page.
func ServeAsset(c fiber.Ctx, store *Store, kind AssetKind, cacheControl string) error {
	if store == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "branding is unavailable")
	}
	asset, err := store.OpenAsset(c.Context(), kind)
	if errors.Is(err, ErrAssetNotFound) {
		return apierr.New(fiber.StatusNotFound, apierr.BrandingAssetNotFound, "branding asset not found")
	}
	if err != nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "branding asset unavailable")
	}
	c.Set(fiber.HeaderContentType, asset.ContentType)
	c.Set(fiber.HeaderCacheControl, cacheControl)
	c.Set("ETag", asset.ETag)
	c.Set("X-Content-Type-Options", "nosniff")
	if IsSVG(asset.ContentType) {
		c.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	}
	if etagMatches(c.Get("If-None-Match"), asset.ETag) {
		return c.Status(fiber.StatusNotModified).Send(nil)
	}
	return c.Send(asset.Data)
}

// readUpload accepts a multipart form field named file or a raw request body.
// The byte limit is enforced again after reading because a header or a chunked
// body can understate the size.
func readUpload(c fiber.Ctx, limit int64) ([]byte, error) {
	if strings.HasPrefix(strings.ToLower(c.Get(fiber.HeaderContentType)), "multipart/form-data") {
		fileHeader, err := c.FormFile("file")
		if err != nil || fileHeader == nil {
			return nil, &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.FileRequired, Message: "file is required"}
		}
		if fileHeader.Size > limit {
			return nil, &middleware.Failure{Status: fiber.StatusRequestEntityTooLarge, Code: apierr.AssetTooLarge, Message: "asset exceeds the size limit"}
		}
		file, err := fileHeader.Open()
		if err != nil {
			return nil, &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.UnreadableAsset, Message: "unable to read asset file"}
		}
		defer func() { _ = file.Close() }()
		data, err := io.ReadAll(io.LimitReader(file, limit+1))
		if err != nil {
			return nil, &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.UnreadableAsset, Message: "unable to read asset file"}
		}
		if int64(len(data)) > limit {
			return nil, &middleware.Failure{Status: fiber.StatusRequestEntityTooLarge, Code: apierr.AssetTooLarge, Message: "asset exceeds the size limit"}
		}
		return data, nil
	}
	data := c.Body()
	if len(data) == 0 {
		return nil, &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.AssetRequired, Message: "asset body is required"}
	}
	if int64(len(data)) > limit {
		return nil, &middleware.Failure{Status: fiber.StatusRequestEntityTooLarge, Code: apierr.AssetTooLarge, Message: "asset exceeds the size limit"}
	}
	return data, nil
}

// ResponseFor maps a stored record to the API shape. Null colors mean the
// platform defaults; a null URL means the platform default image.
func ResponseFor(record Record) Response {
	response := Response{
		DisplayName:       record.DisplayName,
		Primary:           record.PrimaryColor,
		Accent:            record.AccentColor,
		PrimaryForeground: record.PrimaryForeground,
	}
	if record.LogoKey != nil {
		path := LogoPath
		response.LogoURL = &path
	}
	if record.IconKey != nil {
		path := IconPath
		response.IconURL = &path
	}
	return response
}

// normalizeDisplayName applies NormalizeDisplayName to an optional request
// field.
func normalizeDisplayName(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	return NormalizeDisplayName(*raw)
}

// paletteError renders a palette validation failure with its stable code. The
// message is the prose the PaletteError carries.
func paletteError(c fiber.Ctx, err error) error {
	var target *PaletteError
	if errors.As(err, &target) {
		return middleware.RespondError(c, fiber.StatusBadRequest, target.Code, target.Message)
	}
	return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidBranding, err.Error())
}

func etagMatches(header, etag string) bool {
	if strings.TrimSpace(header) == "*" {
		return true
	}
	for _, candidate := range strings.Split(header, ",") {
		candidate = strings.TrimSpace(candidate)
		candidate = strings.TrimPrefix(candidate, "W/")
		if candidate == etag {
			return true
		}
	}
	return false
}
