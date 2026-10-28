import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { StockMovement } from "@fryto/ops-core/api/generated";
import {
  balancesToUi,
  categoryInputFromUi,
  conditionFromRequirement,
  itemInputFromUi,
  itemToUi,
  locationInputFromUi,
  locationToUi,
  movementsToTransactions,
  operatorsFromMovements,
  receiptDraftToBody,
  receiptToUi,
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
      categoryInputFromUi(entity, fixed).slug,
      /^category-[0-9a-z]{4}$/,
    );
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
  it("adds ledger operators missing from the local people list once", () => {
    const known = [{ id: "u1" }] as never;
    const added = operatorsFromMovements(
      [
        move({ operator_id: "u1" }),
        move({ operator_id: "op2", operator_name: "Nima" }),
        move({ operator_id: "op2", operator_name: "Nima" }),
      ],
      known,
    );
    assert.equal(added.length, 1);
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

describe("receipts", () => {
  it("maps an API receipt to the UI model", () => {
    const receipt = receiptToUi({
      id: "r1",
      title: null,
      category_id: "c1",
      entered_amount: "4500000",
      amount_minor_units: "45000000",
      quantity: "2.5",
      quantity_unit: "kg",
      notes: null,
      purchase_at: "2026-10-24T12:00:00Z",
      uploader_subject: "sub",
      original_filename: "a.jpg",
      media_type: "image/jpeg",
      file_size: 1200,
      created_at: "2026-10-24T12:00:00Z",
    } as never);
    assert.equal(receipt.amount, 4500000);
    assert.equal(receipt.quantity, 2.5);
    assert.equal(receipt.title, undefined);
    assert.equal(receipt.notes, undefined);
    assert.equal(receipt.quantityUnit, "kg");
  });

  it("builds a multipart body with only the provided optional fields", () => {
    const file = new File(["x"], "r.png", { type: "image/png" });
    const body = receiptDraftToBody({
      categoryId: "c1",
      amount: 850000,
      purchaseAt: "2026-10-24T12:00:00.000Z",
      file,
    });
    assert.deepEqual(Object.keys(body).sort(), [
      "amount",
      "category_id",
      "file",
      "purchase_at",
    ]);
    assert.equal(body.amount, "850000");
    assert.equal(body.file, file);
    const full = receiptDraftToBody({
      categoryId: "c1",
      amount: 1,
      purchaseAt: "2026-10-24T12:00:00.000Z",
      file,
      title: "T",
      notes: "N",
      quantity: 2,
      quantityUnit: "pack",
    });
    assert.equal(full.title, "T");
    assert.equal(full.quantity, "2");
    assert.equal(full.quantity_unit, "pack");
  });
});
