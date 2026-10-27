import type { Session, SessionRole } from "./auth-client";
import type { User } from "./store";

const PRECEDENCE: readonly SessionRole[] = [
  "developer",
  "admin",
  "supervisor",
  "staff",
];

/** Highest role the session holds, or null while Fryto access is still pending. */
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
  const label = session.subject.slice(0, 8);
  return {
    id: session.subject,
    name: { fa: label, en: label },
    phone: "",
    pin: "",
    role,
    active: true,
  };
}
