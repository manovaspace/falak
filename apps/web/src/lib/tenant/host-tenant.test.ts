import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { fetchHostTenant, parseHostTenant } from "./host-tenant";

const BODY = {
  org_id: "org-a",
  slug: "fryto",
  name: "Fryto",
  retired: false,
  branding: {
    display_name: "Fryto",
    primary: "#B82132",
    accent: null,
    primary_foreground: "#FFFFFF",
    logo_url: "/api/v1/public/tenants/fryto/logo",
    icon_url: null,
  },
};

function respond(status: number, body: unknown): typeof fetch {
  return (async () =>
    new Response(JSON.stringify(body), { status })) as unknown as typeof fetch;
}

describe("host tenant", () => {
  it("reads the public answer", () => {
    const tenant = parseHostTenant(BODY);
    assert.equal(tenant?.orgId, "org-a");
    assert.equal(tenant?.slug, "fryto");
    assert.equal(tenant?.retired, false);
    assert.equal(tenant?.branding.primary, "#B82132");
  });

  it("rejects bodies that are not a tenant", () => {
    assert.equal(parseHostTenant(null), null);
    assert.equal(parseHostTenant({}), null);
    assert.equal(parseHostTenant({ ...BODY, org_id: "" }), null);
    assert.equal(parseHostTenant({ ...BODY, slug: 3 }), null);
  });

  it("falls back to platform branding when the answer has none", () => {
    const tenant = parseHostTenant({ ...BODY, branding: undefined });
    assert.equal(tenant?.branding.primary, null);
    assert.equal(tenant?.branding.logo_url, null);
  });

  it("tells an unknown tenant from a failed lookup", async () => {
    assert.equal(
      (await fetchHostTenant("fryto", respond(200, BODY)))?.name,
      "Fryto",
    );
    assert.equal(
      await fetchHostTenant("nobody", respond(404, { error: "x" })),
      null,
    );
    await assert.rejects(fetchHostTenant("fryto", respond(503, {})));
    await assert.rejects(
      fetchHostTenant("fryto", respond(200, { nope: true })),
    );
  });

  it("asks for the encoded slug on the same origin", async () => {
    const seen: string[] = [];
    const fetchImpl = (async (input: RequestInfo | URL) => {
      seen.push(String(input));
      return new Response(JSON.stringify(BODY), { status: 200 });
    }) as unknown as typeof fetch;
    await fetchHostTenant("a/b", fetchImpl);
    assert.deepEqual(seen, ["/api/v1/public/tenants/a%2Fb"]);
  });
});
