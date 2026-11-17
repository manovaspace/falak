import {
  decodeClaims,
  expireCookie,
  isSecureRequest,
  isSessionExpired,
  jsonResponse,
  loadDiscovery,
  type OidcConfig,
  oidcConfig,
  parseSessionCookie,
  postTokenRequest,
  readCookie,
  SESSION_COOKIE,
  SESSION_MAX_AGE_SECONDS,
  type SessionCookie,
  serializeCookie,
  sessionFromTokens,
} from "@/lib/oidc";

export const runtime = "nodejs";
export const dynamic = "force-dynamic";

export async function GET(request: Request) {
  const secure = isSecureRequest(request);
  const clear = expireCookie(SESSION_COOKIE, secure);
  const unauthenticated = (cookies: string[] = []) =>
    jsonResponse(401, { authenticated: false }, cookies);

  const raw = readCookie(request.headers.get("cookie"), SESSION_COOKIE);
  if (raw === null) return unauthenticated();

  let session: SessionCookie | null = parseSessionCookie(raw);
  if (!session) return unauthenticated([clear]);

  const now = Date.now();
  let refreshed = false;
  if (isSessionExpired(session, now)) {
    const refreshToken = session.refreshToken;
    if (!refreshToken) return unauthenticated([clear]);

    let config: OidcConfig;
    try {
      config = oidcConfig();
    } catch {
      return unauthenticated([clear]);
    }
    const discovery = await loadDiscovery(config.issuer);
    if (!discovery) return unauthenticated([clear]);

    const tokens = await postTokenRequest(
      discovery.tokenEndpoint,
      new URLSearchParams({
        grant_type: "refresh_token",
        refresh_token: refreshToken,
        client_id: config.clientId,
      }),
    );
    if (!tokens) return unauthenticated([clear]);

    session = sessionFromTokens(tokens, now, refreshToken);
    refreshed = true;
  }

  const claims = decodeClaims(session.accessToken);
  if (!claims) return unauthenticated([clear]);

  const cookies = refreshed
    ? [
        serializeCookie(SESSION_COOKIE, JSON.stringify(session), {
          maxAgeSeconds: SESSION_MAX_AGE_SECONDS,
          secure,
        }),
      ]
    : [];

  return jsonResponse(
    200,
    {
      authenticated: true,
      subject: claims.subject,
      name: claims.name,
      email: claims.email,
      isStaff: claims.isStaff,
    },
    cookies,
  );
}
