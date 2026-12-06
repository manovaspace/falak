import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import type { Item as ApiItem } from "@falak/core/api/generated";
import type { Item } from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  makeTestQueryClient,
  renderWithProviders,
} from "../../../test/render";
import { itemInputFromUi } from "../model/mappers";
import { useInventoryActions } from "./inventory";

const FORM_ITEM: Item = {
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

function ActionsHarness({
  onReady,
}: {
  onReady: (actions: ReturnType<typeof useInventoryActions>) => void;
}) {
  const actions = useInventoryActions();
  onReady(actions);
  return null;
}

describe("useInventoryActions item save", () => {
  const originalGetItem = opsApi.getItem.bind(opsApi);
  const originalUpdateItem = opsApi.updateItem.bind(opsApi);
  const originalListItems = opsApi.listItems.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.getItem = originalGetItem;
    opsApi.updateItem = originalUpdateItem;
    opsApi.listItems = originalListItems;
  });

  it("fetches the stored item by id before updating and preserves its sku and warn_threshold", async () => {
    const calls: string[] = [];
    let updatedPayload: Record<string, unknown> | undefined;

    opsApi.listItems = async () => {
      calls.push("listItems");
      throw new Error("listItems must not be called when updating an item");
    };
    opsApi.getItem = async (id) => {
      calls.push(`getItem:${id}`);
      return {
        id,
        sku: "SERVER-SKU",
        name_fa: "روغن",
        name_en: "Oil",
        category_id: "c1",
        unit: "liter",
        storage_condition: "ambient",
        warn_threshold: 9,
        min_threshold: 1,
        is_active: true,
      } as unknown as ApiItem;
    };
    opsApi.updateItem = async (id, input) => {
      calls.push(`updateItem:${id}`);
      updatedPayload = input as unknown as Record<string, unknown>;
      return {
        id,
        sku: "SERVER-SKU",
        name_fa: "روغن",
        name_en: "Oil",
        category_id: "c1",
        unit: "liter",
        storage_condition: "ambient",
        warn_threshold: 9,
        min_threshold: 3,
        is_active: true,
      } as unknown as ApiItem;
    };

    let actions!: ReturnType<typeof useInventoryActions>;
    renderWithProviders(
      <ActionsHarness
        onReady={(next) => {
          actions = next;
        }}
      />,
      { queryClient: makeTestQueryClient() },
    );

    await actions.saveEntry({ kind: "items", value: FORM_ITEM }, false);

    assert.deepEqual(calls, ["getItem:i1", "updateItem:i1"]);
    assert.equal(updatedPayload?.sku, "SERVER-SKU");
    assert.equal(updatedPayload?.warn_threshold, 9);
    assert.equal(updatedPayload?.min_threshold, 3);
  });
});

describe("item update merge", () => {
  it("keeps sku and warn_threshold from the fetched item even when a stale preload disagrees", () => {
    const stale = { sku: "OLD", warn_threshold: 1 } as ApiItem;
    const fresh = { sku: "NEW-SKU", warn_threshold: 9 } as ApiItem;
    assert.equal(itemInputFromUi(FORM_ITEM, stale).sku, "OLD");
    const input = itemInputFromUi(FORM_ITEM, fresh);
    assert.equal(input.sku, "NEW-SKU");
    assert.equal(input.warn_threshold, 9);
    assert.equal(input.min_threshold, 3);
  });
});
