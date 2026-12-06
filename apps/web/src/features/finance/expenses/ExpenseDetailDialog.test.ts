import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string) {
  return fs.readFileSync(path.resolve(__dirname, relPath), "utf-8");
}

describe("ExpenseDetailDialog redesign", () => {
  const dialog = read("./ExpenseDetailDialog.tsx");
  // The detail view's markup lives in its own parts; read them as one source.
  const view = [
    "./ExpenseDetailView.tsx",
    "./ExpenseDetailAttachment.tsx",
    "./ExpenseDetailSummary.tsx",
    "./ExpenseDetailMeta.tsx",
    "./ExpenseVoidDialog.tsx",
  ]
    .map((file) => read(file))
    .join("\n");

  it("renders one full-variant ResponsiveSheet instead of the old dialog shell", () => {
    assert.ok(
      dialog.includes("<ResponsiveSheet"),
      "must render the shared ResponsiveSheet",
    );
    assert.ok(
      dialog.includes('variant="full"'),
      "must use the full sheet variant on every width",
    );
    assert.ok(
      !dialog.includes("<DialogContent"),
      "must not render the old DialogContent shell",
    );
    assert.ok(
      !dialog.includes("max-md:"),
      "must not carry the custom max-md: responsive classes",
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

  it("hands focus to the sheet heading on every view change", () => {
    assert.ok(
      dialog.includes("focusKey={viewKey}"),
      "must pass the view name as focusKey so the sheet moves focus to its heading",
    );
    assert.ok(
      dialog.includes("title={title}"),
      "must pass the per-view title to the sheet heading",
    );
    assert.ok(
      !dialog.includes("onClosed"),
      "must not use the onClosed prop; the sheet restores focus to the opening row",
    );
  });

  it("keeps the header X as the only close control", () => {
    assert.ok(
      !dialog.includes('icon="close"'),
      "dialog must not add its own close control; the sheet renders the header X",
    );
    assert.ok(
      !view.includes('icon="close"'),
      "detail view must not add a second close control",
    );
  });
});
