import type { IconName } from "../components/Icon";
import type { Session } from "./auth-client";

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
  "reports.read",
  "receipts.read",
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
  { path: "/people", permission: "users.staff.manage" },
  { path: "/reports", permission: "reports.read" },
  { path: "/settings", permission: null },
  { path: "/", permission: null },
  { path: "/activity", permission: null },
  { path: "/receipts", permission: null },
];

const DEFAULT_RULE: RouteRule = { path: "", permission: null };

function normalizePath(pathname: string): string {
  const path = pathname.split(/[?#]/, 1)[0] || "/";
  return path.length > 1 && path.endsWith("/") ? path.slice(0, -1) : path;
}

function matchesRule(path: string, rule: RouteRule): boolean {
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
  | "settings";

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
  | "settings";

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
};

function navItem(
  key: NavItemKey,
  icon: IconName,
  labelKey: NavLabelKey,
  section: NavSection,
  path?: string,
  permission?: Permission,
): NavItem {
  const routePermission = path ? routeRuleFor(path).permission : null;
  return {
    key,
    icon,
    labelKey,
    section,
    path,
    permission: permission ?? routePermission,
  };
}

/**
 * Display order for the rail and the mobile bar. Management entries stay out
 * of the mobile bar and appear in the menu sheet instead.
 */
export const NAV_ITEMS: readonly NavItem[] = [
  navItem("home", "home", "home", "primary", "/"),
  navItem("balance", "box", "balance", "primary", "/inventory"),
  navItem("operations", "plus", "operations", "operations"),
  navItem(
    "receipts",
    "receipt",
    "receipts",
    "primary",
    "/receipts",
    // The receipts page keeps its `receipts.read` gate; mirror it here so the
    // tab disappears instead of leading to a denial screen.
    "receipts.read",
  ),
  navItem("history", "history", "history", "primary", "/activity"),
  navItem("reports", "chart", "reports", "management", "/reports"),
  navItem("catalog", "list", "catalog", "management", "/catalog"),
  navItem("team", "users", "team", "management", "/team"),
  navItem("people", "users", "peopleTitle", "management", "/people"),
  navItem("settings", "settings", "settings", "management", "/settings"),
] as const;

/** Entries this account may open, in display order. */
export function navItemsFor(
  permissions: ReadonlySet<string>,
): readonly NavItem[] {
  return NAV_ITEMS.filter(
    (item) => item.permission === null || permissions.has(item.permission),
  );
}
