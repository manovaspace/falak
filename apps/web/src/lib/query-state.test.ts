import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { queryViewState } from "./query-state";

describe("queryViewState", () => {
  it("reports failure before loading, empty or stale data", () => {
    assert.equal(
      queryViewState({ isError: true, isPending: true, isEmpty: true }),
      "error",
    );
    assert.equal(
      queryViewState({ isError: true, isPending: false, isEmpty: false }),
      "error",
    );
  });

  it("reports loading until the first result arrives", () => {
    assert.equal(
      queryViewState({ isError: false, isPending: true, isEmpty: true }),
      "loading",
    );
    assert.equal(
      queryViewState({ isError: false, isPending: true, isEmpty: false }),
      "loading",
    );
  });

  it("reports empty only for a successful result with no rows", () => {
    assert.equal(
      queryViewState({ isError: false, isPending: false, isEmpty: true }),
      "empty",
    );
  });

  it("reports ready for a successful result with rows", () => {
    assert.equal(
      queryViewState({ isError: false, isPending: false, isEmpty: false }),
      "ready",
    );
  });
});
