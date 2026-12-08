import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { QueryClient } from "@tanstack/react-query";
import { useStockAlertItems } from "../features/inventory";
import { inventoryKeys } from "../features/inventory/api/keys";
import { messages } from "../lib/i18n";
import type { InventoryFilter } from "../lib/store";
import { opsApi } from "../shared/api";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  screen,
} from "../test/render";
import StockAlertsSection from "./StockAlertsSection";

function makeClient() {
  return new QueryClient({
    defaultOptions: { queries: { retry: false, staleTime: Infinity } },
  });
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

// The caller owns the stock queries; this harness mirrors how the sheet calls them.
function Harness({
  onOpenInventory,
}: {
  onOpenInventory: (filter: InventoryFilter) => void;
}) {
  const sources = {
    out: useStockAlertItems("out"),
    low: useStockAlertItems("low"),
  };
  return (
    <StockAlertsSection sources={sources} onOpenInventory={onOpenInventory} />
  );
}

describe("StockAlertsSection", () => {
  const originalListItems = opsApi.listItems.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.listItems = originalListItems;
  });

  it("shows a loading indicator while alert pages are pending", () => {
    opsApi.listItems = () => new Promise(() => {});
    renderWithProviders(<Harness onOpenInventory={() => {}} />);
    assert.ok(screen.getByRole("status"));
  });

  it("shows an error callout when loading fails", async () => {
    opsApi.listItems = () => Promise.reject(new Error("network failure"));
    renderWithProviders(<Harness onOpenInventory={() => {}} />);
    const alert = await screen.findByRole("alert");
    assert.ok(alert.textContent?.includes(messages.fa.listLoadFailed));
  });

  it("renders out-of-stock and low-stock groups and opens inventory with each filter", () => {
    const queryClient = makeClient();
    queryClient.setQueryData([...inventoryKeys.all, "alert-items", "out"], {
      pages: [
        {
          items: [makeItem("i1", "Milk", 0, 5)],
          total: 1,
          page: 1,
          page_size: 20,
        },
      ],
      pageParams: [1],
    });
    queryClient.setQueryData([...inventoryKeys.all, "alert-items", "low"], {
      pages: [
        {
          items: [makeItem("i2", "Sugar", 2, 10)],
          total: 1,
          page: 1,
          page_size: 20,
        },
      ],
      pageParams: [1],
    });

    const opened: string[] = [];
    renderWithProviders(
      <Harness onOpenInventory={(filter) => opened.push(filter)} />,
      { queryClient },
    );

    assert.ok(screen.getByText("Milk"));
    assert.ok(screen.getByText("Sugar"));

    fireEvent.click(
      screen.getByRole("button", {
        name: new RegExp(messages.fa.outOfStockItems),
      }),
    );
    fireEvent.click(
      screen.getByRole("button", {
        name: new RegExp(messages.fa.lowStockItems),
      }),
    );
    assert.deepEqual(opened, ["out", "low"]);
  });
});
