import type { SessionRole } from "./enums";
import type { DemoPersona } from "./personas";

const SESSION_KEY = "fryto-ops:session";

export interface OpsSession {
  role: SessionRole;
  label: string;
  personaId?: string;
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
    const label =
      typeof parsed.label === "string" && parsed.label.trim()
        ? parsed.label
        : roleLabel(parsed.role);
    const session: OpsSession = { role: parsed.role, label };
    if (typeof parsed.personaId === "string" && parsed.personaId) {
      session.personaId = parsed.personaId;
    }
    return session;
  } catch {
    return null;
  }
}

export function saveSession(persona: DemoPersona): OpsSession {
  const session: OpsSession = {
    role: persona.role,
    label: persona.name,
    personaId: persona.id,
  };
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

/** Actor for movements before login gate — defaults to Manager. */
export function currentActor(): OpsSession {
  return loadSession() ?? { role: "manager", label: "Manager" };
}
