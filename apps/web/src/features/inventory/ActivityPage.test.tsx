import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../../lib/i18n";
import {
  defaultActivityFilter,
  type Item,
  type NamedEntity,
  type Store,
  type User,
} from "../../lib/store";
import { opsApi } from "../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  screen,
  within,
} from "../../test/render";
import { ActivityPage } from "./ActivityPage";
import { lookupKeys } from "./api/keys";

const TEST_USER: User = {
  id: "u1",
  name: { fa: "علی رضایی", en: "Ali Rezaei" },
  phone: "",
  role: "admin",
  active: true,
};

const TEST_ITEM: Item = {
  id: "item-1",
  name: { fa: "شیر تازه", en: "Fresh milk" },
  categoryId: "cat-1",
  unit: "liter",
  condition: "fridge",
  glyph: "milk",
  color: "sage",
  active: true,
};

const TEST_LOCATION: NamedEntity = {
  id: "loc-1",
  name: { fa: "یخچال اصلی", en: "Main fridge" },
  active: true,
};

const TEST_STORE = {
  items: [],
  categories: [],
  locations: [],
  reasons: [],
  users: [TEST_USER],
  balancesVisible: true,
} as unknown as Store;

function seedLookups() {
  const queryClient = makeTestQueryClient();
  queryClient.setQueryData(lookupKeys.item(TEST_ITEM.id), TEST_ITEM);
  queryClient.setQueryData(
    lookupKeys.location(TEST_LOCATION.id),
    TEST_LOCATION,
  );
  return queryClient;
}

describe("ActivityPage responsive ledger", () => {
  const originalListMovements = opsApi.listMovements.bind(opsApi);
  const originalListCategories = opsApi.listCategories.bind(opsApi);
  const originalIntersectionObserver = globalThis.IntersectionObserver;

  afterEach(() => {
    cleanup();
    opsApi.listMovements = originalListMovements;
    opsApi.listCategories = originalListCategories;
    globalThis.IntersectionObserver = originalIntersectionObserver;
  });

  it("renders one mobile card and one table row per batch inside lg-aware containers and opens transactions via buttons", async () => {
    opsApi.listCategories = async () => ({
      items: [],
      total: 0,
      page: 1,
      page_size: 100,
    });
    opsApi.listMovements = async () => ({
      items: [
        {
          id: "mov-1",
          batch_id: "batch-1",
          movement_type: "INBOUND",
          item_id: TEST_ITEM.id,
          location_id: TEST_LOCATION.id,
          quantity: 5,
          operator_id: TEST_USER.id,
          operator_name: "علی رضایی",
          created_at: "2026-11-01T10:00:00Z",
        },
        {
          id: "mov-2",
          batch_id: "batch-2",
          movement_type: "CONSUME",
          item_id: TEST_ITEM.id,
          location_id: TEST_LOCATION.id,
          quantity: 2,
          operator_id: TEST_USER.id,
          operator_name: "علی رضایی",
          created_at: "2026-11-01T11:00:00Z",
        },
      ],
      total: 2,
      op_total: 2,
      page: 1,
      page_size: 50,
    });

    const opened: string[] = [];
    renderWithProviders(
      <ActivityPage
        store={TEST_STORE}
        filter={defaultActivityFilter}
        onFilterChange={() => {}}
        dateRange={{ from: "" }}
        onDateRangeChange={() => {}}
        onOpenTransaction={(id) => opened.push(id)}
        user={TEST_USER}
      />,
      { queryClient: seedLookups() },
    );

    // AppListPage region, sticky toolbar, search, sort and filter controls.
    const region = screen.getByRole("region", { name: messages.fa.history });
    assert.ok(region.querySelector('[data-sticky="true"]'));
    assert.ok(screen.getByRole("button", { name: messages.fa.filters }));
    assert.ok(
      screen.getByRole("button", {
        name: new RegExp(`^${messages.fa.sortBy}`),
      }),
    );

    const mobileRowLink = await within(region).findByRole("link", {
      name: /شیر تازه.*۵/,
    });
    const mobileList = mobileRowLink.closest<HTMLElement>(
      'ul[data-slot="row-list"]',
    );
    assert.ok(mobileList);
    assert.ok(mobileList.closest(".activity-list"));
    assert.ok(mobileList.closest(".lg\\:hidden"));
    const mobileRows = within(mobileList).getAllByRole("listitem");
    assert.equal(mobileRows.length, 2);

    const table = within(region).getByRole("table");
    assert.ok(table.closest(".hidden.lg\\:block"));
    // 1 header row + 2 operation rows.
    const tableRows = within(table).getAllByRole("row");
    assert.equal(tableRows.length, 3);
    for (const bodyRow of tableRows.slice(1)) {
      assert.equal(bodyRow.getAttribute("role"), null);
      assert.ok(within(bodyRow).getByRole("link"));
    }

    fireEvent.click(within(mobileRows[0]!).getByRole("link"));
    fireEvent.click(within(tableRows[2]!).getByRole("link"));
    assert.deepEqual(opened, ["batch-2", "batch-1"]);
  });

  it("loads the next server page from the load-more footer", async () => {
    // Capture the IntersectionObserver callback so we can trigger the next page
    // while keeping Next <Link>'s useIntersection intact.
    let onIntersect:
      | ((entries: Array<{ isIntersecting: boolean }>) => void)
      | undefined;
    (
      globalThis as unknown as { IntersectionObserver?: unknown }
    ).IntersectionObserver = class {
      constructor(cb: (entries: Array<{ isIntersecting: boolean }>) => void) {
        onIntersect = cb;
      }
      observe() {}
      unobserve() {}
      disconnect() {}
    };
    const requestedPages: number[] = [];
    opsApi.listCategories = async () => ({
      items: [],
      total: 0,
      page: 1,
      page_size: 100,
    });
    opsApi.listMovements = async (query) => {
      const page = query?.page ?? 1;
      requestedPages.push(page);
      return {
        items: [
          {
            id: `mov-${page}`,
            batch_id: `batch-${page}`,
            movement_type: "INBOUND",
            item_id: TEST_ITEM.id,
            location_id: TEST_LOCATION.id,
            quantity: page,
            operator_id: TEST_USER.id,
            operator_name: "علی رضایی",
            created_at: `2026-11-0${page}T10:00:00Z`,
          },
        ],
        total: 2,
        op_total: 2,
        page,
        page_size: 1,
      };
    };

    const { container } = renderWithProviders(
      <ActivityPage
        store={TEST_STORE}
        filter={defaultActivityFilter}
        onFilterChange={() => {}}
        dateRange={{ from: "" }}
        onDateRangeChange={() => {}}
        onOpenTransaction={() => {}}
        user={TEST_USER}
      />,
      { queryClient: seedLookups() },
    );

    await screen.findByRole("link", { name: /شیر تازه.*۱/ });
    assert.equal(
      screen.queryByRole("navigation", { name: messages.fa.listPagination }),
      null,
    );
    assert.ok(onIntersect);
    onIntersect([{ isIntersecting: true }]);

    await screen.findByRole("link", { name: /شیر تازه.*۲/ });
    const rows = within(
      container.querySelector('.activity-list ul[data-slot="row-list"]')!,
    ).getAllByRole("listitem");
    assert.equal(rows.length, 2);
    assert.deepEqual(requestedPages, [1, 2]);
  });

  it("shows the plain search placeholder and retry alert on failure, and count when ready", async () => {
    let shouldFail = true;
    opsApi.listCategories = async () => ({
      items: [],
      total: 0,
      page: 1,
      page_size: 100,
    });
    opsApi.listMovements = async () => {
      if (shouldFail) throw new Error("network down");
      return {
        items: [
          {
            id: "mov-1",
            batch_id: "batch-1",
            movement_type: "INBOUND",
            item_id: TEST_ITEM.id,
            location_id: TEST_LOCATION.id,
            quantity: 5,
            operator_id: TEST_USER.id,
            operator_name: "علی رضایی",
            created_at: "2026-11-01T10:00:00Z",
          },
        ],
        total: 1,
        op_total: 3,
        page: 1,
        page_size: 50,
      };
    };

    renderWithProviders(
      <ActivityPage
        store={TEST_STORE}
        filter={defaultActivityFilter}
        onFilterChange={() => {}}
        dateRange={{ from: "" }}
        onDateRangeChange={() => {}}
        onOpenTransaction={() => {}}
        user={TEST_USER}
      />,
      { queryClient: seedLookups() },
    );

    const alert = await screen.findByRole("alert");
    assert.ok(within(alert).getByText(messages.fa.historyLoadFailed));
    const searchBox = screen.getByRole("textbox") as HTMLInputElement;
    assert.equal(searchBox.placeholder, messages.fa.search);

    shouldFail = false;
    fireEvent.click(
      within(alert).getByRole("button", { name: messages.fa.retry }),
    );

    await screen.findByRole("list");
    assert.equal(
      searchBox.placeholder,
      messages.fa.searchOperationsCount.replace("{n}", "۳"),
    );
  });
});
