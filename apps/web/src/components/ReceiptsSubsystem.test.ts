import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { operationsForRole } from "../lib/operations";
import {
  addReceiptToStore,
  deleteReceiptFromStore,
  RECEIPT_CATEGORIES,
  type Receipt,
  type Store,
} from "../lib/store";
import { getNavItemsForRole, NAV_ITEMS } from "./MainNav";

const mockStore: Store = {
  users: [
    {
      id: "u1",
      name: { fa: "مدیر آزمایشی", en: "Test Admin" },
      phone: "09120000001",
      pin: "1111",
      role: "admin",
      active: true,
    },
  ],
  items: [],
  categories: [],
  locations: [],
  reasons: [],
  transactions: [],
  messages: [],
  balances: {},
  receipts: [
    {
      id: "rc-test-1",
      title: "خرید گوشت و مرغ",
      categoryId: "c1111111-1111-1111-1111-111111111111",
      amount: 4500000,
      purchaseAt: "2026-10-24T12:00:00.000Z",
      uploaderSubject: "u1",
      payerId: "u1",
      originalFilename: "poultry.jpg",
      mediaType: "image/jpeg",
      fileSize: 120000,
      imageData: "data:image/jpeg;base64,...",
      createdAt: "2026-10-24T12:00:00.000Z",
    },
  ],
};

describe("Receipts Subsystem", () => {
  it("defines standard predefined receipt categories", () => {
    assert.equal(RECEIPT_CATEGORIES.length, 6);
    const slugs = RECEIPT_CATEGORIES.map((c) => c.slug);
    assert.deepEqual(slugs, [
      "ingredients",
      "produce",
      "packaging",
      "equipment",
      "utilities",
      "other",
    ]);
  });

  it("adds a receipt to the store", () => {
    const newReceipt: Receipt = {
      id: "rc-test-2",
      title: "جعبه پیتزا",
      categoryId: "c3333333-3333-3333-3333-333333333333",
      amount: 850000,
      purchaseAt: "2026-10-24T14:00:00.000Z",
      uploaderSubject: "u1",
      originalFilename: "boxes.png",
      mediaType: "image/png",
      fileSize: 45000,
      createdAt: "2026-10-24T14:00:00.000Z",
    };

    const updated = addReceiptToStore(mockStore, newReceipt);
    assert.equal(updated.receipts.length, 2);
    assert.equal(updated.receipts[0]?.id, "rc-test-2");
    assert.equal(updated.receipts[0]?.title, "جعبه پیتزا");
  });

  it("deletes a receipt from the store", () => {
    const updated = deleteReceiptFromStore(mockStore, "rc-test-1");
    assert.equal(updated.receipts.length, 0);
  });

  it("configures operations menu based on user role", () => {
    const adminOps = operationsForRole("admin");
    assert.deepEqual(adminOps, [
      "receive",
      "transfer",
      "consume",
      "waste",
      "adjust",
      "receipt",
    ]);

    const devOps = operationsForRole("developer");
    assert.deepEqual(devOps, [
      "receive",
      "transfer",
      "consume",
      "waste",
      "adjust",
      "receipt",
    ]);

    const staffOps = operationsForRole("staff");
    assert.deepEqual(staffOps, ["receive", "transfer", "consume", "waste"]);
    assert.equal(staffOps.includes("receipt"), false);
    assert.equal(staffOps.includes("adjust"), false);
  });

  it("configures navbar with receipts as 4th item for admin and hides for staff", () => {
    assert.equal(NAV_ITEMS[3]?.key, "receipts");
    assert.equal(NAV_ITEMS[3]?.icon, "receipt");

    const adminNav = getNavItemsForRole("admin");
    assert.equal(adminNav.length, 5);
    assert.equal(adminNav[3]?.key, "receipts");

    const staffNav = getNavItemsForRole("staff");
    assert.equal(staffNav.length, 3);
    assert.equal(
      staffNav.some((item) => item.key === "receipts"),
      false,
    );
  });
});
