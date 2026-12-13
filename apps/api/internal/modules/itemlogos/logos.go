// Package itemlogos keeps the food and ingredient logo set in object storage and
// serves it to the app. Style rules are in handbook/docs/clients/manova/products/falak/item-logos.md.
package itemlogos

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"regexp"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	svgart "github.com/manovaspace/falak/apps/api/internal/platform/svg"
	"github.com/manovaspace/orbit-auth/tenancy"
)

const (
	// KeyPrefix places logos under their own prefix in the environment bucket.
	KeyPrefix = "item-logos/"
	// MaxBytes is the largest logo the store accepts.
	MaxBytes = 8 * 1024
	// ViewBox is the only grid a logo may use.
	ViewBox = "0 0 36 36"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// ValidSlug reports whether slug is lowercase ASCII words joined by hyphens.
func ValidSlug(slug string) bool {
	return len(slug) <= 60 && slugPattern.MatchString(slug)
}

// Key returns the legacy object key that holds a logo before keys were scoped
// by organization.
func Key(slug string) string {
	return KeyPrefix + slug + ".svg"
}

// OrgKey returns the legacy organization-scoped key for a logo.
// Managed uploads use immutable keys. Existing legacy objects remain readable.
func OrgKey(orgID uuid.UUID, slug string) string {
	return orgID.String() + "/" + Key(slug)
}

// ValidateSVG enforces the logo style rules: a well-formed SVG on the 36-unit
// grid without text, images, scripts, links, event handlers or fixed size.
func ValidateSVG(data []byte) error {
	return svgart.Validate(data, svgart.Rules{
		MaxBytes:        MaxBytes,
		ViewBox:         ViewBox,
		RejectFixedSize: true,
	})
}

// OwnerLookup resolves which organization owns the item that uses a logo slug.
// It is the row check that keeps a legacy shared key readable only for the
// organization that owns the item row.
type OwnerLookup interface {
	ItemLogoOrg(ctx context.Context, slug string) (uuid.UUID, bool, error)
}

// Store reads and writes logos in the environment's object storage. Owners is
// optional for callers that only use organization-scoped keys.
type Store struct {
	Objects   storage.ObjectStore
	Owners    OwnerLookup
	db        *sql.DB
	lifecycle ObjectLifecycle
}

// Put validates a logo and replaces the request organization's current reference.
// A configured lifecycle uploads an immutable object and retires the previous object.
func (s Store) Put(ctx context.Context, slug string, data []byte) error {
	if !ValidSlug(slug) {
		return fmt.Errorf("invalid logo slug %q", slug)
	}
	if err := ValidateSVG(data); err != nil {
		return fmt.Errorf("logo %s: %w", slug, err)
	}
	orgID := tenancy.MustOrg(ctx)
	if s.lifecycle != nil {
		return s.putManaged(ctx, slug, data)
	}
	if s.db != nil {
		return errors.New("item logo lifecycle is not configured")
	}
	return s.Objects.Put(ctx, OrgKey(orgID, slug), bytes.NewReader(data), int64(len(data)), "image/svg+xml")
}

// Open streams a stored logo. It prefers the organization-scoped key, then
// falls back to the legacy shared key only when the lookup confirms the row
// belongs to the requested organization. It returns storage.ErrNotFound when no
// logo exists.
func (s Store) Open(ctx context.Context, slug string) (io.ReadCloser, error) {
	if !ValidSlug(slug) {
		return nil, storage.ErrNotFound
	}
	requestOrg, requestScoped := tenancy.OrgFrom(ctx)
	if requestScoped {
		if body, found, err := s.openMapped(ctx, slug); found || err != nil {
			return body, err
		}
		body, err := s.Objects.Get(ctx, OrgKey(requestOrg, slug))
		if err == nil {
			return body, nil
		}
		if !errors.Is(err, storage.ErrNotFound) {
			return nil, err
		}
	}
	if s.Owners != nil {
		owner, found, err := s.Owners.ItemLogoOrg(ctx, slug)
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, storage.ErrNotFound
		}
		if requestScoped && owner != requestOrg {
			return nil, storage.ErrNotFound
		}
		if owner != requestOrg {
			ownerCtx := tenancy.WithOrg(ctx, owner)
			if body, found, err := s.openMapped(ownerCtx, slug); found || err != nil {
				return body, err
			}
			body, err := s.Objects.Get(ownerCtx, OrgKey(owner, slug))
			if err == nil {
				return body, nil
			}
			if !errors.Is(err, storage.ErrNotFound) {
				return nil, err
			}
		}
	}
	return s.Objects.Get(ctx, Key(slug))
}
