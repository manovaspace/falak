import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { Item as ApiItem } from "@falak/core/api/generated";
import type { InventoryTransaction } from "../../../lib/store";
import {
  itemPickerQuery,
  NAME_PLACEHOLDER_CLASS,
  nextPickerPage,
  PICKER_PAGE_SIZE,
  transactionNameRefs,
  uniqueItems,
  withSelectedOption,
} from "./activity-lookups";

function apiItem(id: string, name = id): ApiItem {
  return {
    id,
    name_fa: name,
    name_en: name,
    category_id: "cat-1",
    unit: "kg",
    storage_requirement: "ambient",
    glyph: "",
    color: "sage",
    is_active: true,
    min_threshold: 0,
  } as unknown as ApiItem;
}

const transactions: InventoryTransaction[] = [
  {
    id: "batch-1",
    type: "transfer",
    userId: "user-1",
    createdAt: "2026-10-28T10:00:00.000Z",
    lines: [
      { itemId: "item-1", quantity: 2, from: "loc-1", to: "loc-2" },
      { itemId: "item-2", quantity: 1, from: "loc-1" },
    ],
  },
  {
    id: "batch-2",
    type: "waste",
    userId: "user-1",
    createdAt: "2026-10-28T11:00:00.000Z",
    lines: [{ itemId: "item-1", quantity: 1, from: "loc-3" }],
  },
];

describe("itemPickerQuery", () => {
  it("sends one page of name-sorted items", () => {
    assert.deepEqual(itemPickerQuery({ q: "", page: 2 }), {
      page: 2,
      page_size: PICKER_PAGE_SIZE,
      sort: "name_asc",
    });
  });

  it("trims the search and omits it when blank", () => {
    assert.equal(itemPickerQuery({ q: "  شیر  ", page: 1 }).q, "شیر");
    assert.equal("q" in itemPickerQuery({ q: "   ", page: 1 }), false);
  });

  it("sends the category only when one is chosen", () => {
    assert.equal(
      itemPickerQuery({ q: "", categoryId: "cat-1", page: 1 }).category_id,
      "cat-1",
    );
    assert.equal(
      "category_id" in itemPickerQuery({ q: "", categoryId: "all", page: 1 }),
      false,
    );
    assert.equal("category_id" in itemPickerQuery({ q: "", page: 1 }), false);
  });
});

describe("nextPickerPage", () => {
  it("asks for the next page while loaded rows are short of the total", () => {
    const first = { items: new Array(20).fill(0), total: 45 };
    assert.equal(nextPickerPage(first, [first]), 2);
    const second = { items: new Array(20).fill(0), total: 45 };
    assert.equal(nextPickerPage(second, [first, second]), 3);
  });

  it("stops once every matching row is loaded", () => {
    const last = { items: new Array(5).fill(0), total: 45 };
    const pages = [
      { items: new Array(20).fill(0) },
      { items: new Array(20).fill(0) },
      last,
    ];
    assert.equal(nextPickerPage(last, pages), undefined);
  });

  it("stops on an empty page even when the total says more", () => {
    const empty = { items: [], total: 45 };
    assert.equal(nextPickerPage(empty, [{ items: [1] }, empty]), undefined);
  });
});

describe("withSelectedOption", () => {
  const options = [
    { value: "a", label: "A" },
    { value: "b", label: "B" },
  ];

  it("keeps a selected value that the page does not carry, labelled", () => {
    assert.deepEqual(withSelectedOption(options, "z", "Zed"), [
      { value: "z", label: "Zed" },
      { value: "a", label: "A" },
      { value: "b", label: "B" },
    ]);
  });

  it("adds nothing when the selection is on the page, all, or empty", () => {
    assert.deepEqual(withSelectedOption(options, "b", "B"), options);
    assert.deepEqual(withSelectedOption(options, "all", "All"), options);
    assert.deepEqual(withSelectedOption(options, undefined, "x"), options);
  });
});

describe("transactionNameRefs", () => {
  it("collects every item and location id the lines reference", () => {
    const refs = transactionNameRefs(transactions);
    assert.deepEqual([...new Set(refs.itemIds)].sort(), ["item-1", "item-2"]);
    assert.deepEqual([...new Set(refs.locationIds)].filter(Boolean).sort(), [
      "loc-1",
      "loc-2",
      "loc-3",
    ]);
  });

  it("returns empty lists for no transactions", () => {
    assert.deepEqual(transactionNameRefs([]), {
      itemIds: [],
      locationIds: [],
    });
  });
});

describe("uniqueItems", () => {
  it("keeps the first copy of a row that shifts across pages", () => {
    const rows = uniqueItems([
      { items: [apiItem("a", "Milk"), apiItem("b", "Rice")] },
      { items: [apiItem("b", "Rice"), apiItem("c", "Tea")] },
    ]);
    assert.deepEqual(
      rows.map((row) => row.id),
      ["a", "b", "c"],
    );
    assert.equal(rows[0]?.name.en, "Milk");
  });

  it("is empty before any page is loaded", () => {
    assert.deepEqual(uniqueItems(undefined), []);
  });
});

describe("placeholder", () => {
  it("defines inline sizing for skeleton placeholders", () => {
    assert.match(NAME_PLACEHOLDER_CLASS, /\binline-block\b/);
    assert.match(NAME_PLACEHOLDER_CLASS, /\bh-3\b/);
  });
});
