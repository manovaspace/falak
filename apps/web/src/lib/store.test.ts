import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  canDeleteCatalogEntity,
  deleteCatalogEntity,
  type Store,
  setCatalogEntityActive,
  updateCategory,
  updateLocation,
  updateReason,
} from "./store";

const createMockStore = (): Store => ({
  users: [],
  categories: [
    { id: "c1", name: { fa: "پروتئین", en: "Protein" }, active: true },
    { id: "c2", name: { fa: "خالی", en: "Empty" }, active: true },
  ],
  locations: [
    { id: "l1", name: { fa: "انبار ۱", en: "Storage 1" }, active: true },
    { id: "l2", name: { fa: "انبار ۲", en: "Storage 2" }, active: true },
  ],
  reasons: [
    {
      id: "r1",
      name: { fa: "ضایعات", en: "Waste" },
      active: true,
      type: "waste",
    },
    {
      id: "r2",
      name: { fa: "خالی", en: "Empty" },
      active: true,
      type: "waste",
    },
  ],
  items: [
    {
      id: "i1",
      name: { fa: "مرغ", en: "Chicken" },
      categoryId: "c1",
      unit: "kg",
      condition: "fridge",
      glyph: "CH",
      color: "sage",
      active: true,
      minStock: 5,
    },
    {
      id: "i2",
      name: { fa: "ادویه", en: "Spice" },
      categoryId: "c1",
      unit: "kg",
      condition: "ambient",
      glyph: "SP",
      color: "gold",
      active: true,
    },
  ],
  balances: {
    "i1:l1": 10,
  },
  transactions: [
    {
      id: "t1",
      type: "receive",
      userId: "u1",
      createdAt: "2026-10-23T10:00:00Z",
      timestamp: "2026-10-23T10:00:00Z",
      lines: [{ itemId: "i1", quantity: 10, destination: "l1" }],
    },
  ],
  messages: [],
  receipts: [],
});

describe("Catalog Store Mutations", () => {
  it("updates category, location, and reason", () => {
    const store = createMockStore();
    const updatedCat = updateCategory(store, {
      id: "c1",
      name: { fa: "پروتئین تازه", en: "Fresh Protein" },
      active: true,
    });
    assert.equal(
      updatedCat.categories.find((c) => c.id === "c1")?.name.en,
      "Fresh Protein",
    );

    const updatedLoc = updateLocation(store, {
      id: "l1",
      name: { fa: "سردخانه اصلی", en: "Main Cold Room" },
      active: true,
      type: "fridge",
    });
    assert.equal(
      updatedLoc.locations.find((l) => l.id === "l1")?.type,
      "fridge",
    );

    const updatedReason = updateReason(store, {
      id: "r1",
      name: { fa: "ضایعات غیرقابل مصرف", en: "Inedible Waste" },
      active: true,
      type: "waste",
    });
    assert.equal(
      updatedReason.reasons.find((r) => r.id === "r1")?.name.en,
      "Inedible Waste",
    );
  });

  it("toggles active status for any catalog entity", () => {
    const store = createMockStore();
    const deactivated = setCatalogEntityActive(store, "items", "i1", false);
    assert.equal(deactivated.items.find((i) => i.id === "i1")?.active, false);

    const reactivated = setCatalogEntityActive(
      deactivated,
      "items",
      "i1",
      true,
    );
    assert.equal(reactivated.items.find((i) => i.id === "i1")?.active, true);
  });

  it("prevents hard-deleting items with stock balances or transactions", () => {
    const store = createMockStore();
    const checkItemWithBalance = canDeleteCatalogEntity(store, "items", "i1");
    assert.equal(checkItemWithBalance.allowed, false);
    assert.equal(checkItemWithBalance.reasonCode, "has_balance");

    // Zero balance item with transaction history
    const zeroBalanceStore: Store = {
      ...store,
      balances: {},
    };
    const checkItemWithTx = canDeleteCatalogEntity(
      zeroBalanceStore,
      "items",
      "i1",
    );
    assert.equal(checkItemWithTx.allowed, false);
    assert.equal(checkItemWithTx.reasonCode, "has_transactions");

    const checkCleanItem = canDeleteCatalogEntity(store, "items", "i2");
    assert.equal(checkCleanItem.allowed, true);

    const deleted = deleteCatalogEntity(store, "items", "i2");
    assert.equal(
      deleted.items.find((i) => i.id === "i2"),
      undefined,
    );
  });

  it("prevents hard-deleting categories with linked items", () => {
    const store = createMockStore();
    const checkUsedCat = canDeleteCatalogEntity(store, "categories", "c1");
    assert.equal(checkUsedCat.allowed, false);
    assert.equal(checkUsedCat.reasonCode, "has_linked_items");

    const checkEmptyCat = canDeleteCatalogEntity(store, "categories", "c2");
    assert.equal(checkEmptyCat.allowed, true);

    const deleted = deleteCatalogEntity(store, "categories", "c2");
    assert.equal(
      deleted.categories.find((c) => c.id === "c2"),
      undefined,
    );
  });

  it("prevents hard-deleting locations with stored stock or transactions", () => {
    const store = createMockStore();
    const checkUsedLoc = canDeleteCatalogEntity(store, "locations", "l1");
    assert.equal(checkUsedLoc.allowed, false);
    assert.equal(checkUsedLoc.reasonCode, "has_location_stock");

    // Zero balance location with transaction history
    const zeroStockStore: Store = {
      ...store,
      balances: {},
    };
    const checkLocWithTx = canDeleteCatalogEntity(
      zeroStockStore,
      "locations",
      "l1",
    );
    assert.equal(checkLocWithTx.allowed, false);
    assert.equal(checkLocWithTx.reasonCode, "has_location_stock");

    const checkCleanLoc = canDeleteCatalogEntity(store, "locations", "l2");
    assert.equal(checkCleanLoc.allowed, true);

    const deleted = deleteCatalogEntity(store, "locations", "l2");
    assert.equal(
      deleted.locations.find((l) => l.id === "l2"),
      undefined,
    );
  });

  it("prevents hard-deleting reasons with logged movements", () => {
    const base = createMockStore();
    const store: Store = {
      ...base,
      transactions: [
        {
          id: "t2",
          type: "waste",
          userId: "u1",
          createdAt: "2026-10-23T10:00:00Z",
          lines: [{ itemId: "i2", quantity: 1, reason: "r1" }],
        },
      ],
    };
    const checkUsedReason = canDeleteCatalogEntity(store, "reasons", "r1");
    assert.equal(checkUsedReason.allowed, false);
    assert.equal(checkUsedReason.reasonCode, "has_reason_movements");

    const checkCleanReason = canDeleteCatalogEntity(store, "reasons", "r2");
    assert.equal(checkCleanReason.allowed, true);

    const deleted = deleteCatalogEntity(store, "reasons", "r2");
    assert.equal(
      deleted.reasons.find((r) => r.id === "r2"),
      undefined,
    );
  });
});
