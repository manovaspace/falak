import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  DEFAULT_TENANT_HOST_SUFFIXES,
  isTenantSlug,
  productHost,
  tenantHostForSlug,
  tenantHostSuffixes,
  tenantSlugFromHost,
} from "./host";

describe("tenant slug from host", () => {
  it("reads the single label in front of a known suffix", () => {
    assert.equal(tenantSlugFromHost("fryto.falak.demo.manova.space"), "fryto");
    assert.equal(
      tenantSlugFromHost("acme-cafe.falak.manova.space"),
      "acme-cafe",
    );
    assert.equal(tenantSlugFromHost("fryto.localhost:10102"), "fryto");
    assert.equal(
      tenantSlugFromHost("  FRYTO.Falak.Demo.Manova.Space "),
      "fryto",
    );
  });

  it("names no tenant for hosts that are not tenant hosts", () => {
    for (const host of [
      "legacy.demo.manova.space",
      "falak.manova.space",
      "falak.demo.manova.space",
      "localhost:10102",
      "a.b.falak.manova.space",
      "fryto.falak.manova.space.evil.example",
      "evilfalak.manova.space",
      "",
    ]) {
      assert.equal(tenantSlugFromHost(host), null, host);
    }
    assert.equal(tenantSlugFromHost(null), null);
    assert.equal(tenantSlugFromHost(undefined), null);
  });

  it("never treats a platform host or a malformed label as a tenant", () => {
    for (const label of [
      "www",
      "api",
      "admin",
      "demo",
      "login",
      "mcp",
      "falak",
      "a",
      "ab",
      "1abc",
      "-abc",
      "abc-",
      "ab--cd",
      "xn--abc",
      "under_score",
    ]) {
      assert.equal(
        tenantSlugFromHost(`${label}.falak.manova.space`),
        null,
        label,
      );
    }
  });

  it("matches the slug format", () => {
    assert.ok(isTenantSlug("fryto"));
    assert.ok(isTenantSlug("org-461c9ad2afef"));
    assert.ok(!isTenantSlug("www"));
    assert.ok(!isTenantSlug("A1b"));
  });
});

describe("tenant host suffixes", () => {
  it("falls back to the defaults", () => {
    assert.deepEqual(
      tenantHostSuffixes(undefined),
      DEFAULT_TENANT_HOST_SUFFIXES,
    );
    assert.deepEqual(tenantHostSuffixes("  "), DEFAULT_TENANT_HOST_SUFFIXES);
    assert.deepEqual(
      tenantHostSuffixes("nonsense,,..bad"),
      DEFAULT_TENANT_HOST_SUFFIXES,
    );
  });

  it("reads a configured list and drops malformed entries", () => {
    assert.deepEqual(
      tenantHostSuffixes(".Falak.Example.com, bad ,.stg.example.com"),
      [".falak.example.com", ".stg.example.com"],
    );
    assert.equal(
      tenantSlugFromHost(
        "fryto.falak.example.com",
        tenantHostSuffixes(".falak.example.com"),
      ),
      "fryto",
    );
    assert.equal(
      tenantSlugFromHost(
        "fryto.falak.manova.space",
        tenantHostSuffixes(".falak.example.com"),
      ),
      null,
    );
  });
});

describe("tenant host for a slug", () => {
  it("keeps the suffix and the port", () => {
    assert.equal(
      tenantHostForSlug("old-name.falak.manova.space", "fryto"),
      "fryto.falak.manova.space",
    );
    assert.equal(
      tenantHostForSlug("old.localhost:10102", "fryto"),
      "fryto.localhost:10102",
    );
  });

  it("refuses a non-tenant host or an invalid target slug", () => {
    assert.equal(tenantHostForSlug("falak.manova.space", "fryto"), null);
    assert.equal(tenantHostForSlug("old.falak.manova.space", "www"), null);
    assert.equal(tenantHostForSlug("old.falak.manova.space", "Bad Slug"), null);
  });
});

describe("product host", () => {
  it("names the bare host of a configured suffix", () => {
    assert.deepEqual(productHost("falak.demo.manova.space"), {
      kind: "bare",
      bareHost: "falak.demo.manova.space",
    });
    assert.deepEqual(productHost("FALAK.manova.space"), {
      kind: "bare",
      bareHost: "falak.manova.space",
    });
  });

  it("names one reserved label in front of a suffix", () => {
    for (const host of [
      "auth.falak.demo.manova.space",
      "www.falak.manova.space",
      "console.falak.demo.manova.space",
    ]) {
      assert.equal(productHost(host)?.kind, "reserved", host);
    }
    assert.deepEqual(productHost("auth.falak.demo.manova.space"), {
      kind: "reserved",
      bareHost: "falak.demo.manova.space",
    });
  });

  it("keeps the port of the request", () => {
    assert.deepEqual(productHost("falak.demo.manova.space:8443"), {
      kind: "bare",
      bareHost: "falak.demo.manova.space:8443",
    });
    assert.deepEqual(productHost("auth.falak.manova.space:443"), {
      kind: "reserved",
      bareHost: "falak.manova.space:443",
    });
  });

  it("is null for tenant hosts, localhost and unrelated hosts", () => {
    for (const host of [
      "fryto.falak.demo.manova.space",
      "fryto.falak.manova.space",
      "localhost:10102",
      "localhost",
      "auth.localhost:10102",
      "a.b.falak.manova.space",
      "fryto.falak.manova.space.evil.example",
      "legacy.demo.manova.space",
      "",
      null,
    ]) {
      assert.equal(productHost(host), null, String(host));
    }
  });

  it("uses the configured suffixes and never the localhost suffix", () => {
    assert.deepEqual(
      productHost(
        "falak.example.com",
        tenantHostSuffixes(".falak.example.com"),
      ),
      { kind: "bare", bareHost: "falak.example.com" },
    );
    assert.equal(productHost("auth.localhost", [".localhost"]), null);
  });

  it("reserves console as a slug", () => {
    assert.equal(isTenantSlug("console"), false);
    assert.equal(tenantSlugFromHost("console.falak.manova.space"), null);
  });
});
