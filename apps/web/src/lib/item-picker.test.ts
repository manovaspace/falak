import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  addAllMatching,
  matchesItemQuery,
  toggleSelection,
} from "./item-picker";

describe("item picker", () => {
  it("matches English names case-insensitively", () => {
    const item = { name: { en: "Tomato Paste", fa: "رب گوجه" } };
    assert.equal(matchesItemQuery(item, "tomato", "en"), true);
    assert.equal(matchesItemQuery(item, "PASTE", "en"), true);
    assert.equal(matchesItemQuery(item, "oil", "en"), false);
  });

  it("matches Persian names typed with Arabic yeh and kaf", () => {
    const item = { name: { en: "Yogurt", fa: "ماست پاک" } };
    assert.equal(matchesItemQuery(item, "پاك", "fa"), true);
    assert.equal(matchesItemQuery(item, "ماست", "fa"), true);
  });

  it("toggles an id without mutating the input", () => {
    const selected = ["a"];
    assert.deepEqual(toggleSelection(selected, "b"), ["a", "b"]);
    assert.deepEqual(toggleSelection(selected, "a"), []);
    assert.deepEqual(selected, ["a"]);
  });

  it("keeps selections hidden by search and does not duplicate ids", () => {
    assert.deepEqual(addAllMatching(["x"], ["a", "b"]), ["x", "a", "b"]);
    assert.deepEqual(addAllMatching(["x", "a"], ["a", "b"]), ["x", "a", "b"]);
  });
});
