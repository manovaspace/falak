// Package itemlogos keeps the food and ingredient logo set in object storage and
// serves it to the app. Style rules are in handbook/docs/clients/fryto/products/ops/item-logos.md.
package itemlogos

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/storage"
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

// forbiddenElements keep logos flat and self-contained: no text labels, embedded
// images, scripts, external references or animation.
var forbiddenElements = map[string]bool{
	"text": true, "tspan": true, "image": true, "script": true, "foreignObject": true,
	"style": true, "use": true, "a": true, "animate": true, "animateTransform": true, "set": true,
}

// ValidSlug reports whether slug is lowercase ASCII words joined by hyphens.
func ValidSlug(slug string) bool {
	return len(slug) <= 60 && slugPattern.MatchString(slug)
}

// Key returns the legacy object key that holds a logo before keys were scoped
// by organization.
func Key(slug string) string {
	return KeyPrefix + slug + ".svg"
}

// OrgKey returns the organization-scoped object key for a logo. New uploads use
// this key; Key remains readable so existing objects keep working.
func OrgKey(orgID uuid.UUID, slug string) string {
	return orgID.String() + "/" + Key(slug)
}

// ValidateSVG enforces the logo style rules: a well-formed SVG on the 36-unit
// grid without text, images, scripts, links, event handlers or fixed size.
func ValidateSVG(data []byte) error {
	if len(data) == 0 {
		return errors.New("logo is empty")
	}
	if len(data) > MaxBytes {
		return fmt.Errorf("logo is %d bytes, limit is %d", len(data), MaxBytes)
	}
	decoder := xml.NewDecoder(bytes.NewReader(data))
	rootSeen := false
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("not well-formed XML: %w", err)
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if !rootSeen {
			rootSeen = true
			if start.Name.Local != "svg" {
				return errors.New("root element must be svg")
			}
			if attrValue(start, "viewBox") != ViewBox {
				return fmt.Errorf("viewBox must be %q", ViewBox)
			}
			if attrValue(start, "width") != "" || attrValue(start, "height") != "" {
				return errors.New("width and height must not be set")
			}
		}
		if forbiddenElements[start.Name.Local] {
			return fmt.Errorf("element <%s> is not allowed", start.Name.Local)
		}
		for _, attr := range start.Attr {
			name := attr.Name.Local
			if name == "href" {
				return errors.New("href is not allowed")
			}
			if strings.HasPrefix(name, "on") {
				return fmt.Errorf("event attribute %q is not allowed", name)
			}
		}
	}
	if !rootSeen {
		return errors.New("no svg element")
	}
	return nil
}

func attrValue(element xml.StartElement, local string) string {
	for _, attr := range element.Attr {
		if attr.Name.Local == local {
			return attr.Value
		}
	}
	return ""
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
	Objects storage.ObjectStore
	Owners  OwnerLookup
}

// Put validates a logo and uploads it under the request organization's prefix,
// replacing any previous file.
func (s Store) Put(ctx context.Context, slug string, data []byte) error {
	if !ValidSlug(slug) {
		return fmt.Errorf("invalid logo slug %q", slug)
	}
	if err := ValidateSVG(data); err != nil {
		return fmt.Errorf("logo %s: %w", slug, err)
	}
	orgID := tenancy.MustOrg(ctx)
	return s.Objects.Put(ctx, OrgKey(orgID, slug), bytes.NewReader(data), int64(len(data)), "image/svg+xml")
}

// Open streams a stored logo. It prefers the organization-scoped key, then
// falls back to the legacy shared key only when the lookup confirms the row
// belongs to the requested organization. It returns storage.ErrNotFound when no
// logo exists.
func (s Store) Open(ctx context.Context, slug string) (io.ReadCloser, error) {
	requestOrg, requestScoped := tenancy.OrgFrom(ctx)
	if requestScoped {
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
			body, err := s.Objects.Get(ctx, OrgKey(owner, slug))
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
