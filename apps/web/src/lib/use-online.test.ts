import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { getOnlineSnapshot, subscribeToOnline } from "./use-online";

describe("useOnline connectivity subscription", () => {
  it("notifies on offline and online events, then stops after unsubscribe", () => {
    const target = new EventTarget();
    let calls = 0;
    const unsubscribe = subscribeToOnline(() => {
      calls += 1;
    }, target);

    target.dispatchEvent(new Event("offline"));
    assert.equal(calls, 1);

    target.dispatchEvent(new Event("online"));
    assert.equal(calls, 2);

    unsubscribe();
    target.dispatchEvent(new Event("offline"));
    assert.equal(calls, 2);
  });

  it("reads a boolean snapshot when no window exists", () => {
    assert.equal(typeof getOnlineSnapshot(), "boolean");
  });
});
