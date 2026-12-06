import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { resolveWebVersionIdentity } from "@manovaspace/versioning/server";
import { config as proxyConfig } from "../../../proxy";
import { GET } from "./route";

describe("GET /api/web-version", () => {
  it("responds 200", async () => {
    const res = GET();
    assert.equal(res.status, 200);
  });

  it("returns the web service identity as JSON", async () => {
    const res = GET();
    const body = (await res.json()) as { service?: unknown; buildId?: unknown };
    assert.equal(body.service, "web");
    assert.equal(body.buildId, resolveWebVersionIdentity().buildId);
  });

  it("is never cached", () => {
    const res = GET();
    const cacheControl = res.headers.get("cache-control") ?? "";
    assert.ok(
      cacheControl.includes("no-store"),
      `cache-control must include no-store, got "${cacheControl}"`,
    );
  });

  it("stays outside the tenant proxy matcher", () => {
    assert.ok(
      proxyConfig.matcher.some((pattern) => pattern.includes("(?!api/")),
      "src/proxy.ts matcher must skip api/ paths",
    );
  });
});
