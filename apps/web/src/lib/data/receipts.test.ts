import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { ReceiptPage } from "@fryto/ops-core/api/generated";
import {
  type ReceiptListQuery,
  receiptListParams,
  receiptListQueryFromSearch,
  receiptListSearch,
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
    category_id: "category-1",
    category_name_fa: "دسته",
    category_name_en: "Category",
    currency_code: "IRR",
    currency_label: "Rial",
    denomination: "toman",
    entered_amount: "450000",
    amount_minor_units: "4500000",
    due_on: null,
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
  it("reads page, size, search, status, category and sort", () => {
    const query = receiptListQueryFromSearch(
      "?page=2&size=10&q=نان&status=paid&category=cat-1&sort=oldest",
    );
    assert.deepEqual(query, {
      page: 2,
      size: 10,
      q: "نان",
      filters: { status: "paid", category: "cat-1" },
      sort: "oldest",
    });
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
        page: 2,
        size: 10,
        q: " نان ",
        filters: { status: "unpaid", category: "cat-1" },
        sort: "oldest",
      }).toString(),
      "page=2&size=10&q=%D9%86%D8%A7%D9%86&status=unpaid&category=cat-1&sort=oldest",
    );
  });
});

describe("receipt list values", () => {
  it("narrows sort and status filters", () => {
    assert.equal(toReceiptSortKey("oldest"), "oldest");
    assert.equal(toReceiptSortKey("amountHigh"), "newest");
    assert.equal(toReceiptStatusFilter("partial"), "partial");
    assert.equal(toReceiptStatusFilter("overdue"), "all");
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
