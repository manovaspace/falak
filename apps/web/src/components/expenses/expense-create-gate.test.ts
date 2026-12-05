import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { canWriteEntries } from "../../lib/entry-rules";

// Source-level checks: ExpensesPage renders through client hooks, so the gate
// on its add action is asserted on the source, as the other page tests do.
const page = fs.readFileSync(
  path.resolve(__dirname, "../ExpensesPage.tsx"),
  "utf-8",
);

describe("new-expense buttons are gated by the finance write permission", () => {
  it("derives canCreate from canWriteEntries (finance.entries.write or .own)", () => {
    assert.ok(
      /const canCreate = canWriteEntries\(permissions\);/.test(page),
      "canCreate must come from canWriteEntries",
    );
    assert.equal(
      page.includes("canOpenEntryCreate"),
      false,
      "a transfer-only grant must not open the purchase wizard from this page",
    );
  });

  it("passes the add action, which drives the header and floating button, only when canCreate", () => {
    assert.match(
      page,
      /addAction=\{\s*canCreate\s*\?\s*\{/,
      "addAction must be behind canCreate",
    );
  });

  it("the write permission alone grants purchase creation, transfers alone do not", () => {
    assert.equal(canWriteEntries(new Set()), false);
    assert.equal(canWriteEntries(new Set(["finance.transfers.record"])), false);
    assert.equal(canWriteEntries(new Set(["finance.entries.write"])), true);
    assert.equal(canWriteEntries(new Set(["finance.entries.write.own"])), true);
  });
});
