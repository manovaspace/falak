import type { Branding } from "@falak/core/api/generated";
import { clearAccessBlock } from "../access-block";
import { resetOrgDirectory } from "../org-directory";
import { resetHostTenant } from "../tenant/host-tenant";
import type { AuthState, UnavailableReason } from "./types";

// Module-level session state. Other modules change it only through the exported
// accessors below and never hold a copy of these bindings.

// The access token lives in memory only. The refresh token is an HttpOnly
// cookie set by the API, so scripts never see it.
let accessToken: string | null = null;
let state: AuthState = { status: "loading", session: null };
let started = false;
let refreshInFlight: Promise<boolean> | null = null;
// Bumped by `retry` so a stale boot refresh cannot overwrite the new attempt.
let generation = 0;
let orgsInFlight: Promise<void> | null = null;
const listeners = new Set<() => void>();

export function getAccessToken(): string | null {
  return accessToken;
}

export function setAccessToken(token: string | null): void {
  accessToken = token;
}

export function getStarted(): boolean {
  return started;
}

export function setStarted(value: boolean): void {
  started = value;
}

export function getRefreshInFlight(): Promise<boolean> | null {
  return refreshInFlight;
}

export function setRefreshInFlight(run: Promise<boolean> | null): void {
  refreshInFlight = run;
}

export function getGeneration(): number {
  return generation;
}

export function nextGeneration(): void {
  generation += 1;
}

export function getOrgsInFlight(): Promise<void> | null {
  return orgsInFlight;
}

export function setOrgsInFlight(run: Promise<void> | null): void {
  orgsInFlight = run;
}

export function setState(next: AuthState) {
  state = next;
  for (const listener of listeners) listener();
}

export function isCurrent(attempt: number) {
  return attempt === generation;
}

export function clearSession(attempt?: number) {
  if (attempt !== undefined && !isCurrent(attempt)) return;
  accessToken = null;
  orgsInFlight = null;
  clearAccessBlock();
  resetOrgDirectory();
  setState({ status: "anonymous", session: null });
}

export function markUnavailable(attempt: number, reason: UnavailableReason) {
  if (!isCurrent(attempt)) return;
  // Keep the memory token and the HttpOnly refresh cookie: the next retry can
  // recover, and a failed boot is not proof that the session ended.
  setState({ status: "unavailable", session: null, reason });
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

/** Keep the in-memory session in step after a branding save or asset upload. */
export function setSessionBranding(branding: Branding | null): void {
  if (state.status !== "authenticated") return;
  setState({
    status: "authenticated",
    session: { ...state.session, branding },
  });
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
