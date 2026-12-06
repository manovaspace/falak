import { clearDrafts, clearSignedOut, markSignedOut } from "../drafts";
import { isInviteRefused } from "../invite-acceptance";
import { API_BASE, REQUEST_TIMEOUT_MS, timedFetch, tokenFrom } from "./http";
import { adoptSession } from "./refresh";
import { authenticatedRequest } from "./request";
import { clearSession, getState, nextGeneration, setState } from "./store";
import { AuthError } from "./types";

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
  nextGeneration();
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
  const current = getState();
  if (current.status === "authenticated") {
    setState({
      status: "authenticated",
      session: { ...current.session, displayName },
    });
  }
}
