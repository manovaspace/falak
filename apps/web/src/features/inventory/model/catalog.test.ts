import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  type CatalogQuery,
  catalogPageQuery,
  smallCatalogRows,
} from "./catalog";

describe("catalogPageQuery", () => {
  it("sends paging, name order and nothing else for a blank search with all statuses", () => {
    const query = catalogPageQuery({
      q: "",
      page: 2,
      status: "all",
      sort: "nameAsc",
    });
    assert.deepEqual(query, {
      page: 2,
      page_size: 20,
      sort: "name_asc",
    } satisfies CatalogQuery);
  });

  it("trims the search and sends it as q", () => {
    const query = catalogPageQuery({
      q: "  روغن ",
      page: 1,
      status: "active",
      sort: "nameDesc",
    });
    assert.equal(query.q, "روغن");
    assert.equal(query.sort, "name_desc");
  });

  it("maps the active and inactive pills to is_active and omits it for all", () => {
    const base = { q: "", page: 1, sort: "nameAsc" as const };
    assert.equal(
      catalogPageQuery({ ...base, status: "active" }).is_active,
      true,
    );
    assert.equal(
      catalogPageQuery({ ...base, status: "inactive" }).is_active,
      false,
    );
    assert.equal(
      "is_active" in catalogPageQuery({ ...base, status: "all" }),
      false,
    );
  });

  it("treats a whitespace-only search as no search", () => {
    const query = catalogPageQuery({
      q: "   ",
      page: 1,
      status: "all",
      sort: "nameAsc",
    });
    assert.equal("q" in query, false);
  });
});

describe("smallCatalogRows", () => {
  const entries = [
    { id: "c2", name: { fa: "نظافت", en: "Cleaning" }, active: true },
    { id: "c1", name: { fa: "پروتئین", en: "Protein" }, active: true },
    { id: "c3", name: { fa: "ملزومات", en: "Supplies" }, active: false },
  ];

  it("keeps only active entries for the active pill, sorted by name", () => {
    const rows = smallCatalogRows(entries, {
      q: "",
      status: "active",
      sort: "nameAsc",
      locale: "en",
    });
    assert.deepEqual(
      rows.map((row) => row.id),
      ["c2", "c1"],
    );
  });

  it("keeps only inactive entries for the inactive pill", () => {
    const rows = smallCatalogRows(entries, {
      q: "",
      status: "inactive",
      sort: "nameAsc",
      locale: "en",
    });
    assert.deepEqual(
      rows.map((row) => row.id),
      ["c3"],
    );
  });

  it("reverses the order for name descending and does not change the input", () => {
    const before = entries.map((entry) => entry.id);
    const rows = smallCatalogRows(entries, {
      q: "",
      status: "all",
      sort: "nameDesc",
      locale: "en",
    });
    // English names descending: Supplies, Protein, Cleaning.
    assert.deepEqual(
      rows.map((row) => row.id),
      ["c3", "c1", "c2"],
    );
    assert.deepEqual(
      entries.map((entry) => entry.id),
      before,
    );
  });

  it("matches the search against the name in the active locale", () => {
    const rows = smallCatalogRows(entries, {
      q: "PROTEIN",
      status: "all",
      sort: "nameAsc",
      locale: "en",
    });
    assert.deepEqual(
      rows.map((row) => row.id),
      ["c1"],
    );
    assert.equal(
      smallCatalogRows(entries, {
        q: "protein",
        status: "all",
        sort: "nameAsc",
        locale: "fa",
      }).length,
      0,
    );
  });
});
