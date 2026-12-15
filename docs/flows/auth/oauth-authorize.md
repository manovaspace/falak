---
id: auth/oauth-authorize
module: auth
personas: [member, manager, owner, admin]
devices: [phone, tablet, desktop]
routes: [/oauth/authorize]
permissions: []
entitlement: none
status: current
---

# Connect AI assistant (اتصال دستیار هوش مصنوعی)

## Job
Authorize a third-party MCP client (such as ChatGPT or Gemini) with OAuth 2.1 + PKCE (`S256`), sign in if needed, choose which organization to connect, and grant read-only (`mcp:read`) access.

## Entry points
- External OAuth 2.1 client sends the browser to `https://auth.falak.<env>/oauth/authorize` with `response_type=code`, `client_id`, `redirect_uri`, `code_challenge`, `code_challenge_method=S256`, `state`, `resource`, and `scope=mcp:read`.
- Direct local dev URL `http://localhost:10102/oauth/authorize?...` or `http://auth.localhost:10102/oauth/authorize?...`.

## Steps
1. Parse and validate query parameters strictly before rendering actions or signing in (`parseOAuthAuthorizeParams`). If invalid or missing `S256` PKCE parameters, render the refusal card and never redirect to an unverified `redirect_uri`.
2. If unauthenticated (`auth.status === "anonymous"`), render `LoginPage` (`signIn` without binding a host tenant) so the person signs into their Orbit account on `auth.falak.<env>`.
3. Once authenticated, call `POST /api/v1/oauth/clients/resolve` to verify `client_id`, exact `redirect_uri`, and normalized `scopes`, while loading organizations via `GET /api/v1/orgs`.
4. Show the client name, verified host/source, requested read-only scope (`mcp:read`), explicit read-only reassurance notice, and `SelectableOptionCard` list of the account's organizations (pre-selecting when one org exists).
5. On «تأیید و اتصال» (Approve and connect): call `POST /api/v1/oauth/codes` with `org_id`, verified parameters, and PKCE challenge, then redirect browser to `${redirect_uri}?code=...&state=...`.
6. On «انصراف» (Cancel): redirect browser to `${redirect_uri}?error=access_denied&state=...` only after the client and `redirect_uri` have been verified.

## Rules
- Served on `auth.falak.<env>` and localhost only (`proxy-logic.ts`); other reserved subdomains (`mcp.`, `www.`, `admin.`) redirect to the bare host.
- **MCP endpoint URL source:** `McpEndpointCard` and the default OAuth `resource` use `NEXT_PUBLIC_MCP_URL` when set. When it is unset or blank, `defaultMcpResource` maps `auth.falak.manova.space` to `https://mcp.falak.manova.space/mcp`, `auth.falak.demo.manova.space` to `https://mcp.falak.demo.manova.space/mcp`, and any other origin to the demo URL.
- Always binds a delegated connection to a single explicit `org_id`.
- Read-only scope `mcp:read` only in v1; effective permissions and masking are enforced on every MCP call.
- Never redirects to an unverified `redirect_uri`.

## Acceptance
- Unauthenticated visit prompts sign-in, then immediately proceeds to org picker + consent without losing OAuth query parameters.
- Multi-org account picks an organization explicitly before code issuance.
- Invalid `client_id`, mismatched `redirect_uri`, or non-`S256` PKCE renders an inline error card without redirecting.
- Denying redirects back with `error=access_denied` only for a verified client redirect URI.

## Screens
- `/oauth/authorize` (sign-in, consent & org picker, invalid-request refusal) at 390, 768, 1440

## Operator OAuth 2.1 client configuration (`orbit-auth`)
- **CIMD:** Set `AUTH_OAUTH_CIMD_ENABLED=true` on `orbit-auth` for clients that publish HTTPS Client ID Metadata Documents (such as ChatGPT Apps SDK).
- **Predefined clients (`AUTH_OAUTH_CLIENTS`):** Gemini (Google Connected Apps) requires either DCR (deferred) or a pre-registered client entry in `AUTH_OAUTH_CLIENTS` (JSON array on `orbit-auth`):
  ```json
  [
    {
      "client_id": "gemini-mcp",
      "client_name": "Gemini",
      "redirect_uris": ["https://oauth-redirect.googleusercontent.com/r/<connector-id>"]
    }
  ]
  ```
- **User allowance:** Users in `owner`, `admin`, and `developer` roles have `settings.mcp.use` by default; other members must be assigned the `mcp_user` role before `/oauth/authorize` issues an authorization code.
