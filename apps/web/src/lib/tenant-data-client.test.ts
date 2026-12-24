import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import {
  fetchTenantDataStatus,
  postTenantDataAction,
} from "./tenant-data-client";

describe("tenant-data-client paths", () => {
  const originalFetch = globalThis.fetch;

  afterEach(() => {
    globalThis.fetch = originalFetch;
  });

  it("calls /api/v1/tenant-data/status without double /api/v1 prefix", async () => {
    const urls: string[] = [];
    globalThis.fetch = (async (input: RequestInfo | URL) => {
      urls.push(String(input));
      return new Response(
        JSON.stringify({
          environment: "development",
          allowed_in_env: true,
          profiles: ["restaurant", "generic"],
        }),
        { status: 200, headers: { "Content-Type": "application/json" } },
      );
    }) as typeof fetch;

    const status = await fetchTenantDataStatus();
    assert.equal(status.allowed_in_env, true);
    assert.equal(urls[0], "/api/v1/tenant-data/status");
  });

  it("calls /api/v1/tenant-data/:kind without double /api/v1 prefix", async () => {
    const urls: string[] = [];
    globalThis.fetch = (async (input: RequestInfo | URL) => {
      urls.push(String(input));
      return new Response(
        JSON.stringify({ action: "reset-and-seed", org_id: "org-1" }),
        { status: 200, headers: { "Content-Type": "application/json" } },
      );
    }) as typeof fetch;

    await postTenantDataAction({
      kind: "reset-and-seed",
      confirm: "RESET",
      offset_days: 0,
      profile: "restaurant",
    });
    assert.equal(urls[0], "/api/v1/tenant-data/reset-and-seed");
  });
});
