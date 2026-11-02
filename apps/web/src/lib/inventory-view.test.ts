import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { formatInventoryDate, localized } from "./inventory-view";

const entity = { name: { fa: "انبار اصلی", en: "Main storage" } };

describe("inventory view helpers", () => {
  it("picks the name for the active locale", () => {
    assert.equal(localized(entity, "fa"), "انبار اصلی");
    assert.equal(localized(entity, "en"), "Main storage");
  });

  it("formats a movement date for each locale", () => {
    const date = "2026-11-01T10:30:00.000Z";
    assert.notEqual(formatInventoryDate(date, "fa"), "");
    assert.notEqual(formatInventoryDate(date, "en"), "");
  });
});
