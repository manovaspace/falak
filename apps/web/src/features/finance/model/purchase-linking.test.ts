import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { Can } from "../../../lib/capabilities";
import {
  allReceiveAllocationsFailed,
  canBrowseUnbilledReceipts,
  canCorrectLineAllocations,
  canReadLineReceiptLinks,
  canWritePurchaseLinks,
  filterMatchingUnbilledReceipts,
  normalizeDecimalText,
  parsePositiveDecimal,
  receiveAllocationErrorMessageKey,
  receiveAllocationStatusKey,
  validateAllocationCorrection,
  validateWizardItemLines,
  wizardLinesToEntryLines,
  wizardLinesTotal,
} from "./purchase-linking";

const allow =
  (perms: readonly string[]): Can =>
  (p) =>
    perms.includes(p);

describe("purchase-linking pure helpers", () => {
  it("normalizes Persian and Arabic numerals and parses positive decimals", () => {
    assert.equal(normalizeDecimalText("۱۲٫۵"), "12.5");
    assert.equal(parsePositiveDecimal("۲۵"), 25);
    assert.equal(parsePositiveDecimal("0"), null);
    assert.equal(parsePositiveDecimal("-3"), null);
    assert.equal(parsePositiveDecimal(""), null);
  });

  it("validates bill-first item lines and receive allocations", () => {
    const valid = validateWizardItemLines(
      [
        {
          id: "l1",
          itemId: "item-1",
          description: "آرد",
          quantity: "10",
          unitPrice: "5000",
          receiveAllocations: [
            { id: "a1", locationId: "loc-1", quantity: "6" },
            { id: "a2", locationId: "loc-2", quantity: "4" },
          ],
        },
      ],
      { entryType: "out", inventoryEnabled: true, itemLinesMode: "optional" },
    );
    assert.equal(valid.hasErrors, false);

    const invalid = validateWizardItemLines(
      [
        {
          id: "l1",
          itemId: "item-1",
          description: "",
          quantity: "0",
          unitPrice: "-5",
          receiveAllocations: [{ id: "a1", locationId: "", quantity: "0" }],
        },
      ],
      { entryType: "out", inventoryEnabled: true, itemLinesMode: "optional" },
    );
    assert.equal(invalid.hasErrors, true);
    assert.equal(invalid.byLineId.l1?.description, "purchaseLineDescRequired");
    assert.equal(invalid.byLineId.l1?.quantity, "purchaseLineQtyInvalid");
    assert.equal(invalid.byLineId.l1?.unitPrice, "purchaseLinePriceInvalid");
    assert.equal(
      invalid.byLineId.l1?.allocations.a1?.locationId,
      "purchaseAllocationLocationRequired",
    );
    assert.equal(
      invalid.byLineId.l1?.allocations.a1?.quantity,
      "purchaseAllocationQtyInvalid",
    );
  });

  it("serializes wizard lines and omits receive_allocations when inventory is disabled", () => {
    const lines = [
      {
        id: "l1",
        itemId: "item-1",
        description: "Flour",
        quantity: "5",
        unitPrice: "2000",
        receiveAllocations: [{ id: "a1", locationId: "loc-1", quantity: "5" }],
      },
    ];
    assert.equal(wizardLinesTotal(lines), 10000);

    const withInventory = wizardLinesToEntryLines(lines, {
      entryType: "out",
      inventoryEnabled: true,
    });
    assert.deepEqual(withInventory, [
      {
        item_id: "item-1",
        description: "Flour",
        quantity: 5,
        unit_price: 2000,
        total_price: 10000,
        receive_allocations: [{ location_id: "loc-1", quantity: 5 }],
      },
    ]);

    const withoutInventory = wizardLinesToEntryLines(lines, {
      entryType: "out",
      inventoryEnabled: false,
    });
    assert.equal(withoutInventory[0]?.receive_allocations, undefined);

    const forInEntry = wizardLinesToEntryLines(lines, {
      entryType: "in",
      inventoryEnabled: true,
    });
    assert.deepEqual(forInEntry, []);
  });

  it("enforces all-failed rule and permission gates for correcting allocations", () => {
    const writer = allow(["finance.entries.write"]);
    const ownWriter = allow(["finance.entries.write.own"]);
    const readerOnly = allow(["finance.entries.read"]);
    const outEntry = { type: "out" as const, recordStatus: "posted" as const };
    const voidEntry = { type: "out" as const, recordStatus: "void" as const };

    assert.equal(
      allReceiveAllocationsFailed([
        { location_id: "l1", quantity: 2, status: "failed" },
        { location_id: "l2", quantity: 3, status: "failed" },
      ]),
      true,
    );
    assert.equal(
      allReceiveAllocationsFailed([
        { location_id: "l1", quantity: 2, status: "failed" },
        { location_id: "l2", quantity: 3, status: "pending" },
      ]),
      false,
    );
    assert.equal(allReceiveAllocationsFailed([]), false);

    const failedLine = {
      item_id: "item-1",
      receive_allocations: [
        { location_id: "l1", quantity: 2, status: "failed" as const },
      ],
    };

    assert.equal(
      canCorrectLineAllocations(writer, outEntry, failedLine, true),
      true,
    );
    assert.equal(
      canCorrectLineAllocations(ownWriter, outEntry, failedLine, true),
      true,
    );
    assert.equal(
      canCorrectLineAllocations(readerOnly, outEntry, failedLine, true),
      false,
    );
    assert.equal(
      canCorrectLineAllocations(writer, outEntry, failedLine, false),
      false,
    );
    assert.equal(
      canCorrectLineAllocations(writer, voidEntry, failedLine, true),
      false,
    );
    assert.equal(
      canCorrectLineAllocations(
        writer,
        { type: "out", recordStatus: "posted", allowedActions: [] },
        failedLine,
        true,
      ),
      false,
    );
  });

  it("validates allocation correction count preservation", () => {
    const mismatch = validateAllocationCorrection(
      [{ locationId: "loc-1", quantity: "5" }],
      2,
    );
    assert.equal(mismatch.valid, false);
    assert.equal(mismatch.formError, "purchaseAllocCorrectCountMismatch");

    const ok = validateAllocationCorrection(
      [
        { locationId: "loc-1", quantity: "3" },
        { locationId: "loc-2", quantity: "2" },
      ],
      2,
    );
    assert.equal(ok.valid, true);
  });

  it("gates receipt links read, write, and unbilled receipts picker permissions", () => {
    const readOwn = allow(["finance.entries.read.own"]);
    const readAll = allow(["finance.entries.read"]);
    const writeOwn = allow(["finance.entries.write.own"]);
    const outEntry = { type: "out" as const, recordStatus: "posted" as const };
    const lineWithItem = { item_id: "item-1" };
    const lineWithoutItem = { item_id: null };

    assert.equal(
      canReadLineReceiptLinks(readOwn, outEntry, lineWithItem),
      true,
    );
    assert.equal(
      canReadLineReceiptLinks(readAll, outEntry, lineWithoutItem),
      false,
    );
    assert.equal(canBrowseUnbilledReceipts(readOwn), false);
    assert.equal(canBrowseUnbilledReceipts(readAll), true);
    assert.equal(canWritePurchaseLinks(writeOwn, outEntry), true);
    assert.equal(
      canWritePurchaseLinks(writeOwn, { type: "out", recordStatus: "void" }),
      false,
    );
  });

  it("filters unbilled receipts by item_id, excludes already linked, and searches supplier/site", () => {
    const receipts = [
      {
        id: "batch-1",
        site_id: "site-1",
        supplier_name: "بهاران",
        received_at: "2026-12-01T10:00:00Z",
        lines: [{ item_id: "item-1", location_id: "loc-1", quantity: 8 }],
      },
      {
        id: "batch-2",
        site_id: "site-2",
        supplier_name: "کاله",
        received_at: "2026-12-02T10:00:00Z",
        lines: [{ item_id: "item-1", location_id: "loc-2", quantity: 4 }],
      },
      {
        id: "batch-3",
        site_id: "site-1",
        supplier_name: "میهن",
        received_at: "2026-12-02T10:00:00Z",
        lines: [{ item_id: "item-2", location_id: "loc-1", quantity: 10 }],
      },
    ];
    const activeLinks = [
      { id: "link-1", batch_id: "batch-1", created_at: "2026-12-03T10:00:00Z" },
    ];
    const filtered = filterMatchingUnbilledReceipts(
      receipts,
      "item-1",
      activeLinks,
      "کاله",
      (id) => (id === "site-2" ? "شعبه غرب" : "مرکزی"),
    );
    assert.equal(filtered.length, 1);
    assert.equal(filtered[0]?.receipt.id, "batch-2");
    assert.equal(filtered[0]?.matchingQuantity, 4);
  });

  it("maps allocation status and refusal error codes to localized copy keys", () => {
    assert.equal(
      receiveAllocationStatusKey("pending"),
      "purchaseAllocStatusPending",
    );
    assert.equal(
      receiveAllocationStatusKey("recorded"),
      "purchaseAllocStatusRecorded",
    );
    assert.equal(
      receiveAllocationStatusKey("failed"),
      "purchaseAllocStatusFailed",
    );
    assert.equal(
      receiveAllocationErrorMessageKey("storage_mismatch"),
      "purchaseAllocErrorStorageMismatch",
    );
    assert.equal(
      receiveAllocationErrorMessageKey("unknown_code"),
      "purchaseAllocErrorGeneric",
    );
  });
});
