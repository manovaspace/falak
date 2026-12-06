import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { DialogProvider } from "../../components/Dialog";
import { messages } from "../../lib/i18n";
import { defaultInventoryListState } from "../../lib/inventory-list";
import { pageSlice } from "../../lib/list";
import type { CatalogActions, Store } from "../../lib/store";
import { opsApi } from "../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  screen,
  within,
} from "../../test/render";
import InventoryPage from "./InventoryPage";

const TEST_STORE = {
  items: [],
  categories: [],
  locations: [],
  reasons: [],
  users: [],
  balancesVisible: true,
  canManageCatalog: true,
} as unknown as Store;

const NO_ACTIONS: CatalogActions = {
  save: async () => {},
  setActive: async () => {},
};

const API_ITEMS = [
  {
    id: "item-1",
    name_fa: "شیر تازه",
    name_en: "Fresh milk",
    category_id: "cat-1",
    unit: "liter" as const,
    storage_condition: "fridge" as const,
    current_stock: 12,
    stock_status: "LOW_STOCK" as const,
    is_active: true,
  },
];

const API_LOCATIONS = [
  {
    id: "loc-1",
    name_fa: "یخچال مرکزی",
    name_en: "Central fridge",
    storage_condition: "fridge" as const,
    item_count: 5,
    is_active: true,
  },
];

describe("InventoryPage server list", () => {
  const originalListItems = opsApi.listItems.bind(opsApi);
  const originalListLocations = opsApi.listLocations.bind(opsApi);
  const originalListCategories = opsApi.listCategories.bind(opsApi);
  const originalGetItem = opsApi.getItem.bind(opsApi);
  const originalListBalances = opsApi.listBalances.bind(opsApi);
  const originalListMovements = opsApi.listMovements.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.listItems = originalListItems;
    opsApi.listLocations = originalListLocations;
    opsApi.listCategories = originalListCategories;
    opsApi.getItem = originalGetItem;
    opsApi.listBalances = originalListBalances;
    opsApi.listMovements = originalListMovements;
  });

  function mockServerDefaults() {
    opsApi.listCategories = async () =>
      ({
        items: [
          { id: "cat-1", name_fa: "لبنیات", name_en: "Dairy", is_active: true },
        ],
        total: 1,
        page: 1,
        page_size: 100,
      }) as never;
    opsApi.listItems = async () =>
      ({
        items: API_ITEMS,
        total: 42,
        page: 1,
        page_size: 20,
        status_counts: { all: 42, low: 7, out: 3 },
      }) as never;
    opsApi.listLocations = async () =>
      ({
        items: API_LOCATIONS,
        total: 25,
        page: 1,
        page_size: 20,
      }) as never;
  }

  function renderInventoryPage(
    overrides: Partial<Parameters<typeof InventoryPage>[0]> = {},
  ) {
    return renderWithProviders(
      <DialogProvider>
        <InventoryPage
          store={TEST_STORE}
          catalog={NO_ACTIONS}
          list={defaultInventoryListState}
          onListChange={() => {}}
          tab="items"
          {...overrides}
        />
      </DialogProvider>,
      { queryClient: makeTestQueryClient() },
    );
  }

  it("renders items in pages mode with server counts, discrete pagination, flush mobile rows without chevrons, and 3-column table", async () => {
    const itemParams: unknown[] = [];
    mockServerDefaults();
    opsApi.listItems = async (params) => {
      itemParams.push(params);
      return {
        items: API_ITEMS,
        total: 42,
        page: params?.page ?? 1,
        page_size: params?.page_size ?? 20,
        status_counts: { all: 42, low: 7, out: 3 },
      } as never;
    };

    const changes: unknown[] = [];
    renderInventoryPage({
      list: { ...defaultInventoryListState, q: "شیر", page: 2, size: 20 },
      onListChange: (next) => changes.push(next),
    });

    // Wait for server page to load, then check placeholder uses server total (42).
    const rowButtons = await screen.findAllByRole("button", {
      name: /شیر تازه/,
    });
    const searchBox = screen.getByRole("textbox") as HTMLInputElement;
    assert.equal(
      searchBox.placeholder,
      messages.fa.searchItemsCount.replace("{n}", "۴۲"),
    );
    assert.deepEqual(itemParams[0], {
      q: "شیر",
      page: 2,
      page_size: 20,
      sort: "name_asc",
    });

    // Discrete pagination (not load-more).
    assert.ok(
      screen.getByRole("navigation", { name: messages.fa.listPagination }),
    );
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.paginationLoadMore }),
      null,
    );
    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.paginationNext }),
    );
    assert.ok(changes.some((c) => (c as { page?: number }).page === 3));

    // Mobile RowList: flush, no chevrons, status dot text rendered.
    const mobileList = rowButtons[0]!.closest<HTMLElement>(
      'ul[data-slot="row-list"]',
    );
    assert.ok(mobileList);
    assert.equal(mobileList.getAttribute("data-variant"), "flush");
    assert.equal(mobileList.querySelector('[data-slot="row-chevron"]'), null);
    assert.ok(within(mobileList).getByText(messages.fa.lowStock));

    // Desktop table: 3 columns when stockVisible is true, category under item name (no category column).
    const table = screen.getByRole("table");
    const headers = within(table).getAllByRole("columnheader");
    assert.equal(headers.length, 3);
    assert.equal(
      within(table).queryByRole("columnheader", { name: messages.fa.category }),
      null,
    );
  });

  it("hides stock columns, status filter, and add dialog controls according to permissions", async () => {
    mockServerDefaults();
    renderInventoryPage({
      store: { ...TEST_STORE, balancesVisible: false, canManageCatalog: false },
    });

    await screen.findAllByRole("button", { name: /شیر تازه/ });
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.filters }),
      null,
    );
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.addItem }),
      null,
    );
    const table = screen.getByRole("table");
    assert.equal(within(table).getAllByRole("columnheader").length, 1);
  });

  it("wires server status counts, location filter, and stock sort in items toolbar", async () => {
    mockServerDefaults();
    const changes: Array<Record<string, unknown>> = [];
    renderInventoryPage({
      onListChange: (next) =>
        changes.push(next as unknown as Record<string, unknown>),
    });

    await screen.findAllByRole("button", { name: /شیر تازه/ });
    fireEvent.click(screen.getByRole("button", { name: messages.fa.filters }));
    const dialog = await screen.findByRole("dialog");

    // Status filter shows server status_counts (42, 7, 3).
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: new RegExp(messages.fa.status),
      }),
    );
    assert.ok(
      within(dialog).getByRole("button", {
        name: new RegExp(`${messages.fa.lowStock}.*۷`),
      }),
    );
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: new RegExp(`${messages.fa.lowStock}.*۷`),
      }),
    );
    assert.ok(changes.some((c) => c.status === "low"));

    // FilterSheet returns to the main page after picking a single option.
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: new RegExp(messages.fa.location),
      }),
    );
    const locBtn = await within(dialog).findByRole("button", {
      name: "یخچال مرکزی",
    });
    fireEvent.click(locBtn);
    assert.ok(changes.some((c) => c.location === "loc-1"));
  });

  it("wires location tab search, server sorts, 2-column table, and flush rows without chevrons", async () => {
    mockServerDefaults();
    const changes: Array<Record<string, unknown>> = [];
    renderInventoryPage({
      tab: "locations",
      onListChange: (next) =>
        changes.push(next as unknown as Record<string, unknown>),
    });

    const locButtons = await screen.findAllByRole("button", {
      name: /یخچال مرکزی/,
    });
    const searchBox = screen.getByRole("textbox") as HTMLInputElement;
    assert.equal(searchBox.disabled, false);
    assert.equal(
      searchBox.placeholder,
      messages.fa.searchLocationsCount.replace("{n}", "۲۵"),
    );

    const mobileList = locButtons[0]!.closest('ul[data-slot="row-list"]');
    assert.ok(mobileList);
    assert.equal(mobileList.getAttribute("data-variant"), "flush");
    assert.equal(mobileList.querySelector('[data-slot="row-chevron"]'), null);

    const table = screen.getByRole("table");
    assert.equal(within(table).getAllByRole("columnheader").length, 2);

    fireEvent.click(
      screen.getByRole("button", {
        name: new RegExp(`^${messages.fa.sortBy}`),
      }),
    );
    const sortDialog = await screen.findByRole("dialog");
    fireEvent.click(
      within(sortDialog).getByRole("button", {
        name: messages.fa.sortItemsHigh,
      }),
    );
    assert.ok(changes.some((c) => c.locationSort === "items_desc"));
  });

  it("clamps URL page when total shrinks, shows error retry without zero count, opens AddItemDialog, and restores row focus", async () => {
    let failItems = true;
    mockServerDefaults();
    opsApi.listItems = async () => {
      if (failItems) throw new Error("network down");
      return {
        items: API_ITEMS,
        total: 10,
        page: 1,
        page_size: 20,
        status_counts: { all: 10, low: 1, out: 0 },
      } as never;
    };
    opsApi.getItem = async (id) => ({ ...API_ITEMS[0]!, id }) as never;
    opsApi.listBalances = async () => ({
      items: [],
      total: 0,
      page: 1,
      page_size: 10,
    });
    opsApi.listMovements = async () => ({
      items: [],
      total: 0,
      op_total: 0,
      page: 1,
      page_size: 10,
    });

    const changes: Array<{ page: number }> = [];
    renderInventoryPage({
      list: { ...defaultInventoryListState, page: 3, size: 20 },
      onListChange: (next) => changes.push({ page: next.page }),
    });

    const alert = await screen.findByRole("alert");
    const searchBox = screen.getByRole("textbox") as HTMLInputElement;
    assert.equal(searchBox.placeholder, messages.fa.searchItems);

    failItems = false;
    fireEvent.click(
      within(alert).getByRole("button", { name: messages.fa.retry }),
    );

    const rowButtons = await screen.findAllByRole("button", {
      name: /شیر تازه/,
    });
    assert.ok(changes.some((c) => c.page === 1));

    // Add button opens AddItemDialog.
    const addButtons = screen.getAllByRole("button", {
      name: messages.fa.addItem,
    });
    fireEvent.click(addButtons[0]!);
    const addDialog = await screen.findByRole("dialog", {
      name: messages.fa.addItem,
    });
    fireEvent.click(
      within(addDialog).getByRole("button", { name: messages.fa.cancel }),
    );

    // Opening item detail and returning restores focus to the row.
    fireEvent.click(rowButtons[0]!);
    const backBtn = await screen.findByRole("button", {
      name: messages.fa.back,
    });
    fireEvent.click(backBtn);
    await screen.findAllByRole("button", { name: /شیر تازه/ });
    assert.equal(
      document.activeElement
        ?.closest("[data-row-id]")
        ?.getAttribute("data-row-id"),
      "item-1",
    );
  });

  it("pages 20 rows at a time over a 23-item store", () => {
    assert.deepEqual(pageSlice(1, 20, 23), {
      from: 1,
      to: 20,
      lastPage: 2,
    });
    assert.deepEqual(pageSlice(2, 20, 23), {
      from: 21,
      to: 23,
      lastPage: 2,
    });
  });
});
