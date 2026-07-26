import type { SessionRole } from "./enums";

const SESSION_KEY = "fryto-ops:session";

export interface OpsSession {
  role: SessionRole;
  label: string;
}

export function roleLabel(role: SessionRole): string {
  return role === "manager" ? "Manager" : "Staff";
}

export function loadSession(): OpsSession | null {
  if (typeof window === "undefined" || !window.sessionStorage) {
    return null;
  }
  try {
    const raw = window.sessionStorage.getItem(SESSION_KEY);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as Partial<OpsSession>;
    if (parsed.role !== "manager" && parsed.role !== "staff") return null;
    return { role: parsed.role, label: roleLabel(parsed.role) };
  } catch {
    return null;
  }
}

export function saveSession(role: SessionRole): OpsSession {
  const session: OpsSession = { role, label: roleLabel(role) };
  if (typeof window !== "undefined" && window.sessionStorage) {
    window.sessionStorage.setItem(SESSION_KEY, JSON.stringify(session));
  }
  return session;
}

export function clearSession(): void {
  if (typeof window !== "undefined" && window.sessionStorage) {
    window.sessionStorage.removeItem(SESSION_KEY);
  }
}

/** Actor for movements before PIN gate — defaults to Manager. */
export function currentActor(): OpsSession {
  return loadSession() ?? { role: "manager", label: "Manager" };
}
