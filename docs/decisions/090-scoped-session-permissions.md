# ADR-090: Scoped permissions in the session

## Context

`GET /api/v1/auth/session` previously returned `permissions` as a flat `string[]` merging every active assignment across all scopes (organization, site, location). Two bugs followed from that shape:

1. The web app treated every permission in `session.permissions` as organization-wide.
2. API read helpers such as `dashboardScope` called `identity.HasPermission(c, perm)` (which checks organization-wide only) instead of `AllowedLocations` / `AllowedSites`, hiding dashboard severity counts or other operators' movements from site- or location-scoped managers.

## Decision

1. **`GET /api/v1/auth/session` keeps `permissions: string[]` for backward compatibility and adds `scoped_permissions`:**

   ```json
   {
     "permission": "movements.read.all",
     "all": false,
     "sites": ["<site-uuid>"],
     "locations": ["<location-uuid>"]
   }
   ```

   - An organization-wide assignment sets `"all": true` and omits `sites` and `locations`.
   - Site-scoped and location-scoped assignments populate `sites` and `locations` (deduplicated and sorted).
   - One-level `implies` rules are expanded per assignment at the assignment's own scope.

2. **API read paths use `AllowedLocations` or `AllowedSites` instead of `HasPermission` whenever a permission can be granted at site or location scope.**
   - `HasPermission` remains only for strictly organization-wide permissions (`users.admins.manage`, `settings.modules.manage`, `parties.sensitive.read`, etc.) and as the legacy fallback when no scoped `Authorizer` is attached.
