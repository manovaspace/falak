import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { truncateExpenseTitle } from "./title-display";

describe("truncateExpenseTitle", () => {
  it("keeps short titles unchanged", () => {
    assert.equal(truncateExpenseTitle("خرید سینه مرغ"), "خرید سینه مرغ");
    assert.equal(truncateExpenseTitle(""), "");
  });

  it("keeps a title of exactly 30 characters unchanged", () => {
    const title = "a".repeat(30);
    assert.equal(truncateExpenseTitle(title), title);
  });

  it("cuts a 31 character title to 30 characters plus an ellipsis", () => {
    const title = `${"a".repeat(30)}b`;
    assert.equal(truncateExpenseTitle(title), `${"a".repeat(30)}…`);
  });

  it("counts Persian letters as one character each", () => {
    const title = "ا".repeat(45);
    const result = truncateExpenseTitle(title);
    assert.equal(result, `${"ا".repeat(30)}…`);
    assert.equal(Array.from(result).length, 31);
  });

  it("counts an emoji as one character", () => {
    const title = "😀".repeat(31);
    assert.equal(truncateExpenseTitle(title), `${"😀".repeat(30)}…`);
  });
});
