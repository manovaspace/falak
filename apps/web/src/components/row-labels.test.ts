import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

const read = (relative: string) =>
  fs.readFileSync(path.resolve(__dirname, relative), "utf8");

describe("list rows name themselves from their visible text", () => {
  it("does not label item and location rows with a summary that differs from the row", () => {
    for (const file of [
      "../features/inventory/ItemList.tsx",
      "../features/inventory/LocationList.tsx",
    ]) {
      assert.equal(
        read(file).includes("aria-label={`"),
        false,
        `${file} must not set a label that differs from its visible text`,
      );
    }
  });

  it("does not label expense rows with a summary that differs from the row", () => {
    const row = read("../features/finance/expenses/ExpenseRow.tsx");
    assert.equal(row.includes("aria-label={label}"), false);
  });
});

describe("expense list markup", () => {
  it("loads the list as ExpenseRow placeholders, not a table", () => {
    const directory = read("../features/finance/expenses/ExpenseDirectory.tsx");
    assert.ok(
      !directory.includes("<table") &&
        !directory.includes("<TableRowsSkeleton"),
      "the expense list is a flush RowList at every width, so no table skeleton",
    );
    assert.ok(
      directory.includes("<ExpenseRowsSkeleton"),
      "the loading state must be the ExpenseRow placeholder",
    );
  });
});
