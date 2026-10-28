import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { defaultActivityFilter } from "../store";
import { activityQueryParams } from "./activity";

const input = {
  filter: defaultActivityFilter,
  dateRange: { from: "" },
  sort: "newest" as const,
  today: "2026-10-28",
};

describe("activityQueryParams", () => {
  it("sends the trimmed search text as q", () => {
    const params = activityQueryParams({ ...input, query: "  کوکاکولا " });
    assert.equal(params.q, "کوکاکولا");
  });

  it("omits q when the search is blank", () => {
    assert.equal("q" in activityQueryParams({ ...input, query: "   " }), false);
    assert.equal("q" in activityQueryParams(input), false);
  });
});
