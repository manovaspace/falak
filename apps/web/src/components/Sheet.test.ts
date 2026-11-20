import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("Sheet modal semantics and focus lifecycle", () => {
  const sheetPath = path.resolve(__dirname, "./Sheet.tsx");
  const content = fs.readFileSync(sheetPath, "utf-8");

  it("marks every sheet variant as modal", () => {
    const matches = content.match(/aria-modal="true"/g) ?? [];
    assert.equal(
      matches.length,
      3,
      "Drawer, bottom/full and centred sheet variants must each set aria-modal",
    );
  });

  it("remembers focus on open and restores it when the top layer closes", () => {
    assert.ok(
      content.includes("onOpenAutoFocus"),
      "Sheet must capture the previously focused element on open",
    );
    assert.ok(
      content.includes("onCloseAutoFocus"),
      "Sheet must restore focus when it closes",
    );
    assert.ok(
      content.includes("restoreFocusRef") &&
        content.includes("restoreFocusRef.current = active"),
      "Sheet must keep the previously focused element in a ref",
    );
    assert.ok(
      content.includes("target.focus()") &&
        content.includes("event.preventDefault()"),
      "Sheet must focus the saved element instead of falling back to body",
    );
  });

  it("falls back to the heading when the panel has no focusable control", () => {
    assert.ok(
      content.includes("FOCUSABLE_SELECTOR") &&
        content.includes("headingRef.current?.focus()"),
      "Sheet must focus the heading when the panel is read-only",
    );
    const headings = content.match(/tabIndex=\{-1\}/g) ?? [];
    assert.equal(
      headings.length,
      3,
      "Each sheet heading must be a programmatic focus target",
    );
  });

  it("keeps Escape and overlay close wired through Radix onOpenChange", () => {
    const sheetRoots =
      content.match(
        /<SheetRoot open=\{open\} onOpenChange=\{onOpenChange\}>/g,
      ) ?? [];
    const dialogRoots =
      content.match(/<Dialog open=\{open\} onOpenChange=\{onOpenChange\}>/g) ??
      [];
    assert.equal(
      sheetRoots.length + dialogRoots.length,
      3,
      "All sheet variants must delegate Escape and outside clicks to Radix",
    );
  });

  it("slides drawer from the logical trailing edge (left in Persian, right in LTR)", () => {
    assert.ok(
      content.includes('side={locale === "fa" ? "left" : "right"}'),
      "Drawer variant must slide in from left in Persian RTL and right in LTR",
    );
  });

  it("declares the onBack, actions and focusKey props", () => {
    assert.ok(
      content.includes("onBack?: () => void") &&
        content.includes("actions?: ReactNode") &&
        content.includes("focusKey?: string | number"),
      "ResponsiveSheetProps must declare onBack, actions and focusKey as optional",
    );
  });

  it('renders a back IconButton labelled with t("back") in the full header', () => {
    assert.ok(
      content.includes('icon="back"') &&
        content.includes('label={t("back")}') &&
        content.includes("onClick={onBack}"),
      "Full sheet must render a back IconButton wired to onBack",
    );
  });

  it("moves focus and resets scroll when focusKey changes while open", () => {
    assert.ok(
      content.includes("useEffect(") &&
        content.includes("focusKeyRef") &&
        content.includes("}, [focusKey, open]);"),
      "Sheet must run a focusKey effect that skips the first run",
    );
    assert.ok(
      content.includes("bodyRef.current?.scrollTo({ top: 0 })"),
      "Sheet must scroll the body to top when focusKey changes",
    );
  });

  it("renders actions in the header row before the close button", () => {
    const actionsIndex = content.indexOf("{actions}");
    const closeIndex = content.indexOf("{closeButton}", actionsIndex);
    assert.ok(
      actionsIndex > 0 &&
        content.includes(
          '<div className="flex items-center gap-1">{actions}</div>',
        ) &&
        closeIndex > actionsIndex,
      "Header must render actions in a gap-1 flex row before the close button",
    );
  });
});
