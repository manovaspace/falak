-- name: EnsureOrgBranding :exec
INSERT INTO branding.org_branding (org_id) VALUES ($1)
ON CONFLICT (org_id) DO NOTHING;

-- name: LockOrgBranding :one
SELECT org_id, display_name, primary_color, accent_color, primary_foreground,
       logo_key, icon_key, updated_by, updated_at
FROM branding.org_branding
WHERE org_id = $1
FOR UPDATE;

-- name: GetOrgBranding :one
SELECT org_id, display_name, primary_color, accent_color, primary_foreground,
       logo_key, icon_key, updated_by, updated_at
FROM branding.org_branding
WHERE org_id = $1;

-- name: UpsertOrgBranding :one
INSERT INTO branding.org_branding (
  org_id, display_name, primary_color, accent_color, primary_foreground,
  updated_by, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, now())
ON CONFLICT (org_id) DO UPDATE
SET display_name = EXCLUDED.display_name,
    primary_color = EXCLUDED.primary_color,
    accent_color = EXCLUDED.accent_color,
    primary_foreground = EXCLUDED.primary_foreground,
    updated_by = EXCLUDED.updated_by,
    updated_at = now()
RETURNING org_id, display_name, primary_color, accent_color, primary_foreground,
          logo_key, icon_key, updated_by, updated_at;

-- name: SetBrandingLogoKey :one
INSERT INTO branding.org_branding (org_id, logo_key, updated_by, updated_at)
VALUES ($1, $2, $3, now())
ON CONFLICT (org_id) DO UPDATE
SET logo_key = EXCLUDED.logo_key,
    updated_by = EXCLUDED.updated_by,
    updated_at = now()
RETURNING org_id, display_name, primary_color, accent_color, primary_foreground,
          logo_key, icon_key, updated_by, updated_at;

-- name: SetBrandingIconKey :one
INSERT INTO branding.org_branding (org_id, icon_key, updated_by, updated_at)
VALUES ($1, $2, $3, now())
ON CONFLICT (org_id) DO UPDATE
SET icon_key = EXCLUDED.icon_key,
    updated_by = EXCLUDED.updated_by,
    updated_at = now()
RETURNING org_id, display_name, primary_color, accent_color, primary_foreground,
          logo_key, icon_key, updated_by, updated_at;
