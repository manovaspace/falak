import type { Branding } from "@falak/core/api/generated";
import type { AccessBlock } from "../access-block";
import type { CapabilityManifest } from "../capabilities";
import type { ModuleName } from "../modules";
import type { Org } from "../orgs";
import type { SessionPlan } from "../plan";

export type SessionRole =
  | "developer"
  | "owner"
  | "admin"
  | "supervisor"
  | "staff";

export type ScopedPermission = {
  permission: string;
  all: boolean;
  sites?: string[];
  locations?: string[];
};

export type Session = {
  subject: string;
  /** Self-reported name; empty until the account sets one. */
  displayName: string;
  roles: string[];
  permissions: string[];
  /** Per-permission scope summaries; absent on older servers or mock sessions. */
  scopedPermissions?: ScopedPermission[];
  /** Product modules the active organization enabled. */
  modules: ModuleName[];
  /** Plan the active organization is subscribed to; absent or null when none. */
  plan?: SessionPlan | null;
  /** Active organization; null when the account must still choose one. */
  org: Org | null;
  /** Organizations the account may switch between. */
  orgs: Org[];
  /** True once the organization list has been asked for. */
  orgsLoaded: boolean;
  /** Active organization branding; null or missing means the platform defaults. */
  branding?: Branding | null;
  /**
   * Optional capability manifest embedded in `/auth/session` (decision #1441: 6A)
   * so the shell can hydrate capabilities without a separate cold-boot fetch.
   */
  capabilities?: CapabilityManifest;
  /**
   * Set when the page is on a tenant host and the account is not a member of
   * that tenant's organization. The shell shows "not a member" and loads no
   * data; the account can sign out or open its own organization's host.
   */
  hostMismatch?: HostMismatch | null;
};

/** The tenant host the account is not a member of. */
export type HostMismatch = { slug: string; name: string };

/** Why the boot refresh could not finish. `timeout` gets the boot-time-out copy. */
export type UnavailableReason = "timeout" | "unreachable";

export type AuthState =
  | { status: "loading"; session: null }
  | { status: "anonymous"; session: null }
  | { status: "unavailable"; session: null; reason: UnavailableReason }
  | { status: "blocked"; session: null; block: AccessBlock }
  | { status: "authenticated"; session: Session };

export class AuthError extends Error {
  constructor(
    readonly kind: "invalid" | "unavailable" | "blocked" | "org",
    message: string,
    readonly block?: AccessBlock,
  ) {
    super(message);
    this.name = "AuthError";
  }
}
