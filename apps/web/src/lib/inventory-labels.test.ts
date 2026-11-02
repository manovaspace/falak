import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { inventoryListLabels, inventoryTotalLabel } from "./inventory-labels";

const t = (key: string) => {
  if (key === "pageOf") return "page {page} of {total}";
  if (key === "showingRange") return "{from}–{to} of {total}";
  return key;
};
const localizeDigits = (value: string) => value;

describe("inventory list labels", () => {
  it("fills the page and range placeholders", () => {
    const labels = inventoryListLabels(t, localizeDigits);
    assert.equal(labels.previous, "paginationPrevious");
    assert.equal(labels.next, "paginationNext");
    assert.equal(labels.loadMore, "showMore");
    assert.equal(labels.page(2, 4), "page 2 of 4");
    assert.equal(labels.showing(21, 40, 120), "21–40 of 120");
  });

  it("formats digits through the injected localizer", () => {
    const labels = inventoryListLabels(t, (value) => `fa:${value}`);
    assert.match(labels.page(2, 4), /fa:2/);
    assert.match(labels.page(2, 4), /fa:4/);
  });
});

describe("inventory total label", () => {
  it("shows a dash when the active tab failed", () => {
    assert.equal(inventoryTotalLabel("items", "error", 12, 3, "fa", t), "—");
  });

  it("shows the real total, including zero", () => {
    assert.match(inventoryTotalLabel("items", "ready", 0, 3, "en", t), /0/);
    assert.match(inventoryTotalLabel("locations", "ready", 4, 3, "en", t), /3/);
  });
});
