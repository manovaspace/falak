import { useEffect, useState } from "react";

const API_BASE = "/api/v1";

/** The list read gives up after this budget; the page then shows no quick sign-in. */
const DEMO_ACCOUNTS_TIMEOUT_MS = 5_000;

const ROLE_PATTERN = /^[a-z][a-z0-9-]{1,23}$/;

/**
 * Reads the role names from a `GET /auth/demo-accounts` answer. Returns the
 * valid roles in order, without duplicates. Anything malformed gives []; an
 * entry without a valid role string is skipped.
 */
export function parseDemoAccounts(json: unknown): string[] {
  if (typeof json !== "object" || json === null) return [];
  const accounts = (json as { accounts?: unknown }).accounts;
  if (!Array.isArray(accounts)) return [];
  const roles = new Set<string>();
  for (const entry of accounts) {
    if (typeof entry !== "object" || entry === null) continue;
    const role = (entry as { role?: unknown }).role;
    if (typeof role === "string" && ROLE_PATTERN.test(role)) roles.add(role);
  }
  return [...roles];
}

/**
 * Asks the API which demo roles can sign in. The request carries no credentials.
 * A feature that is off answers 404, which is not an error here: any non-200,
 * network failure or timeout gives [] and the page shows no quick sign-in.
 */
export async function fetchDemoAccounts(): Promise<string[]> {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), DEMO_ACCOUNTS_TIMEOUT_MS);
  try {
    const response = await fetch(`${API_BASE}/auth/demo-accounts`, {
      method: "GET",
      credentials: "omit",
      signal: controller.signal,
    });
    if (!response.ok) return [];
    return parseDemoAccounts(await response.json());
  } catch {
    return [];
  } finally {
    clearTimeout(timer);
  }
}

/** The demo roles on offer, read once on mount. Empty until the read answers. */
export function useDemoAccounts(): string[] {
  const [roles, setRoles] = useState<string[]>([]);
  useEffect(() => {
    let live = true;
    void fetchDemoAccounts().then((next) => {
      if (live) setRoles(next);
    });
    return () => {
      live = false;
    };
  }, []);
  return roles;
}
