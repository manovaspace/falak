"use client";

import { useEffect, useMemo, useSyncExternalStore } from "react";
import {
  type AccessBlock,
  getAccessBlock,
  subscribeAccessBlock,
} from "./access-block";
import {
  type AuthState,
  getState,
  loadOrgs,
  start,
  subscribe,
} from "./auth-client";
import { allModulesSet, type ModuleName } from "./modules";
import { useOrgDirectory } from "./org-directory";
import type { SessionPlan } from "./plan";
import { sessionUser } from "./session-user";
import type { User } from "./store";

const SERVER_STATE: AuthState = { status: "loading", session: null };

/** Current auth state; restores the session from the refresh cookie on first use. */
export function useAuthState(): AuthState {
  useEffect(() => {
    start();
  }, []);
  return useSyncExternalStore(subscribe, getState, () => SERVER_STATE);
}

/** The signed-in account with a Falak role, or null when signed out or pending access. */
export function useCurrentUser(): User | null {
  const { session } = useAuthState();
  return useMemo(() => (session ? sessionUser(session) : null), [session]);
}

/** Server-evaluated permission names for the signed-in account. */
export function usePermissions(): ReadonlySet<string> {
  const { session } = useAuthState();
  return useMemo(() => new Set(session?.permissions ?? []), [session]);
}

/** Role keys held by the signed-in account in the active organization. */
export function useSessionRoles(): readonly string[] {
  const { session } = useAuthState();
  return session?.roles ?? [];
}

/** Active organization branding; null until the session names one. */
export function useSessionBranding() {
  const { session } = useAuthState();
  return session?.branding ?? null;
}

/** The organization's subscribed plan; null when none or not signed in. */
export function useSessionPlan(): SessionPlan | null {
  const { session } = useAuthState();
  return session?.plan ?? null;
}

/**
 * Module or organization rejection reported by an API call. Null means no
 * block; the shell decides how to recover.
 */
export function useAccessBlock(): AccessBlock | null {
  return useSyncExternalStore(subscribeAccessBlock, getAccessBlock, () => null);
}

/**
 * Modules the active organization enabled. A session that predates the
 * entitlement field keeps every module, matching the server's fallback.
 */
export function useModules(): ReadonlySet<string> {
  const { session } = useAuthState();
  return useMemo<ReadonlySet<string>>(
    () => (session ? new Set<ModuleName>(session.modules) : allModulesSet()),
    [session],
  );
}

/**
 * Loads the organization directory once per session. The shell waits for
 * `loaded` before it can tell whether to show the picker.
 */
export function useOrgs() {
  const auth = useAuthState();
  const directory = useOrgDirectory();
  const needs =
    auth.status === "blocked" ||
    (auth.status === "authenticated" && !auth.session.orgsLoaded);

  useEffect(() => {
    if (needs) void loadOrgs();
  }, [needs]);

  return directory;
}
