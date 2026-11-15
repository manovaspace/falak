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

/** Highest role the session holds, or null while Falak access is still pending. */
export function primaryRole(session: Session): SessionRole | null {
  return PRECEDENCE.find((role) => session.roles.includes(role)) ?? null;
}

/**
 * Presentation model for the signed-in account. Authorization always comes
 * from the server; `role` here only decides which screens to show.
 */
export function sessionUser(session: Session): User | null {
  const role = primaryRole(session);
  if (!role) return null;
  return {
    id: session.subject,
    name: displayName(session.displayName),
    phone: "",
    role,
    active: true,
  };
}
