import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../../../lib/i18n";
import type { Transaction } from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  resetTestSession,
  screen,
  seedTestSession,
  within,
} from "../../../test/render";
import { inventoryKeys } from "../../inventory";
import { iamKeys } from "../../org/api/keys";
import { transactionKeys } from "../api/keys";
import { EntryPurchaseLinesSection } from "./EntryPurchaseLinesSection";

const BASE_BILL: Transaction = {
  id: "exp-1",
  type: "out",
  version: 1,
  recordStatus: "posted",
  categoryId: "cat-1",
  amount: 200000,
  paid: 0,
  remaining: 200000,
  status: "unpaid",
  isOverdue: false,
  payments: [],
  purchaseAt: "2026-12-01T10:00:00Z",
  uploaderSubject: "user-1",
  uploaderName: "Ali",
  createdAt: "2026-12-01T10:00:00Z",
  lines: [
    {
      id: "line-1",
      expense_id: "exp-1",
      item_id: "item-1",
      description: "آرد گندم",
      quantity: 10,
      unit_price: 20000,
      total_price: 200000,
      receive_allocations: [
        {
          index: 0,
          location_id: "loc-1",
          quantity: 4,
          status: "pending",
        },
        {
          index: 1,
          location_id: "loc-2",
          quantity: 6,
          status: "recorded",
          inventory_batch_id: "batch-9",
          received_quantity: 6,
        },
      ],
    },
  ],
};

describe("EntryPurchaseLinesSection", () => {
  const origListReceiptLinks = opsApi.listReceiptLinks;
  const origListUnbilled = opsApi.listUnbilledReceipts;
  const origLinkReceipts = opsApi.linkReceipts;
  const origUnlinkReceipt = opsApi.unlinkReceipt;
  const origCorrectAllocs = opsApi.correctReceiveAllocations;
  const origListLocations = opsApi.listLocations;
  const origListItems = opsApi.listItems;
  const origListSites = opsApi.listSites;

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.listReceiptLinks = origListReceiptLinks;
    opsApi.listUnbilledReceipts = origListUnbilled;
    opsApi.linkReceipts = origLinkReceipts;
    opsApi.unlinkReceipt = origUnlinkReceipt;
    opsApi.correctReceiveAllocations = origCorrectAllocs;
    opsApi.listLocations = origListLocations;
    opsApi.listItems = origListItems;
    opsApi.listSites = origListSites;
  });

  function makeClient() {
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(iamKeys.sites, [
      { id: "site-1", name: "شعبه مرکزی", active: true },
    ]);
    opsApi.listItems = async () =>
      ({
        items: [
          {
            id: "item-1",
            name_fa: "آرد گندم",
            name_en: "Wheat flour",
            category_id: "c1",
            unit: "kg",
            storage_condition: "ambient",
            glyph: "",
            color: "sage",
            is_active: true,
          },
        ],
        total: 1,
        page: 1,
        page_size: 20,
      }) as never;
    opsApi.listLocations = async () =>
      ({
        items: [
          {
            id: "loc-1",
            name_fa: "انبار خشک",
            name_en: "Dry storage",
            is_active: true,
          },
          {
            id: "loc-2",
            name_fa: "سردخانه",
            name_en: "Cold room",
            is_active: true,
          },
        ],
        total: 2,
        page: 1,
        page_size: 20,
      }) as never;
    opsApi.listReceiptLinks = async () => ({ links: [] });
    return queryClient;
  }

  it("renders bill-first allocation statuses and hides correction unless all allocations failed", async () => {
    seedTestSession(["finance.entries.read", "finance.entries.write"]);
    const queryClient = makeClient();
    renderWithProviders(<EntryPurchaseLinesSection transaction={BASE_BILL} />, {
      queryClient,
    });

    assert.ok(screen.getByText(messages.fa.purchaseAllocStatusPending));
    assert.ok(screen.getByText(messages.fa.purchaseAllocStatusRecorded));
    assert.equal(
      screen.queryByRole("button", {
        name: messages.fa.purchaseAllocCorrectAction,
      }),
      null,
    );
  });

  it("corrects failed allocations while preserving exact allocation count", async () => {
    seedTestSession([
      "finance.entries.read",
      "finance.entries.write",
      "inventory.catalog.read",
    ]);
    const queryClient = makeClient();
    void inventoryKeys;

    const correctedCalls: Array<{
      id: string;
      lineId: string;
      allocations: Array<{ location_id: string; quantity: number }>;
    }> = [];
    opsApi.correctReceiveAllocations = async (id, lineId, body) => {
      correctedCalls.push({ id, lineId, allocations: body.allocations });
      return {
        id,
        type: "out",
        version: 2,
        status: "posted",
        payment_status: "unpaid",
        record_status: "posted",
        category_id: "cat-1",
        currency_code: "IRR",
        currency_label: "Rial",
        denomination_code: "toman",
        entered_amount: "200000",
        amount_minor_units: "2000000",
        amount_paid_units: "0",
        amount_remaining_units: "2000000",
        occurred_at: "2026-12-01T10:00:00Z",
        purchase_at: "2026-12-01T10:00:00Z",
        recorded_by_subject: "user-1",
        recorded_by_name: "Ali",
        uploader_subject: "user-1",
        uploader_name: "Ali",
        attachment_count: 0,
        has_receipt: false,
        recorded_at: "2026-12-01T10:00:00Z",
        created_at: "2026-12-01T10:00:00Z",
        lines: [],
      };
    };

    const failedBill: Transaction = {
      ...BASE_BILL,
      lines: [
        {
          id: "line-1",
          expense_id: "exp-1",
          item_id: "item-1",
          description: "آرد گندم",
          quantity: 10,
          unit_price: 20000,
          total_price: 200000,
          receive_allocations: [
            {
              index: 0,
              location_id: "loc-1",
              quantity: 4,
              status: "failed",
              error_code: "storage_mismatch",
            },
            {
              index: 1,
              location_id: "loc-2",
              quantity: 6,
              status: "failed",
              error_code: "location_not_found",
            },
          ],
        },
      ],
    };

    renderWithProviders(
      <EntryPurchaseLinesSection transaction={failedBill} />,
      {
        queryClient,
      },
    );

    assert.ok(screen.getByText(messages.fa.purchaseAllocErrorStorageMismatch));
    assert.ok(screen.getByText(messages.fa.purchaseAllocErrorLocationNotFound));

    fireEvent.click(
      screen.getByRole("button", {
        name: messages.fa.purchaseAllocCorrectAction,
      }),
    );

    const dialog = screen.getByRole("dialog");
    const qtyInputs = within(dialog).getAllByLabelText(
      new RegExp(messages.fa.purchaseAllocationQtyLabel),
    ) as HTMLInputElement[];
    assert.equal(qtyInputs.length, 2);
    // Open location picker to verify active locations load via opsApi.listLocations
    const locTriggers = within(dialog).getAllByLabelText(
      new RegExp(messages.fa.purchaseAllocationLocationLabel),
    );
    fireEvent.click(locTriggers[0]!);
    const dialogs = screen.getAllByRole("dialog");
    const locDialog = dialogs[dialogs.length - 1]!;
    const locOption = await within(locDialog).findByText("سردخانه");
    fireEvent.click(locOption);

    fireEvent.change(qtyInputs[0]!, { target: { value: "5" } });
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: messages.fa.purchaseAllocCorrectSave,
      }),
    );

    await new Promise((r) => setTimeout(r, 10));
    assert.equal(correctedCalls.length, 1);
    assert.deepEqual(correctedCalls[0], {
      id: "exp-1",
      lineId: "line-1",
      allocations: [
        { location_id: "loc-2", quantity: 5 },
        { location_id: "loc-2", quantity: 6 },
      ],
    });
  });

  it("gates unbilled receipts picker by finance.entries.read and supports link/unlink", async () => {
    // read.own + write.own cannot browse GET /unbilled-receipts
    seedTestSession(["finance.entries.read.own", "finance.entries.write.own"]);
    const ownClient = makeClient();
    ownClient.setQueryData(transactionKeys.receiptLinks("exp-1", "line-1"), {
      links: [],
    });
    renderWithProviders(<EntryPurchaseLinesSection transaction={BASE_BILL} />, {
      queryClient: ownClient,
    });
    assert.equal(
      screen.queryByRole("button", {
        name: messages.fa.purchaseLinkReceiptsAction,
      }),
      null,
    );
    cleanup();
    resetTestSession();

    // Full finance.entries.read + write can pick unbilled receipts, link, and unlink
    seedTestSession(["finance.entries.read", "finance.entries.write"]);
    const queryClient = makeClient();
    queryClient.setQueryData(transactionKeys.receiptLinks("exp-1", "line-1"), {
      links: [
        {
          id: "link-existing",
          batch_id: "batch-old",
          created_at: "2026-12-01T11:00:00Z",
          summary: { accessible: true, label: "رسید قدیمی" },
        },
      ],
    });
    queryClient.setQueryData(transactionKeys.unbilledReceipts({ limit: 200 }), {
      items: [
        {
          id: "batch-new",
          site_id: "site-1",
          supplier_name: "تأمین‌کننده بهار",
          received_at: "2026-12-02T09:00:00Z",
          lines: [{ item_id: "item-1", location_id: "loc-1", quantity: 10 }],
        },
      ],
    });

    const linkedBatches: string[][] = [];
    const unlinkedBatches: string[] = [];
    opsApi.linkReceipts = async (_id, _lineId, body) => {
      linkedBatches.push(body.batch_ids);
      return {
        links: [
          {
            id: "link-existing",
            batch_id: "batch-old",
            created_at: "2026-12-01T11:00:00Z",
            summary: { accessible: true, label: "رسید قدیمی" },
          },
          {
            id: "link-new",
            batch_id: "batch-new",
            created_at: "2026-12-02T09:05:00Z",
            summary: { accessible: true, label: "رسید جدید" },
          },
        ],
      };
    };
    opsApi.unlinkReceipt = async (_id, _lineId, batchId) => {
      unlinkedBatches.push(batchId);
      return { links: [] };
    };

    renderWithProviders(<EntryPurchaseLinesSection transaction={BASE_BILL} />, {
      queryClient,
    });

    assert.ok(screen.getByText("رسید قدیمی"));
    fireEvent.click(
      screen.getByRole("button", {
        name: messages.fa.purchaseLinkReceiptsAction,
      }),
    );

    const picker = screen.getByRole("dialog");
    fireEvent.click(within(picker).getByText("تأمین‌کننده بهار"));
    fireEvent.click(
      within(picker).getByRole("button", {
        name: messages.fa.purchaseUnbilledConfirm.replace("{n}", "۱"),
      }),
    );
    await new Promise((r) => setTimeout(r, 10));
    assert.deepEqual(linkedBatches, [["batch-new"]]);

    // Unlink existing link via ConfirmDialog
    fireEvent.click(
      screen.getAllByRole("button", {
        name: messages.fa.purchaseUnlinkReceiptAction,
      })[0]!,
    );
    const confirmDialog = screen.getByRole("alertdialog");
    fireEvent.click(
      within(confirmDialog).getByRole("button", {
        name: messages.fa.purchaseUnlinkConfirmAction,
      }),
    );
    await new Promise((r) => setTimeout(r, 10));
    assert.deepEqual(unlinkedBatches, ["batch-old"]);
  });
});
