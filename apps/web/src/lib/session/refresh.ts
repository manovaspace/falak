import {
  accessBlockFromResponse,
  clearAccessBlock,
  reportAccessBlock,
} from "../access-block";
import type { CapabilityManifest } from "../capabilities";
import { modulesFromSession } from "../modules";
import { resetOrgDirectory } from "../org-directory";
import { parseSessionPlan } from "../plan";
import {
  API_BASE,
  BOOT_TIMEOUT_MS,
  isTimeout,
  timedFetch,
  tokenFrom,
} from "./http";
import { parseSessionBranding, parseSessionOrg } from "./parse";
import {
  clearSession,
  getGeneration,
  getRefreshInFlight,
  getStarted,
  getState,
  isCurrent,
  markUnavailable,
  nextGeneration,
  setAccessToken,
  setOrgsInFlight,
  setRefreshInFlight,
  setStarted,
  setState,
} from "./store";
import { AuthError, type ScopedPermission, type Session } from "./types";

export async function readSession(token: string): Promise<Session> {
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
    scoped_permissions?: ScopedPermission[];
    modules?: string[];
    plan?: unknown;
    org?: unknown;
    org_id?: string;
    org_name?: string;
    branding?: unknown;
    capabilities?: CapabilityManifest;
  };
  if (!body.subject)
    throw new AuthError("unavailable", "session has no subject");
  return {
    subject: body.subject,
    displayName: body.display_name ?? "",
    roles: (body.roles ?? [])
      .filter((role): role is string => typeof role === "string")
      .map((role) => role.trim())
      .filter((role) => role.length > 0),
    permissions: body.permissions ?? [],
    ...(body.scoped_permissions
      ? { scopedPermissions: body.scoped_permissions }
      : {}),
    modules: modulesFromSession(body.modules),
    plan: parseSessionPlan(body.plan),
    org: parseSessionOrg(body),
    orgs: [],
    orgsLoaded: false,
    branding: parseSessionBranding(body.branding),
    ...(body.capabilities ? { capabilities: body.capabilities } : {}),
  };
}

export async function adoptSession(
  token: string,
  attempt?: number,
): Promise<boolean> {
  try {
    const session = await readSession(token);
    if (attempt !== undefined && !isCurrent(attempt)) return false;
    setAccessToken(token);
    clearAccessBlock();
    setState({ status: "authenticated", session });
    return true;
  } catch (error) {
    if (error instanceof AuthError && error.kind === "blocked") {
      if (attempt !== undefined && !isCurrent(attempt)) return false;
      // Keep the access token: the blocked screen still needs the org list and
      // the organization switch, both authenticated by this token.
      setAccessToken(token);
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

/** Exchanges the refresh cookie for a new access token. Concurrent calls share one request. */
export function refresh(): Promise<boolean> {
  const pending = getRefreshInFlight();
  if (pending) return pending;
  const attempt = getGeneration();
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
  setRefreshInFlight(run);
  void run.finally(() => {
    if (getRefreshInFlight() === run) setRefreshInFlight(null);
  });
  return run;
}

/** Restores a session from the refresh cookie once per page load. */
export function start(): Promise<boolean> {
  if (getStarted()) {
    return (
      getRefreshInFlight() ??
      Promise.resolve(getState().status === "authenticated")
    );
  }
  setStarted(true);
  return refresh();
}

/**
 * Re-runs boot after an `unavailable` result. Unlike a page reload this keeps
 * the app mounted, resets the once-per-load guards, and discards stale results.
 */
export function retry(): Promise<boolean> {
  nextGeneration();
  setStarted(false);
  setRefreshInFlight(null);
  setOrgsInFlight(null);
  clearAccessBlock();
  resetOrgDirectory();
  setState({ status: "loading", session: null });
  return start();
}
