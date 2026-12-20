import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { HostTenant } from "./host-tenant";
import {
  createTenantLookupCache,
  decideTenant,
  isRscRequest,
  lookupFromResponse,
  type TenantLookup,
} from "./proxy-logic";

const TENANT: HostTenant = {
  orgId: "org-a",
  slug: "fryto",
  name: "Fryto",
  retired: false,
  branding: {
    display_name: "Fryto",
    primary: null,
    accent: null,
    primary_foreground: null,
    logo_url: null,
    icon_url: null,
  },
};

function lookupReturning(answer: TenantLookup) {
  const seen: string[] = [];
  return {
    seen,
    lookup: async (slug: string) => {
      seen.push(slug);
      return answer;
    },
  };
}

describe("tenant decision", () => {
  it("passes hosts that name no tenant without a lookup", async () => {
    const { lookup, seen } = lookupReturning({ status: "error" });
    for (const host of ["legacy.demo.manova.space", "localhost:10102", null]) {
      assert.deepEqual(await decideTenant(host, "/", "https:", lookup), {
        kind: "pass",
      });
    }
    assert.deepEqual(seen, []);
  });

  it("serves a known tenant host with its identity", async () => {
    const { lookup, seen } = lookupReturning({
      status: "found",
      tenant: TENANT,
    });
    assert.deepEqual(
      await decideTenant(
        "fryto.falak.manova.space",
        "/inventory",
        "https:",
        lookup,
      ),
      { kind: "tenant", slug: "fryto", orgId: "org-a" },
    );
    assert.deepEqual(seen, ["fryto"]);
  });

  it("answers an unknown tenant with not-found and never a default tenant", async () => {
    const { lookup } = lookupReturning({ status: "missing" });
    assert.deepEqual(
      await decideTenant("nobody.falak.manova.space", "/", "https:", lookup),
      { kind: "not-found" },
    );
  });

  it("answers a failed lookup with unavailable, not a pass", async () => {
    const { lookup } = lookupReturning({ status: "error" });
    assert.deepEqual(
      await decideTenant("fryto.falak.manova.space", "/", "https:", lookup),
      { kind: "unavailable" },
    );
  });

  it("redirects a retired slug to the current host, keeping path, query and port", async () => {
    const { lookup } = lookupReturning({
      status: "found",
      tenant: { ...TENANT, slug: "fryto", retired: true },
    });
    assert.deepEqual(
      await decideTenant(
        "old-name.falak.manova.space",
        "/inventory?filter=low",
        "https:",
        lookup,
      ),
      {
        kind: "redirect",
        location: "https://fryto.falak.manova.space/inventory?filter=low",
      },
    );
    assert.deepEqual(
      await decideTenant("old.localhost:10102", "/", "http:", lookup),
      { kind: "redirect", location: "http://fryto.localhost:10102/" },
    );
  });

  it("does not trust an answer whose slug differs from the host", async () => {
    const { lookup } = lookupReturning({
      status: "found",
      tenant: { ...TENANT, slug: "other", retired: false },
    });
    const decision = await decideTenant(
      "fryto.falak.manova.space",
      "/",
      "https:",
      lookup,
    );
    assert.equal(decision.kind, "redirect");
  });
});

describe("tenant lookup response", () => {
  it("maps the API statuses", () => {
    assert.deepEqual(lookupFromResponse(404, {}), { status: "missing" });
    assert.deepEqual(lookupFromResponse(503, {}), { status: "error" });
    assert.deepEqual(lookupFromResponse(200, { nope: true }), {
      status: "error",
    });
    const found = lookupFromResponse(200, {
      org_id: "org-a",
      slug: "fryto",
      name: "Fryto",
      retired: false,
    });
    assert.equal(found.status, "found");
  });
});

describe("public privacy page", () => {
  const refusingLookup = async (): Promise<TenantLookup> => {
    throw new Error("the privacy page must not look up a tenant");
  };

  it("passes /privacy on a tenant host without a lookup", async () => {
    assert.deepEqual(
      await decideTenant(
        "fryto.falak.demo.manova.space",
        "/privacy",
        "https:",
        refusingLookup,
      ),
      { kind: "pass" },
    );
  });

  it("passes /privacy on the reserved auth host without a lookup", async () => {
    assert.deepEqual(
      await decideTenant(
        "auth.falak.demo.manova.space",
        "/privacy",
        "https:",
        refusingLookup,
      ),
      { kind: "pass" },
    );
  });

  it("passes /privacy on the bare product host without a lookup", async () => {
    assert.deepEqual(
      await decideTenant(
        "falak.demo.manova.space",
        "/privacy",
        "https:",
        refusingLookup,
      ),
      { kind: "pass" },
    );
  });

  it("passes /privacy with a query string or trailing slash", async () => {
    for (const pathAndQuery of ["/privacy?lang=fa", "/privacy/"]) {
      assert.deepEqual(
        await decideTenant(
          "fryto.falak.demo.manova.space",
          pathAndQuery,
          "https:",
          refusingLookup,
        ),
        { kind: "pass" },
      );
    }
  });

  it("does not exempt other paths that start with /privacy", async () => {
    const { lookup, seen } = lookupReturning({
      status: "found",
      tenant: TENANT,
    });
    assert.deepEqual(
      await decideTenant(
        "fryto.falak.demo.manova.space",
        "/privacy-settings",
        "https:",
        lookup,
      ),
      { kind: "tenant", slug: "fryto", orgId: "org-a" },
    );
    assert.deepEqual(seen, ["fryto"]);
  });
});

describe("product hosts", () => {
  const refusingLookup = async (): Promise<TenantLookup> => {
    throw new Error("a product host must not look up a tenant");
  };

  it("serves the workspace opener on the bare host at the root", async () => {
    assert.deepEqual(
      await decideTenant(
        "falak.demo.manova.space",
        "/",
        "https:",
        refusingLookup,
      ),
      { kind: "product-home" },
    );
    assert.deepEqual(
      await decideTenant(
        "falak.demo.manova.space",
        "/?x=1",
        "https:",
        refusingLookup,
      ),
      { kind: "product-home" },
    );
  });

  it("redirects every other document on the bare host to its root", async () => {
    for (const pathAndQuery of ["/login", "/inventory?x=1"]) {
      assert.deepEqual(
        await decideTenant(
          "falak.demo.manova.space",
          pathAndQuery,
          "https:",
          refusingLookup,
        ),
        { kind: "redirect", location: "https://falak.demo.manova.space/" },
        pathAndQuery,
      );
    }
  });

  it("redirects every path on a reserved host to the bare host", async () => {
    for (const pathAndQuery of ["/", "/login"]) {
      assert.deepEqual(
        await decideTenant(
          "auth.falak.demo.manova.space",
          pathAndQuery,
          "https:",
          refusingLookup,
        ),
        { kind: "redirect", location: "https://falak.demo.manova.space/" },
        pathAndQuery,
      );
    }
    assert.deepEqual(
      await decideTenant(
        "www.falak.manova.space",
        "/",
        "https:",
        refusingLookup,
      ),
      { kind: "redirect", location: "https://falak.manova.space/" },
    );
    assert.deepEqual(
      await decideTenant(
        "console.falak.demo.manova.space",
        "/",
        "https:",
        refusingLookup,
      ),
      { kind: "redirect", location: "https://falak.demo.manova.space/" },
    );
    assert.deepEqual(
      await decideTenant(
        "auth.falak.demo.manova.space",
        "/oauth/authorize?client_id=chatgpt",
        "https:",
        refusingLookup,
      ),
      { kind: "pass" },
    );
    assert.deepEqual(
      await decideTenant(
        "mcp.falak.demo.manova.space",
        "/oauth/authorize",
        "https:",
        refusingLookup,
      ),
      { kind: "redirect", location: "https://falak.demo.manova.space/" },
    );
  });

  it("keeps the port in the redirect location", async () => {
    const decision = await decideTenant(
      "falak.demo.manova.space:8443",
      "/login",
      "https:",
      refusingLookup,
    );
    assert.deepEqual(decision, {
      kind: "redirect",
      location: "https://falak.demo.manova.space:8443/",
    });
  });

  it("passes /privacy on the bare, reserved and tenant hosts", async () => {
    for (const host of [
      "falak.demo.manova.space",
      "auth.falak.demo.manova.space",
      "fryto.falak.demo.manova.space",
    ]) {
      assert.deepEqual(
        await decideTenant(host, "/privacy", "https:", refusingLookup),
        { kind: "pass" },
        host,
      );
    }
  });

  it("sends a direct /falak-home to the host's root, except on localhost", async () => {
    const { lookup, seen } = lookupReturning({
      status: "found",
      tenant: TENANT,
    });
    const cases: Array<[string, string]> = [
      ["falak.demo.manova.space", "https://falak.demo.manova.space/"],
      ["auth.falak.demo.manova.space", "https://falak.demo.manova.space/"],
      ["fryto.falak.manova.space", "https://fryto.falak.manova.space/"],
    ];
    for (const [host, location] of cases) {
      assert.deepEqual(
        await decideTenant(host, "/falak-home", "https:", lookup),
        { kind: "redirect", location },
        host,
      );
    }
    assert.deepEqual(seen, []);
    assert.deepEqual(
      await decideTenant("localhost:10102", "/falak-home", "http:", lookup),
      { kind: "pass" },
    );
  });

  it("answers a host under a product suffix that is no tenant with not-found", async () => {
    const { lookup, seen } = lookupReturning({ status: "error" });
    for (const host of [
      "a.falak.manova.space",
      "a.b.falak.manova.space",
      "Bad_Label.falak.demo.manova.space",
      "x--y.falak.demo.manova.space",
    ]) {
      assert.deepEqual(
        await decideTenant(host, "/login", "https:", lookup),
        { kind: "not-found" },
        host,
      );
    }
    assert.deepEqual(seen, []);
  });

  it("passes localhost and auth.localhost, which are local development", async () => {
    const cases: Array<{ host: string; pathAndQuery: string }> = [
      { host: "localhost:10102", pathAndQuery: "/" },
      { host: "localhost:10102", pathAndQuery: "/login" },
      { host: "auth.localhost:10102", pathAndQuery: "/login" },
    ];
    for (const { host, pathAndQuery } of cases) {
      assert.deepEqual(
        await decideTenant(host, pathAndQuery, "http:", refusingLookup),
        { kind: "pass" },
        `${host}${pathAndQuery}`,
      );
    }
  });
});

describe("isRscRequest", () => {
  it("detects RSC header and _rsc query parameter", () => {
    assert.equal(isRscRequest("", "1"), true);
    assert.equal(isRscRequest("?_rsc=abc123", null), true);
    assert.equal(isRscRequest("?open=1&_rsc=xyz", null), true);
    assert.equal(isRscRequest("?open=1", null), false);
    assert.equal(isRscRequest("", null), false);
    assert.equal(isRscRequest("", "0"), false);
  });
});

describe("createTenantLookupCache", () => {
  it("caches found and missing responses until TTL expires", async () => {
    let clock = 1_000;
    let calls = 0;
    const cached = createTenantLookupCache(
      async () => {
        calls += 1;
        return { status: "found", tenant: TENANT };
      },
      { ttlMs: 60_000, now: () => clock },
    );

    assert.equal((await cached("fryto")).status, "found");
    clock = 30_000;
    assert.equal((await cached("fryto")).status, "found");
    assert.equal(calls, 1);

    clock = 61_000;
    assert.equal((await cached("fryto")).status, "found");
    assert.equal(calls, 2);
  });

  it("never caches error responses", async () => {
    let calls = 0;
    const cached = createTenantLookupCache(async () => {
      calls += 1;
      return calls === 1
        ? { status: "error" }
        : { status: "found", tenant: TENANT };
    });

    assert.equal((await cached("fryto")).status, "error");
    assert.equal((await cached("fryto")).status, "found");
    assert.equal(calls, 2);
  });

  it("evicts oldest entry when maxEntries is reached", async () => {
    let calls = 0;
    const cached = createTenantLookupCache(
      async (slug) => {
        calls += 1;
        return { status: "found", tenant: { ...TENANT, slug } };
      },
      { maxEntries: 2, ttlMs: 60_000 },
    );

    await cached("a");
    await cached("b");
    await cached("c");
    assert.equal(calls, 3);
    // "b" and "c" remain cached; "a" was evicted.
    await cached("b");
    await cached("c");
    assert.equal(calls, 3);
    await cached("a");
    assert.equal(calls, 4);
  });
});
