import type { IconName } from "../components/Icon";
import type { Session } from "./auth-client";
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
  "users.staff.manage",
  "people.manage",
  "reports.read",
  "receipts.read",
  "iam.roles.read",
  "iam.audit.read",
  "settings.branding.manage",
] as const satisfies readonly SessionPermission[];

export type Permission = (typeof ACCESS_PERMISSIONS)[number];

export type RouteRule = {
  /** Path prefix this rule covers. Segment-aware, so `/team` never matches `/teams`. */
  path: string;
  /** Permission required to open the route; `null` means every signed-in account. */
  permission: Permission | null;
};

/**
 * The single source of truth for route access. The API policies in
 * `apps/api/internal/modules/identity/permissions.go` grant these names.
 *
 * Receipts keep their existing page-level `receipts.read` gate: the route
 * stays open so the page can render its own copy, and the navigation entry is
 * hidden by the same permission below.
 */
export const ROUTE_RULES: readonly RouteRule[] = [
  { path: "/inventory", permission: "inventory.balance.read" },
  { path: "/catalog", permission: "inventory.catalog.manage" },
  { path: "/team", permission: "users.staff.manage" },
  { path: "/people", permission: "people.manage" },
  { path: "/reports", permission: "reports.read" },
  { path: "/settings/brand", permission: "settings.branding.manage" },
  { path: "/settings", permission: null },
  { path: "/settings/roles", permission: "iam.roles.read" },
  { path: "/settings/users", permission: "users.staff.manage" },
  { path: "/settings/activity", permission: "iam.audit.read" },
  { path: "/", permission: null },
  { path: "/activity", permission: null },
  { path: "/receipts", permission: null },
];

const DEFAULT_RULE: RouteRule = { path: "", permission: null };

function normalizePath(pathname: string): string {
  const path = pathname.split(/[?#]/, 1)[0] || "/";
  return path.length > 1 && path.endsWith("/") ? path.slice(0, -1) : path;
}

function matchesRule(path: string, rule: { path: string }): boolean {
  if (rule.path === "/") return path === "/";
  return path === rule.path || path.startsWith(`${rule.path}/`);
}

/** Longest matching prefix rule; unknown paths are open to signed-in accounts. */
export function routeRuleFor(pathname: string): RouteRule {
  const path = normalizePath(pathname);
  let match: RouteRule | null = null;
  for (const rule of ROUTE_RULES) {
    if (!matchesRule(path, rule)) continue;
    if (!match || rule.path.length > match.path.length) match = rule;
  }
  return match ?? DEFAULT_RULE;
}

/** Whether the session permissions may open this pathname. */
export function canAccess(
  pathname: string,
  permissions: ReadonlySet<string>,
): boolean {
  const { permission } = routeRuleFor(pathname);
  return permission === null || permissions.has(permission);
}

export type RouteModuleRule = {
  /** Path prefix this module covers. Segment-aware, like the access rules. */
  path: string;
  module: ModuleName;
};

/**
 * Routes owned by one product module. Home, settings and team stay reachable
 * for every organization; inventory screens, receipts and People do not.
 */
export const ROUTE_MODULES: readonly RouteModuleRule[] = [
  { path: "/inventory", module: "inventory" },
  { path: "/catalog", module: "inventory" },
  { path: "/activity", module: "inventory" },
  { path: "/receipts", module: "finance" },
  { path: "/people", module: "people" },
];

/** The module a pathname belongs to, or null when it belongs to none. */
export function routeModuleFor(pathname: string): ModuleName | null {
  const path = normalizePath(pathname);
  let match: RouteModuleRule | null = null;
  for (const rule of ROUTE_MODULES) {
    if (!matchesRule(path, rule)) continue;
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

export type NavItemKey =
  | "home"
  | "balance"
  | "operations"
  | "receipts"
  | "history"
  | "reports"
  | "catalog"
  | "team"
  | "people"
  | "settings"
  | "brand";

export type NavLabelKey =
  | "home"
  | "balance"
  | "operations"
  | "receipts"
  | "history"
  | "reports"
  | "catalog"
  | "team"
  | "peopleTitle"
  | "settings"
  | "brand";

export type NavSection = "primary" | "operations" | "management";

export type NavItem = {
  key: NavItemKey;
  icon: IconName;
  labelKey: NavLabelKey;
  section: NavSection;
  /** Route the entry opens. Sheet actions such as `operations` have none. */
  path?: string;
  /** Permission required to see the entry; `null` means everyone. */
  permission: Permission | null;
  /** Modules that can show this entry; empty means every organization. */
  modules: readonly ModuleName[];
};

function navItem(
  key: NavItemKey,
  icon: IconName,
  labelKey: NavLabelKey,
  section: NavSection,
  path?: string,
  permission?: Permission,
  modules: readonly ModuleName[] = [],
): NavItem {
  const routePermission = path ? routeRuleFor(path).permission : null;
  return {
    key,
    icon,
    labelKey,
    section,
    path,
    permission: permission ?? routePermission,
    modules,
  };
}

/**
 * Display order for the rail and the mobile bar. Management entries stay out
 * of the mobile bar and appear in the menu sheet instead.
 */
export const NAV_ITEMS: readonly NavItem[] = [
  navItem("home", "home", "home", "primary", "/"),
  navItem("balance", "box", "balance", "primary", "/inventory", undefined, [
    "inventory",
  ]),
  // Operations spans both modules: movements need inventory, receipts need
  // finance. The shell hides the entry when neither module offers an action.
  navItem(
    "operations",
    "plus",
    "operations",
    "operations",
    undefined,
    undefined,
    ["inventory", "finance"],
  ),
  navItem(
    "receipts",
    "receipt",
    "receipts",
    "primary",
    "/receipts",
    // The receipts page keeps its `receipts.read` gate; mirror it here so the
    // tab disappears instead of leading to a denial screen.
    "receipts.read",
    ["finance"],
  ),
  navItem("history", "history", "history", "primary", "/activity", undefined, [
    "inventory",
  ]),
  navItem("reports", "chart", "reports", "management", "/reports"),
  navItem("catalog", "list", "catalog", "management", "/catalog", undefined, [
    "inventory",
  ]),
  navItem("team", "users", "team", "management", "/team"),
  navItem(
    "people",
    "users",
    "peopleTitle",
    "management",
    "/people",
    undefined,
    ["people"],
  ),
  navItem("settings", "settings", "settings", "management", "/settings"),
  navItem("brand", "swatch", "brand", "management", "/settings/brand"),
] as const;

/**
 * Entries this account may open, in display order. `modules` is optional so
 * calls that only care about permissions keep every module visible; the shell
 * always passes the session modules.
 */
export function navItemsFor(
  permissions: ReadonlySet<string>,
  modules?: ReadonlySet<string>,
): readonly NavItem[] {
  return NAV_ITEMS.filter((item) => {
    if (item.permission !== null && !permissions.has(item.permission)) {
      return false;
    }
    if (!modules || item.modules.length === 0) return true;
    return item.modules.some((module) => modules.has(module));
  });
}
