# Branding module

`internal/modules/branding` owns how one organization's app looks: display name,
logo, icon and color palette. Branding is tenant configuration, not a
subscribable module. A provisioned organization therefore always has it, and it
never appears in `entitlements.org_modules` or the session `modules` list.

## Ownership

- `branding.org_branding` is the only table. Its primary key is `org_id`, and
  every query filters by the organization in the request context
  (`tenancy.MustOrg`) inside `database.BeginTx` for writes.
- `display_name` is null or 1–60 characters. `primary_color`,
  `accent_color` and `primary_foreground` are `#RRGGBB` only; null colors mean
  the platform defaults. `logo_key` and `icon_key` are null when the platform
  default image is in use.
- The store reads an organization's row through `Get`; a missing row is the
  default branding, not an error. `Update` replaces metadata without touching
  stored images. `PutAsset`/`DeleteAsset` change one image and its key.
- New images use immutable keys in the environment's private object storage.
  The storage lifecycle reserves capacity before upload. The metadata transaction
  retains the new image and schedules deletion of the previous image. Both images
  remain charged until deletion succeeds. Reads use the actual stored key.
- Reconciliation imports legacy `<org_id>/branding/logo` and
  `<org_id>/branding/icon` keys without changing their bytes. A missing lifecycle
  record blocks replacement or deletion until reconciliation repairs ownership.

## Palette rules

`BuildPalette` is a pure function in `palette.go` and has table tests:

- Input is trimmed and normalised to upper-case `#RRGGBB`; alpha, shorthand,
  named colors and invalid hex are rejected.
- `primary_foreground` is white or near-black `#1A1A1A`, whichever has the
  higher WCAG contrast against the primary. The winning ratio must be at least
  4.5:1 or the API answers `400 color_low_contrast`.
- An accent, when supplied, must reach 3:1 against white or near-black. Invalid
  accent hex answers `400 invalid_color`.
- The web derives the rest of the scale from `primary` with the design tokens;
  the API stores and validates only the inputs.

The error body is the standard API error envelope. The `message` carries the
machine-readable code (`invalid_color` or `color_low_contrast`) so the web can
show a localized explanation.

## HTTP routes

| Route | Permission | Behaviour |
| --- | --- | --- |
| `GET /api/v1/branding` | authenticated member | Display name, primary, accent, derived foreground and `logo_url`/`icon_url`, or nulls for platform defaults. |
| `PUT /api/v1/branding` | `settings.branding.manage` | Replaces display name, primary and accent. `primary` is required. |
| `GET /api/v1/branding/logo`, `/icon` | authenticated member | Streams the stored image with `Cache-Control: private, max-age=300` and a strong `ETag`; `If-None-Match` answers 304. |
| `PUT /api/v1/branding/logo`, `/icon` | `settings.branding.manage` | Accepts `multipart/form-data` with field `file` or a raw body. PNG, WebP or SVG. Logo ≤ 512 KiB, icon ≤ 128 KiB; a raster icon must be square. |
| `DELETE /api/v1/branding/logo`, `/icon` | `settings.branding.manage` | Removes the object and resets the image to the platform default. |

Uploads validate bytes, not the request header: PNG is decoded with the standard
library, WebP checks its RIFF/VP8 chunk structure, and SVG passes the shared
sanitizer used by item logos. Scripts, `foreignObject`, embedded images, links,
event handlers and animation are rejected exactly as they are for item logos.
SVG responses add `Content-Security-Policy: default-src 'none'; style-src
'unsafe-inline'` and every image response adds `X-Content-Type-Options: nosniff`.

The permission lives in the identity catalog and is granted to the `developer`
and `admin` system roles. Role sync updates existing organizations at the next
process start. Every change writes a `log/slog` line with `org_id`, `actor`,
action and asset kind; it does not depend on the F10 IAM audit log.

`/api/v1/auth/session` includes the same `branding` object so the web shell can
theme itself on the first authenticated call.

## Operator command

`cmd/branding` seeds or inspects one organization. It applies the same palette
and image validation as the HTTP routes.

```bash
cd apps/api

# Fryto is organization #1. This seeds Fryto's brand (tenant data, passed on the command line):
export DEFAULT_ORG_ID=461c9ad2-afef-4f6c-810c-0a828a51c23f
go run ./cmd/branding set \
  --org "$DEFAULT_ORG_ID" \
  --name "Fryto" \
  --primary "#B82132" \
  --accent "#8D1523" \
  --logo ./tenant-logo.svg \
  --icon ./tenant-icon.svg

go run ./cmd/branding show --org 461c9ad2-afef-4f6c-810c-0a828a51c23f
```

`--logo` and `--icon` read the `S3_*` variables and use the same quota,
reservation, and metering path as API uploads. The organization's storage account
must be initialized before uploads. Without these flags the command writes only
the database row and needs no object storage. The snippet exports `DEFAULT_ORG_ID` as Fryto's organization id
for convenience only; there is no built-in default organization, so pass the
organization you are seeding to `--org`.

The seed uses:

| Item | Source |
| --- | --- |
| Display name | `Fryto` |
| Primary | Fryto's brand colour `#B82132` (Anabi), passed as `--primary`; the repository holds no tenant palette |
| Accent | `#8D1523`, passed as `--accent` |
| Logo | The tenant's own logo file; none is kept in the repository |
| Icon | The tenant's own icon file; none is kept in the repository |

The default theme is the neutral `@manovaspace/tokens` palette; the Fryto colours
above are tenant data stored for organization #1 only.

## Verification

```bash
cd apps/api
GOWORK=off go test ./internal/modules/branding ./internal/httpapi
GOWORK=off go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 generate
node ../../scripts/validate-openapi.mjs openapi/openapi.json
GOWORK=off go run ./cmd/openapi-check
```

Database tests need `FALAK_TEST_DATABASE_URL` pointing at a disposable database
whose name ends in `_test` (for example `falak_test`) and `FALAK_TEST_ALLOW_DB_RESET=true`. The tests cover palette tables, store and
object isolation between two organizations, upload validation, the staff/admin
permission split, object key prefixes, ETag/304 and the session branding field.
