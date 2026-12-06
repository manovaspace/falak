import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { DialogProvider } from "../../components/Dialog";
import { messages } from "../../lib/i18n";
import type { CatalogActions, Store } from "../../lib/store";
import { opsApi } from "../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithNavigation,
  screen,
  within,
} from "../../test/render";
import CatalogPage from "./CatalogPage";

const TEST_STORE = {
  items: [],
  categories: [],
  locations: [],
  reasons: [
    {
      id: "r1",
      name: { fa: "تاریخ گذشته", en: "Expired" },
      type: "waste",
      active: true,
    },
  ],
  users: [],
  balancesVisible: true,
  canManageCatalog: true,
} as unknown as Store;

const NO_ACTIONS: CatalogActions = {
  save: async () => {},
  setActive: async () => {},
};

function makeItemsPage(count: number, total: number, page = 1) {
  return {
    items: Array.from({ length: count }, (_, idx) => ({
      id: `item-${page}-${idx + 1}`,
      name_fa: `کالا ${idx + 1}`,
      name_en: `Item ${idx + 1}`,
      category_id: "cat-1",
      unit: "kg" as const,
      storage_condition: "ambient" as const,
      is_active: true,
    })),
    total,
    page,
    page_size: 20,
  } as never;
}

describe("CatalogPage server-backed lists", () => {
  const originalListItems = opsApi.listItems.bind(opsApi);
  const originalListLocations = opsApi.listLocations.bind(opsApi);
  const originalListCategories = opsApi.listCategories.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.listItems = originalListItems;
    opsApi.listLocations = originalListLocations;
    opsApi.listCategories = originalListCategories;
  });

  it("loads items, locations, categories from server queries and reasons from store", async () => {
    const itemCalls: unknown[] = [];
    const locationCalls: unknown[] = [];
    const categoryCalls: unknown[] = [];
    opsApi.listItems = async (params) => {
      itemCalls.push(params);
      return makeItemsPage(1, 1);
    };
    opsApi.listLocations = async (params) => {
      locationCalls.push(params);
      return {
        items: [
          {
            id: "loc-1",
            name_fa: "انبار خشک",
            name_en: "Dry storage",
            storage_condition: "ambient",
            is_active: true,
          },
        ],
        total: 1,
        page: 1,
        page_size: 20,
      } as never;
    };
    opsApi.listCategories = async (params) => {
      categoryCalls.push(params);
      return {
        items: [
          { id: "cat-1", name_fa: "لبنیات", name_en: "Dairy", is_active: true },
        ],
        total: 1,
        page: 1,
        page_size: 100,
      } as never;
    };

    renderWithNavigation(
      <DialogProvider>
        <CatalogPage kind="items" store={TEST_STORE} actions={NO_ACTIONS} />
      </DialogProvider>,
      {
        pathname: "/inventory/catalog/items",
        queryClient: makeTestQueryClient(),
      },
    );

    assert.ok(screen.getByRole("region", { name: messages.fa.items }));
    assert.ok(await screen.findByRole("link", { name: /کالا 1/ }));
    assert.equal(itemCalls.length, 1);
    assert.equal(categoryCalls.length, 1);
    assert.equal(locationCalls.length, 0);
    cleanup();

    renderWithNavigation(
      <DialogProvider>
        <CatalogPage kind="locations" store={TEST_STORE} actions={NO_ACTIONS} />
      </DialogProvider>,
      {
        pathname: "/inventory/catalog/locations",
        queryClient: makeTestQueryClient(),
      },
    );

    assert.ok(await screen.findByRole("link", { name: /انبار خشک/ }));
    assert.equal(locationCalls.length, 1);
    cleanup();

    renderWithNavigation(
      <DialogProvider>
        <CatalogPage kind="reasons" store={TEST_STORE} actions={NO_ACTIONS} />
      </DialogProvider>,
      {
        pathname: "/inventory/catalog/reasons",
        queryClient: makeTestQueryClient(),
      },
    );

    assert.ok(await screen.findByRole("link", { name: /تاریخ گذشته/ }));
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.addReason }),
      null,
    );
  });

  it("debounces search input and pages with EntityPagination", async () => {
    const queries: Array<{ q?: string; page?: number }> = [];
    opsApi.listCategories = async () => ({
      items: [],
      total: 0,
      page: 1,
      page_size: 100,
    });
    opsApi.listItems = async (params) => {
      queries.push({ q: params?.q, page: params?.page });
      return makeItemsPage(20, 35, params?.page ?? 1);
    };

    renderWithNavigation(
      <DialogProvider>
        <CatalogPage kind="items" store={TEST_STORE} actions={NO_ACTIONS} />
      </DialogProvider>,
      {
        pathname: "/inventory/catalog/items",
        queryClient: makeTestQueryClient(),
      },
    );

    const nextBtn = await screen.findByRole("button", {
      name: messages.fa.paginationNext,
    });
    assert.ok(
      screen.getByRole("button", { name: messages.fa.paginationPrevious }),
    );
    fireEvent.click(nextBtn);
    await new Promise((resolve) => setTimeout(resolve, 20));
    assert.ok(queries.some((q) => q.page === 2));

    const searchBox = screen.getByRole("textbox") as HTMLInputElement;
    fireEvent.change(searchBox, { target: { value: "شیر" } });
    assert.equal(searchBox.value, "شیر");
    // Debounced query runs after 300ms.
    await new Promise((resolve) => setTimeout(resolve, 350));
    assert.ok(queries.some((q) => q.q === "شیر" && q.page === 1));
  });

  it("shows retryable error alert on failure and handles status filter sheet without allLabel", async () => {
    let shouldFail = true;
    const isActiveCalls: Array<boolean | undefined> = [];
    const replaced: string[] = [];

    opsApi.listCategories = async () => ({
      items: [],
      total: 0,
      page: 1,
      page_size: 100,
    });
    opsApi.listItems = async (params) => {
      isActiveCalls.push(params?.is_active);
      if (shouldFail) throw new Error("network error");
      return makeItemsPage(1, 1);
    };

    renderWithNavigation(
      <DialogProvider>
        <CatalogPage kind="items" store={TEST_STORE} actions={NO_ACTIONS} />
      </DialogProvider>,
      {
        pathname: "/inventory/catalog/items",
        searchParams: "status=inactive",
        router: {
          replace: (href) => {
            replaced.push(href);
          },
        },
        queryClient: makeTestQueryClient(),
      },
    );

    const alert = await screen.findByRole("alert");
    assert.ok(within(alert).getByText(messages.fa.catalogLoadFailed));
    assert.deepEqual(isActiveCalls, [false]);

    shouldFail = false;
    fireEvent.click(
      within(alert).getByRole("button", { name: messages.fa.retry }),
    );
    assert.ok(await screen.findByRole("link", { name: /کالا 1/ }));

    // Active non-default status renders a removable chip.
    fireEvent.click(
      screen.getByRole("button", {
        name: `${messages.fa.clearFilter}: ${messages.fa.inactiveOnly}`,
      }),
    );
    assert.deepEqual(replaced, ["/inventory/catalog/items"]);

    // Filter sheet lists active, inactive and all without an extra allLabel row.
    fireEvent.click(screen.getByRole("button", { name: messages.fa.filters }));
    const dialog = await screen.findByRole("dialog");
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: new RegExp(messages.fa.status),
      }),
    );
    assert.ok(
      within(dialog).getByRole("button", { name: messages.fa.activeOnly }),
    );
    assert.ok(
      within(dialog).getByRole("button", { name: messages.fa.inactiveOnly }),
    );
    assert.equal(
      within(dialog).getAllByRole("button", { name: messages.fa.allStatuses })
        .length,
      1,
    );
  });
});
