import type { AccessBlock } from "./access-block";
import type { AuthState } from "./auth-client";

/** What the ops shell should render for the current route and session. */
export type ShellGate =
  | "blocked"
  | "unavailable"
  | "anonymous"
  | "pending"
  | "loading"
  | "org-picker"
  | "module-disabled"
  | "forbidden"
  | "ready";

export type ShellGateInput = {
  /** Module or organization rejection reported by an API call or the session. */
  accessBlock: AccessBlock | null;
  authStatus: AuthState["status"];
  hasUser: boolean;
  /** True when the organization directory has answered for this session. */
  orgsLoaded: boolean;
  needsOrgPicker: boolean;
  moduleAllowed: boolean;
  permitted: boolean;
};

/**
 * The single order of shell decisions. Module availability is checked before
 * routes render so a disabled module never reaches its data layer, and the org
 * picker comes before every route.
 */
export function shellGate({
  accessBlock,
  authStatus,
  hasUser,
  orgsLoaded,
  needsOrgPicker,
  moduleAllowed,
  permitted,
}: ShellGateInput): ShellGate {
  if (accessBlock !== null || authStatus === "blocked") return "blocked";
  if (authStatus === "unavailable") return "unavailable";
  if (authStatus === "anonymous") return "anonymous";
  if (authStatus === "loading") return "loading";
  if (!hasUser) return "pending";
  if (!orgsLoaded) return "loading";
  if (needsOrgPicker) return "org-picker";
  if (!moduleAllowed) return "module-disabled";
  if (!permitted) return "forbidden";
  return "ready";
}
