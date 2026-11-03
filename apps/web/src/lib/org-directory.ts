"use client";

import { useSyncExternalStore } from "react";
import { type Org, parseOrgDirectory } from "./orgs";

export type OrgDirectoryState = {
  orgs: Org[];
  activeOrgId: string | null;
  /** False until one request has finished; the shell waits before choosing. */
  loaded: boolean;
  error: boolean;
};

const EMPTY: OrgDirectoryState = {
  orgs: [],
  activeOrgId: null,
  loaded: false,
  error: false,
};

let state: OrgDirectoryState = EMPTY;
let inFlight: Promise<OrgDirectoryState> | null = null;
let generation = 0;
const listeners = new Set<() => void>();

function setState(next: OrgDirectoryState) {
  state = next;
  for (const listener of listeners) listener();
}

export function getOrgDirectory(): OrgDirectoryState {
  return state;
}

export function subscribeOrgDirectory(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

type OrgRequest = (path: string, init?: RequestInit) => Promise<Response>;

/**
 * Ask the gateway for the account's organizations once. A missing endpoint is
 * treated as "no list" instead of an error so single-organization accounts
 * keep working while the API catches up.
 */
export function loadOrgDirectory(
  request: OrgRequest,
): Promise<OrgDirectoryState> {
  if (state.loaded) return Promise.resolve(state);
  if (inFlight) return inFlight;

  const attempt = generation;
  const run = (async () => {
    try {
      const response = await request("/orgs");
      if (attempt !== generation) return state;
      if (response.status === 404 || response.status === 405) {
        setState({ ...state, loaded: true, error: false });
        return state;
      }
      if (!response.ok) {
        setState({ ...state, loaded: true, error: true });
        return state;
      }
      const parsed = parseOrgDirectory(await response.json());
      if (attempt !== generation) return state;
      setState({
        orgs: parsed.orgs,
        activeOrgId: parsed.activeOrgId,
        loaded: true,
        error: false,
      });
      return state;
    } catch {
      if (attempt === generation) {
        setState({ ...state, loaded: true, error: true });
      }
      return state;
    } finally {
      if (attempt === generation) inFlight = null;
    }
  })();
  inFlight = run;
  return run;
}

export function resetOrgDirectory(): void {
  generation += 1;
  inFlight = null;
  setState(EMPTY);
}

/** Test-only: drops the cache and every subscriber. */
export function resetOrgDirectoryForTests() {
  resetOrgDirectory();
  listeners.clear();
}

const SERVER_SNAPSHOT = EMPTY;

export function useOrgDirectory(): OrgDirectoryState {
  return useSyncExternalStore(
    subscribeOrgDirectory,
    getOrgDirectory,
    () => SERVER_SNAPSHOT,
  );
}
