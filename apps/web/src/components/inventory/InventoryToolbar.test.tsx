import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { I18nProvider, messages } from "../../lib/i18n";
import {
  defaultInventoryListState,
  EMPTY_ITEM_STATUS_COUNTS,
  type InventoryListState,
} from "../../lib/inventory-list";
import { InventoryToolbar } from "./InventoryToolbar";

const render = (list: InventoryListState, stockVisible = true) =>
  renderToStaticMarkup(
    createElement(
      I18nProvider,
      null,
      createElement(InventoryToolbar, {
        tab: "items",
        stockVisible,
        searchInput: "",
        onSearchChange: () => undefined,
        list,
        onListChange: () => undefined,
        filterCounts: EMPTY_ITEM_STATUS_COUNTS,
        locations: [],
        total: 0,
      }),
    ),
  );

describe("InventoryToolbar filters", () => {
  it("opens the filter sheet and renders no pill row", () => {
    const html = render(defaultInventoryListState);
    assert.ok(html.includes(`aria-label="${messages.fa.filters}"`));
    assert.ok(!html.includes("filter-pill"));
  });

  it("shows no chip for the default status", () => {
    const html = render(defaultInventoryListState);
    assert.ok(!html.includes(`${messages.fa.clearFilter}:`));
  });

  it("shows a chip for an active status filter", () => {
    const html = render({ ...defaultInventoryListState, status: "out" });
    assert.ok(
      html.includes(
        `aria-label="${messages.fa.clearFilter}: ${messages.fa.outOfStock}"`,
      ),
    );
  });

  it("shows a chip for an active location filter", () => {
    const html = render({ ...defaultInventoryListState, location: "loc-1" });
    assert.ok(
      html.includes(
        `aria-label="${messages.fa.clearFilter}: ${messages.fa.location}"`,
      ),
    );
  });

  it("renders no filter button when stock is hidden", () => {
    const html = render(defaultInventoryListState, false);
    assert.ok(!html.includes(`aria-label="${messages.fa.filters}"`));
  });
});
