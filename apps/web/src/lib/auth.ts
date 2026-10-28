"use client";

import { useEffect, useMemo, useSyncExternalStore } from "react";
import { type AuthState, getState, start, subscribe } from "./auth-client";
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

/** The signed-in account with a Fryto role, or null when signed out or pending access. */
export function useCurrentUser(): User | null {
  const { session } = useAuthState();
  return useMemo(() => (session ? sessionUser(session) : null), [session]);
}

/** Server-evaluated permission names for the signed-in account. */
export function usePermissions(): ReadonlySet<string> {
  const { session } = useAuthState();
  return useMemo(() => new Set(session?.permissions ?? []), [session]);
}
