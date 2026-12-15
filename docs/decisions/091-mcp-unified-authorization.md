---
title: ADR-091 MCP server and unified authorization layer
description: Falak serves an MCP endpoint on a dedicated host (`mcp.falak.<env>`) over Orbit Auth OAuth 2.1 tokens with identical live IAM permissions, role-based MCP allowance, controlled write staging, immediate user/admin revocation, and two-layer auditing.
rule: "Serve MCP on one dedicated host (`mcp.falak.<env>`), authorize solely via live Falak IAM plus an org-scoped non-privileged MCP role permission (`settings.mcp.use`), enforce strict RFC 8707 token audience separation, keep v1 reads read-only and stage writes behind human confirmation, support immediate user and admin revocation, and audit every lifecycle event and tool call without leaking masked fields."
status: accepted
date: 2026-12-14
supersedes: []
superseded_by: []
amends: []
related: [60, 62, 89, 90]
enforced_by: "apps/api/internal/modules/identity/mcp_auth_test.go, apps/api/internal/modules/identity/mcp_audit_integration_test.go, apps/api/internal/modules/mcp/tools_test.go, apps/api/internal/app/mcp_parity_integration_test.go"
scope: clients
tags: [architecture, mcp, oauth, iam, authorization, audit]
---

# ADR-091: MCP server and unified authorization layer

## Status

Accepted, 2026-12-14. Phases 1–3 (#1356–#1358), context-based auth/masking refactoring (#1359, #1368), tool-schema alignment (#1373), controlled MCP write staging (#1371), and staff-specific site/location-scoped MCP tools (#1370) are implemented on `main`. Option B transport-free use cases (#1369) remain deferred until a non-HTTP caller requires them. Records the investigation and design in [2026-12-14-mcp-unified-authorization.md](../design/2026-12-14-mcp-unified-authorization.md) for [manovaspace/falak#1355](https://github.com/manovaspace/falak/issues/1355).

## Context

Users want to query Falak from external AI assistants (starting with ChatGPT and Gemini web apps) over the Model Context Protocol (MCP) with the exact same permissions, site/location scopes, masking, and entitlements they have in the Falak web app. Today Falak's `/api/v1` uses browser-only HttpOnly refresh cookies (`falak_refresh`), Orbit Auth (`orbit-auth` + `orbit-api-gateway`) has no third-party OAuth 2.1 authorization-code flow, and Orbit `oat_` API tokens have no `org_id` binding.

## Decision

### 1. Authorization server and token boundary (Option 1 + RFC 8707)

- **Orbit Auth (`orbit-auth` + `orbit-api-gateway`)** owns the OAuth 2.1 authorization server core: authorization codes with PKCE (`S256`), RFC 8707 `resource` validation, predefined clients plus CIMD (unauthenticated DCR deferred), `oauth_connections`, rotating refresh token families bound to `connection_id`, RFC 8414 metadata, and RS256 access tokens carrying `org`, `aud`, `client_id`, `scope`, and `conn_id` (`jti`).
- **Falak** owns the consent/org-selection UI and checks the user's Falak MCP allowance before issuing an authorization code through Orbit Auth.
- **Strict audience isolation:** `mcp.falak.<env>` rejects tokens whose `aud` does not equal `https://mcp.falak.<env>`. Public `/api/v1` rejects tokens carrying `aud = https://mcp.falak.<env>` so MCP tokens cannot bypass the MCP server to call write endpoints directly.

### 2. Single MCP host (`mcp.falak.<env>`) and reserved slug

- MCP is served from one dedicated host per environment (`https://mcp.falak.<env>`) behind VPS Caddy, consistent with [ADR-060](060-tenant-hosts-and-slugs.md) H7 ("One API host. Tenancy comes from the token, never from the API host").
- `"mcp"` must be added to `RESERVED_LABELS` (`apps/web/src/lib/tenant/host.ts`) and `reservedSlugs` (`orbit-auth/internal/domain/slug.go`). `auth.falak.<env>` routes OAuth AS endpoints via VPS Caddy while preserving `/api/v1/sso/google/callback`.

### 3. MCP server transport: Hybrid (Option A for v1)

- v1 runs as a thin MCP layer (Option A) calling internal/verified Falak read APIs with `via: mcp:<client>` attribution and a global v1 read-only enforcement cap.
- Option B (in-process shared use cases) is deferred until existing `fiber.Ctx`-coupled masking and scope helpers in `reports`, `expenses`, `inventory`, and `parties` are migrated to `context.Context` (`Option C` hybrid path).

### 4. Unified authorization and role-based MCP allowance (3c)

- Effective MCP permissions equal the user's live Falak IAM permissions (`roles`, `scopes`, `.own`, masking, entitlements); there are no per-app delegated scopes in v1.
- MCP allowance is a pure IAM role permission (`settings.mcp.use`, `ScopeOrg`, `RiskHigh`, **`Privileged: false`**) with no separate per-member toggle table. `Privileged: false` allows both Owners and Admins to grant/revoke it (`requirePrivilegedGrant` restricts `Privileged: true` keys to `users.admins.manage`). Included in `owner`, `admin`, and `developer` by default, plus a single-permission add-on role (`mcp_user`) for per-member assignments.

### 5. Immediate user & admin revocation and two-layer audit (3b, 4)

- Both users themselves (`/me` "Connected AI assistants") and owners/admins (`/org/mcp`, respecting role hierarchy) can list and revoke MCP connections. Revocation checks `conn_id` state on every MCP request in addition to revoking the refresh family, taking effect immediately.
- **All MCP activity is audited** across two append-only, RLS-enforced tables:
  1. `identity.iam_audit` records allowance role/assignment changes, `mcp.connection.created`, and `mcp.connection.revoked`.
  2. `identity.mcp_audit` records every MCP tool call (allowed and denied) with actor, client, connection ID, tool, filter/scope summary, outcome/refusal code, and unmasked-sensitive-category flags — never raw secrets, tokens, or unmasked `RiskHigh` field values.

## Consequences

- `orbit-auth` and `orbit-api-gateway` require OAuth 2.1 AS extensions (`aud`, `client_id`, `conn_id`, `scope`, PKCE, CIMD, connection revocation) before Phase 1 completes.
- `falak` gains `settings.mcp.use` + `mcp_user`, `identity.mcp_audit`, OAuth consent UI, `/me` + admin connection management UI, the v1 read-only MCP service on `mcp.falak.<env>`, and an 8-role/scope parity test suite.
- Existing `ParseAccessToken` callers in `orbit-auth`, `waypoint-api`, and `falak` remain wire-compatible with `aud` claims, but `falak` and `mcp` must explicitly verify `claims.Audience` because `orbittoken.ParseAccessToken` does not validate `aud` automatically.

## Alternatives considered

- **Per-tenant MCP hosts (`<slug>.falak.<env>/mcp`):** Rejected. Breaks a single ChatGPT/Gemini connector URL, forces Vercel Next.js rewrites and per-tenant cert issuance, and conflicts with ADR-060 H7 and future custom tenant domains.
- **Repurposing Orbit `oat_` API tokens:** Rejected. `identity.api_tokens` has no `org_id` column and does not support OAuth 2.1 PKCE consent/org selection.
- **Per-member boolean toggle for MCP allowance:** Rejected. Splits authorization outside `identity.role_assignments`, bypassing `iam_audit`, `iam.review.read`, `expires_at`, `CanGrant`, capabilities, and access requests.
- **Writing every MCP tool read into `identity.iam_audit`:** Rejected. High-volume assistant reads would bury IAM governance changes and risk exposing `RiskHigh` masked values to `iam.audit.read` (`RiskLow`) readers.
