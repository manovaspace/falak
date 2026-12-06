import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { spreadRowTitle } from "./spread-row-title";

const ROW = {
  entryId: "entry-1",
  title: null,
  categoryNameFa: "برق",
  categoryNameEn: "Electricity",
};

describe("spreadRowTitle", () => {
  it("prefers the bill title", () => {
    assert.equal(
      spreadRowTitle({ ...ROW, title: "March bill" }, "en"),
      "March bill",
    );
  });

  it("falls back to the category name in the active locale", () => {
    assert.equal(spreadRowTitle(ROW, "fa"), "برق");
    assert.equal(spreadRowTitle(ROW, "en"), "Electricity");
  });

  it("falls back to the entry id when there is no title or category name", () => {
    assert.equal(
      spreadRowTitle(
        {
          entryId: "entry-1",
          title: "",
          categoryNameFa: null,
          categoryNameEn: null,
        },
        "fa",
      ),
      "entry-1",
    );
  });
});
