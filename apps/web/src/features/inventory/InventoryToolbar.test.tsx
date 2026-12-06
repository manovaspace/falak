import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { AppListPage } from "../../components/page/AppListPage";
import { I18nProvider, messages } from "../../lib/i18n";
import {
  defaultInventoryListState,
  EMPTY_ITEM_STATUS_COUNTS,
  type InventoryListState,
} from "../../lib/inventory-list";
import {
  useInventoryItemControls,
  useInventoryLocationControls,
} from "./InventoryToolbar";

type ItemControlsInput = Parameters<typeof useInventoryItemControls>[0];
type LocationControlsInput = Parameters<typeof useInventoryLocationControls>[0];

// Hook callers render inside a component, so each list gets a small harness
// that spreads its controls into AppListPage, the way InventoryPage does.
function ItemListHarness(props: ItemControlsInput) {
  return (
    <AppListPage aria-label="test" {...useInventoryItemControls(props)}>
      {null}
    </AppListPage>
  );
}

function LocationListHarness(props: LocationControlsInput) {
  return (
    <AppListPage aria-label="test" {...useInventoryLocationControls(props)}>
      {null}
    </AppListPage>
  );
}

const render = (list: InventoryListState, stockVisible = true) =>
  renderToStaticMarkup(
    createElement(
      I18nProvider,
      null,
      createElement(ItemListHarness, {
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

const renderLocations = () =>
  renderToStaticMarkup(
    createElement(
      I18nProvider,
      null,
      createElement(LocationListHarness, {
        searchInput: "",
        onSearchChange: () => undefined,
        list: defaultInventoryListState,
        onListChange: () => undefined,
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

  it("puts the filter button before the sort button (search, filter, sort)", () => {
    const html = render(defaultInventoryListState);
    const filterAt = html.indexOf(`aria-label="${messages.fa.filters}"`);
    const sortAt = html.indexOf(`aria-label="${messages.fa.sortBy}:`);
    assert.ok(filterAt >= 0, "filter button must render");
    assert.ok(sortAt >= 0, "sort button must render");
    assert.ok(filterAt < sortAt, "filter must come before sort");
  });
});

describe("InventoryToolbar locations", () => {
  it("renders sort and no filter button for the locations list", () => {
    const html = renderLocations();
    assert.ok(html.includes(`aria-label="${messages.fa.sortBy}:`));
    assert.ok(!html.includes(`aria-label="${messages.fa.filters}"`));
  });
});
