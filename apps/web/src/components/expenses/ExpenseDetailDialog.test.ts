import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string) {
  return fs.readFileSync(path.resolve(__dirname, relPath), "utf-8");
}

describe("ExpenseDetailDialog redesign", () => {
  const dialog = read("./ExpenseDetailDialog.tsx");
  const view = read("./ExpenseDetailView.tsx");

  it("uses responsive container: mobile full-viewport sheet and desktop centered modal", () => {
    assert.ok(
      dialog.includes("max-md:fixed max-md:inset-0"),
      "must be full viewport on mobile",
    );
    assert.ok(
      dialog.includes("md:max-w-lg"),
      "must be max-w-lg centered dialog on desktop",
    );
  });

  it("keeps footer actions pinned outside the scroll container", () => {
    const scrollContainerIdx = view.indexOf("flex-1 overflow-y-auto");
    const footerIdx = view.indexOf("border-t border-border bg-card");
    assert.ok(scrollContainerIdx !== -1, "must have scrollable body");
    assert.ok(footerIdx !== -1, "must have pinned footer");
    assert.ok(
      scrollContainerIdx < footerIdx,
      "footer must come after and outside the scrolling body",
    );
    assert.ok(
      view.includes("safe-area-inset-bottom"),
      "footer must respect safe-area insets",
    );
  });

  it("uses compact document preview tile with view and download actions", () => {
    assert.ok(
      view.includes("viewFullImage"),
      "must provide view full image action",
    );
    assert.ok(
      view.includes("downloadImage"),
      "must provide download image action",
    );
    assert.ok(
      view.includes("expenseNoPhoto"),
      "must render clean empty state when no photo attached",
    );
  });

  it("uses compact financial summary card with side-by-side paid and remaining", () => {
    assert.ok(
      view.includes('variant="compact"'),
      "must render compact progress bar",
    );
    assert.ok(
      view.includes("grid-cols-2 gap-2"),
      "must display paid and remaining side by side in a 2-col grid",
    );
  });

  it("preserves focus management and accessible dialog title", () => {
    assert.ok(
      dialog.includes("<DialogTitle") && !/<DialogTitle[^>]*\sid=/.test(dialog),
      "DialogTitle keeps the generated id so the dialog's aria-labelledby names it",
    );
    assert.ok(
      dialog.includes("titleRef.current?.focus()"),
      "must focus title on open and on every view change",
    );
    assert.ok(
      dialog.includes("onClosed()"),
      "must trigger onClosed for row focus restoration",
    );
  });

  it("keeps the header X as the only close control", () => {
    assert.ok(
      dialog.includes("showCloseButton={false}"),
      "must hide the kit's built-in close button",
    );
    assert.ok(
      !view.includes('icon="close"'),
      "detail view must not add a second close control",
    );
  });
});
