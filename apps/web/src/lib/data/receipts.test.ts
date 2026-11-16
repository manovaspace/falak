import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { ReceiptPage } from "@falak/core/api/generated";
import {
  nextReceiptPage,
  RECEIPT_SORT_KEYS,
  RECEIPT_STATUS_KEYS,
  type ReceiptListQuery,
  receiptFilterParams,
  receiptListParams,
  receiptListQueryFromSearch,
  receiptListSearch,
  receiptRowsFromPages,
  receiptsPageToResult,
  toReceiptSortKey,
  toReceiptStatusFilter,
} from "./receipts";

const emptyQuery: ReceiptListQuery = {
  page: 1,
  size: 20,
  q: "",
  filters: {},
  sort: "newest",
};

function apiReceipt(
  overrides: Partial<ReceiptPage["items"][number]> = {},
): ReceiptPage["items"][number] {
  return {
    id: "receipt-1",
    version: 1,
    category_id: "category-1",
    category_name_fa: "دسته",
    category_name_en: "Category",
    currency_code: "IRR",
    currency_label: "Rial",
    denomination: "toman",
    entered_amount: "450000",
    amount_minor_units: "4500000",
    due_on: null,
    payer_account_id: null,
    payer_account_name: null,
    receiver_id: null,
    receiver_name: null,
    paid_entered_amount: "0",
    paid_minor_units: "0",
    remaining_entered_amount: "450000",
    remaining_minor_units: "4500000",
    status: "unpaid",
    is_overdue: false,
    purchase_at: "2026-10-01T10:00:00.000Z",
    uploader_subject: "subject-1",
    uploader_name: "Sara",
    original_filename: null,
    media_type: null,
    file_size: null,
    created_at: "2026-10-01T10:00:00.000Z",
    ...overrides,
  };
}

describe("receiptListParams", () => {
  it("builds exactly the server parameters for one page", () => {
    const params = receiptListParams({
      page: 3,
      size: 10,
      q: "  روغن ",
      filters: { status: "partial" },
      sort: "oldest",
    });
    assert.deepEqual(params, {
      page: 3,
      page_size: 10,
      q: "روغن",
      status: "partial",
      sort: "oldest",
    });
    assert.deepEqual(Object.keys(params).sort(), [
      "page",
      "page_size",
      "q",
      "sort",
      "status",
    ]);
  });

  it("omits blank search and the all filter", () => {
    assert.deepEqual(receiptListParams({ ...emptyQuery, q: "   " }), {
      page: 1,
      page_size: 20,
      sort: "newest",
    });
    assert.deepEqual(
      receiptListParams({ ...emptyQuery, filters: { status: "all" } }),
      { page: 1, page_size: 20, sort: "newest" },
    );
  });

  it("passes the category filter as category_id", () => {
    assert.equal(
      receiptListParams({ ...emptyQuery, filters: { category: "cat-1" } })
        .category_id,
      "cat-1",
    );
  });

  it("omits category_id when category filter is not set or blank", () => {
    assert.equal(
      receiptListParams({ ...emptyQuery, filters: {} }).category_id,
      undefined,
    );
    assert.equal(
      receiptListParams({ ...emptyQuery, filters: { category: "   " } })
        .category_id,
      undefined,
    );
  });

  it("does not debounce q a second time", () => {
    const original = globalThis.setTimeout;
    let timers = 0;
    globalThis.setTimeout = ((...args: Parameters<typeof setTimeout>) => {
      timers += 1;
      return original(...args);
    }) as typeof setTimeout;
    try {
      const params = receiptListParams({ ...emptyQuery, q: " milk " });
      assert.equal(params.q, "milk");
      assert.equal(timers, 0);
    } finally {
      globalThis.setTimeout = original;
    }
  });
});

describe("receipt list URL state", () => {
  it("reads search, status, category and sort; page and size are ignored", () => {
    const query = receiptListQueryFromSearch(
      "?page=2&size=10&q=نان&status=paid&category=cat-1&sort=oldest",
    );
    assert.deepEqual(query, {
      page: 1,
      size: 20,
      q: "نان",
      filters: { status: "paid", category: "cat-1" },
      sort: "oldest",
    });
  });

  it("drops page and size from the canonical URL", () => {
    const search = receiptListSearch({
      page: 1,
      size: 20,
      q: "",
      filters: { status: "paid" },
      sort: "newest",
    }).toString();
    assert.equal(search, "status=paid&sort=newest");
    assert.doesNotMatch(search, /page|size/);
  });

  it("falls back to page 1, size 20 and newest for stale values", () => {
    assert.deepEqual(
      receiptListQueryFromSearch("?page=0&size=50&status=void"),
      {
        page: 1,
        size: 20,
        q: "",
        filters: {},
        sort: "newest",
      },
    );
  });

  it("writes a canonical search string", () => {
    assert.equal(receiptListSearch(emptyQuery).toString(), "sort=newest");
    assert.equal(
      receiptListSearch({
        page: 1,
        size: 20,
        q: " نان ",
        filters: { status: "unpaid", category: "cat-1" },
        sort: "oldest",
      }).toString(),
      "q=%D9%86%D8%A7%D9%86&status=unpaid&category=cat-1&sort=oldest",
    );
  });
});

describe("receipt infinite list", () => {
  it("keeps page out of the filter key", () => {
    const params = receiptFilterParams({
      q: " milk ",
      filters: { status: "partial" },
      sort: "due_asc",
    });
    assert.deepEqual(params, { q: "milk", status: "partial", sort: "due_asc" });
    assert.equal("page" in params, false);
    assert.equal("page_size" in params, false);
  });

  it("requests the next page only while rows remain on the server", () => {
    const pageOf = (page: number, total: number): ReceiptPage => ({
      items: [],
      page,
      page_size: 20,
      total,
    });
    assert.equal(nextReceiptPage(pageOf(1, 20)), undefined);
    assert.equal(nextReceiptPage(pageOf(1, 21)), 2);
    assert.equal(nextReceiptPage(pageOf(2, 41)), 3);
    assert.equal(nextReceiptPage(pageOf(3, 41)), undefined);
  });

  it("flattens loaded pages and keeps a shifted row once", () => {
    const first = apiReceipt({ id: "a" });
    const second = apiReceipt({ id: "b" });
    const repeated = apiReceipt({ id: "a" });
    const rows = receiptRowsFromPages([
      { page: 1, page_size: 20, total: 3, items: [first, second] },
      { page: 2, page_size: 20, total: 3, items: [repeated] },
    ]);
    assert.deepEqual(
      rows.map((row) => row.id),
      ["a", "b"],
    );
    assert.deepEqual(receiptRowsFromPages(undefined), []);
  });
});

describe("receipt list values", () => {
  it("narrows every generated sort and status value", () => {
    for (const sort of RECEIPT_SORT_KEYS) {
      assert.equal(toReceiptSortKey(sort), sort);
    }
    for (const status of RECEIPT_STATUS_KEYS) {
      assert.equal(toReceiptStatusFilter(status), status);
    }
    assert.equal(toReceiptSortKey("amountHigh"), "newest");
    assert.equal(toReceiptStatusFilter("void"), "all");
  });

  it("maps the restored chips to the server sort params", () => {
    const cases = [
      ["amount_desc", "amount_desc"],
      ["amount_asc", "amount_asc"],
      ["remaining_desc", "remaining_desc"],
      ["due_asc", "due_asc"],
    ] as const;
    for (const [chip, serverSort] of cases) {
      const query = receiptListQueryFromSearch(`?sort=${chip}&status=overdue`);
      assert.deepEqual(
        { ...receiptListParams(query) },
        { page: 1, page_size: 20, status: "overdue", sort: serverSort },
      );
    }
  });

  it("takes the total from the server response", () => {
    const result = receiptsPageToResult({
      page: 1,
      page_size: 20,
      total: 57,
      items: [apiReceipt()],
    });
    assert.equal(result.total, 57);
    assert.equal(result.items.length, 1);
    assert.equal(result.items[0]?.id, "receipt-1");
  });
});
