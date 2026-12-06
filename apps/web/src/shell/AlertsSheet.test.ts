import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

const source = fs.readFileSync(
  path.resolve(__dirname, "./AlertsSheet.tsx"),
  "utf-8",
);

describe("AlertsSheet server-backed list", () => {
  it("reads out-of-stock then low-stock items from the server", () => {
    assert.ok(source.includes('useStockAlertItems("out")'));
    assert.ok(source.includes('useStockAlertItems("low")'));
    assert.equal(source.includes("stockAlerts("), false);
    assert.equal(
      source.includes("store: Store") || source.includes("store={"),
      false,
      "Sheet must not take the store",
    );
  });

  it("pages with the kit infinite-scroll trigger and shows loading and error states", () => {
    assert.ok(source.includes("<InfiniteScrollTrigger"));
    assert.ok(source.includes("<LoadingSpinner"));
    assert.ok(source.includes("<InlineLoadError"));
    assert.ok(source.includes('t("noAlerts")'));
  });

  it("keeps group links to the inventory filter", () => {
    assert.ok(source.includes("onOpenInventory(filter)"));
  });
});
