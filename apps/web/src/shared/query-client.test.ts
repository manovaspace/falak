import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { queryClient } from "./query-client";

describe("queryClient network mode", () => {
  const defaults = queryClient.getDefaultOptions();

  it("runs stock mutations while offline instead of pausing them", () => {
    assert.equal(defaults.mutations?.networkMode, "always");
  });

  it("runs list queries while offline so they can fail and retry", () => {
    assert.equal(defaults.queries?.networkMode, "always");
  });
});
