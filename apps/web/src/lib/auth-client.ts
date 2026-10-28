import type { AuthenticatedRequest } from "@fryto/ops-core";

export type SessionRole = "developer" | "admin" | "supervisor" | "staff";

export type Session = {
  subject: string;
  /** Self-reported name; empty until the account sets one. */
  displayName: string;
  roles: SessionRole[];
  permissions: string[];
};

export type AuthState =
  | { status: "loading"; session: null }
  | { status: "anonymous"; session: null }
  | { status: "authenticated"; session: Session };

export class AuthError extends Error {
  constructor(
    readonly kind: "invalid" | "unavailable",
    message: string,
  ) {
    super(message);
    this.name = "AuthError";
  }
}

const API_BASE = "/api/v1";
const ROLES: readonly SessionRole[] = [
  "developer",
  "admin",
  "supervisor",
  "staff",
];

// The access token lives in memory only. The refresh token is an HttpOnly
// cookie set by the API, so scripts never see it.
let accessToken: string | null = null;
let state: AuthState = { status: "loading", session: null };
let started = false;
let refreshInFlight: Promise<boolean> | null = null;
const listeners = new Set<() => void>();

function setState(next: AuthState) {
  state = next;
  for (const listener of listeners) listener();
}

function clearSession() {
  accessToken = null;
  setState({ status: "anonymous", session: null });
}

export function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function getState(): AuthState {
  return state;
}

async function readSession(token: string): Promise<Session> {
  const response = await fetch(`${API_BASE}/auth/session`, {
    headers: { Authorization: `Bearer ${token}` },
    credentials: "include",
  });
  if (!response.ok) throw new Error("session unavailable");
  const body = (await response.json()) as {
    subject?: string;
    display_name?: string;
    roles?: string[];
    permissions?: string[];
  };
  if (!body.subject) throw new Error("session has no subject");
  return {
    subject: body.subject,
    displayName: body.display_name ?? "",
    roles: (body.roles ?? []).filter((role): role is SessionRole =>
      (ROLES as readonly string[]).includes(role),
    ),
    permissions: body.permissions ?? [],
  };
}

async function acceptToken(token: string) {
  const session = await readSession(token);
  accessToken = token;
  setState({ status: "authenticated", session });
}

async function tokenFrom(response: Response): Promise<string> {
  const body = (await response.json()) as { access_token?: string };
  if (!body.access_token) throw new Error("response has no access token");
  return body.access_token;
}

/** Exchanges the refresh cookie for a new access token. Concurrent calls share one request. */
export function refresh(): Promise<boolean> {
  refreshInFlight ??= (async () => {
    try {
      const response = await fetch(`${API_BASE}/auth/refresh`, {
        method: "POST",
        credentials: "include",
      });
      if (!response.ok) {
        clearSession();
        return false;
      }
      await acceptToken(await tokenFrom(response));
      return true;
    } catch {
      clearSession();
      return false;
    } finally {
      refreshInFlight = null;
    }
  })();
  return refreshInFlight;
}

/** Restores a session from the refresh cookie once per page load. */
export function start() {
  if (started) return;
  started = true;
  void refresh();
}

export async function signIn(identifier: string, password: string) {
  let response: Response;
  try {
    response = await fetch(`${API_BASE}/auth/login`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      credentials: "include",
      body: JSON.stringify({ identifier, password }),
    });
  } catch {
    throw new AuthError("unavailable", "sign-in service unreachable");
  }
  if (response.status === 401 || response.status === 403) {
    throw new AuthError("invalid", "credentials rejected");
  }
  if (!response.ok) {
    throw new AuthError("unavailable", `sign-in failed (${response.status})`);
  }
  try {
    await acceptToken(await tokenFrom(response));
  } catch {
    clearSession();
    throw new AuthError("unavailable", "sign-in response was not usable");
  }
}

export async function signOut() {
  clearSession();
  try {
    await fetch(`${API_BASE}/auth/logout`, {
      method: "POST",
      credentials: "include",
    });
  } catch {}
}

/** Authenticated request adapter for the typed API client; paths are relative to /api/v1. */
export const authenticatedRequest: AuthenticatedRequest = async (
  path,
  init,
) => {
  const url = `${API_BASE}${path.startsWith("/") ? path : `/${path}`}`;
  const send = (token: string | null) => {
    const headers = new Headers(init?.headers);
    if (token) headers.set("Authorization", `Bearer ${token}`);
    if (!headers.has("Content-Type") && init?.body) {
      headers.set("Content-Type", "application/json");
    }
    return fetch(url, { ...init, headers, credentials: "include" });
  };
  let response = await send(accessToken);
  if (response.status === 401 && (await refresh())) {
    response = await send(accessToken);
  }
  return response;
};

/** Saves the signed-in account's name and keeps the session in step with it. */
export async function updateDisplayName(name: string): Promise<void> {
  const displayName = name.trim().replace(/\s+/g, " ");
  const response = await authenticatedRequest("/auth/profile", {
    method: "PUT",
    body: JSON.stringify({ display_name: displayName }),
  });
  if (!response.ok) {
    throw new AuthError(
      "unavailable",
      `profile update failed (${response.status})`,
    );
  }
  if (state.status === "authenticated") {
    setState({
      status: "authenticated",
      session: { ...state.session, displayName },
    });
  }
}

/** Test-only: resets module state between cases. */
export function resetForTests() {
  accessToken = null;
  state = { status: "loading", session: null };
  started = false;
  refreshInFlight = null;
  listeners.clear();
}
