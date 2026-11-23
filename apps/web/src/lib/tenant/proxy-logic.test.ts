import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { HostTenant } from "./host-tenant";
import {
  decideTenant,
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
    for (const host of [
      "legacy.demo.manova.space",
      "falak.manova.space",
      "www.falak.manova.space",
      "localhost:10102",
      null,
    ]) {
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
