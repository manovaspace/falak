import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { queryClient } from "../shared/query-client";
import { clearSessionCache } from "./session-cache";

describe("clearSessionCache", () => {
  it("drops cached query payloads of the previous session", () => {
    const key = ["transactions", "list"];
    queryClient.setQueryData(key, { items: ["previous user's transaction"] });
    assert.ok(queryClient.getQueryData(key));

    clearSessionCache();

    assert.equal(queryClient.getQueryData(key), undefined);
    assert.equal(queryClient.getQueryCache().getAll().length, 0);
  });
});
