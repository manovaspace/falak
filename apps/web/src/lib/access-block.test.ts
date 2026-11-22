import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import {
  accessBlockFromResponse,
  clearAccessBlock,
  getAccessBlock,
  parseAccessBlock,
  reportAccessBlock,
  resetAccessBlockForTests,
} from "./access-block";

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });

afterEach(() => {
  resetAccessBlockForTests();
});

describe("access block mapping", () => {
  it("maps a disabled module", () => {
    assert.deepEqual(
      parseAccessBlock(403, {
        error: "module_not_enabled",
        module: "inventory",
      }),
      { kind: "module", module: "inventory" },
    );
  });

  it("maps an unprovisioned organization", () => {
    assert.deepEqual(parseAccessBlock(403, { error: "org_not_provisioned" }), {
      kind: "org",
    });
  });

  it("maps the membership and organization pauses", () => {
    assert.deepEqual(parseAccessBlock(403, { error: "org_suspended" }), {
      kind: "org-suspended",
    });
    assert.deepEqual(parseAccessBlock(403, { error: "membership_suspended" }), {
      kind: "membership-suspended",
    });
    assert.deepEqual(parseAccessBlock(403, { error: "membership_removed" }), {
      kind: "membership-removed",
    });
    assert.equal(parseAccessBlock(404, { error: "membership_removed" }), null);
  });

  it("ignores permission denials and other statuses", () => {
    assert.equal(
      parseAccessBlock(403, { error: "insufficient permission" }),
      null,
    );
    assert.equal(parseAccessBlock(404, { error: "module_not_enabled" }), null);
    assert.equal(parseAccessBlock(403, null), null);
  });

  it("reads the body without consuming the response", async () => {
    const response = json(
      { error: "module_not_enabled", module: "finance" },
      403,
    );
    const block = await accessBlockFromResponse(response);
    assert.deepEqual(block, { kind: "module", module: "finance" });
    // The caller can still read the original body.
    assert.deepEqual(await response.json(), {
      error: "module_not_enabled",
      module: "finance",
    });
  });

  it("records and clears the current block", () => {
    assert.equal(getAccessBlock(), null);
    reportAccessBlock({ kind: "org" });
    assert.deepEqual(getAccessBlock(), { kind: "org" });
    clearAccessBlock();
    assert.equal(getAccessBlock(), null);
  });

  it("records a membership pause as the current block and clears it", () => {
    reportAccessBlock({ kind: "membership-suspended" });
    assert.deepEqual(getAccessBlock(), { kind: "membership-suspended" });
    clearAccessBlock();
    assert.equal(getAccessBlock(), null);
  });
});
