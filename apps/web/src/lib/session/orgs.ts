import { clearAccessBlock } from "../access-block";
import { getOrgDirectory, loadOrgDirectory } from "../org-directory";
import { readRememberedOrgId, rememberOrgId, resolveActiveOrg } from "../orgs";
import { resolveHostTenant } from "../tenant/host-tenant";
import { tokenFrom } from "./http";
import { readSession } from "./refresh";
import { authenticatedRequest } from "./request";
import {
  getGeneration,
  getOrgsInFlight,
  getState,
  setAccessToken,
  setOrgsInFlight,
  setState,
} from "./store";
import { AuthError } from "./types";

/**
 * Fetches the account's organizations once and resolves the active one. A
 * single organization is selected silently; two or more without a remembered
 * choice leave `org` null so the shell shows the picker.
 */
export function loadOrgs(): Promise<void> {
  const pending = getOrgsInFlight();
  if (pending) return pending;
  const current = getState();
  if (current.status === "authenticated" && current.session.orgsLoaded) {
    return Promise.resolve();
  }
  if (current.status !== "authenticated" && current.status !== "blocked") {
    return Promise.resolve();
  }

  const attempt = getGeneration();
  const run = (async () => {
    const directory = await loadOrgDirectory(authenticatedRequest);
    const hostTenant = await resolveHostTenant();
    if (attempt !== getGeneration()) return;
    const latest = getState();
    if (latest.status !== "authenticated" || latest.session.orgsLoaded) return;
    const session = latest.session;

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
    const afterSwitch = getState();
    if (switched || afterSwitch.status !== "authenticated") return;

    // A failed switch must not strand a single-organization account. Two or
    // more organizations fall back to the picker so nobody sees another
    // organization's data under the wrong name.
    setState({
      status: "authenticated",
      session: {
        ...afterSwitch.session,
        orgs: directory.orgs,
        orgsLoaded: true,
        org: directory.orgs.length <= 1 ? target : null,
      },
    });
  })();
  setOrgsInFlight(run);
  void run.finally(() => {
    if (getOrgsInFlight() === run) setOrgsInFlight(null);
  });
  return run;
}

/**
 * Switches the active organization through the API proxy. The Go API reads
 * and rotates the HttpOnly refresh cookie; this only sends the organization
 * id and adopts the returned access token.
 */
export async function switchOrg(orgId: string): Promise<boolean> {
  const attempt = getGeneration();
  let response: Response;
  try {
    response = await authenticatedRequest("/session/org", {
      method: "POST",
      body: JSON.stringify({ org_id: orgId }),
    });
  } catch {
    return false;
  }
  if (attempt !== getGeneration()) return false;
  if (!response.ok) return false;

  let token: string;
  try {
    token = await tokenFrom(response);
  } catch {
    return false;
  }

  const before = getState();
  const previous = before.status === "authenticated" ? before.session : null;
  const directory = getOrgDirectory();
  const chosen =
    directory.orgs.find((org) => org.id === orgId) ??
    previous?.orgs.find((org) => org.id === orgId);

  try {
    const session = await readSession(token);
    if (attempt !== getGeneration()) return false;
    setAccessToken(token);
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
      setAccessToken(token);
      setState({
        status: "blocked",
        session: null,
        block: error.block ?? { kind: "org" },
      });
    }
    return false;
  }
}
