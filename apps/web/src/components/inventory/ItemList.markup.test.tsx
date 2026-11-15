import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { I18nProvider } from "../../lib/i18n";
import { defaultInventoryListState } from "../../lib/inventory-list";
import type { Item, StockView } from "../../lib/store";
import { ItemList } from "./ItemList";

const item = {
  id: "item-1",
  name: { fa: "پنیر", en: "Cheese" },
  categoryId: "cat-1",
  unit: "kg",
  condition: "fridge",
  glyph: "cheese",
  color: "sage",
  active: true,
} as unknown as Item;

const stock = {
  items: [item],
  categories: [
    { id: "cat-1", name: { fa: "لبنیات", en: "Dairy" }, active: true },
  ],
  locations: [],
  balances: {},
  balancesVisible: true,
} as unknown as StockView;

describe("ItemList markup", () => {
  it("renders each item as an li action row with a button action, not role=button", () => {
    const html = renderToStaticMarkup(
      createElement(
        I18nProvider,
        null,
        createElement(ItemList, {
          items: [item],
          total: 1,
          status: "ready",
          list: defaultInventoryListState,
          itemsList: defaultInventoryListState,
          stockVisible: true,
          stock,
          labels: {
            page: () => "",
            showing: () => "",
            previous: "",
            next: "",
            loadMore: "",
          } as never,
          emptyState: {} as never,
          onOpenItem: () => undefined,
          onPageChange: () => undefined,
          onSizeChange: () => undefined,
          onRetry: () => undefined,
        }),
      ),
    );
    assert.match(html, /<ul\b[^>]*data-slot="row-list"/);
    assert.match(html, /<li\b[^>]*data-row-id="item-1"/);
    assert.match(html, /<button\b[^>]*data-slot="row-action"/);
    assert.match(
      html,
      /<tr\b[^>]*data-row-id="item-1"[^>]*>[\s\S]*?<button type="button"/,
    );
    assert.doesNotMatch(html, /role="button"/);
  });
});
