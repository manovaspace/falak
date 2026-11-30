import type { Session, SessionRole } from "./auth-client";
import { displayName } from "./display-name";
import type { User } from "./store";

const PRECEDENCE: readonly SessionRole[] = [
  "developer",
  "owner",
  "admin",
  "supervisor",
  "staff",
];

/** Highest legacy presentation role the session holds, or null when none matches. */
export function primaryRole(session: Session): SessionRole | null {
  return PRECEDENCE.find((role) => session.roles.includes(role)) ?? null;
}

/**
 * Presentation model for the signed-in account. Authorization always comes
 * from the server; `role` here only decides which screens to show.
 * Any member with at least one assigned role (system or custom) is active
 * rather than pending access.
 */
export function sessionUser(session: Session): User | null {
  if (session.roles.length === 0) return null;
  const role = primaryRole(session) ?? "staff";
  return {
    id: session.subject,
    name: displayName(session.displayName),
    phone: "",
    role,
    active: true,
  };
}
