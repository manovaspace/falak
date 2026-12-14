import { authenticatedRequest } from "./auth-client";

export type OAuthAuthorizeRequest = {
  clientId: string;
  redirectUri: string;
  state: string;
  resource: string;
  scopes: string[];
  codeChallenge: string;
  codeChallengeMethod: "S256";
};

export type ResolvedOAuthClient = {
  clientId: string;
  clientName: string;
  redirectUris: string[];
  scopes: string[];
  isPublic: boolean;
  source: string;
};

export type IssuedOAuthCode = {
  code: string;
  connectionId: string;
  clientName: string;
  scopes: string[];
  expiresAt: string;
};

const PKCE_S256_RE = /^[A-Za-z0-9_-]{43}$/;

function isAllowedRedirectUri(raw: string): boolean {
  try {
    const parsed = new URL(raw);
    if (parsed.hash) return false;
    if (parsed.protocol === "https:") return parsed.hostname.length > 0;
    if (parsed.protocol === "http:") {
      return (
        parsed.hostname === "localhost" ||
        parsed.hostname === "127.0.0.1" ||
        parsed.hostname === "::1"
      );
    }
    return false;
  } catch {
    return false;
  }
}

export function defaultMcpResource(locationOrigin?: string): string {
  if (locationOrigin) {
    try {
      const parsed = new URL(locationOrigin);
      const host = parsed.hostname.toLowerCase();
      if (host === "auth.falak.manova.space") {
        return "https://mcp.falak.manova.space/mcp";
      }
      if (host === "auth.falak.demo.manova.space") {
        return "https://mcp.falak.demo.manova.space/mcp";
      }
    } catch {
      // fall through to demo resource
    }
  }
  return "https://mcp.falak.demo.manova.space/mcp";
}

/**
 * Validate OAuth 2.1 authorization code + PKCE query parameters.
 * Returns null if any required parameter is absent, malformed, or insecure.
 */
export function parseOAuthAuthorizeParams(
  params: URLSearchParams,
  locationOrigin?: string,
): OAuthAuthorizeRequest | null {
  if (params.get("response_type") !== "code") return null;
  const clientId = (params.get("client_id") ?? "").trim();
  const redirectUri = (params.get("redirect_uri") ?? "").trim();
  const codeChallenge = (params.get("code_challenge") ?? "").trim();
  const method = (params.get("code_challenge_method") ?? "").trim();
  const state = params.get("state") ?? "";
  if (!clientId || !redirectUri || !isAllowedRedirectUri(redirectUri)) {
    return null;
  }
  if (method !== "S256" || !PKCE_S256_RE.test(codeChallenge)) {
    return null;
  }
  const rawResource = (params.get("resource") ?? "").trim();
  const resource = rawResource || defaultMcpResource(locationOrigin);
  if (!isAllowedRedirectUri(resource)) return null;

  const rawScopes = (params.get("scope") ?? "")
    .split(/\s+/)
    .map((s) => s.trim())
    .filter(Boolean);
  const scopes =
    rawScopes.length > 0 ? Array.from(new Set(rawScopes)) : ["mcp:read"];
  return {
    clientId,
    redirectUri,
    state,
    resource,
    scopes,
    codeChallenge,
    codeChallengeMethod: "S256",
  };
}

export function buildOAuthCallbackUrl(
  redirectUri: string,
  params: { code?: string; error?: string; state?: string },
): string {
  const url = new URL(redirectUri);
  if (params.code) url.searchParams.set("code", params.code);
  if (params.error) url.searchParams.set("error", params.error);
  if (params.state) url.searchParams.set("state", params.state);
  return url.toString();
}

export async function resolveOAuthClient(
  req: OAuthAuthorizeRequest,
): Promise<ResolvedOAuthClient> {
  const response = await authenticatedRequest("/oauth/clients/resolve", {
    method: "POST",
    body: JSON.stringify({
      client_id: req.clientId,
      redirect_uri: req.redirectUri,
      scopes: req.scopes,
    }),
  });
  if (!response.ok) {
    throw new OAuthConsentError(
      response.status === 404 || response.status === 400
        ? "invalid_request"
        : "unavailable",
    );
  }
  const body = (await response.json()) as Record<string, unknown>;
  return {
    clientId: String(body.client_id ?? req.clientId),
    clientName: String(body.client_name ?? req.clientId),
    redirectUris: Array.isArray(body.redirect_uris)
      ? body.redirect_uris.map(String)
      : [],
    scopes: Array.isArray(body.scopes) ? body.scopes.map(String) : req.scopes,
    isPublic: Boolean(body.is_public),
    source: String(body.source ?? "predefined"),
  };
}

export async function issueOAuthAuthorizationCode(
  req: OAuthAuthorizeRequest,
  orgId: string,
): Promise<IssuedOAuthCode> {
  const response = await authenticatedRequest("/oauth/codes", {
    method: "POST",
    body: JSON.stringify({
      org_id: orgId,
      client_id: req.clientId,
      redirect_uri: req.redirectUri,
      resource: req.resource,
      scopes: req.scopes,
      code_challenge: req.codeChallenge,
      code_challenge_method: req.codeChallengeMethod,
    }),
  });
  if (!response.ok) {
    if (response.status === 403) {
      throw new OAuthConsentError("forbidden");
    }
    throw new OAuthConsentError("failed");
  }
  const body = (await response.json()) as Record<string, unknown>;
  return {
    code: String(body.code ?? ""),
    connectionId: String(body.connection_id ?? ""),
    clientName: String(body.client_name ?? req.clientId),
    scopes: Array.isArray(body.scopes) ? body.scopes.map(String) : req.scopes,
    expiresAt: String(body.expires_at ?? ""),
  };
}

export class OAuthConsentError extends Error {
  readonly kind: "invalid_request" | "forbidden" | "unavailable" | "failed";
  constructor(
    kind: "invalid_request" | "forbidden" | "unavailable" | "failed",
  ) {
    super(kind);
    this.kind = kind;
  }
}
