import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { cleanAddress } from "./clean-address";

type Call = { state: unknown; path: string };

const original = Object.getOwnPropertyDescriptor(globalThis, "window");

function fakeWindow(start: string) {
  const calls: Call[] = [];
  const timers: (() => void)[] = [];
  const location = new URL(start, "https://fryto.example") as unknown as {
    pathname: string;
    search: string;
    hash: string;
  };
  const fake = {
    location,
    history: {
      state: { __NA: true },
      replaceState(state: unknown, _title: string, path: string) {
        calls.push({ state, path });
        const next = new URL(path, "https://fryto.example");
        location.pathname = next.pathname;
        location.search = next.search;
        location.hash = next.hash;
      },
    },
    setTimeout(run: () => void) {
      timers.push(run);
    },
  };
  Object.defineProperty(globalThis, "window", {
    configurable: true,
    value: fake,
  });
  return { calls, timers, location };
}

afterEach(() => {
  if (original) Object.defineProperty(globalThis, "window", original);
  else Reflect.deleteProperty(globalThis, "window");
});

describe("cleanAddress", () => {
  it("cleans at once and then tells the router about the new address", () => {
    const { calls, timers } = fakeWindow("/me#google_code=c&google_state=s");
    cleanAddress("/me");
    assert.deepEqual(calls, [{ state: { __NA: true }, path: "/me" }]);
    for (const run of timers) run();
    assert.deepEqual(calls[1], { state: null, path: "/me" });
  });

  it("leaves a page that was opened meanwhile alone", () => {
    const { calls, timers, location } = fakeWindow(
      "/login?error=google_failed",
    );
    cleanAddress("/login");
    location.pathname = "/stock";
    for (const run of timers) run();
    assert.equal(calls.length, 1);
  });
});
