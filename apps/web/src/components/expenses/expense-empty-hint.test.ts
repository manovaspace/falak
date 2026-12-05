import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

const page = fs.readFileSync(
  path.resolve(__dirname, "../ExpensesPage.tsx"),
  "utf-8",
);
const empty = fs.readFileSync(
  path.resolve(__dirname, "ExpenseListEmpty.tsx"),
  "utf-8",
);

describe("empty expense list hint respects write permission", () => {
  it("passes canCreate into useExpenseEmptyStates", () => {
    assert.match(
      page,
      /useExpenseEmptyStates\(\s*expensesQuery\.clearFilters,\s*list\.refetch,\s*canCreate,\s*\)/,
      "empty-state hint must know whether the caller can write",
    );
  });

  it("shows the write hint only when canWrite is true", () => {
    assert.match(
      empty,
      /canWrite \? \(\s*<p[^>]*>\s*\{t\("noExpensesHint"\)\}/,
      "write hint must sit behind canWrite",
    );
    assert.match(
      empty,
      /t\("noExpensesHintReadOnly"\)/,
      "read-only callers get a neutral hint",
    );
  });
});
