import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type {
  TransactionCategory,
  TransactionPage,
} from "../../../lib/api-types";
import { buildCreateEntryBody } from "./entry-input";
import {
  nextTransactionPage,
  TRANSACTION_SORT_KEYS,
  TRANSACTION_STATUS_KEYS,
  type TransactionListQuery,
  toTransactionSortKey,
  toTransactionStatusFilter,
  transactionAccountOf,
  transactionFilterParams,
  transactionListParams,
  transactionListQueryFromSearch,
  transactionListSearch,
  transactionListStatus,
  transactionProviderOf,
  transactionRowsFromPages,
  transactionsPageToResult,
} from "./transaction-list";

const emptyQuery: TransactionListQuery = {
  page: 1,
  size: 20,
  q: "",
  filters: {},
  sort: "newest",
};

const categories: TransactionCategory[] = [
  {
    id: "c1111111-1111-1111-1111-111111111111",
    parent_id: null,
    depth: 1,
    nature: "cost_of_sales",
    nature_locked: false,
    slug: "ingredients",
    name_fa: "مواد اولیه",
    name_en: "Ingredients",
    standard_category_code: "ingredients",
    field_toggles: {
      counterparty: "optional",
      person: "optional",
      site: "optional",
      item_lines: "optional",
      attachment: "optional",
      period: "optional",
    },
    sort_order: 1,
    is_active: true,
  },
];

function apiTransaction(
  overrides: Partial<TransactionPage["items"][number]> = {},
): TransactionPage["items"][number] {
  return {
    id: "transaction-1",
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
    account_id: null,
    account_name: null,
    provider_id: null,
    provider_name: null,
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
    attachment_count: 0,
    has_receipt: false,
    created_at: "2026-10-01T10:00:00.000Z",
    ...overrides,
  };
}

describe("transactionListParams", () => {
  it("builds exactly the server parameters for one page", () => {
    const params = transactionListParams({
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
    assert.deepEqual(transactionListParams({ ...emptyQuery, q: "   " }), {
      page: 1,
      page_size: 20,
      sort: "newest",
    });
    assert.deepEqual(
      transactionListParams({ ...emptyQuery, filters: { status: "all" } }),
      { page: 1, page_size: 20, sort: "newest" },
    );
  });

  it("resolves the category slug to category_id", () => {
    assert.equal(
      transactionListParams(
        { ...emptyQuery, filters: { category: "ingredients" } },
        categories,
      ).category_id,
      "c1111111-1111-1111-1111-111111111111",
    );
  });

  it("omits category_id while the slug is unknown or categories are not loaded", () => {
    const query = { ...emptyQuery, filters: { category: "ingredients" } };
    assert.equal(transactionListParams(query).category_id, undefined);
    assert.equal(
      transactionListParams(
        { ...query, filters: { category: "nope" } },
        categories,
      ).category_id,
      undefined,
    );
  });

  it("omits category_id when category filter is not set or blank", () => {
    assert.equal(
      transactionListParams({ ...emptyQuery, filters: {} }).category_id,
      undefined,
    );
    assert.equal(
      transactionListParams({ ...emptyQuery, filters: { category: "   " } })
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
      const params = transactionListParams({ ...emptyQuery, q: " milk " });
      assert.equal(params.q, "milk");
      assert.equal(timers, 0);
    } finally {
      globalThis.setTimeout = original;
    }
  });
});

describe("transaction list URL state", () => {
  it("reads search, status, category and sort; page and size are ignored", () => {
    const query = transactionListQueryFromSearch(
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

  it("reads the account and provider ids and round-trips them", () => {
    const query = transactionListQueryFromSearch(
      "?account=acc-1&provider=prov-1&status=paid",
    );
    assert.deepEqual(query.filters, {
      status: "paid",
      account: "acc-1",
      provider: "prov-1",
    });
    assert.equal(transactionAccountOf(query), "acc-1");
    assert.equal(transactionProviderOf(query), "prov-1");
    assert.equal(
      transactionListSearch(query).toString(),
      "status=paid&account=acc-1&provider=prov-1",
    );
  });

  it("drops blank account and provider values from the query", () => {
    const query = transactionListQueryFromSearch("?account=%20&provider=");
    assert.deepEqual(query.filters, {});
    assert.equal(transactionAccountOf(query), undefined);
    assert.equal(transactionProviderOf(query), undefined);
  });

  it("sends account_id and provider_id, omitting blank ones", () => {
    const params = transactionFilterParams({
      q: "",
      filters: { account: "acc-1", provider: "prov-1" },
      sort: "newest",
    });
    assert.equal(params.account_id, "acc-1");
    assert.equal(params.provider_id, "prov-1");
    const blank = transactionFilterParams({
      q: "",
      filters: { account: " ", provider: "" },
      sort: "newest",
    });
    assert.equal(blank.account_id, undefined);
    assert.equal(blank.provider_id, undefined);
  });

  it("drops page and size from the canonical URL", () => {
    const search = transactionListSearch({
      page: 1,
      size: 20,
      q: "",
      filters: { status: "paid" },
      sort: "newest",
    }).toString();
    assert.equal(search, "status=paid");
    assert.doesNotMatch(search, /page|size/);
  });

  it("writes the category slug and omits the default sort", () => {
    assert.equal(
      transactionListSearch({
        ...emptyQuery,
        filters: { category: "ingredients" },
      }).toString(),
      "category=ingredients",
    );
    assert.equal(
      transactionListSearch({ ...emptyQuery, sort: "amount_desc" }).toString(),
      "sort=amount_desc",
    );
  });

  it("reads the category slug back and defaults a missing sort", () => {
    const query = transactionListQueryFromSearch("?category=ingredients");
    assert.deepEqual(query.filters, { category: "ingredients" });
    assert.equal(query.sort, "newest");
  });

  it("falls back to page 1, size 20 and newest for stale values", () => {
    assert.deepEqual(
      transactionListQueryFromSearch("?page=0&size=50&status=void"),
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
    assert.equal(transactionListSearch(emptyQuery).toString(), "");
    assert.equal(
      transactionListSearch({
        page: 1,
        size: 20,
        q: " نان ",
        filters: { status: "unpaid", category: "ingredients" },
        sort: "oldest",
      }).toString(),
      "q=%D9%86%D8%A7%D9%86&status=unpaid&category=ingredients&sort=oldest",
    );
  });
});

describe("transaction infinite list", () => {
  it("keeps page out of the filter key", () => {
    const params = transactionFilterParams({
      q: " milk ",
      filters: { status: "partial" },
      sort: "due_asc",
    });
    assert.deepEqual(params, { q: "milk", status: "partial", sort: "due_asc" });
    assert.equal("page" in params, false);
    assert.equal("page_size" in params, false);
  });

  it("requests the next page only while rows remain on the server", () => {
    const pageOf = (page: number, total: number): TransactionPage => ({
      items: [],
      page,
      page_size: 20,
      total,
    });
    assert.equal(nextTransactionPage(pageOf(1, 20)), undefined);
    assert.equal(nextTransactionPage(pageOf(1, 21)), 2);
    assert.equal(nextTransactionPage(pageOf(2, 41)), 3);
    assert.equal(nextTransactionPage(pageOf(3, 41)), undefined);
    assert.equal(nextTransactionPage(pageOf(9, 1000)), 10);
    assert.equal(nextTransactionPage(pageOf(10, 1000)), undefined);
  });

  it("flattens loaded pages and keeps a shifted row once", () => {
    const first = apiTransaction({ id: "a" });
    const second = apiTransaction({ id: "b" });
    const repeated = apiTransaction({ id: "a" });
    const rows = transactionRowsFromPages([
      { page: 1, page_size: 20, total: 3, items: [first, second] },
      { page: 2, page_size: 20, total: 3, items: [repeated] },
    ]);
    assert.deepEqual(
      rows.map((row) => row.id),
      ["a", "b"],
    );
    assert.deepEqual(transactionRowsFromPages(undefined), []);
  });
});

describe("transaction list values", () => {
  it("narrows every generated sort and status value", () => {
    for (const sort of TRANSACTION_SORT_KEYS) {
      assert.equal(toTransactionSortKey(sort), sort);
    }
    for (const status of TRANSACTION_STATUS_KEYS) {
      assert.equal(toTransactionStatusFilter(status), status);
    }
    assert.equal(toTransactionSortKey("amountHigh"), "newest");
    assert.equal(toTransactionStatusFilter("void"), "all");
  });

  it("maps the restored chips to the server sort params", () => {
    const cases = [
      ["amount_desc", "amount_desc"],
      ["amount_asc", "amount_asc"],
      ["remaining_desc", "remaining_desc"],
      ["due_asc", "due_asc"],
    ] as const;
    for (const [chip, serverSort] of cases) {
      const query = transactionListQueryFromSearch(
        `?sort=${chip}&status=overdue`,
      );
      assert.deepEqual(
        { ...transactionListParams(query) },
        { page: 1, page_size: 20, status: "overdue", sort: serverSort },
      );
    }
  });

  it("takes the total from the server response", () => {
    const result = transactionsPageToResult({
      page: 1,
      page_size: 20,
      total: 57,
      items: [apiTransaction()],
    });
    assert.equal(result.total, 57);
    assert.equal(result.items.length, 1);
    assert.equal(result.items[0]?.id, "transaction-1");
  });
});

describe("transactionListStatus", () => {
  const settled = {
    isError: false,
    hasData: true,
    isPlaceholderData: false,
    categoryReady: true,
  };

  it("is ready while a next page or a background refetch runs", () => {
    // Data present, not a placeholder: fetching state is not an input.
    assert.equal(transactionListStatus(settled), "ready");
  });

  it("is loading with no data for the current query", () => {
    assert.equal(
      transactionListStatus({ ...settled, hasData: false }),
      "loading",
    );
  });

  it("is loading while the rows are the previous filter's placeholder", () => {
    assert.equal(
      transactionListStatus({ ...settled, isPlaceholderData: true }),
      "loading",
    );
  });

  it("is loading until the category slug resolves", () => {
    assert.equal(
      transactionListStatus({ ...settled, categoryReady: false }),
      "loading",
    );
  });

  it("is error whenever the query failed, even with data", () => {
    assert.equal(transactionListStatus({ ...settled, isError: true }), "error");
  });
});

describe("M1 entries filters and URL state", () => {
  it("parses type and has_receipt from URL search and serializes them cleanly", () => {
    const query = transactionListQueryFromSearch(
      "?type=transfer&has_receipt=false&status=unpaid",
    );
    assert.equal(query.filters.type, "transfer");
    assert.equal(query.filters.has_receipt, "false");
    const params = transactionListParams(query);
    assert.equal((params as Record<string, unknown>).type, "transfer");
    assert.equal((params as Record<string, unknown>).has_receipt, false);

    const serialized = transactionListSearch(query).toString();
    assert.ok(serialized.includes("type=transfer"));
    assert.ok(serialized.includes("has_receipt=false"));
  });

  it("drops invalid type and has_receipt values from URL search", () => {
    const query = transactionListQueryFromSearch(
      "?type=bogus&has_receipt=maybe",
    );
    assert.equal(query.filters.type, undefined);
    assert.equal(query.filters.has_receipt, undefined);
  });
});

describe("buildCreateEntryBody", () => {
  it("builds a JSON EntryCreate payload when no attachment is present", () => {
    const body = buildCreateEntryBody({
      type: "out",
      categoryId: "cat-out",
      amount: "450000",
      title: "  Lunch  ",
      occurredAt: "2026-12-03T10:00:00.000Z",
      moneyAccountId: "acc-1",
      notes: "   ",
      payment: {
        moneyAccountId: "acc-1",
        method: "cash",
        amount: "450000",
        paidAt: "2026-12-03T10:00:00.000Z",
      },
    });
    assert.equal("file" in body, false);
    assert.equal("kind" in body, false);
    assert.equal("caption" in body, false);
    assert.deepEqual(body, {
      type: "out",
      category_id: "cat-out",
      amount: "450000",
      title: "Lunch",
      occurred_at: "2026-12-03T10:00:00.000Z",
      money_account_id: "acc-1",
      payment: {
        money_account_id: "acc-1",
        method: "cash",
        amount: "450000",
        paid_at: "2026-12-03T10:00:00.000Z",
      },
    });
  });

  it("builds a multipart EntryCreateMultipartInput payload when a file is attached", () => {
    const file = new File(["%PDF-1.7\ninvoice"], "deposit.pdf", {
      type: "application/pdf",
    });
    const body = buildCreateEntryBody({
      type: "in",
      categoryId: "cat-in",
      amount: "25000",
      title: "Deposit slip",
      occurredAt: "2026-12-03T10:00:00.000Z",
      siteId: "site-1",
      payment: {
        moneyAccountId: "acc-1",
        method: "cash",
        amount: "25000",
        paidAt: "2026-12-03T10:00:00.000Z",
      },
      attachment: {
        file,
        kind: "receipt",
        caption: "  Bank slip  ",
      },
    });
    assert.ok("file" in body);
    assert.equal(body.type, "in");
    assert.equal(body.category_id, "cat-in");
    assert.equal(body.amount, "25000");
    assert.equal(body.title, "Deposit slip");
    assert.equal(body.site_id, "site-1");
    assert.equal(body.file, file);
    assert.equal(body.kind, "receipt");
    assert.equal(body.caption, "Bank slip");
    assert.equal(
      body.payment,
      JSON.stringify({
        money_account_id: "acc-1",
        method: "cash",
        amount: "25000",
        paid_at: "2026-12-03T10:00:00.000Z",
      }),
    );
  });
});
