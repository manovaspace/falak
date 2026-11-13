import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string) {
  return fs.readFileSync(path.resolve(__dirname, relPath), "utf-8");
}

describe("B3c: Catalog and people row migration", () => {
  it("CatalogPage renders mobile rows within RowList and Row", () => {
    const source = read("./CatalogPage.tsx");
    assert.ok(
      source.includes('<RowList variant="flush">'),
      "CatalogPage must render RowList with variant flush",
    );
    assert.ok(
      source.includes("<Row") && source.includes("chevron"),
      "CatalogPage must render Row with chevron",
    );
  });

  it("people/staff/page renders mobile rows within RowList and Row", () => {
    const source = read("../app/(ops)/people/staff/page.tsx");
    assert.ok(
      source.includes('<RowList variant="flush">'),
      "people/staff must render RowList with variant flush",
    );
    assert.ok(
      source.includes("<Row") && source.includes("asChild"),
      "people/staff must render Row asChild",
    );
  });

  it("people/payroll/page renders rows within RowList and Row", () => {
    const source = read("../app/(ops)/people/payroll/page.tsx");
    assert.ok(
      source.includes('<RowList variant="flush">') ||
        source.includes("<RowList"),
      "people/payroll must render RowList",
    );
    assert.ok(source.includes("<Row"), "people/payroll must render Row");
  });

  it("inventory/history/items/page renders items within RowList and Row", () => {
    const source = read("../app/(ops)/inventory/history/items/page.tsx");
    assert.ok(
      source.includes("<RowList"),
      "inventory/history/items must render RowList",
    );
    assert.ok(
      source.includes("<Row"),
      "inventory/history/items must render Row",
    );
  });
});
