import type { AuthenticatedRequest } from "@falak/core";
import type { Branding } from "@falak/core/api/generated";
import {
  type AccessBlock,
  accessBlockFromResponse,
  clearAccessBlock,
  reportAccessBlock,
} from "./access-block";
import { normalizeBrandColor } from "./branding/palette";
import { clearDrafts, clearSignedOut, markSignedOut } from "./drafts";
import { isInviteRefused } from "./invite-acceptance";
import { type ModuleName, modulesFromSession } from "./modules";
import {
  getOrgDirectory,
  loadOrgDirectory,
  resetOrgDirectory,
} from "./org-directory";
import {
  type Org,
  readRememberedOrgId,
  rememberOrgId,
  resolveActiveOrg,
} from "./orgs";
import { parseSessionPlan, type SessionPlan } from "./plan";
import { resetHostTenant, resolveHostTenant } from "./tenant/host-tenant";

export type SessionRole =
  | "developer"
  | "owner"
  | "admin"
  | "supervisor"
  | "staff";

export type Session = {
  subject: string;
  /** Self-reported name; empty until the account sets one. */
  displayName: string;
  roles: SessionRole[];
  permissions: string[];
  /** Product modules the active organization enabled. */
  modules: ModuleName[];
  /** Plan the active organization is subscribed to; absent or null when none. */
  plan?: SessionPlan | null;
  /** Active organization; null when the account must still choose one. */
  org: Org | null;
  /** Organizations the account may switch between. */
  orgs: Org[];
  /** True once the organization list has been asked for. */
  orgsLoaded: boolean;
  /** Active organization branding; null or missing means the platform defaults. */
  branding?: Branding | null;
  /**
   * Set when the page is on a tenant host and the account is not a member of
   * that tenant's organization. The shell shows "not a member" and loads no
   * data; the account can sign out or open its own organization's host.
   */
  hostMismatch?: HostMismatch | null;
};

/** The tenant host the account is not a member of. */
export type HostMismatch = { slug: string; name: string };

/** Why the boot refresh could not finish. `timeout` gets the boot-time-out copy. */
export type UnavailableReason = "timeout" | "unreachable";

export type AuthState =
  | { status: "loading"; session: null }
  | { status: "anonymous"; session: null }
  | { status: "unavailable"; session: null; reason: UnavailableReason }
  | { status: "blocked"; session: null; block: AccessBlock }
  | { status: "authenticated"; session: Session };

/** Budget for one API call once signed in. */
export const REQUEST_TIMEOUT_MS = 15_000;
/** Boot refreshes fail faster so the shell can offer a retry instead of spinning. */
export const BOOT_TIMEOUT_MS = 8_000;

export class AuthError extends Error {
  constructor(
    readonly kind: "invalid" | "unavailable" | "blocked" | "org",
    message: string,
    readonly block?: AccessBlock,
  ) {
    super(message);
    this.name = "AuthError";
  }
}

const API_BASE = "/api/v1";
const ROLES: readonly SessionRole[] = [
  "developer",
  "owner",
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
// Bumped by `retry` so a stale boot refresh cannot overwrite the new attempt.
let generation = 0;
const listeners = new Set<() => void>();

function setState(next: AuthState) {
  state = next;
  for (const listener of listeners) listener();
}

function isCurrent(attempt: number) {
  return attempt === generation;
}

function clearSession(attempt?: number) {
  if (attempt !== undefined && !isCurrent(attempt)) return;
  accessToken = null;
  orgsInFlight = null;
  clearAccessBlock();
  resetOrgDirectory();
  setState({ status: "anonymous", session: null });
}

function markUnavailable(attempt: number, reason: UnavailableReason) {
  if (!isCurrent(attempt)) return;
  // Keep the memory token and the HttpOnly refresh cookie: the next retry can
  // recover, and a failed boot is not proof that the session ended.
  setState({ status: "unavailable", session: null, reason });
}

function isTimeout(error: unknown): boolean {
  if (typeof error !== "object" || error === null) return false;
  const name = (error as { name?: unknown }).name;
  return name === "TimeoutError" || name === "AbortError";
}

/**
 * `fetch` with a hard budget. The budget always rejects, even when the
 * transport ignores the abort signal, so a submit cannot stay busy forever.
 * A caller signal (TanStack Query, a wizard unmount) still cancels the request.
 */
function timedFetch(
  input: Parameters<typeof fetch>[0],
  init: RequestInit | undefined,
  budgetMs: number,
): Promise<Response> {
  const controller = new AbortController();
  const caller = init?.signal;
  const relayAbort = () => controller.abort(caller?.reason);
  if (caller) {
    if (caller.aborted) relayAbort();
    else caller.addEventListener("abort", relayAbort, { once: true });
  }

  let timer: ReturnType<typeof setTimeout> | undefined;
  const timeout = new Promise<never>((_, reject) => {
    timer = setTimeout(() => {
      const error = new Error("request timed out");
      error.name = "TimeoutError";
      controller.abort(error);
      reject(error);
    }, budgetMs);
  });

  return Promise.race([
    fetch(input, { ...init, signal: controller.signal }),
    timeout,
  ]).finally(() => {
    if (timer !== undefined) clearTimeout(timer);
    caller?.removeEventListener("abort", relayAbort);
  });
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
  const response = await timedFetch(
    `${API_BASE}/auth/session`,
    {
      headers: { Authorization: `Bearer ${token}` },
      credentials: "include",
    },
    BOOT_TIMEOUT_MS,
  );
  if (response.status === 403) {
    const block = await accessBlockFromResponse(response);
    if (block) {
      reportAccessBlock(block);
      throw new AuthError("blocked", "session blocked", block);
    }
    throw new AuthError("invalid", "session rejected");
  }
  if (response.status === 401) {
    throw new AuthError("invalid", "session rejected");
  }
  if (!response.ok) {
    throw new AuthError(
      "unavailable",
      `session unavailable (${response.status})`,
    );
  }
  const body = (await response.json()) as {
    subject?: string;
    display_name?: string;
    roles?: string[];
    permissions?: string[];
    modules?: string[];
    plan?: unknown;
    org?: unknown;
    org_id?: string;
    org_name?: string;
    branding?: unknown;
  };
  if (!body.subject)
    throw new AuthError("unavailable", "session has no subject");
  return {
    subject: body.subject,
    displayName: body.display_name ?? "",
    roles: (body.roles ?? []).filter((role): role is SessionRole =>
      (ROLES as readonly string[]).includes(role),
    ),
    permissions: body.permissions ?? [],
    modules: modulesFromSession(body.modules),
    plan: parseSessionPlan(body.plan),
    org: parseSessionOrg(body),
    orgs: [],
    orgsLoaded: false,
    branding: parseSessionBranding(body.branding),
  };
}

function stringOrNull(value: unknown): string | null {
  if (typeof value !== "string") return null;
  const trimmed = value.trim();
  return trimmed ? trimmed : null;
}

/**
 * Read the session's branding defensively. Colours must be strict #RRGGBB so
 * an unexpected session payload can never reach the theme stylesheet.
 */
export function parseSessionBranding(value: unknown): Branding | null {
  if (typeof value !== "object" || value === null) return null;
  const source = value as Record<string, unknown>;
  const displayName = stringOrNull(source.display_name);
  const primary = normalizeBrandColor(source.primary);
  const accent = normalizeBrandColor(source.accent);
  const primaryForeground = normalizeBrandColor(source.primary_foreground);
  const logoUrl = stringOrNull(source.logo_url);
  const iconUrl = stringOrNull(source.icon_url);

  if (
    displayName === null &&
    primary === null &&
    accent === null &&
    logoUrl === null &&
    iconUrl === null
  ) {
    return null;
  }

  return {
    display_name: displayName,
    primary,
    accent,
    primary_foreground: primaryForeground,
    logo_url: logoUrl,
    icon_url: iconUrl,
  };
}

/** Keep the in-memory session in step after a branding save or asset upload. */
export function setSessionBranding(branding: Branding | null): void {
  if (state.status !== "authenticated") return;
  setState({
    status: "authenticated",
    session: { ...state.session, branding },
  });
}

function parseSessionOrg(body: {
  org?: unknown;
  org_id?: string;
  org_name?: string;
}): Org | null {
  if (typeof body.org === "object" && body.org !== null) {
    const source = body.org as { id?: unknown; name?: unknown };
    if (typeof source.id === "string" && source.id) {
      return {
        id: source.id,
        name:
          typeof source.name === "string" && source.name
            ? source.name
            : source.id,
      };
    }
  }
  if (typeof body.org_id === "string" && body.org_id) {
    return {
      id: body.org_id,
      name:
        typeof body.org_name === "string" && body.org_name
          ? body.org_name
          : body.org_id,
    };
  }
  return null;
}

async function adoptSession(token: string, attempt?: number): Promise<boolean> {
  try {
    const session = await readSession(token);
    if (attempt !== undefined && !isCurrent(attempt)) return false;
    accessToken = token;
    clearAccessBlock();
    setState({ status: "authenticated", session });
    return true;
  } catch (error) {
    if (error instanceof AuthError && error.kind === "blocked") {
      if (attempt !== undefined && !isCurrent(attempt)) return false;
      // Keep the access token: the blocked screen still needs the org list and
      // the organization switch, both authenticated by this token.
      accessToken = token;
      setState({
        status: "blocked",
        session: null,
        block: error.block ?? { kind: "org" },
      });
      return false;
    }
    throw error;
  }
}

async function tokenFrom(response: Response): Promise<string> {
  const body = (await response.json()) as { access_token?: string };
  if (!body.access_token) throw new Error("response has no access token");
  return body.access_token;
}

/** Exchanges the refresh cookie for a new access token. Concurrent calls share one request. */
export function refresh(): Promise<boolean> {
  if (refreshInFlight) return refreshInFlight;
  const attempt = generation;
  const run = (async () => {
    try {
      const response = await timedFetch(
        `${API_BASE}/auth/refresh`,
        { method: "POST", credentials: "include" },
        BOOT_TIMEOUT_MS,
      );
      // Only an explicit rejection ends the session. Server faults and
      // transport failures keep the cookie and retry later.
      if (response.status === 401 || response.status === 403) {
        clearSession(attempt);
        return false;
      }
      if (!response.ok) {
        markUnavailable(attempt, "unreachable");
        return false;
      }
      const token = await tokenFrom(response);
      return await adoptSession(token, attempt);
    } catch (error) {
      if (error instanceof AuthError && error.kind === "invalid") {
        clearSession(attempt);
      } else {
        markUnavailable(attempt, isTimeout(error) ? "timeout" : "unreachable");
      }
      return false;
    }
  })();
  refreshInFlight = run;
  void run.finally(() => {
    if (refreshInFlight === run) refreshInFlight = null;
  });
  return run;
}

/** Restores a session from the refresh cookie once per page load. */
export function start(): Promise<boolean> {
  if (started) {
    return refreshInFlight ?? Promise.resolve(state.status === "authenticated");
  }
  started = true;
  return refresh();
}

/**
 * Re-runs boot after an `unavailable` result. Unlike a page reload this keeps
 * the app mounted, resets the once-per-load guards, and discards stale results.
 */
export function retry(): Promise<boolean> {
  generation += 1;
  started = false;
  refreshInFlight = null;
  orgsInFlight = null;
  clearAccessBlock();
  resetOrgDirectory();
  setState({ status: "loading", session: null });
  return start();
}

let orgsInFlight: Promise<void> | null = null;

/**
 * Fetches the account's organizations once and resolves the active one. A
 * single organization is selected silently; two or more without a remembered
 * choice leave `org` null so the shell shows the picker.
 */
export function loadOrgs(): Promise<void> {
  if (orgsInFlight) return orgsInFlight;
  const current = state;
  if (current.status === "authenticated" && current.session.orgsLoaded) {
    return Promise.resolve();
  }
  if (current.status !== "authenticated" && current.status !== "blocked") {
    return Promise.resolve();
  }

  const attempt = generation;
  const run = (async () => {
    const directory = await loadOrgDirectory(authenticatedRequest);
    const hostTenant = await resolveHostTenant();
    if (attempt !== generation) return;
    if (state.status !== "authenticated" || state.session.orgsLoaded) return;
    const session = state.session;

    // On a tenant host the host names the organization. It selects, it never
    // authorizes: the account must already be a member, and the token is
    // switched to that organization below. A non-member gets "not a member"
    // and no organization, so nothing loads under another tenant's name.
    const hostOrg = hostTenant
      ? directory.orgs.find((org) => org.id === hostTenant.orgId)
      : undefined;
    if (hostTenant && !hostOrg) {
      setState({
        status: "authenticated",
        session: {
          ...session,
          orgs: directory.orgs,
          orgsLoaded: true,
          org: null,
          hostMismatch: { slug: hostTenant.slug, name: hostTenant.name },
        },
      });
      return;
    }

    const remembered = readRememberedOrgId(session.subject);
    const currentOrgId = session.org?.id ?? null;
    const directoryOrg = currentOrgId
      ? directory.orgs.find((org) => org.id === currentOrgId)
      : undefined;
    const target =
      hostOrg ??
      directoryOrg ??
      session.org ??
      resolveActiveOrg(directory.orgs, directory.activeOrgId, remembered);

    // The token is already scoped to the target when the session names an
    // organization or the gateway names it as active. Otherwise an
    // auto-selected or remembered organization must be bound to the token;
    // that is the silent "exactly one organization" path. On a tenant host a
    // token scoped to a different organization is not enough: it must be
    // switched to the host's.
    const tokenIsScoped =
      session.org !== null && (!hostOrg || session.org.id === hostOrg.id);
    if (!target || tokenIsScoped || directory.activeOrgId === target.id) {
      setState({
        status: "authenticated",
        session: {
          ...session,
          orgs: directory.orgs,
          orgsLoaded: true,
          org: target,
        },
      });
      return;
    }

    const switched = await switchOrg(target.id);
    if (switched || state.status !== "authenticated") return;

    // A failed switch must not strand a single-organization account. Two or
    // more organizations fall back to the picker so nobody sees another
    // organization's data under the wrong name.
    setState({
      status: "authenticated",
      session: {
        ...state.session,
        orgs: directory.orgs,
        orgsLoaded: true,
        org: directory.orgs.length <= 1 ? target : null,
      },
    });
  })();
  orgsInFlight = run;
  void run.finally(() => {
    if (orgsInFlight === run) orgsInFlight = null;
  });
  return run;
}

/**
 * Switches the active organization through the API proxy. The Go API reads
 * and rotates the HttpOnly refresh cookie; this only sends the organization
 * id and adopts the returned access token.
 */
export async function switchOrg(orgId: string): Promise<boolean> {
  const attempt = generation;
  let response: Response;
  try {
    response = await authenticatedRequest("/session/org", {
      method: "POST",
      body: JSON.stringify({ org_id: orgId }),
    });
  } catch {
    return false;
  }
  if (attempt !== generation) return false;
  if (!response.ok) return false;

  let token: string;
  try {
    token = await tokenFrom(response);
  } catch {
    return false;
  }

  const previous = state.status === "authenticated" ? state.session : null;
  const directory = getOrgDirectory();
  const chosen =
    directory.orgs.find((org) => org.id === orgId) ??
    previous?.orgs.find((org) => org.id === orgId);

  try {
    const session = await readSession(token);
    if (attempt !== generation) return false;
    accessToken = token;
    clearAccessBlock();
    setState({
      status: "authenticated",
      session: {
        ...session,
        org: session.org ??
          chosen ?? {
            id: orgId,
            name: orgId,
          },
        orgs: directory.orgs.length ? directory.orgs : (previous?.orgs ?? []),
        orgsLoaded: true,
      },
    });
    rememberOrgId(session.subject, orgId);
    return true;
  } catch (error) {
    if (error instanceof AuthError && error.kind === "blocked") {
      accessToken = token;
      setState({
        status: "blocked",
        session: null,
        block: error.block ?? { kind: "org" },
      });
    }
    return false;
  }
}

/**
 * Asks the API for a token pair with a password. The API binds an organization
 * to the token when it can decide which one: the `orgId` given, or the
 * account's only organization. Without either the token has no `org` claim.
 * Rejects with AuthError "invalid" for refused credentials and "unavailable"
 * for everything else.
 */
async function loginToken(
  identifier: string,
  password: string,
  orgId: string | null,
): Promise<string> {
  return postTokenRequest(
    `${API_BASE}/auth/login`,
    orgId ? { identifier, password, org_id: orgId } : { identifier, password },
  );
}

/**
 * POSTs a sign-in body to `path` and returns the access token it answers with.
 * Shared by the password sign-in and the demo sign-in: both answer with the same
 * token pair and map refusals and outages the same way.
 */
async function postTokenRequest(
  path: string,
  body: Record<string, unknown>,
): Promise<string> {
  let response: Response;
  try {
    response = await timedFetch(
      path,
      {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        credentials: "include",
        body: JSON.stringify(body),
      },
      REQUEST_TIMEOUT_MS,
    );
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
    return await tokenFrom(response);
  } catch {
    clearSession();
    throw new AuthError("unavailable", "sign-in response was not usable");
  }
}

/**
 * Signs in and adopts the session. The API binds an organization
 * to the token when it can decide which one: the `orgId` the tenant host names,
 * or the account's only organization. A token it could not bind has no `org`
 * claim, so the session read is rejected; that means the account has several
 * organizations and none was chosen, or none at all, and the login screen
 * reports it as "org".
 */
export async function signIn(
  identifier: string,
  password: string,
  orgId?: string | null,
) {
  const token = await loginToken(identifier, password, orgId ?? null);
  await adoptLoginToken(token);
}

/**
 * Signs in as a demo role (the demo login page's quick sign-in). The API answers
 * like `signIn`: the same token pair and refresh cookie, with no password. The
 * `orgId` is sent only when the tenant host names one.
 */
export async function demoSignIn(role: string, orgId?: string | null) {
  const token = await postTokenRequest(
    `${API_BASE}/auth/demo-login`,
    orgId ? { role, org_id: orgId } : { role },
  );
  await adoptLoginToken(token);
}

/** Adopts the token a sign-in answered with, or rejects with the login error kind. */
async function adoptLoginToken(token: string) {
  try {
    await adoptSession(token);
    clearSignedOut();
  } catch (error) {
    clearSession();
    // A 401/403 from `/auth/session` means the token names no organization.
    // Everything else keeps its own kind so the login screen stays honest.
    if (error instanceof AuthError && error.kind === "invalid") {
      throw new AuthError("org", "no active organization");
    }
    if (error instanceof AuthError) throw error;
    throw new AuthError("unavailable", "sign-in response was not usable");
  }
}

/** The outcome of accepting an invitation for an existing account. */
export type InviteSignInResult =
  | "ok"
  | "invalid"
  | "not-for-account"
  | "joined"
  | "no-org"
  | "unavailable";

/**
 * Accepts an invitation for an existing account that is signed out. The first
 * sign-in binds no organization and its token stays local: it is the bearer for
 * the accept call only, and is never adopted. The accepted organization comes
 * back in the answer, and the second sign-in binds it and is adopted. A wrong
 * password stops at the first step with "invalid". "joined" means the
 * invitation is accepted but the second sign-in failed: it must not be retried,
 * because the invitation is used up.
 */
export async function acceptInviteAs(
  identifier: string,
  password: string,
  token: string,
): Promise<InviteSignInResult> {
  let bearer: string;
  try {
    bearer = await loginToken(identifier, password, null);
  } catch (error) {
    if (error instanceof AuthError && error.kind === "invalid")
      return "invalid";
    return "unavailable";
  }

  let accepted: Response;
  try {
    accepted = await timedFetch(
      `${API_BASE}/invites/accept`,
      {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${bearer}`,
        },
        credentials: "include",
        body: JSON.stringify({ token }),
      },
      REQUEST_TIMEOUT_MS,
    );
  } catch {
    return "unavailable";
  }
  if (isInviteRefused(accepted.status)) return "not-for-account";
  if (!accepted.ok) return "unavailable";
  let orgId: unknown;
  try {
    orgId = ((await accepted.json()) as { invite?: { org_id?: unknown } })
      .invite?.org_id;
  } catch {
    return "joined";
  }
  if (typeof orgId !== "string" || !orgId) return "joined";

  let scoped: string;
  try {
    scoped = await loginToken(identifier, password, orgId);
  } catch {
    return "joined";
  }
  try {
    // A blocked account is adopted into the blocked state, which the page
    // leaves for the shell's block screen.
    await adoptSession(scoped);
    clearSignedOut();
    return "ok";
  } catch (error) {
    clearSession();
    if (error instanceof AuthError && error.kind === "invalid") return "no-org";
    return "joined";
  }
}

export async function signOut() {
  generation += 1;
  clearSession();
  if (typeof window !== "undefined") {
    try {
      clearDrafts(window.localStorage);
    } catch {
      // Blocked storage holds no drafts to clear.
    }
  }
  markSignedOut();
  try {
    await timedFetch(
      `${API_BASE}/auth/logout`,
      { method: "POST", credentials: "include" },
      REQUEST_TIMEOUT_MS,
    );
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
    return timedFetch(
      url,
      { ...init, headers, credentials: "include" },
      REQUEST_TIMEOUT_MS,
    );
  };
  let response = await noteAccessBlock(await send(accessToken));
  if (response.status === 401 && (await refresh())) {
    response = await noteAccessBlock(await send(accessToken));
  }
  return response;
};

/**
 * A 403 may be a module or organization gate rather than a permission denial.
 * Record it so the shell can replace the page, without consuming the response
 * the caller still reads.
 */
async function noteAccessBlock(response: Response): Promise<Response> {
  if (response.status === 403) {
    const block = await accessBlockFromResponse(response);
    if (block) reportAccessBlock(block);
  }
  return response;
}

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
  generation += 1;
  accessToken = null;
  orgsInFlight = null;
  state = { status: "loading", session: null };
  started = false;
  refreshInFlight = null;
  clearAccessBlock();
  resetOrgDirectory();
  resetHostTenant();
  listeners.clear();
}
