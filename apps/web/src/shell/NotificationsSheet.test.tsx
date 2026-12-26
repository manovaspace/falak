import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import type { Notification } from "@falak/core/api/generated";
import { QueryClient } from "@tanstack/react-query";
import { inventoryKeys } from "../features/inventory/api/keys";
import { notificationFeedKey } from "../features/notifications";
import { messages } from "../lib/i18n";
import { opsApi } from "../shared/api";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  screen,
} from "../test/render";
import NotificationsSheet from "./NotificationsSheet";

const ORG = "org-1";
const DISCREPANCY_ID = "5f1c2a7e-0000-4000-8000-000000000001";
const READ_AT = "2026-12-08T09:00:00Z";

function makeClient() {
  return new QueryClient({
    defaultOptions: { queries: { retry: false, staleTime: Infinity } },
  });
}

function note(id: string, readAt: string | null = null): Notification {
  return {
    id,
    org_id: ORG,
    recipient_subject: "user-1",
    kind: "discrepancy_assigned",
    title_key: "notifications.discrepancy.assigned",
    params: {},
    link: { module: "discrepancies", type: "discrepancy", id: DISCREPANCY_ID },
    dedup_key: null,
    read_at: readAt,
    created_at: "2026-12-07T08:00:00Z",
  };
}

function makeItem(id: string, name: string, stock: number, minStock: number) {
  return {
    id,
    name_fa: name,
    name_en: name,
    sku: `SKU-${id}`,
    unit: "pcs",
    category_id: "cat-1",
    category_name: "General",
    storage_condition: "ambient" as const,
    min_stock: minStock,
    stock,
    active: true,
    created_at: "2026-01-01T00:00:00Z",
    updated_at: "2026-01-01T00:00:00Z",
  };
}

function seedFeed(
  client: QueryClient,
  items: Notification[],
  unread = items.filter((item) => item.read_at === null).length,
) {
  client.setQueryData(notificationFeedKey(ORG), {
    pages: [
      {
        items,
        total: items.length,
        page: 1,
        page_size: 20,
        unread_count: unread,
      },
    ],
    pageParams: [1],
  });
}

function seedStock(
  client: QueryClient,
  out: ReturnType<typeof makeItem>[],
  low: ReturnType<typeof makeItem>[] = [],
) {
  for (const [status, items] of [
    ["out", out],
    ["low", low],
  ] as const) {
    client.setQueryData([...inventoryKeys.all, "alert-items", status], {
      pages: [{ items, total: items.length, page: 1, page_size: 20 }],
      pageParams: [1],
    });
  }
}

async function until(check: () => boolean) {
  for (let i = 0; i < 100; i++) {
    if (check()) return;
    await new Promise((resolve) => setTimeout(resolve, 5));
  }
  assert.fail("condition not met in time");
}

describe("NotificationsSheet", () => {
  const originalMarkRead = opsApi.markMyNotificationRead.bind(opsApi);
  const originalMarkAll = opsApi.markAllMyNotificationsRead.bind(opsApi);
  const originalListItems = opsApi.listItems.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.markMyNotificationRead = originalMarkRead;
    opsApi.markAllMyNotificationsRead = originalMarkAll;
    opsApi.listItems = originalListItems;
  });

  it("lists member notifications before stock alerts", () => {
    const client = makeClient();
    seedFeed(client, [note("n1")]);
    seedStock(client, [makeItem("i1", "Milk", 0, 5)]);
    renderWithProviders(
      <NotificationsSheet
        orgId={ORG}
        variant="bottom"
        stockEnabled
        onClose={() => {}}
        onOpenInventory={() => {}}
        onNavigate={() => {}}
      />,
      { queryClient: client },
    );
    const text = screen.getByRole("dialog").textContent ?? "";
    const notification = text.indexOf(
      messages.fa.notificationDiscrepancyAssigned,
    );
    const stock = text.indexOf(messages.fa.outOfStockItems);
    assert.ok(notification >= 0 && stock > notification, "feed comes first");
  });

  it("omits the stock section without inventory balance permission", () => {
    const client = makeClient();
    seedFeed(client, [note("n1")]);
    renderWithProviders(
      <NotificationsSheet
        orgId={ORG}
        variant="bottom"
        stockEnabled={false}
        onClose={() => {}}
        onOpenInventory={() => {}}
        onNavigate={() => {}}
      />,
      { queryClient: client },
    );
    assert.equal(
      screen.queryByText(messages.fa.notificationStockAlertsSection),
      null,
    );
    assert.equal(
      screen.queryByText(messages.fa.outOfStockItems, { exact: false }),
      null,
    );
  });

  it("marks a row read on tap, clears its unread dot, then opens the discrepancy sheet", async () => {
    const client = makeClient();
    seedFeed(client, [note("n1")]);
    const posted: string[] = [];
    opsApi.markMyNotificationRead = async (id: string) => {
      posted.push(id);
      return note(id, READ_AT);
    };
    const opened: string[] = [];
    let closed = false;
    renderWithProviders(
      <NotificationsSheet
        orgId={ORG}
        variant="bottom"
        stockEnabled={false}
        onClose={() => {
          closed = true;
        }}
        onOpenInventory={() => {}}
        onOpenDiscrepancy={(id) => opened.push(id)}
        onNavigate={() => {}}
      />,
      { queryClient: client },
    );
    assert.ok(
      screen.getByRole("img", { name: messages.fa.notificationUnreadLabel }),
    );

    fireEvent.click(
      screen.getByText(messages.fa.notificationDiscrepancyAssigned),
    );

    await until(() => opened.length === 1);
    assert.deepEqual(posted, ["n1"]);
    assert.deepEqual(opened, [DISCREPANCY_ID]);
    assert.ok(closed);
    assert.equal(
      screen.queryByRole("img", { name: messages.fa.notificationUnreadLabel }),
      null,
    );
  });

  it("keeps the row unread and the sheet open when marking read fails", async () => {
    const client = makeClient();
    seedFeed(client, [note("n1")]);
    opsApi.markMyNotificationRead = () => Promise.reject(new Error("offline"));
    const navigated: string[] = [];
    renderWithProviders(
      <NotificationsSheet
        orgId={ORG}
        variant="bottom"
        stockEnabled={false}
        onClose={() => {}}
        onOpenInventory={() => {}}
        onNavigate={(href) => navigated.push(href)}
      />,
      { queryClient: client },
    );

    fireEvent.click(
      screen.getByText(messages.fa.notificationDiscrepancyAssigned),
    );

    await until(() => screen.queryByRole("alert") !== null);
    assert.ok(
      screen
        .getByRole("alert")
        .textContent?.includes(messages.fa.notificationMarkReadFailed),
    );
    assert.equal(navigated.length, 0);
    assert.ok(
      screen.getByRole("img", { name: messages.fa.notificationUnreadLabel }),
    );
  });

  it("marks everything read from the header and then hides the action", async () => {
    const client = makeClient();
    seedFeed(client, [note("n1"), note("n2")]);
    let calls = 0;
    opsApi.markAllMyNotificationsRead = async () => {
      calls += 1;
      return { updated: 2 };
    };
    renderWithProviders(
      <NotificationsSheet
        orgId={ORG}
        variant="drawer"
        stockEnabled={false}
        onClose={() => {}}
        onOpenInventory={() => {}}
        onNavigate={() => {}}
      />,
      { queryClient: client },
    );

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.notificationMarkAllRead }),
    );

    await until(() => screen.queryByRole("status") !== null);
    assert.equal(calls, 1);
    assert.equal(
      screen.queryByRole("button", {
        name: messages.fa.notificationMarkAllRead,
      }),
      null,
    );
  });

  it("shows the empty state when there are no notifications and no stock alerts", () => {
    const client = makeClient();
    seedFeed(client, []);
    seedStock(client, []);
    renderWithProviders(
      <NotificationsSheet
        orgId={ORG}
        variant="bottom"
        stockEnabled
        onClose={() => {}}
        onOpenInventory={() => {}}
        onNavigate={() => {}}
      />,
      { queryClient: client },
    );
    assert.ok(screen.getByText(messages.fa.notificationEmptyTitle));
  });
});
