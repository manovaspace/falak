// Pure helpers for the same-origin API proxy (/api-proxy/...). The proxy reads
// the Keycloak access token from the httpOnly session cookie and sends it
// upstream as a bearer token, so the browser never holds the token.

import {
  loadDiscovery,
  type OidcConfig,
  oidcConfig,
  postTokenRequest,
  type SessionCookie,
  sessionFromTokens,
} from "./oidc";

export const API_PROXY_PREFIX = "/api-proxy";
export const DEFAULT_API_ORIGIN = "http://localhost:10101";
export const API_TIMEOUT_MS = 30_000;

// Request headers that never leave the proxy: the browser cookie, the caller's
// own Authorization, the public host, and hop-by-hop headers (RFC 9110 7.6.1).
const DROPPED_REQUEST_HEADERS = new Set([
  "authorization",
  "connection",
  "cookie",
  "host",
  "keep-alive",
  "proxy-authenticate",
  "proxy-authorization",
  "te",
  "trailer",
  "transfer-encoding",
  "upgrade",
]);

// Same variable and fallback as the rewrite in next.config.ts.
export function apiOrigin(
  env: Record<string, string | undefined> = process.env,
): string {
  return (env.API_INTERNAL_URL || DEFAULT_API_ORIGIN).replace(/\/+$/, "");
}

// Maps a proxy pathname (/api-proxy/<path>) to the upstream path (/<path>).
// Segments stay percent-encoded exactly as sent. Returns null when the prefix is
// missing, a segment is empty, or a segment decodes to "." or "..".
export function upstreamPath(pathname: string): string | null {
  const prefix = `${API_PROXY_PREFIX}/`;
  if (!pathname.startsWith(prefix)) return null;
  const rest = pathname.slice(prefix.length);
  for (const segment of rest.split("/")) {
    if (segment === "") return null;
    let decoded: string;
    try {
      decoded = decodeURIComponent(segment);
    } catch {
      return null;
    }
    if (decoded === "." || decoded === "..") return null;
  }
  return `/${rest}`;
}

// Full upstream URL for one proxied request; search includes its leading "?".
export function upstreamUrl(
  origin: string,
  pathname: string,
  search: string,
): string | null {
  const path = upstreamPath(pathname);
  return path === null ? null : `${origin}${path}${search}`;
}

// Copies the caller's headers except the dropped set, then sets the bearer
// token. The caller's Authorization never survives.
export function forwardedHeaders(
  incoming: Headers,
  accessToken: string,
): Headers {
  const headers = new Headers();
  incoming.forEach((value, name) => {
    if (!DROPPED_REQUEST_HEADERS.has(name.toLowerCase())) {
      headers.set(name, value);
    }
  });
  headers.set("authorization", `Bearer ${accessToken}`);
  return headers;
}

// Refresh-token rotation makes a second use of the same refresh token fail, so
// concurrent proxied requests with one expired cookie share one exchange.
const inFlightRefreshes = new Map<string, Promise<SessionCookie | null>>();

// Exchanges the refresh token for a new session. Null on any failure.
export function refreshSession(
  session: SessionCookie,
  nowMs: number,
): Promise<SessionCookie | null> {
  const key = session.refreshToken;
  if (!key) return Promise.resolve(null);
  const existing = inFlightRefreshes.get(key);
  if (existing) return existing;
  const pending = exchangeRefreshToken(session, nowMs).finally(() => {
    inFlightRefreshes.delete(key);
  });
  inFlightRefreshes.set(key, pending);
  return pending;
}

// Mirrors the refresh step of the /auth/session route.
async function exchangeRefreshToken(
  session: SessionCookie,
  nowMs: number,
): Promise<SessionCookie | null> {
  if (!session.refreshToken) return null;
  let config: OidcConfig;
  try {
    config = oidcConfig();
  } catch {
    return null;
  }
  const discovery = await loadDiscovery(config.issuer);
  if (!discovery) return null;
  const tokens = await postTokenRequest(
    discovery.tokenEndpoint,
    new URLSearchParams({
      grant_type: "refresh_token",
      refresh_token: session.refreshToken,
      client_id: config.clientId,
    }),
  );
  if (!tokens) return null;
  return sessionFromTokens(tokens, nowMs, session.refreshToken);
}
