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
});
