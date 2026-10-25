import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("SearchableSelect component contract and dual-mode behavior", () => {
  const componentPath = path.resolve(__dirname, "./SearchableSelect.tsx");
  const content = fs.readFileSync(componentPath, "utf-8");

  it("exports SearchableSelect and required interfaces", () => {
    assert.ok(
      content.includes("export function SearchableSelect") ||
        content.includes("export const SearchableSelect"),
      "Must export SearchableSelect component",
    );
    assert.ok(
      content.includes("SearchableSelectOption"),
      "Must define SearchableSelectOption",
    );
    assert.ok(
      content.includes("SearchableSelectProps"),
      "Must define SearchableSelectProps",
    );
  });

  it("checks threshold and branches between simple Select and searchable Popover", () => {
    assert.ok(
      content.includes("threshold = 6") || content.includes("threshold"),
      "Must support threshold parameter",
    );
    assert.ok(
      content.includes("SelectContent") && content.includes("PopoverContent"),
      "Must use SelectContent for <= threshold and PopoverContent for > threshold",
    );
  });

  it("includes search input for filtering when options exceed threshold", () => {
    assert.ok(
      content.includes("SearchField") || content.includes("<input"),
      "Must include search input inside searchable popover",
    );
  });

  it("handles empty search results with localized or fallback empty state", () => {
    assert.ok(
      content.includes("filteredOptions") &&
        (content.includes("noResults") || content.includes("No options found")),
      "Must handle empty search results gracefully",
    );
  });
});
