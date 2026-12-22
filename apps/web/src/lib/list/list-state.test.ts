import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import {
  clampPage,
  hasActiveFilters,
  hasActiveListQuery,
  listEmptyVariant,
  listSearchParams,
  pageForSizeChange,
  pageFromSearch,
  pageSizeFromSearch,
  pageSizeStorageKey,
  pageSlice,
  parsePage,
  readPageSize,
  readStoredPageSize,
  replaceListSearch,
  resetListPage,
  writePageSize,
} from "./list-state";
import { DEFAULT_PAGE_SIZE } from "./types";

function fakeStorage(): Storage {
  const values = new Map<string, string>();
  return {
    get length() {
      return values.size;
    },
    clear() {
      values.clear();
    },
    getItem(key: string) {
      return values.get(key) ?? null;
    },
    key(index: number) {
      return Array.from(values.keys())[index] ?? null;
    },
    removeItem(key: string) {
      values.delete(key);
    },
    setItem(key: string, value: string) {
      values.set(key, value);
    },
  } satisfies Storage;
}

function install(target: "localStorage" | "window", value: unknown) {
  Object.defineProperty(globalThis, target, {
    value,
    configurable: true,
    writable: true,
  });
}

// The DOM preload defines window and localStorage for every test file, so
// afterEach puts the originals back instead of deleting them.
const ORIGINAL_GLOBALS = {
  localStorage: Object.getOwnPropertyDescriptor(globalThis, "localStorage"),
  window: Object.getOwnPropertyDescriptor(globalThis, "window"),
} as const;

function remove(target: "localStorage" | "window") {
  Reflect.deleteProperty(globalThis, target);
}

function restore(target: "localStorage" | "window") {
  const original = ORIGINAL_GLOBALS[target];
  if (original) Object.defineProperty(globalThis, target, original);
  else remove(target);
}

afterEach(() => {
  restore("localStorage");
  restore("window");
});

describe("parsePage", () => {
  it("accepts positive integers and trims surrounding space", () => {
    assert.equal(parsePage("1"), 1);
    assert.equal(parsePage("3"), 3);
    assert.equal(parsePage(" 42 "), 42);
  });

  it("falls back to page 1 for missing, legacy or malformed values", () => {
    assert.equal(parsePage(null), 1);
    assert.equal(parsePage(""), 1);
    assert.equal(parsePage("0"), 1);
    assert.equal(parsePage("-2"), 1);
    assert.equal(parsePage("2.5"), 1);
    assert.equal(parsePage("abc"), 1);
    assert.equal(parsePage("1e3"), 1);
  });

  it("rejects a page number outside the safe integer range", () => {
    assert.equal(parsePage("999999999999999999999"), 1);
  });
});

describe("clampPage", () => {
  it("keeps a valid page unchanged", () => {
    assert.equal(clampPage(3, 197, 20), 3);
  });

  it("clamps below 1 and above the last page", () => {
    assert.equal(clampPage(0, 197, 20), 1);
    assert.equal(clampPage(-5, 197, 20), 1);
    assert.equal(clampPage(11, 197, 20), 10);
    assert.equal(clampPage(10, 197, 20), 10);
  });

  it("treats empty and negative totals as page 1", () => {
    assert.equal(clampPage(5, 0, 20), 1);
    assert.equal(clampPage(5, -10, 20), 1);
  });

  it("handles a non-finite page", () => {
    assert.equal(clampPage(Number.NaN, 197, 20), 1);
    assert.equal(clampPage(Number.POSITIVE_INFINITY, 197, 20), 10);
  });
});

describe("pageForSizeChange", () => {
  it("keeps the first visible item visible when growing the page", () => {
    assert.equal(pageForSizeChange(2, 10, 20), 1);
    assert.equal(pageForSizeChange(3, 10, 20), 2);
    assert.equal(pageForSizeChange(10, 10, 20), 5);
  });

  it("keeps the first visible item visible when shrinking the page", () => {
    assert.equal(pageForSizeChange(2, 20, 10), 3);
    assert.equal(pageForSizeChange(5, 20, 10), 9);
  });

  it("stays on page 1 from page 1", () => {
    assert.equal(pageForSizeChange(1, 10, 20), 1);
    assert.equal(pageForSizeChange(1, 20, 10), 1);
  });

  it("handles non-finite pages and pages below 1", () => {
    assert.equal(pageForSizeChange(Number.NaN, 10, 20), 1);
    assert.equal(pageForSizeChange(0, 10, 20), 1);
  });
});

describe("pageSlice", () => {
  it("reports a full first page", () => {
    assert.deepEqual(pageSlice(1, 20, 197), {
      from: 1,
      to: 20,
      lastPage: 10,
    });
  });

  it("reports a partial last page", () => {
    assert.deepEqual(pageSlice(10, 20, 197), {
      from: 181,
      to: 197,
      lastPage: 10,
    });
  });

  it("clamps a page beyond the last page", () => {
    assert.deepEqual(pageSlice(99, 20, 197), {
      from: 181,
      to: 197,
      lastPage: 10,
    });
  });

  it("returns an empty window for an empty dataset", () => {
    assert.deepEqual(pageSlice(1, 20, 0), { from: 0, to: 0, lastPage: 1 });
    assert.deepEqual(pageSlice(4, 10, 0), { from: 0, to: 0, lastPage: 1 });
  });

  it("handles a dataset smaller than one page", () => {
    assert.deepEqual(pageSlice(1, 20, 5), { from: 1, to: 5, lastPage: 1 });
  });

  it("respects a size of 10", () => {
    assert.deepEqual(pageSlice(20, 10, 197), {
      from: 191,
      to: 197,
      lastPage: 20,
    });
  });
});

describe("page size storage", () => {
  const key = "inventory.items";

  it("round-trips an allowed size", () => {
    install("localStorage", fakeStorage());
    writePageSize(key, 10);
    assert.equal(readPageSize(key), 10);
    assert.equal(readStoredPageSize(key), 10);
    writePageSize(key, 20);
    assert.equal(readPageSize(key), 20);
  });

  it("uses a namespaced storage key", () => {
    install("localStorage", fakeStorage());
    writePageSize(key, 10);
    assert.equal(
      globalThis.localStorage.getItem(pageSizeStorageKey(key)),
      "10",
    );
    assert.notEqual(
      globalThis.localStorage.getItem(pageSizeStorageKey("transactions")),
      "10",
    );
  });

  it("defaults to 20 when nothing is stored", () => {
    install("localStorage", fakeStorage());
    assert.equal(readStoredPageSize(key), null);
    assert.equal(readPageSize(key), DEFAULT_PAGE_SIZE);
    assert.equal(readPageSize("transactions"), 20);
  });

  it("clamps a malformed stored value to the default", () => {
    const storage = fakeStorage();
    storage.setItem(pageSizeStorageKey(key), "1000");
    install("localStorage", storage);
    assert.equal(readPageSize(key), 20);
    assert.equal(readStoredPageSize(key), 20);
  });

  it("survives missing or throwing storage", () => {
    assert.equal(readPageSize(key), 20);
    assert.equal(readStoredPageSize(key), null);
    assert.doesNotThrow(() => writePageSize(key, 10));

    install("localStorage", {
      getItem() {
        throw new Error("blocked");
      },
      setItem() {
        throw new Error("blocked");
      },
    });
    assert.equal(readPageSize(key), 20);
    assert.equal(readStoredPageSize(key), null);
    assert.doesNotThrow(() => writePageSize(key, 10));
  });
});

describe("list search params", () => {
  it("implies page 1 and the default size", () => {
    assert.equal(listSearchParams({ page: 1, size: 20 }).toString(), "");
  });

  it("writes explicit page and size only when needed", () => {
    assert.equal(listSearchParams({ page: 3, size: 20 }).toString(), "page=3");
    assert.equal(listSearchParams({ page: 1, size: 10 }).toString(), "size=10");
    assert.equal(
      listSearchParams({ page: 2, size: 10 }).toString(),
      "page=2&size=10",
    );
  });

  it("clamps an invalid page to 1", () => {
    assert.equal(listSearchParams({ page: 0, size: 20 }).toString(), "");
    assert.equal(
      listSearchParams({ page: Number.NaN, size: 10 }).toString(),
      "size=10",
    );
  });

  it("reads page and size back from a search string", () => {
    assert.equal(pageFromSearch("?page=4&size=10"), 4);
    assert.equal(pageFromSearch("?page=0"), 1);
    assert.equal(pageSizeFromSearch("?size=10"), 10);
    assert.equal(pageSizeFromSearch("?size=99"), 20);
  });

  it("drops page on filter, search and sort changes but keeps size", () => {
    const current = new URLSearchParams("page=4&size=10&q=tomato&sort=stock");
    const next = resetListPage(current);
    assert.equal(next.get("page"), null);
    assert.equal(next.get("size"), "10");
    assert.equal(next.get("q"), "tomato");
    assert.equal(next.get("sort"), "stock");
    assert.equal(current.get("page"), "4");
  });
});

describe("replaceListSearch", () => {
  it("replaces history instead of pushing and keeps the origin and path", () => {
    let replaced = "";
    install("window", {
      location: { href: "https://ops.example.test/lists?page=9" },
      history: {
        state: null,
        replaceState(_state: unknown, _title: string, url: URL) {
          replaced = url.toString();
        },
      },
    });

    replaceListSearch(new URLSearchParams({ page: "2", size: "10" }));

    assert.equal(replaced, "https://ops.example.test/lists?page=2&size=10");
  });

  it("is a no-op without a window", () => {
    remove("window");
    try {
      assert.doesNotThrow(() => replaceListSearch(new URLSearchParams()));
    } finally {
      restore("window");
    }
  });
});

describe("active filters and empty variants", () => {
  it("detects blank, null and non-empty filters", () => {
    assert.equal(hasActiveFilters({}), false);
    assert.equal(hasActiveFilters({ q: "  ", category: null }), false);
    assert.equal(hasActiveFilters({ category: [] }), false);
    assert.equal(hasActiveFilters({ q: "tomato" }), true);
    assert.equal(hasActiveFilters({ category: ["fresh"] }), true);
  });

  it("treats search and filters as an active query", () => {
    assert.equal(hasActiveListQuery({ q: "", filters: {} }), false);
    assert.equal(hasActiveListQuery({ q: "oil", filters: {} }), true);
    assert.equal(
      hasActiveListQuery({ q: "", filters: { active: "yes" } }),
      true,
    );
  });

  it("distinguishes none, noMatch and pageEmpty", () => {
    assert.equal(
      listEmptyVariant({ total: 0, itemCount: 0, hasQuery: false }),
      "none",
    );
    assert.equal(
      listEmptyVariant({ total: 0, itemCount: 0, hasQuery: true }),
      "noMatch",
    );
    assert.equal(
      listEmptyVariant({ total: 197, itemCount: 0, hasQuery: false }),
      "pageEmpty",
    );
    assert.equal(
      listEmptyVariant({ total: 197, itemCount: 20, hasQuery: true }),
      null,
    );
  });
});
