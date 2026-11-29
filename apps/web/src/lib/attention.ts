import type { MemberInvite } from "@falak/core/api/generated";
import { isPendingInvite } from "./members";

/**
 * One row of the module home «needs attention» strip. `count` is the number
 * the row shows; `href` is the filtered list the row opens.
 */
export type AttentionEntry = {
  key: string;
  labelKey:
    | "outOfStockItems"
    | "lowStockItems"
    | "unpaidExpenses"
    | "pendingInvitesTitle";
  count: number;
  href: string;
};

/** Rows to show: only entries with a count above zero. */
export function visibleAttentionEntries(
  entries: readonly AttentionEntry[],
): AttentionEntry[] {
  return entries.filter((entry) => entry.count > 0);
}

/**
 * Inventory entries: out-of-stock and low-stock items, each with its own
 * filter. No entry when the account cannot read balances.
 */
export function inventoryAttention({
  permitted,
  out,
  low,
}: {
  permitted: boolean;
  out: number;
  low: number;
}): AttentionEntry[] {
  if (!permitted) return [];
  return [
    {
      key: "out",
      labelKey: "outOfStockItems",
      count: out,
      href: "/inventory/items?filter=out",
    },
    {
      key: "low",
      labelKey: "lowStockItems",
      count: low,
      href: "/inventory/items?filter=low",
    },
  ];
}

/** Finance entry: unpaid expenses. No entry without `finance.entries.read`. */
export function financeAttention({
  permitted,
  unpaid,
}: {
  permitted: boolean;
  unpaid: number;
}): AttentionEntry[] {
  if (!permitted) return [];
  return [
    {
      key: "unpaid",
      labelKey: "unpaidExpenses",
      count: unpaid,
      href: "/finance/expenses?status=unpaid",
    },
  ];
}

/**
 * People entry: invitations still open or expired, counted the way the members
 * page lists them. No entry without the members permission.
 */
export function peopleAttention({
  permitted,
  invites,
}: {
  permitted: boolean;
  invites: readonly MemberInvite[] | undefined;
}): AttentionEntry[] {
  if (!permitted) return [];
  const count = (invites ?? []).filter(isPendingInvite).length;
  return [
    {
      key: "invites",
      labelKey: "pendingInvitesTitle",
      count,
      href: "/org/members",
    },
  ];
}
