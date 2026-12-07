import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  contentSignature,
  idempotencyKeyFor,
  inviteLinkFrom,
  normalizeIranMobile,
  normalizeOwnerEmail,
  openIdempotencyKey,
  resolveTenantHostSuffix,
  tenantHost,
  validateOwnerContact,
} from "./tenant-invites";

describe("normalizeIranMobile", () => {
  it("accepts the local, bare, international and 00 forms", () => {
    assert.equal(normalizeIranMobile("09120000001"), "+989120000001");
    assert.equal(normalizeIranMobile("9120000001"), "+989120000001");
    assert.equal(normalizeIranMobile("+989120000001"), "+989120000001");
    assert.equal(normalizeIranMobile("00989120000001"), "+989120000001");
  });

  it("strips spaces and dashes", () => {
    assert.equal(normalizeIranMobile(" 0912 000-0001 "), "+989120000001");
  });

  it("reads Persian and Arabic-Indic digits as Latin", () => {
    // ۰۹۱۲۰۰۰۰۰۰۱ and ٠٩١٢٠٠٠٠٠٠١
    assert.equal(normalizeIranMobile("۰۹۱۲۰۰۰۰۰۰۱"), "+989120000001");
    assert.equal(normalizeIranMobile("٠٩١٢٠٠٠٠٠٠١"), "+989120000001");
  });

  it("rejects numbers that are not Iranian mobiles", () => {
    assert.equal(normalizeIranMobile("02112345678"), null);
    assert.equal(normalizeIranMobile("0912000001"), null);
    assert.equal(normalizeIranMobile("091200000012"), null);
    assert.equal(normalizeIranMobile("abc"), null);
    assert.equal(normalizeIranMobile(""), null);
  });
});

describe("normalizeOwnerEmail", () => {
  it("trims and accepts a plain address", () => {
    assert.equal(
      normalizeOwnerEmail("  owner@example.com "),
      "owner@example.com",
    );
  });

  it("rejects missing @, missing domain dot, spaces and empty input", () => {
    assert.equal(normalizeOwnerEmail("owner.example.com"), null);
    assert.equal(normalizeOwnerEmail("owner@example"), null);
    assert.equal(normalizeOwnerEmail("own er@example.com"), null);
    assert.equal(normalizeOwnerEmail("   "), null);
  });

  it("rejects an address over 254 characters", () => {
    const long = `${"a".repeat(250)}@b.co`;
    assert.equal(normalizeOwnerEmail(long), null);
  });
});

describe("validateOwnerContact", () => {
  it("reports empty for a blank field, whichever channel", () => {
    assert.deepEqual(validateOwnerContact("phone", "  "), {
      ok: false,
      reason: "empty",
    });
    assert.deepEqual(validateOwnerContact("email", ""), {
      ok: false,
      reason: "empty",
    });
  });

  it("returns owner_phone in E.164 for the phone channel", () => {
    assert.deepEqual(validateOwnerContact("phone", "09120000001"), {
      ok: true,
      contact: { owner_phone: "+989120000001" },
    });
  });

  it("returns owner_email for the email channel and never a phone key", () => {
    assert.deepEqual(validateOwnerContact("email", "owner@example.com"), {
      ok: true,
      contact: { owner_email: "owner@example.com" },
    });
  });

  it("reports invalid for the wrong format of the chosen channel", () => {
    assert.deepEqual(validateOwnerContact("phone", "owner@example.com"), {
      ok: false,
      reason: "invalid",
    });
    assert.deepEqual(validateOwnerContact("email", "09120000001"), {
      ok: false,
      reason: "invalid",
    });
  });
});

describe("idempotency key helper", () => {
  const mint = (() => {
    let n = 0;
    return () => `key-${++n}`;
  })();

  it("the first submit adopts the key minted at open", () => {
    const opened = openIdempotencyKey(() => "opened");
    const first = idempotencyKeyFor(opened, "A", mint);
    assert.equal(first.key, "opened");
    assert.equal(first.signature, "A");
  });

  it("a retry of the same content keeps the key", () => {
    const first = idempotencyKeyFor(
      openIdempotencyKey(() => "opened"),
      "A",
      mint,
    );
    const retry = idempotencyKeyFor(first, "A", mint);
    assert.equal(retry.key, "opened");
  });

  it("a changed form after a failed attempt mints a new key", () => {
    const first = idempotencyKeyFor(
      openIdempotencyKey(() => "opened"),
      "A",
      mint,
    );
    const changed = idempotencyKeyFor(first, "B", mint);
    assert.notEqual(changed.key, "opened");
    assert.equal(changed.signature, "B");
  });

  it("a fresh key after success differs from the one just used", () => {
    const used = idempotencyKeyFor(
      openIdempotencyKey(() => "opened"),
      "A",
      mint,
    );
    const next = openIdempotencyKey(mint);
    assert.notEqual(next.key, used.key);
    assert.equal(next.signature, null);
  });

  it("contentSignature ignores property order and keeps values", () => {
    assert.equal(
      contentSignature({ name: "x", reason: "why" }),
      contentSignature({ reason: "why", name: "x" }),
    );
    assert.notEqual(
      contentSignature({ name: "x", reason: "why" }),
      contentSignature({ name: "y", reason: "why" }),
    );
  });
});

describe("inviteLinkFrom and tenantHost", () => {
  it("prefers the URL and falls back to the token", () => {
    assert.deepEqual(
      inviteLinkFrom({ invite_url: "https://h/invite#t", invite_token: "t" }),
      {
        kind: "url",
        value: "https://h/invite#t",
      },
    );
    assert.deepEqual(inviteLinkFrom({ invite_token: "t" }), {
      kind: "token",
      value: "t",
    });
    assert.equal(inviteLinkFrom({}), null);
  });

  it("builds the tenant host from the slug", () => {
    assert.equal(tenantHost("fryto"), "fryto.falak.manova.space");
    assert.equal(
      resolveTenantHostSuffix(".falak.demo.manova.space, .localhost"),
      "falak.demo.manova.space",
    );
    assert.equal(
      resolveTenantHostSuffix("falak.staging.manova.space"),
      "falak.staging.manova.space",
    );
  });
});
