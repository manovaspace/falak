import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { localizedName } from "./localized-name";

describe("localizedName", () => {
  const entity = { name: { fa: "برنج", en: "Rice" } };

  it("returns the Persian name for fa", () => {
    assert.equal(localizedName(entity, "fa"), "برنج");
  });

  it("returns the English name for en", () => {
    assert.equal(localizedName(entity, "en"), "Rice");
  });
});
