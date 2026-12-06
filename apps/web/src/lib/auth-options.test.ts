import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { opsApi } from "../shared/api";
import { loadAuthOptions, resetAuthOptionsForTests } from "./auth-options";

const original = opsApi.getAuthOptions;

describe("loadAuthOptions", () => {
  afterEach(() => {
    opsApi.getAuthOptions = original;
    resetAuthOptionsForTests();
  });

  it("reads the Google flag once per page load", async () => {
    let calls = 0;
    opsApi.getAuthOptions = async () => {
      calls += 1;
      return { google: true };
    };
    assert.deepEqual(await loadAuthOptions(), { google: true });
    assert.deepEqual(await loadAuthOptions(), { google: true });
    assert.equal(calls, 1);
  });

  it("answers google off when the read fails and does not retry", async () => {
    let calls = 0;
    opsApi.getAuthOptions = async () => {
      calls += 1;
      throw new Error("network");
    };
    assert.deepEqual(await loadAuthOptions(), { google: false });
    assert.deepEqual(await loadAuthOptions(), { google: false });
    assert.equal(calls, 1);
  });
});
