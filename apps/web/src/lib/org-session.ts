/**
 * Server-side organization switch. The Orbit refresh token lives in an
 * HttpOnly cookie that browser scripts cannot read, so `POST /session/org`
 * must be sent from a route handler that reads the cookie, forwards it to the
 * gateway, and writes the rotated cookie back with the same format the
 * existing `/auth/refresh` route uses.
 */

export const REFRESH_COOKIE = "fryto_refresh";
export const REFRESH_COOKIE_PATH = "/api/v1";
export const REFRESH_COOKIE_MAX_AGE_SECONDS = 30 * 24 * 60 * 60;

const ORG_SWITCH_TIMEOUT_MS = 15_000;

const DEFAULT_API_ORIGIN = "http://localhost:16000";

/** Where the Next rewrite sends `/api/v1/*`; the route handler uses the same origin. */
export function apiOrigin(): string {
  return (process.env.API_INTERNAL_URL || DEFAULT_API_ORIGIN).replace(
    /\/$/,
    "",
  );
}

export type OrgSwitchCookie = {
  name: string;
  value: string;
  options: {
    path: string;
    httpOnly: true;
    secure: boolean;
    sameSite: "strict";
    expires: Date;
  };
};

export type OrgSwitchOutcome = {
  status: number;
  /** Safe to send to the browser: never the refresh token. */
  body: Record<string, string>;
  cookie?: OrgSwitchCookie;
};

type HandleOrgSwitchInput = {
  orgId: unknown;
  refreshToken: string | null;
  fetchImpl: typeof fetch;
  apiBase: string;
  secure: boolean;
  now?: Date;
};

function field(body: unknown, key: string): string | null {
  if (typeof body !== "object" || body === null) return null;
  const value = (body as Record<string, unknown>)[key];
  return typeof value === "string" && value ? value : null;
}

export async function handleOrgSwitch({
  orgId,
  refreshToken,
  fetchImpl,
  apiBase,
  secure,
  now = new Date(),
}: HandleOrgSwitchInput): Promise<OrgSwitchOutcome> {
  if (typeof orgId !== "string" || !orgId.trim()) {
    return { status: 400, body: { error: "invalid_org" } };
  }
  if (!refreshToken) {
    return { status: 401, body: { error: "session_expired" } };
  }

  let upstream: Response;
  try {
    upstream = await fetchImpl(
      `${apiBase.replace(/\/$/, "")}/api/v1/session/org`,
      {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          org_id: orgId.trim(),
          refresh_token: refreshToken,
        }),
        cache: "no-store",
        signal: AbortSignal.timeout(ORG_SWITCH_TIMEOUT_MS),
      },
    );
  } catch {
    return { status: 502, body: { error: "session_unavailable" } };
  }

  let payload: unknown = null;
  try {
    payload = await upstream.json();
  } catch {}

  if (!upstream.ok) {
    const error = field(payload, "error") ?? "org_switch_failed";
    const module = field(payload, "module");
    return {
      status: upstream.status,
      body: module ? { error, module } : { error },
    };
  }

  const accessToken = field(payload, "access_token");
  const rotatedRefresh = field(payload, "refresh_token");
  if (!accessToken || !rotatedRefresh) {
    return { status: 502, body: { error: "invalid_session_response" } };
  }

  const expiresAt = field(payload, "expires_at");
  return {
    status: 200,
    body: expiresAt
      ? { access_token: accessToken, expires_at: expiresAt }
      : { access_token: accessToken },
    cookie: {
      name: REFRESH_COOKIE,
      value: rotatedRefresh,
      options: {
        path: REFRESH_COOKIE_PATH,
        httpOnly: true,
        secure,
        sameSite: "strict",
        expires: new Date(
          now.getTime() + REFRESH_COOKIE_MAX_AGE_SECONDS * 1000,
        ),
      },
    },
  };
}
