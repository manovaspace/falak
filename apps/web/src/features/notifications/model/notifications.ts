import type {
  Notification,
  NotificationListResult,
} from "@falak/core/api/generated";
import type { MessageKey } from "../../../lib/i18n/messages";

/** The bell shows the count up to this value; above it the badge reads "99+". */
export const BADGE_CAP = 99;

export const NOTIFICATION_PAGE_SIZE = 20;

/** Badge text before digits are localized: the count, or "99+" above the cap. */
export function badgeText(count: number): string {
  return count > BADGE_CAP ? `${BADGE_CAP}+` : String(count);
}

// The API sends dotted title keys and flat kinds; these tables are the only place they map to copy.
const TITLE_KEYS: Record<string, MessageKey> = {
  "notifications.discrepancy.opened": "notificationDiscrepancyOpened",
  "notifications.discrepancy.assigned": "notificationDiscrepancyAssigned",
  "notifications.discrepancy.overdue": "notificationDiscrepancyOverdue",
  "notifications.access_request.requested": "notificationAccessRequested",
};

const KIND_KEYS: Record<string, MessageKey> = {
  discrepancy_opened: "notificationKindDiscrepancy",
  discrepancy_assigned: "notificationKindDiscrepancy",
  discrepancy_overdue: "notificationKindDiscrepancy",
  access_request: "notificationKindAccessRequest",
};

export function titleMessageKey(titleKey: string): MessageKey {
  return TITLE_KEYS[titleKey] ?? "notificationGeneric";
}

export function kindMessageKey(kind: string): MessageKey | null {
  return KIND_KEYS[kind] ?? null;
}

/**
 * The route an item opens, or null when it has none or opens a sheet directly.
 * Access requests go to the members page.
 */
export function notificationHref(
  item: Pick<Notification, "kind" | "link">,
): string | null {
  if (item.kind === "access_request") return "/org/members";
  return null;
}

/** The discrepancy id to open in a detail sheet when tapping a discrepancy notification. */
export function notificationDiscrepancyId(
  item: Pick<Notification, "link">,
): string | null {
  const link = item.link;
  if (link && link.module === "discrepancies" && link.type === "discrepancy") {
    return link.id;
  }
  return null;
}

/** The next page number, or undefined when the loaded pages cover the total. */
export function nextNotificationPage(
  last: NotificationListResult,
): number | undefined {
  return last.page * last.page_size < last.total ? last.page + 1 : undefined;
}

/** The unread count is sent with every page; the first page is the current one. */
export function unreadCountOf(
  pages: readonly NotificationListResult[],
): number {
  return pages[0]?.unread_count ?? 0;
}

/**
 * Sets read_at on one item and lowers the unread count by one, never below
 * zero. Returns the same array when the item is not unread, so the cache is
 * left alone.
 */
export function markItemRead(
  pages: readonly NotificationListResult[],
  id: string,
  readAt: string,
): NotificationListResult[] {
  let changed = false;
  const next = pages.map((page) => ({
    ...page,
    items: page.items.map((item) => {
      if (item.id !== id || item.read_at !== null) return item;
      changed = true;
      return { ...item, read_at: readAt };
    }),
  }));
  if (!changed) return pages as NotificationListResult[];
  return next.map((page, index) =>
    index === 0
      ? { ...page, unread_count: Math.max(0, page.unread_count - 1) }
      : page,
  );
}

/** Every loaded item is read and the unread count is zero. */
export function markAllItemsRead(
  pages: readonly NotificationListResult[],
  readAt: string,
): NotificationListResult[] {
  return pages.map((page) => ({
    ...page,
    unread_count: 0,
    items: page.items.map((item) =>
      item.read_at === null ? { ...item, read_at: readAt } : item,
    ),
  }));
}

/**
 * The bell badge total: unread notifications plus stock alerts when that
 * source is enabled. Null hides the badge while any enabled source is not
 * ready, so a partial count never shows.
 */
export function badgeTotal(
  feed: { status: "loading" | "ready" | "error"; unreadCount: number },
  stock: {
    enabled: boolean;
    status: "loading" | "ready" | "error";
    total: number;
  },
): number | null {
  if (feed.status !== "ready") return null;
  if (stock.enabled && stock.status !== "ready") return null;
  return feed.unreadCount + (stock.enabled ? stock.total : 0);
}
