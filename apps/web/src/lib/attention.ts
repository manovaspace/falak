import type {
  DiscrepancySummary,
  MemberInvite,
} from "@falak/core/api/generated";
import { isPendingInvite } from "./members";
import type { ModuleName } from "./modules";

/** One kind of «needs attention» row. */
export type AttentionKind =
  | "discrepancies"
  | "unreconciledAccounts"
  | "unclosedDayCloses"
  | "unpaidTransactions"
  | "outOfStock"
  | "lowStock"
  | "pendingInvites";

/** Where the strip shows: the workspace root `/` or one module home. */
export type AttentionScope = "workspace" | ModuleName;

/**
 * One row of the «needs attention» strip. `count` is the number the row shows;
 * `href` is the filtered list the row opens.
 */
export type AttentionEntry = {
  key: string;
  labelKey:
    | "openDiscrepancies"
    | "unreconciledAccounts"
    | "unclosedDayCloses"
    | "unpaidTransactions"
    | "outOfStockItems"
    | "lowStockItems"
    | "pendingInvitesTitle";
  count: number;
  href: string;
};

/** Counts per kind. A kind that was not requested counts as zero. */
export type AttentionCounts = Partial<Record<AttentionKind, number>>;

/** Permission gate of one row: the module it needs (or none) and any one permission. */
type AttentionGate = {
  module: ModuleName | null;
  anyOf: readonly string[];
};

/**
 * Declarative gates (Decision 23). A row shows only when its module is on and
 * the caller holds one of its permissions. Pending invitations use the same
 * permissions as the invite list endpoint, which accepts any of the three.
 */
export const ATTENTION_GATES: Readonly<Record<AttentionKind, AttentionGate>> = {
  discrepancies: { module: null, anyOf: ["discrepancies.read"] },
  unreconciledAccounts: {
    module: "finance",
    anyOf: ["finance.accounts.read", "finance.accounts.reconcile"],
  },
  unclosedDayCloses: { module: "sales", anyOf: ["sales.day_close.read"] },
  unpaidTransactions: { module: "finance", anyOf: ["finance.entries.read"] },
  outOfStock: { module: "inventory", anyOf: ["inventory.balance.read"] },
  lowStock: { module: "inventory", anyOf: ["inventory.balance.read"] },
  pendingInvites: {
    module: null,
    anyOf: ["iam.members.invite", "iam.roles.read", "iam.assignments.manage"],
  },
};

/** Rows of each scope, in display order (discrepancies first). */
export const ATTENTION_SCOPES: Partial<
  Readonly<Record<AttentionScope, readonly AttentionKind[]>>
> = {
  workspace: [
    "discrepancies",
    "unreconciledAccounts",
    "unclosedDayCloses",
    "unpaidTransactions",
    "outOfStock",
    "lowStock",
    "pendingInvites",
  ],
  finance: ["discrepancies", "unreconciledAccounts", "unpaidTransactions"],
  inventory: ["discrepancies", "outOfStock", "lowStock"],
  people: ["pendingInvites"],
  sales: ["discrepancies", "unclosedDayCloses"],
  assets: ["discrepancies"],
};

const LABEL_KEYS: Readonly<Record<AttentionKind, AttentionEntry["labelKey"]>> =
  {
    discrepancies: "openDiscrepancies",
    unreconciledAccounts: "unreconciledAccounts",
    unclosedDayCloses: "unclosedDayCloses",
    unpaidTransactions: "unpaidTransactions",
    outOfStock: "outOfStockItems",
    lowStock: "lowStockItems",
    pendingInvites: "pendingInvitesTitle",
  };

/** Days after which an account counts as not reconciled (Decision 17). */
export const UNRECONCILED_DAYS = 7;

function hrefFor(kind: AttentionKind, scope: AttentionScope): string {
  switch (kind) {
    case "discrepancies":
      return scope === "workspace"
        ? "/discrepancies?status=open"
        : `/discrepancies?status=open&module=${scope}`;
    case "unreconciledAccounts":
      return `/finance/accounts?staleDays=${UNRECONCILED_DAYS}`;
    case "unclosedDayCloses":
      return "/sales/day-closes?status=open";
    case "unpaidTransactions":
      return "/finance/transactions?status=unpaid";
    case "outOfStock":
      return "/inventory/items?filter=out";
    case "lowStock":
      return "/inventory/items?filter=low";
    case "pendingInvites":
      return "/org/members";
  }
}

/** Whether the caller may see one row: its module is on and a permission matches. */
export function kindPermitted(
  kind: AttentionKind,
  can: (permission: string) => boolean,
  modules: ReadonlySet<string>,
): boolean {
  const gate = ATTENTION_GATES[kind];
  if (gate.module !== null && !modules.has(gate.module)) return false;
  return gate.anyOf.some((permission) => can(permission));
}

/** The kinds a scope shows for this caller. Summaries are requested only for these. */
export function kindsInScope(
  scope: AttentionScope,
  can: (permission: string) => boolean,
  modules: ReadonlySet<string>,
): AttentionKind[] {
  return (ATTENTION_SCOPES[scope] ?? []).filter((kind) =>
    kindPermitted(kind, can, modules),
  );
}

/** One entry per permitted kind of the scope, zero counts included. */
export function buildAttentionEntries({
  scope,
  can,
  modules,
  counts,
}: {
  scope: AttentionScope;
  can: (permission: string) => boolean;
  modules: ReadonlySet<string>;
  counts: AttentionCounts;
}): AttentionEntry[] {
  return kindsInScope(scope, can, modules).map((kind) => ({
    key: kind,
    labelKey: LABEL_KEYS[kind],
    count: counts[kind] ?? 0,
    href: hrefFor(kind, scope),
  }));
}

/**
 * Open discrepancies for a scope. The workspace shows the combined total; a
 * module home shows that module's count, because its link filters by module.
 */
export function discrepancyCount(
  summary: DiscrepancySummary | undefined,
  scope: AttentionScope,
): number {
  if (!summary) return 0;
  if (scope === "workspace") return summary.total_open;
  return summary.by_module.find((row) => row.module === scope)?.open_count ?? 0;
}

/** Open and expired invitations, counted the way the members page lists them. */
export function pendingInviteCount(
  invites: readonly MemberInvite[] | undefined,
): number {
  return (invites ?? []).filter(isPendingInvite).length;
}

/** True when a summary of a shown kind failed to load. */
export function attentionLoadFailed(
  kinds: readonly AttentionKind[],
  errored: Partial<Record<AttentionKind, boolean>>,
): boolean {
  return kinds.some((kind) => errored[kind] === true);
}

/** Rows to show: only entries with a count above zero. */
export function visibleAttentionEntries(
  entries: readonly AttentionEntry[],
): AttentionEntry[] {
  return entries.filter((entry) => entry.count > 0);
}

/** What the strip renders: its rows and whether a permitted summary failed. */
export type AttentionState = {
  entries: readonly AttentionEntry[];
  loadFailed: boolean;
  retry: () => void;
};
