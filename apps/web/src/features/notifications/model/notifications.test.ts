import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type {
  Notification,
  NotificationListResult,
} from "@falak/core/api/generated";
import {
  BADGE_CAP,
  badgeText,
  badgeTotal,
  kindMessageKey,
  markAllItemsRead,
  markItemRead,
  nextNotificationPage,
  notificationDiscrepancyId,
  notificationHref,
  titleMessageKey,
} from "./notifications";

const DISCREPANCY_ID = "5f1c2a7e-0000-4000-8000-000000000001";

function note(
  id: string,
  readAt: string | null = null,
  kind = "discrepancy_assigned",
): Notification {
  return {
    id,
    org_id: "org-1",
    recipient_subject: "user-1",
    kind,
    title_key: "notifications.discrepancy.assigned",
    params: {},
    link: { module: "discrepancies", type: "discrepancy", id: DISCREPANCY_ID },
    dedup_key: null,
    read_at: readAt,
    created_at: "2026-12-07T08:00:00Z",
  };
}

function page(items: Notification[], unread: number): NotificationListResult {
  return {
    items,
    total: items.length,
    page: 1,
    page_size: 20,
    unread_count: unread,
  };
}

describe("badgeText", () => {
  it("shows the count up to the cap and 99+ above it", () => {
    assert.equal(BADGE_CAP, 99);
    assert.equal(badgeText(0), "0");
    assert.equal(badgeText(99), "99");
    assert.equal(badgeText(100), "99+");
    assert.equal(badgeText(120), "99+");
  });
});

describe("badgeTotal", () => {
  const ready = { status: "ready" as const, unreadCount: 90 };
  const stock = { enabled: true, status: "ready" as const, total: 15 };

  it("adds unread notifications and stock alerts when both are ready", () => {
    const total = badgeTotal(ready, stock);
    assert.equal(total, 105);
    assert.equal(badgeText(total ?? 0), "99+");
  });

  it("counts only notifications when stock is not enabled", () => {
    assert.equal(badgeTotal(ready, { ...stock, enabled: false }), 90);
  });

  it("hides the badge while an enabled source is not ready", () => {
    assert.equal(badgeTotal({ ...ready, status: "loading" }, stock), null);
    assert.equal(badgeTotal(ready, { ...stock, status: "loading" }), null);
    assert.equal(badgeTotal(ready, { ...stock, status: "error" }), null);
  });
});

describe("notification feed reducers", () => {
  it("marks one item read and lowers the unread count", () => {
    const pages = [page([note("a"), note("b")], 2)];
    const next = markItemRead(pages, "a", "2026-12-08T09:00:00Z");
    assert.equal(next[0]?.items[0]?.read_at, "2026-12-08T09:00:00Z");
    assert.equal(next[0]?.items[1]?.read_at, null);
    assert.equal(next[0]?.unread_count, 1);
  });

  it("leaves the pages untouched when the item is already read", () => {
    const pages = [page([note("a", "2026-12-07T10:00:00Z")], 0)];
    assert.equal(markItemRead(pages, "a", "2026-12-08T09:00:00Z"), pages);
  });

  it("never lowers the unread count below zero", () => {
    const pages = [page([note("a")], 0)];
    assert.equal(
      markItemRead(pages, "a", "2026-12-08T09:00:00Z")[0]?.unread_count,
      0,
    );
  });

  it("marks every loaded item read and zeroes the count", () => {
    const next = markAllItemsRead(
      [page([note("a"), note("b")], 2)],
      "2026-12-08T09:00:00Z",
    );
    assert.equal(next[0]?.unread_count, 0);
    assert.ok(
      next[0]?.items.every((item) => item.read_at === "2026-12-08T09:00:00Z"),
    );
  });
});

describe("paging and routing", () => {
  it("asks for the next page until the total is covered", () => {
    const first = {
      items: [],
      total: 45,
      page: 1,
      page_size: 20,
      unread_count: 0,
    };
    assert.equal(nextNotificationPage(first), 2);
    assert.equal(nextNotificationPage({ ...first, page: 3 }), undefined);
  });

  it("exposes discrepancy ids for in-place detail sheets and routes access requests to members", () => {
    assert.equal(notificationHref(note("a")), null);
    assert.equal(notificationDiscrepancyId(note("a")), DISCREPANCY_ID);
    assert.equal(
      notificationHref({ kind: "access_request", link: null }),
      "/org/members",
    );
    assert.equal(notificationHref({ kind: "other", link: null }), null);
    assert.equal(notificationDiscrepancyId({ link: null }), null);
  });

  it("maps known keys to copy and falls back for unknown ones", () => {
    assert.equal(
      titleMessageKey("notifications.discrepancy.overdue"),
      "notificationDiscrepancyOverdue",
    );
    assert.equal(
      titleMessageKey("notifications.unknown"),
      "notificationGeneric",
    );
    assert.equal(
      kindMessageKey("discrepancy_opened"),
      "notificationKindDiscrepancy",
    );
    assert.equal(kindMessageKey("unknown"), null);
  });
});
