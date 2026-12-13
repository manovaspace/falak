import { MODULE_REGISTRY } from "../modules/registry";
import type { ModuleManifest, ModuleSection } from "../modules/types";
import type { Session } from "./auth-client";
import type { Can } from "./capabilities";
import type { ModuleName } from "./modules";

/** A permission string as the session reports it. */
type SessionPermission = Session["permissions"][number];

/**
 * Permission names the API reports on the session. The server owns the
 * policy; the browser only uses these names to decide which screens and
 * navigation entries to show.
 */
export const ACCESS_PERMISSIONS = [
  "inventory.balance.read",
  "inventory.catalog.manage",
  "inventory.write",
  "inventory.receive",
  "inventory.adjust",
  "movements.read.own",
  "movements.read.all",
  "people.manage",
  "people.payroll.read",
  "people.work_logs.record",
  "reports.read",
  "finance.entries.read",
  "finance.entries.read.own",
  "finance.accounts.read",
  "finance.cheques.read",
  "finance.cheque_books.manage",
  "finance.guarantees.manage",
  "finance.categories.read",
  "finance.categories.manage",
  "finance.periods.close",
  "finance.periods.reopen",
  "sales.day_close.read",
  "sales.day_close.write",
  "sales.day_close.finalize",
  "sales.day_close.reopen",
  "sales.channels.read",
  "sales.tips.payout",
  "assets.read",
  "assets.write",
  "assets.move",
  "assets.dispose",
  "assets.counts.manage",
  "assets.cost.read",
  "assets.classes.manage",
  "assets.history.read",
  "parties.read",
  "structure.sites.read",
  "discrepancies.read",
  "imports.read",
  "imports.review",
  "iam.roles.read",
  "iam.review.read",
  "iam.audit.read",
  "iam.members.invite",
  "iam.members.suspend",
  "iam.assignments.manage",
  "settings.branding.manage",
  "system.tenant_data.manage",
] as const satisfies readonly SessionPermission[];

export type Permission = (typeof ACCESS_PERMISSIONS)[number];

export type RouteRule = {
  /** Path prefix this rule covers. Segment-aware, so `/org` never matches `/orgs`. */
  path: string;
  /** Permission required to open the route; `null` means every signed-in account. */
  permission: Permission | null;
  /** Optional alternative permissions; holding any one satisfies the route. */
  extraPermissions?: readonly Permission[];
  /** Optional additional permissions; all must be held alongside `permission`. */
  requiredPermissions?: readonly Permission[];
};

/** Route rules come from the module manifests; the shell's own pages stay open. */
export const ROUTE_RULES: readonly RouteRule[] = [
  ...MODULE_REGISTRY.flatMap((manifest) =>
    manifest.sections.map((section) => ({
      path: section.scope ?? section.path,
      permission: section.permission,
      ...(section.extraPermissions
        ? { extraPermissions: section.extraPermissions }
        : {}),
      ...(section.requiredPermissions
        ? { requiredPermissions: section.requiredPermissions }
        : {}),
    })),
  ),
  { path: "/", permission: null },
  { path: "/me", permission: null },
  // The cross-module discrepancies inbox has no module section; the shell gates it here.
  { path: "/discrepancies", permission: "discrepancies.read" },
];

const DEFAULT_RULE: RouteRule = { path: "", permission: null };

export function normalizePath(pathname: string): string {
  const path = pathname.split(/[?#]/, 1)[0] || "/";
  return path.length > 1 && path.endsWith("/") ? path.slice(0, -1) : path;
}

/** Segment-aware prefix match; `/` matches only itself. */
export function pathWithin(path: string, base: string): boolean {
  if (base === "/") return path === "/";
  return path === base || path.startsWith(`${base}/`);
}

/** Longest matching prefix rule; unknown paths are open to signed-in accounts. */
export function routeRuleFor(pathname: string): RouteRule {
  const path = normalizePath(pathname);
  let match: RouteRule | null = null;
  for (const rule of ROUTE_RULES) {
    if (!pathWithin(path, rule.path)) continue;
    if (!match || rule.path.length > match.path.length) match = rule;
  }
  return match ?? DEFAULT_RULE;
}

/**
 * Whether a page rule is open to the caller. `permission` null means every
 * signed-in account; otherwise `permission` or any `extraPermissions` grants
 * it, and every `requiredPermissions` must also hold.
 */
export function pageAllowed(
  rule: Pick<
    RouteRule,
    "permission" | "extraPermissions" | "requiredPermissions"
  >,
  can: Can,
): boolean {
  const { permission, extraPermissions, requiredPermissions } = rule;
  if (permission === null) return true;
  if (requiredPermissions && !requiredPermissions.every((req) => can(req))) {
    return false;
  }
  if (can(permission)) return true;
  return Boolean(extraPermissions?.some((alt) => can(alt)));
}

/** Whether the caller's capabilities may open this pathname. */
export function canAccess(pathname: string, can: Can): boolean {
  return pageAllowed(routeRuleFor(pathname), can);
}

export type RouteModuleRule = {
  /** Path prefix this module covers. Segment-aware, like the access rules. */
  path: string;
  module: ModuleName;
};

/** Routes owned by one entitlement module, taken from each manifest's base path. */
export const ROUTE_MODULES: readonly RouteModuleRule[] =
  MODULE_REGISTRY.flatMap((manifest) =>
    manifest.entitlement === null
      ? []
      : [{ path: manifest.basePath, module: manifest.entitlement }],
  );

/** The module a pathname belongs to, or null when it belongs to none. */
export function routeModuleFor(pathname: string): ModuleName | null {
  const path = normalizePath(pathname);
  let match: RouteModuleRule | null = null;
  for (const rule of ROUTE_MODULES) {
    if (!pathWithin(path, rule.path)) continue;
    if (!match || rule.path.length > match.path.length) match = rule;
  }
  return match?.module ?? null;
}

/** Whether the active organization enabled the module this pathname needs. */
export function canUseModule(
  pathname: string,
  modules: ReadonlySet<string>,
): boolean {
  const module = routeModuleFor(pathname);
  return module === null || modules.has(module);
}

/** Whether an organization module is switched on. The organization area is always on. */
export function moduleEnabled(
  manifest: ModuleManifest,
  modules?: ReadonlySet<string>,
): boolean {
  if (manifest.entitlement === null || !modules) return true;
  return modules.has(manifest.entitlement);
}

/** Sections of one module this account may see and open, in manifest order. */
export function visibleSections(
  manifest: ModuleManifest,
  can: Can,
): readonly ModuleSection[] {
  return manifest.sections.filter(
    (section) => !section.hidden && pageAllowed(section, can),
  );
}

export type NavGroup = {
  manifest: ModuleManifest;
  sections: readonly ModuleSection[];
};

/**
 * What the shell may show for this account. `modules` lists the enabled product
 * modules in catalog order; `organization` is the organization area when the
 * account can open at least one of its pages. Modules with no visible section
 * are left out, so a finance tab never leads to a denial screen.
 */
export function navigationFor(
  can: Can,
  modules?: ReadonlySet<string>,
): { modules: NavGroup[]; organization: NavGroup | null } {
  const groups: NavGroup[] = MODULE_REGISTRY.map((manifest) => ({
    manifest,
    sections: visibleSections(manifest, can),
  })).filter((group) => group.sections.length > 0);
  return {
    modules: groups.filter(
      (group) =>
        group.manifest.entitlement !== null &&
        moduleEnabled(group.manifest, modules),
    ),
    organization:
      groups.find((group) => group.manifest.entitlement === null) ?? null,
  };
}
