import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import type { Item as ApiItem } from "@falak/core/api/generated";
import type { Item } from "../store";
import { itemInputFromUi } from "./mappers";

const source = fs.readFileSync(
  path.resolve(__dirname, "./inventory.ts"),
  "utf-8",
);

function actionsBody(): string {
  const start = source.indexOf("export function useInventoryActions(");
  const end = source.indexOf("export type { Item, NamedEntity };");
  assert.ok(start > 0 && end > start, "useInventoryActions must exist");
  return source.slice(start, end);
}

describe("useInventoryActions item save", () => {
  it("reads the stored item by id before updating, not the preloaded list", () => {
    const body = actionsBody();
    assert.ok(
      body.includes("await opsApi.getItem(entry.value.id)"),
      "an item update must fetch the stored item by id",
    );
    // The parameter is kept for the store's call; the body must not read it.
    assert.equal(
      body.replace("_apiItems", "").includes("apiItems"),
      false,
      "the preloaded apiItems must not be read by the save",
    );
  });
});

describe("item update merge", () => {
  const form: Item = {
    id: "i1",
    name: { fa: "روغن", en: "Oil" },
    categoryId: "c1",
    unit: "liter",
    condition: "ambient",
    glyph: "RO",
    color: "gold",
    active: true,
    minStock: 3,
  };

  it("keeps sku and warn_threshold from the fetched item even when a stale preload disagrees", () => {
    const stale = { sku: "OLD", warn_threshold: 1 } as ApiItem;
    const fresh = { sku: "NEW-SKU", warn_threshold: 9 } as ApiItem;
    assert.equal(itemInputFromUi(form, stale).sku, "OLD");
    const input = itemInputFromUi(form, fresh);
    assert.equal(input.sku, "NEW-SKU");
    assert.equal(input.warn_threshold, 9);
    assert.equal(input.min_threshold, 3);
  });
});
