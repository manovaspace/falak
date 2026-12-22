import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { StockMovement } from "@falak/core/api/generated";
import {
  balancesToUi,
  categoryInputFromUi,
  conditionFromRequirement,
  itemInputFromUi,
  itemToUi,
  locationInputFromUi,
  locationToUi,
  movementsToTransactions,
  operatorsToUi,
  requirementFromCondition,
  wasteReasons,
} from "./mappers";

const move = (over: Partial<StockMovement>): StockMovement => ({
  id: "m1",
  item_id: "i1",
  location_id: "l1",
  movement_type: "INBOUND",
  quantity: 5,
  operator_id: "op1",
  operator_name: "Sara",
  created_at: "2026-10-28T10:00:00Z",
  ...over,
});

describe("stock and count fields", () => {
  const apiItem = {
    id: "i1",
    category_id: "c1",
    sku: "S",
    name_fa: "ف",
    name_en: "E",
    unit: "kg",
    min_threshold: 0,
    storage_requirement: "fridge",
    color: "sage",
    is_active: true,
    target_stock: 0,
    created_at: "",
    updated_at: "",
  };

  it("maps stock and stock status when the server sends them", () => {
    const item = itemToUi({
      ...apiItem,
      current_stock: 0,
      stock_status: "OUT_OF_STOCK",
    } as never);
    assert.equal(item.stock, 0);
    assert.equal(item.stockStatus, "OUT_OF_STOCK");
  });

  it("leaves stock undefined, not zero, when the server omits it", () => {
    const item = itemToUi(apiItem as never);
    assert.equal(item.stock, undefined);
    assert.equal(item.stockStatus, undefined);
    assert.equal("stock" in item, false);
    assert.equal("stockStatus" in item, false);
  });

  it("maps a location item count when present and leaves it undefined otherwise", () => {
    const counted = locationToUi({
      id: "l1",
      name_fa: "ف",
      name_en: "Shelf",
      is_active: true,
      item_count: 4,
    } as never);
    assert.equal(counted.itemCount, 4);

    const hidden = locationToUi({
      id: "l2",
      name_fa: "ف",
      name_en: "Shelf",
      is_active: true,
    } as never);
    assert.equal(hidden.itemCount, undefined);
    assert.equal("itemCount" in hidden, false);
  });
});

describe("storage condition mapping", () => {
  it("maps icebox to freezer and back", () => {
    assert.equal(conditionFromRequirement("icebox"), "freezer");
    assert.equal(conditionFromRequirement("fridge"), "fridge");
    assert.equal(requirementFromCondition("freezer"), "icebox");
    assert.equal(requirementFromCondition("ambient"), "ambient");
  });
});

describe("catalog mapping", () => {
  it("maps API items to UI items with safe fallbacks", () => {
    const item = itemToUi({
      id: "i1",
      category_id: "c1",
      sku: "S",
      name_fa: "ف",
      name_en: "E",
      unit: "l",
      min_threshold: 3,
      storage_requirement: "icebox",
      color: "not-a-color",
      is_active: true,
      target_stock: 0,
      created_at: "",
      updated_at: "",
    } as never);
    assert.equal(item.unit, "liter");
    assert.equal(item.condition, "freezer");
    assert.equal(item.color, "sand");
    assert.equal(item.minStock, 3);
    assert.equal(item.active, true);
  });

  it("maps a location capability to the UI storage type", () => {
    const location = locationToUi({
      id: "l1",
      name_fa: "ف",
      name_en: "Freezer",
      is_active: true,
      storage_capability: "icebox",
    } as never);
    assert.equal(location.type, "freezer");
  });

  it("keeps server-owned fields when updating an item", () => {
    const input = itemInputFromUi(
      {
        id: "i1",
        name: { fa: "ف", en: "Beef" },
        categoryId: "c1",
        unit: "kg",
        condition: "fridge",
        glyph: "x",
        color: "rose",
        active: true,
        minStock: 2,
      },
      { sku: "KEEP-1", warn_threshold: 4, image_slug: "beef" } as never,
    );
    assert.equal(input.sku, "KEEP-1");
    assert.equal(input.warn_threshold, 4);
    assert.equal(input.image_slug, "beef");
    assert.equal(input.min_threshold, 2);
    assert.equal(input.storage_requirement, "fridge");
  });

  it("generates unique-looking slugs, codes and SKUs for new entities", () => {
    const fixed = () => 0.5;
    const entity = {
      id: "",
      name: { fa: "خشکبار", en: "خشکبار" },
      active: true,
    };
    assert.match(
      categoryInputFromUi(entity, undefined, fixed).slug,
      /^category-[0-9a-z]{4}$/,
    );
    const stored = {
      id: "c1",
      parent_id: "p1",
      slug: "protein",
      name_fa: "پروتئین",
      name_en: "Protein",
      icon_slug: "meat",
      sort_order: 1,
      path: "c_food.c_protein",
      depth: 1,
      active: true,
      created_at: "2026-01-01T00:00:00Z",
    };
    const edited = categoryInputFromUi(
      {
        id: "c1",
        name: { fa: "پروتئین تازه", en: "پروتئین تازه" },
        active: true,
      },
      stored,
      fixed,
    );
    assert.equal(edited.slug, "protein");
    assert.equal(edited.name_fa, "پروتئین تازه");
    assert.equal(edited.name_en, "Protein");
    assert.equal(edited.parent_id, "p1");
    assert.equal(edited.icon_slug, "meat");
    assert.equal(edited.sort_order, 1);

    const reparented = categoryInputFromUi(
      {
        id: "c1",
        parentId: null,
        iconSlug: "leaf",
        name: { fa: "پروتئین تازه", en: "Fresh Protein" },
        active: true,
      },
      stored,
      fixed,
    );
    assert.equal(reparented.name_en, "Fresh Protein");
    assert.equal(reparented.parent_id, null);
    assert.equal(reparented.icon_slug, "leaf");
    const location = locationInputFromUi({ ...entity, type: "freezer" }, fixed);
    assert.match(location.code, /^LOC-[0-9A-Z]{4}$/);
    assert.equal(location.storage_capability, "icebox");
    assert.equal(location.zone_slug, "inventory_storage");
    assert.equal(location.class_slug, "perishable");
  });
});

describe("balances", () => {
  it("keys balances by item and location", () => {
    const result = balancesToUi([
      { item_id: "i1", location_id: "l1", current_stock: 7 },
    ] as never);
    assert.deepEqual(Object.values(result), [7]);
  });
});

describe("movementsToTransactions", () => {
  it("groups rows by batch and sorts newest first", () => {
    const txs = movementsToTransactions([
      move({ id: "a", batch_id: "b1", location_id: "l1", quantity: 2 }),
      move({
        id: "b",
        batch_id: "b1",
        item_id: "i2",
        location_id: "l2",
        quantity: 3,
      }),
      move({ id: "c", batch_id: "b2", created_at: "2026-10-28T12:00:00Z" }),
    ]);
    assert.equal(txs.length, 2);
    assert.equal(txs[0]?.id, "b2");
    assert.equal(txs[1]?.lines.length, 2);
    assert.equal(txs[1]?.type, "receive");
  });

  it("collapses a transfer out/in pair into one line with both ends", () => {
    const txs = movementsToTransactions([
      move({
        id: "in",
        batch_id: "t",
        movement_type: "TRANSFER_IN",
        location_id: "dest",
        quantity: 4,
      }),
      move({
        id: "out",
        batch_id: "t",
        movement_type: "TRANSFER_OUT",
        location_id: "src",
        quantity: -4,
      }),
    ]);
    assert.equal(txs.length, 1);
    assert.deepEqual(txs[0]?.lines, [
      {
        itemId: "i1",
        quantity: 4,
        from: "src",
        to: "dest",
        reasonId: undefined,
        description: undefined,
      },
    ]);
  });

  it("reads a transfer destination from the logical operation row", () => {
    const [transfer] = movementsToTransactions([
      move({
        movement_type: "TRANSFER_OUT",
        location_id: "src",
        to_location_id: "dest",
        quantity: -4,
      }),
    ]);
    assert.equal(transfer?.lines[0]?.from, "src");
    assert.equal(transfer?.lines[0]?.to, "dest");
  });

  it("records waste and consume as positive quantities leaving a location", () => {
    const [waste] = movementsToTransactions([
      move({ movement_type: "WASTE", quantity: -2, reason_code: "spoiled" }),
    ]);
    assert.equal(waste?.type, "waste");
    assert.equal(waste?.lines[0]?.quantity, 2);
    assert.equal(waste?.lines[0]?.from, "l1");
    assert.equal(waste?.lines[0]?.reasonId, "spoiled");
  });

  it("splits adjustments by the sign of the difference", () => {
    const [up] = movementsToTransactions([
      move({ movement_type: "ADJUSTMENT", quantity: 3 }),
    ]);
    const [down] = movementsToTransactions([
      move({ movement_type: "ADJUSTMENT", quantity: -3 }),
    ]);
    assert.equal(up?.lines[0]?.to, "l1");
    assert.equal(down?.lines[0]?.from, "l1");
  });
});

describe("operators and reasons", () => {
  it("adds ledger operators missing from the local people list", () => {
    const known = [{ id: "u1" }] as never;
    const added = operatorsToUi(
      [
        { operator_id: "u1", operator_name: "Ali" },
        { operator_id: "op2", operator_name: "Nima" },
      ],
      known,
    );
    assert.equal(added.length, 1);
    assert.equal(added[0]?.id, "op2");
    assert.equal(added[0]?.name.en, "Nima");
  });

  it("offers exactly the four server-accepted waste reasons", () => {
    const reasons = wasteReasons();
    assert.deepEqual(
      reasons.map((reason) => reason.id),
      ["spoiled", "damaged", "prep_error", "other"],
    );
    assert.equal(
      reasons.find((reason) => reason.id === "other")?.isOther,
      true,
    );
  });
});
