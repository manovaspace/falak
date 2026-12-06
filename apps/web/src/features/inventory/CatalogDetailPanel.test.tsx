import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import { DialogProvider } from "../../components/Dialog";
import { messages } from "../../lib/i18n";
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
import CatalogDetailPanel from "./CatalogDetailPanel";

const TEST_STORE = {
  items: [],
  categories: [],
  locations: [],
  reasons: [],
  users: [],
  balancesVisible: true,
  canManageCatalog: true,
} as unknown as Store;

const NO_BALANCES_STORE = {
  ...TEST_STORE,
  balancesVisible: false,
} as unknown as Store;

const NO_ACTIONS: CatalogActions = {
  save: async () => {},
  setActive: async () => {},
};

describe("CatalogDetailPanel", () => {
  const originalGetItem = opsApi.getItem.bind(opsApi);
  const originalGetLocation = opsApi.getLocation.bind(opsApi);
  const originalListCategories = opsApi.listCategories.bind(opsApi);
  const originalListBalances = opsApi.listBalances.bind(opsApi);
  const originalListItems = opsApi.listItems.bind(opsApi);
  const originalListLocations = opsApi.listLocations.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.getItem = originalGetItem;
    opsApi.getLocation = originalGetLocation;
    opsApi.listCategories = originalListCategories;
    opsApi.listBalances = originalListBalances;
    opsApi.listItems = originalListItems;
    opsApi.listLocations = originalListLocations;
  });

  it("loads an item by id, renders specifications and stock by location, and passes the entry to onEdit", async () => {
    const called: string[] = [];
    opsApi.getItem = async (id) => {
      called.push(`getItem:${id}`);
      return {
        id,
        sku: "SKU-1",
        name_fa: "شیر تازه",
        name_en: "Fresh milk",
        category_id: "cat-1",
        unit: "liter",
        storage_condition: "fridge",
        current_stock: 14,
        is_active: true,
      } as never;
    };
    opsApi.listCategories = async () =>
      ({
        items: [
          { id: "cat-1", name_fa: "لبنیات", name_en: "Dairy", is_active: true },
        ],
        total: 1,
        page: 1,
        page_size: 100,
      }) as never;
    opsApi.listBalances = async () =>
      ({
        items: [
          {
            item_id: "item-1",
            location_id: "loc-1",
            current_stock: 14,
            is_low_stock: false,
          },
        ],
        total: 1,
        page: 1,
        page_size: 10,
      }) as never;
    opsApi.listLocations = async () =>
      ({
        items: [
          {
            id: "loc-1",
            name_fa: "یخچال اصلی",
            name_en: "Main fridge",
            storage_condition: "fridge",
            is_active: true,
          },
        ],
        total: 1,
        page: 1,
        page_size: 100,
      }) as never;

    const edited: string[] = [];
    renderWithProviders(
      <DialogProvider>
        <CatalogDetailPanel
          kind="items"
          id="item-1"
          store={TEST_STORE}
          catalog={NO_ACTIONS}
          onBack={() => {}}
          onEdit={(entity) => edited.push(entity.id)}
        />
      </DialogProvider>,
      { queryClient: makeTestQueryClient() },
    );

    assert.ok(await screen.findByRole("heading", { name: "شیر تازه" }));
    assert.deepEqual(called, ["getItem:item-1"]);
    assert.ok(screen.getByText(messages.fa.totalStock));
    assert.ok(screen.getByText(messages.fa.stockByLocation));
    assert.ok(await screen.findByText("یخچال اصلی"));

    fireEvent.click(screen.getByRole("button", { name: messages.fa.edit }));
    assert.deepEqual(edited, ["item-1"]);
  });

  it("hides stock figures and location stock queries when balancesVisible is false", async () => {
    let balancesCalled = false;
    let itemsCalled = false;
    opsApi.getItem = async (id) =>
      ({
        id,
        name_fa: "شیر تازه",
        name_en: "Fresh milk",
        category_id: "cat-1",
        unit: "liter",
        storage_condition: "fridge",
        current_stock: 14,
        is_active: true,
      }) as never;
    opsApi.listCategories = async () => ({
      items: [],
      total: 0,
      page: 1,
      page_size: 100,
    });
    opsApi.listBalances = async () => {
      balancesCalled = true;
      return { items: [], total: 0, page: 1, page_size: 10 };
    };
    opsApi.getLocation = async (id) =>
      ({
        id,
        name_fa: "یخچال اصلی",
        name_en: "Main fridge",
        storage_condition: "fridge",
        item_count: 5,
        is_active: true,
      }) as never;
    opsApi.listItems = async () => {
      itemsCalled = true;
      return { items: [], total: 0, page: 1, page_size: 20 } as never;
    };

    renderWithProviders(
      <DialogProvider>
        <CatalogDetailPanel
          kind="items"
          id="item-1"
          store={NO_BALANCES_STORE}
          catalog={NO_ACTIONS}
          onBack={() => {}}
          onEdit={() => {}}
        />
      </DialogProvider>,
      { queryClient: makeTestQueryClient() },
    );

    await screen.findByRole("heading", { name: "شیر تازه" });
    assert.equal(screen.queryByText(messages.fa.totalStock), null);
    assert.equal(screen.queryByText(messages.fa.stockByLocation), null);
    assert.equal(balancesCalled, false);

    cleanup();

    renderWithProviders(
      <DialogProvider>
        <CatalogDetailPanel
          kind="locations"
          id="loc-1"
          store={NO_BALANCES_STORE}
          catalog={NO_ACTIONS}
          onBack={() => {}}
          onEdit={() => {}}
        />
      </DialogProvider>,
      { queryClient: makeTestQueryClient() },
    );

    await screen.findByRole("heading", { name: "یخچال اصلی" });
    assert.equal(screen.queryByText(messages.fa.skuCount), null);
    assert.equal(screen.queryByText(messages.fa.storedItems), null);
    assert.equal(itemsCalled, false);
  });

  it("renders loading, retryable error, and missing states", async () => {
    let mode: "pending" | "error" | "ok" = "pending";
    let resolvePending!: (value: never) => void;
    opsApi.getItem = async () => {
      if (mode === "pending") {
        return new Promise((resolve) => {
          resolvePending = resolve;
        });
      }
      if (mode === "error") throw new Error("boom");
      throw new OpsApiError("not found", 404, undefined, "item_not_found");
    };

    renderWithProviders(
      <DialogProvider>
        <CatalogDetailPanel
          kind="items"
          id="item-1"
          store={TEST_STORE}
          catalog={NO_ACTIONS}
          onBack={() => {}}
          onEdit={() => {}}
        />
      </DialogProvider>,
      { queryClient: makeTestQueryClient() },
    );

    assert.ok(screen.getByRole("status"));
    assert.ok(screen.getByRole("button", { name: messages.fa.back }));
    // Unblock pending promise before cleaning up.
    mode = "error";
    resolvePending({
      id: "item-1",
      name_fa: "X",
      category_id: "c1",
      unit: "kg",
      storage_condition: "ambient",
      is_active: true,
    } as never);
    cleanup();

    opsApi.getItem = async () => {
      if (mode === "error") throw new Error("boom");
      throw new OpsApiError("not found", 404, undefined, "item_not_found");
    };

    renderWithProviders(
      <DialogProvider>
        <CatalogDetailPanel
          kind="items"
          id="item-missing"
          store={TEST_STORE}
          catalog={NO_ACTIONS}
          onBack={() => {}}
          onEdit={() => {}}
        />
      </DialogProvider>,
      { queryClient: makeTestQueryClient() },
    );

    const alert = await screen.findByRole("alert");
    assert.ok(within(alert).getByText(messages.fa.catalogLoadFailed));

    mode = "ok";
    fireEvent.click(
      within(alert).getByRole("button", { name: messages.fa.retry }),
    );
    assert.ok(await screen.findByText(messages.fa.itemNotFound));
  });

  it("shows missing state for an absent category and counts linked items from server total", async () => {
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
        items: [
          {
            id: "i1",
            name_fa: "پنیر",
            name_en: "Cheese",
            category_id: "cat-1",
            unit: "kg",
            storage_condition: "fridge",
            is_active: true,
          },
        ],
        total: 12,
        page: 1,
        page_size: 20,
      }) as never;

    renderWithProviders(
      <DialogProvider>
        <CatalogDetailPanel
          kind="categories"
          id="cat-unknown"
          store={TEST_STORE}
          catalog={NO_ACTIONS}
          onBack={() => {}}
          onEdit={() => {}}
        />
      </DialogProvider>,
      { queryClient: makeTestQueryClient() },
    );

    assert.ok(await screen.findByText(messages.fa.catalogEntryNotFound));
    cleanup();

    renderWithProviders(
      <DialogProvider>
        <CatalogDetailPanel
          kind="categories"
          id="cat-1"
          store={TEST_STORE}
          catalog={NO_ACTIONS}
          onBack={() => {}}
          onEdit={() => {}}
        />
      </DialogProvider>,
      { queryClient: makeTestQueryClient() },
    );

    assert.ok(await screen.findByRole("heading", { name: "لبنیات" }));
    assert.ok(
      await screen.findByRole("heading", {
        name: `${messages.fa.itemsInCategory} (۱۲)`,
      }),
    );
    assert.ok(screen.getByText("پنیر"));
  });
});
