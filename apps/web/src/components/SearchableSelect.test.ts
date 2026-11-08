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

  it("always uses the searchable Popover, whatever the option count", () => {
    assert.ok(
      !content.includes("threshold"),
      "Must not branch on an option-count threshold",
    );
    assert.ok(
      content.includes("PopoverContent"),
      "Must render the searchable PopoverContent for every option count",
    );
  });

  it("includes search input for filtering", () => {
    assert.ok(
      content.includes("SearchInput") || content.includes("<input"),
      "Must include search input inside searchable popover",
    );
  });

  it("declares the 36px search-field height once", () => {
    assert.equal(
      (content.match(/!h-9/g) ?? []).length,
      1,
      "Only one 36px override may exist in the component",
    );
    assert.ok(
      content.includes("COMPACT_SEARCH_FIELD"),
      "The override is a named constant in this file",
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
