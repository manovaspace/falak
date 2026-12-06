import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../../lib/i18n";
import { defaultInventoryListState } from "../../lib/inventory-list";
import type { CatalogActions, Store } from "../../lib/store";
import { opsApi } from "../../shared/api";
import {
  cleanup,
  makeTestQueryClient,
  renderWithProviders,
  screen,
} from "../../test/render";
import InventoryPage from "./InventoryPage";

const BASE_STORE = {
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

describe("inventory empty hint respects catalog manage permission", () => {
  const originalListItems = opsApi.listItems.bind(opsApi);
  const originalListLocations = opsApi.listLocations.bind(opsApi);
  const originalListCategories = opsApi.listCategories.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.listItems = originalListItems;
    opsApi.listLocations = originalListLocations;
    opsApi.listCategories = originalListCategories;
  });

  function mockEmptyServer() {
    opsApi.listItems = async () => ({
      items: [],
      total: 0,
      page: 1,
      page_size: 20,
      status_counts: { all: 0, low: 0, out: 0 },
    });
    opsApi.listLocations = async () => ({
      items: [],
      total: 0,
      page: 1,
      page_size: 20,
    });
    opsApi.listCategories = async () => ({
      items: [],
      total: 0,
      page: 1,
      page_size: 100,
    });
  }

  it("shows the write hint when canManageCatalog is true", async () => {
    mockEmptyServer();
    renderWithProviders(
      <InventoryPage
        store={{ ...BASE_STORE, canManageCatalog: true }}
        catalog={NO_ACTIONS}
        list={defaultInventoryListState}
        onListChange={() => {}}
        tab="items"
      />,
      { queryClient: makeTestQueryClient() },
    );

    assert.ok(await screen.findByText(messages.fa.noItemsYet));
    assert.ok(screen.getByText(messages.fa.noItemsYetHint));
    assert.equal(screen.queryByText(messages.fa.noItemsYetHintReadOnly), null);
  });

  it("shows the read-only hint when canManageCatalog is false", async () => {
    mockEmptyServer();
    renderWithProviders(
      <InventoryPage
        store={{ ...BASE_STORE, canManageCatalog: false }}
        catalog={NO_ACTIONS}
        list={defaultInventoryListState}
        onListChange={() => {}}
        tab="items"
      />,
      { queryClient: makeTestQueryClient() },
    );

    assert.ok(await screen.findByText(messages.fa.noItemsYet));
    assert.ok(screen.getByText(messages.fa.noItemsYetHintReadOnly));
    assert.equal(screen.queryByText(messages.fa.noItemsYetHint), null);
  });
});
