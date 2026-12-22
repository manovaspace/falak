import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  PROVIDER_FILTER_PAGE_SIZE,
  type ProviderFilterRow,
  providerFilterPage,
} from "./transaction-provider-filter";

const rows = (count: number): ProviderFilterRow[] =>
  Array.from({ length: count }, (_, index) => ({
    id: `p-${index + 1}`,
    name: `تأمین ${index + 1}`,
    isActive: true,
  }));

describe("providerFilterPage", () => {
  it("lists active providers and keeps the selected inactive one", () => {
    const list: ProviderFilterRow[] = [
      { id: "a", name: "Alpha", isActive: true },
      { id: "b", name: "Beta", isActive: false },
      { id: "c", name: "Gamma", isActive: false },
    ];
    const page = providerFilterPage({
      rows: list,
      selectedId: "b",
      search: "",
      page: 1,
    });
    assert.deepEqual(
      page.items.map((row) => row.id),
      ["a", "b"],
    );
    assert.equal(page.total, 2);
  });

  it("matches the search with the same normalization as the server", () => {
    const list: ProviderFilterRow[] = [
      { id: "a", name: "بسته‌بندی نوین", isActive: true },
      { id: "b", name: "Acme Packaging", isActive: true },
      { id: "c", name: "تجهیزات آشپزخانه", isActive: true },
    ];
    const persian = providerFilterPage({
      rows: list,
      selectedId: undefined,
      search: "بستهبندي",
      page: 1,
    });
    assert.deepEqual(
      persian.items.map((row) => row.id),
      ["a"],
    );
    const latin = providerFilterPage({
      rows: list,
      selectedId: undefined,
      search: "  ACME ",
      page: 1,
    });
    assert.deepEqual(
      latin.items.map((row) => row.id),
      ["b"],
    );
  });

  it("drops the selected inactive provider from the list when the search misses it", () => {
    const list: ProviderFilterRow[] = [
      { id: "a", name: "Alpha", isActive: true },
      { id: "b", name: "Beta", isActive: false },
    ];
    const page = providerFilterPage({
      rows: list,
      selectedId: "b",
      search: "alp",
      page: 1,
    });
    assert.deepEqual(
      page.items.map((row) => row.id),
      ["a"],
    );
  });

  it("cuts pages of the page size and keeps the total across pages", () => {
    const list = rows(45);
    assert.equal(PROVIDER_FILTER_PAGE_SIZE, 20);

    const first = providerFilterPage({
      rows: list,
      selectedId: undefined,
      search: "",
      page: 1,
    });
    const second = providerFilterPage({
      rows: list,
      selectedId: undefined,
      search: "",
      page: 2,
    });
    const last = providerFilterPage({
      rows: list,
      selectedId: undefined,
      search: "",
      page: 3,
    });

    assert.equal(first.items.length, 20);
    assert.equal(second.items[0]?.id, "p-21");
    assert.equal(second.items.at(-1)?.id, "p-40");
    assert.equal(
      last.items.map((row) => row.id).join(","),
      "p-41,p-42,p-43,p-44,p-45",
    );
    assert.equal(first.pageCount, 3);
    assert.equal(last.total, 45);
  });

  it("clamps a page past the last one to the last page", () => {
    const page = providerFilterPage({
      rows: rows(25),
      selectedId: undefined,
      search: "",
      page: 9,
    });
    assert.equal(page.page, 2);
    assert.equal(page.items.length, 5);
  });

  it("reports one empty page when nothing matches", () => {
    const page = providerFilterPage({
      rows: rows(3),
      selectedId: undefined,
      search: "zzz",
      page: 4,
    });
    assert.deepEqual(page, { items: [], total: 0, page: 1, pageCount: 1 });
  });

  it("takes the page size from the caller when one is given", () => {
    const page = providerFilterPage({
      rows: rows(5),
      selectedId: undefined,
      search: "",
      page: 2,
      pageSize: 2,
    });
    assert.equal(page.pageCount, 3);
    assert.deepEqual(
      page.items.map((row) => row.id),
      ["p-3", "p-4"],
    );
  });
});
