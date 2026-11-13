import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string) {
  return fs.readFileSync(path.resolve(__dirname, relPath), "utf-8");
}

describe("ReceiptDetailDialog redesign", () => {
  const source = read("./ReceiptDetailDialog.tsx");

  it("uses responsive container: mobile full-viewport sheet and desktop centered modal", () => {
    assert.ok(
      source.includes("max-md:fixed max-md:inset-0"),
      "must be full viewport on mobile",
    );
    assert.ok(
      source.includes("md:max-w-lg"),
      "must be max-w-lg centered dialog on desktop",
    );
  });

  it("keeps footer actions pinned outside the scroll container", () => {
    const scrollContainerIdx = source.indexOf("flex-1 overflow-y-auto");
    const footerIdx = source.indexOf("border-t border-border bg-card");
    assert.ok(scrollContainerIdx !== -1, "must have scrollable body");
    assert.ok(footerIdx !== -1, "must have pinned footer");
    assert.ok(
      scrollContainerIdx < footerIdx,
      "footer must come after and outside the scrolling body",
    );
    assert.ok(
      source.includes("safe-area-inset-bottom"),
      "footer must respect safe-area insets",
    );
  });

  it("uses compact document preview tile with view and download actions", () => {
    assert.ok(
      source.includes("viewFullImage"),
      "must provide view full image action",
    );
    assert.ok(
      source.includes("downloadImage"),
      "must provide download image action",
    );
    assert.ok(
      source.includes("receiptNoPhoto"),
      "must render clean empty state when no photo attached",
    );
  });

  it("uses compact financial summary card with side-by-side paid and remaining", () => {
    assert.ok(
      source.includes('variant="compact"'),
      "must render compact progress bar",
    );
    assert.ok(
      source.includes("grid-cols-2 gap-2"),
      "must display paid and remaining side by side in a 2-col grid",
    );
  });

  it("preserves focus management and accessible dialog title", () => {
    assert.ok(
      source.includes('id="receipt-detail-title"'),
      "must preserve dialog title id",
    );
    assert.ok(
      source.includes("detailTitleRef.current?.focus()"),
      "must focus title on open",
    );
    assert.ok(
      source.includes("onClosed()"),
      "must trigger onClosed for row focus restoration",
    );
  });
});
