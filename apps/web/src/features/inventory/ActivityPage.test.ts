import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("ActivityPage responsive ledger", () => {
  // The page, its row and card components, and the data and filter hook.
  const pageContent = [
    "./ActivityPage.tsx",
    "./activity/ActivityRow.tsx",
    "./activity/use-activity-page.ts",
  ]
    .map((file) => fs.readFileSync(path.resolve(__dirname, file), "utf-8"))
    .join("\n");
  const tablePath = path.resolve(
    __dirname,
    "../../components/AdaptiveEntityTable.tsx",
  );
  const tableContent = fs.readFileSync(tablePath, "utf-8");

  it("renders one card per operation below lg and the table above", () => {
    assert.ok(
      pageContent.includes("ActivityCard"),
      "ActivityPage must render the operation card below lg",
    );
    assert.ok(
      pageContent.includes('<div className="activity-list">'),
      "Cards must reuse the existing activity list container",
    );
    assert.ok(
      pageContent.includes("AdaptiveEntityTable"),
      "The ledger must switch through the lg-aware table wrapper",
    );
    assert.ok(
      tableContent.includes('<div className="lg:hidden">') &&
        tableContent.includes('<div className="hidden lg:block">'),
      "Cards must show below lg and the table from lg up",
    );
    assert.equal(
      pageContent.includes("md:hidden"),
      false,
      "Activity must not fall back to the shared md breakpoint",
    );
  });

  it("keeps grouping, row activation and the load-more footer", () => {
    assert.ok(
      pageContent.includes("items.map((tx) =>") &&
        pageContent.includes("onOpen={() => onOpenTransaction(tx.id)}"),
      "Each batch must stay one activatable card",
    );
    assert.ok(
      pageContent.includes('mode="load-more"') &&
        pageContent.includes("onLoadMore={loadMore}"),
      "The load-more footer must stay outside the breakpoint switch",
    );
    assert.ok(
      pageContent.includes("<Button") &&
        !pageContent.includes('role="button"') &&
        !pageContent.includes("rowKeyActivates(event)"),
      "Table rows keep keyboard activation through a button action, not a role on the row",
    );
  });

  it("reports a failed ledger with the plain placeholder, never a zero count", () => {
    assert.match(
      pageContent,
      /status === "ready"\s*\?\s*t\("searchOperationsCount"\)/,
      "The count is only shown in the search placeholder once the ledger is ready",
    );
    assert.ok(
      !pageContent.includes("resultMeta"),
      "No count line above the toolbar",
    );
    assert.equal(
      (pageContent.match(/localizeDigits\(String\(operationTotal\)\)/g) ?? [])
        .length,
      1,
      "The count must be built once, behind the ready guard",
    );
  });

  it("renders through AppListPage, not the old list shell or toolbar", () => {
    assert.ok(
      pageContent.includes("<AppListPage"),
      "ActivityPage must render through AppListPage",
    );
    assert.doesNotMatch(
      pageContent,
      /<ListPage\b|<ListToolbar\b|variant="framed"/,
      "ActivityPage must not use the old shell, its toolbar or the framed variant prop",
    );
  });
});
