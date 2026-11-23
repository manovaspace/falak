// Keycloak OIDC helpers for the staff console (authorization code + PKCE).
// Pure helpers come first. The network helpers at the bottom are the only I/O in this file.

export const TX_COOKIE = "falak_oidc_tx";
export const SESSION_COOKIE = "falak_staff_session";
export const TX_MAX_AGE_SECONDS = 600;
export const SESSION_MAX_AGE_SECONDS = 8 * 60 * 60;

export const OIDC_SCOPE = "openid profile email";
export const DEFAULT_OIDC_ISSUER =
  "https://identity.internal.manova.space/realms/staff";
export const DEFAULT_OIDC_CLIENT_ID = "falak-console";

export const CALLBACK_PATH = "/auth/callback";
export const HOME_PATH = "/";
export const AUTH_FAILED_PATH = "/?auth=failed";

const EXPIRY_MARGIN_MS = 30_000;
const NETWORK_TIMEOUT_MS = 10_000;

export interface TxCookie {
  state: string;
  nonce: string;
  verifier: string;
}

export interface SessionCookie {
  accessToken: string;
  refreshToken: string | null;
  expiresAt: number;
}

export interface TokenResponse {
  accessToken: string;
  expiresIn: number;
  refreshToken?: string;
  idToken?: string;
}

export interface Discovery {
  authorizationEndpoint: string;
  tokenEndpoint: string;
  endSessionEndpoint: string | null;
}

export interface StaffClaims {
  subject: string;
  name: string | null;
  email: string | null;
  isStaff: boolean;
}

export interface OidcConfig {
  issuer: string;
  clientId: string;
}

export function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function toBase64Url(bytes: Uint8Array): string {
  let binary = "";
  for (const byte of bytes) binary += String.fromCharCode(byte);
  return btoa(binary)
    .replace(/\+/g, "-")
    .replace(/\//g, "_")
    .replace(/=+$/, "");
}

function fromBase64Url(input: string): Uint8Array | null {
  if (!/^[A-Za-z0-9_-]+$/.test(input) || input.length % 4 === 1) return null;
  const base64 = input.replace(/-/g, "+").replace(/_/g, "/");
  const padded = base64 + "=".repeat((4 - (base64.length % 4)) % 4);
  try {
    const binary = atob(padded);
    return Uint8Array.from(binary, (char) => char.charCodeAt(0));
  } catch {
    return null;
  }
}

// randomToken(48) yields a 64-character base64url string, which is a valid PKCE verifier.
export function randomToken(bytes: number): string {
  const buffer = new Uint8Array(bytes);
  crypto.getRandomValues(buffer);
  return toBase64Url(buffer);
}

// S256 code challenge: base64url(SHA-256(verifier)), RFC 7636 section 4.2.
export async function pkceChallenge(verifier: string): Promise<string> {
  const digest = await crypto.subtle.digest(
    "SHA-256",
    new TextEncoder().encode(verifier),
  );
  return toBase64Url(new Uint8Array(digest));
}

export function buildAuthorizeUrl(
  endpoint: string,
  params: {
    clientId: string;
    redirectUri: string;
    state: string;
    nonce: string;
    codeChallenge: string;
  },
): string {
  const url = new URL(endpoint);
  url.searchParams.set("response_type", "code");
  url.searchParams.set("client_id", params.clientId);
  url.searchParams.set("redirect_uri", params.redirectUri);
  url.searchParams.set("scope", OIDC_SCOPE);
  url.searchParams.set("state", params.state);
  url.searchParams.set("nonce", params.nonce);
  url.searchParams.set("code_challenge", params.codeChallenge);
  url.searchParams.set("code_challenge_method", "S256");
  return url.toString();
}

// Validates a token endpoint JSON body. Never throws.
export function parseTokenResponse(json: unknown): TokenResponse | null {
  if (!isRecord(json)) return null;
  const { access_token, expires_in, refresh_token, id_token } = json;
  if (typeof access_token !== "string" || access_token === "") return null;
  if (typeof expires_in !== "number" || !Number.isFinite(expires_in)) {
    return null;
  }
  if (refresh_token !== undefined && typeof refresh_token !== "string") {
    return null;
  }
  if (id_token !== undefined && typeof id_token !== "string") return null;

  const result: TokenResponse = {
    accessToken: access_token,
    expiresIn: expires_in,
  };
  if (typeof refresh_token === "string") result.refreshToken = refresh_token;
  if (typeof id_token === "string") result.idToken = id_token;
  return result;
}

// Validates an OpenID discovery document. Never throws.
export function parseDiscovery(json: unknown): Discovery | null {
  if (!isRecord(json)) return null;
  const { authorization_endpoint, token_endpoint, end_session_endpoint } = json;
  if (!isHttpUrl(authorization_endpoint) || !isHttpUrl(token_endpoint)) {
    return null;
  }
  return {
    authorizationEndpoint: authorization_endpoint,
    tokenEndpoint: token_endpoint,
    endSessionEndpoint: isHttpUrl(end_session_endpoint)
      ? end_session_endpoint
      : null,
  };
}

function isHttpUrl(value: unknown): value is string {
  if (typeof value !== "string" || value === "") return false;
  try {
    const url = new URL(value);
    return url.protocol === "https:" || url.protocol === "http:";
  } catch {
    return false;
  }
}

export function tokenExpiresAt(nowMs: number, expiresIn: number): number {
  return nowMs + expiresIn * 1000 - EXPIRY_MARGIN_MS;
}

// Builds the session cookie value. Keeps the previous refresh token when the
// response does not rotate it.
export function sessionFromTokens(
  tokens: TokenResponse,
  nowMs: number,
  previousRefreshToken: string | null,
): SessionCookie {
  return {
    accessToken: tokens.accessToken,
    refreshToken: tokens.refreshToken ?? previousRefreshToken,
    expiresAt: tokenExpiresAt(nowMs, tokens.expiresIn),
  };
}

export function isSessionExpired(
  session: SessionCookie,
  nowMs: number,
): boolean {
  return session.expiresAt <= nowMs;
}

// Reads the JWT payload WITHOUT verifying the signature. Display and routing only.
export function decodeJwtPayload(
  token: string,
): Record<string, unknown> | null {
  const parts = token.split(".");
  if (parts.length !== 3 || !parts[1]) return null;
  const bytes = fromBase64Url(parts[1]);
  if (!bytes) return null;
  try {
    const text = new TextDecoder("utf-8", { fatal: true }).decode(bytes);
    const value: unknown = JSON.parse(text);
    return isRecord(value) ? value : null;
  } catch {
    return null;
  }
}

// Display only. The API verifies the token and its audience.
export function decodeClaims(token: string): StaffClaims | null {
  const payload = decodeJwtPayload(token);
  if (!payload) return null;
  const subject = payload.sub;
  if (typeof subject !== "string" || subject === "") return null;
  const realmAccess = payload.realm_access;
  const roles =
    isRecord(realmAccess) && Array.isArray(realmAccess.roles)
      ? realmAccess.roles
      : [];
  return {
    subject,
    name: typeof payload.name === "string" ? payload.name : null,
    email: typeof payload.email === "string" ? payload.email : null,
    isStaff: roles.includes("staff"),
  };
}

export function idTokenNonceMatches(idToken: string, nonce: string): boolean {
  const payload = decodeJwtPayload(idToken);
  return payload !== null && payload.nonce === nonce;
}

// Pure decision for the callback. Any error, a missing code or state, or a
// state mismatch fails.
export type CallbackDecision =
  | { ok: true; code: string; tx: TxCookie }
  | { ok: false };

export function decideCallback(
  params: { code: string | null; state: string | null; error: string | null },
  tx: TxCookie | null,
): CallbackDecision {
  if (params.error) return { ok: false };
  if (!params.code || !params.state) return { ok: false };
  if (!tx || tx.state !== params.state) return { ok: false };
  return { ok: true, code: params.code, tx };
}

export function parseTxCookie(raw: string | null | undefined): TxCookie | null {
  const value = parseJsonRecord(raw);
  if (!value) return null;
  const { state, nonce, verifier } = value;
  if (typeof state !== "string" || state === "") return null;
  if (typeof nonce !== "string" || nonce === "") return null;
  if (typeof verifier !== "string" || verifier === "") return null;
  return { state, nonce, verifier };
}

export function parseSessionCookie(
  raw: string | null | undefined,
): SessionCookie | null {
  const value = parseJsonRecord(raw);
  if (!value) return null;
  const { accessToken, refreshToken, expiresAt } = value;
  if (typeof accessToken !== "string" || accessToken === "") return null;
  if (typeof expiresAt !== "number" || !Number.isFinite(expiresAt)) return null;
  if (
    refreshToken !== undefined &&
    refreshToken !== null &&
    typeof refreshToken !== "string"
  ) {
    return null;
  }
  return {
    accessToken,
    refreshToken:
      typeof refreshToken === "string" && refreshToken !== ""
        ? refreshToken
        : null,
    expiresAt,
  };
}

function parseJsonRecord(
  raw: string | null | undefined,
): Record<string, unknown> | null {
  if (!raw) return null;
  try {
    const value: unknown = JSON.parse(raw);
    return isRecord(value) ? value : null;
  } catch {
    return null;
  }
}

// Reads one cookie value from a Cookie request header.
export function readCookie(header: string | null, name: string): string | null {
  if (!header) return null;
  for (const part of header.split(";")) {
    const trimmed = part.trim();
    const eq = trimmed.indexOf("=");
    if (eq === -1) continue;
    if (trimmed.slice(0, eq) !== name) continue;
    try {
      return decodeURIComponent(trimmed.slice(eq + 1));
    } catch {
      return null;
    }
  }
  return null;
}

export function serializeCookie(
  name: string,
  value: string,
  options: { maxAgeSeconds: number; secure: boolean },
): string {
  const parts = [
    `${name}=${encodeURIComponent(value)}`,
    "Path=/",
    `Max-Age=${options.maxAgeSeconds}`,
    "HttpOnly",
    "SameSite=Lax",
  ];
  if (options.secure) parts.push("Secure");
  return parts.join("; ");
}

export function expireCookie(name: string, secure: boolean): string {
  return serializeCookie(name, "", { maxAgeSeconds: 0, secure });
}

// The public origin of the request. Behind Caddy the app sees http and the
// internal host, so X-Forwarded-Proto and X-Forwarded-Host win when present.
export function requestOrigin(request: Request): URL {
  const url = new URL(request.url);
  const proto = request.headers
    .get("x-forwarded-proto")
    ?.split(",")[0]
    ?.trim()
    .toLowerCase();
  if (proto === "http" || proto === "https") url.protocol = `${proto}:`;
  const host = request.headers.get("x-forwarded-host")?.split(",")[0]?.trim();
  if (host) {
    try {
      // Set hostname and port together: the host setter keeps the old port
      // when the forwarded host names none.
      const forwarded = new URL(`${url.protocol}//${host}`);
      url.hostname = forwarded.hostname;
      url.port = forwarded.port;
    } catch {
      // A malformed forwarded host keeps the request's own host.
    }
  }
  return url;
}

export function isSecureRequest(request: Request): boolean {
  return requestOrigin(request).protocol === "https:";
}

// Redirect URI is the public origin plus CALLBACK_PATH.
export function callbackUri(request: Request): string {
  return new URL(CALLBACK_PATH, requestOrigin(request)).toString();
}

export function redirectResponse(
  location: string,
  cookies: string[],
  status = 302,
): Response {
  const headers = new Headers({ Location: location });
  for (const cookie of cookies) headers.append("Set-Cookie", cookie);
  return new Response(null, { status, headers });
}

// A path on the public origin of the request. request.url carries the bind
// address of the server (0.0.0.0 in the container), so redirects use the
// forwarded origin instead.
export function publicUrl(request: Request, path: string): string {
  return new URL(path, requestOrigin(request)).toString();
}

export function homeResponse(request: Request, cookies: string[]): Response {
  return redirectResponse(publicUrl(request, HOME_PATH), cookies);
}

export function failedResponse(
  request: Request,
  cookies: string[] = [],
): Response {
  return redirectResponse(publicUrl(request, AUTH_FAILED_PATH), cookies);
}

export function jsonResponse(
  status: number,
  body: unknown,
  cookies: string[] = [],
): Response {
  const headers = new Headers({
    "content-type": "application/json; charset=utf-8",
    "cache-control": "no-store",
  });
  for (const cookie of cookies) headers.append("Set-Cookie", cookie);
  return new Response(JSON.stringify(body), { status, headers });
}

// Reads the configuration from the environment. Throws a clear error when an
// env value resolves to an invalid issuer URL.
export function oidcConfig(
  env: Record<string, string | undefined> = process.env,
): OidcConfig {
  const issuer = (env.FALAK_OIDC_ISSUER ?? "").trim() || DEFAULT_OIDC_ISSUER;
  const clientId =
    (env.FALAK_OIDC_CLIENT_ID ?? "").trim() || DEFAULT_OIDC_CLIENT_ID;
  if (!isHttpUrl(issuer)) {
    throw new Error("FALAK_OIDC_ISSUER must be an http(s) URL");
  }
  return { issuer: issuer.replace(/\/+$/, ""), clientId };
}

// ---------------------------------------------------------------------------
// Network helpers. These never throw; they return null on any failure.
// ---------------------------------------------------------------------------

let discoveryCache: { issuer: string; doc: Discovery } | null = null;

export async function loadDiscovery(issuer: string): Promise<Discovery | null> {
  if (discoveryCache?.issuer === issuer) return discoveryCache.doc;
  try {
    const response = await fetch(`${issuer}/.well-known/openid-configuration`, {
      headers: { accept: "application/json" },
      cache: "no-store",
      signal: AbortSignal.timeout(NETWORK_TIMEOUT_MS),
    });
    if (!response.ok) return null;
    const doc = parseDiscovery(await response.json());
    if (doc) discoveryCache = { issuer, doc };
    return doc;
  } catch {
    return null;
  }
}

export async function postTokenRequest(
  endpoint: string,
  params: URLSearchParams,
): Promise<TokenResponse | null> {
  try {
    const response = await fetch(endpoint, {
      method: "POST",
      headers: {
        "content-type": "application/x-www-form-urlencoded",
        accept: "application/json",
      },
      body: params,
      cache: "no-store",
      signal: AbortSignal.timeout(NETWORK_TIMEOUT_MS),
    });
    if (!response.ok) return null;
    return parseTokenResponse(await response.json());
  } catch {
    return null;
  }
}
