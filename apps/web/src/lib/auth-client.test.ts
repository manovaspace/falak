import assert from "node:assert/strict";
import { afterEach, beforeEach, describe, it } from "node:test";
import { getAccessBlock } from "./access-block";
import {
  AuthError,
  authenticatedRequest,
  BOOT_TIMEOUT_MS,
  getState,
  loadOrgs,
  REQUEST_TIMEOUT_MS,
  refresh,
  resetForTests,
  retry,
  signIn,
  signOut,
  switchOrg,
} from "./auth-client";

type Call = { url: string; init?: RequestInit };

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });

const SESSION = {
  subject: "u1",
  roles: ["admin"],
  permissions: ["x"],
};
const realFetch = globalThis.fetch;
let calls: Call[];

function stub(handler: (call: Call) => Response | Promise<Response>) {
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const call = { url: String(input), init };
    calls.push(call);
    return handler(call);
  }) as typeof fetch;
}

/**
 * Replaces the global timer so a test can fire the request budget on demand,
 * without waiting 8 or 15 real seconds and without hitting the network.
 */
function fakeTimer() {
  const realSetTimeout = globalThis.setTimeout;
  const realClearTimeout = globalThis.clearTimeout;
  let fire: (() => void) | null = null;
  globalThis.setTimeout = ((handler: () => void) => {
    fire = handler;
    return 1;
  }) as unknown as typeof setTimeout;
  globalThis.clearTimeout = (() => {}) as unknown as typeof clearTimeout;
  return {
    trigger() {
      const handler = fire;
      fire = null;
      handler?.();
    },
    restore() {
      globalThis.setTimeout = realSetTimeout;
      globalThis.clearTimeout = realClearTimeout;
    },
  };
}

beforeEach(() => {
  calls = [];
  resetForTests();
});
afterEach(() => {
  globalThis.fetch = realFetch;
});

describe("signIn", () => {
  it("sends the identifier and password, then loads the session", async () => {
    stub(({ url }) =>
      url.endsWith("/auth/login")
        ? json({ access_token: "tok" })
        : json(SESSION),
    );
    await signIn("+989121234567", "pw");
    assert.deepEqual(JSON.parse(String(calls[0]?.init?.body)), {
      identifier: "+989121234567",
      password: "pw",
    });
    assert.equal(calls[0]?.init?.credentials, "include");
    const state = getState();
    assert.equal(state.status, "authenticated");
    assert.deepEqual(state.session?.roles, ["admin"]);
  });

  it("keeps the owner role when the session carries it", async () => {
    stub(({ url }) =>
      url.endsWith("/auth/login")
        ? json({ access_token: "tok" })
        : json({ ...SESSION, roles: ["owner"] }),
    );
    await signIn("+989121234567", "pw");
    assert.deepEqual(getState().session?.roles, ["owner"]);
  });

  it("keeps custom roles and newer system roles while ignoring blank entries", async () => {
    stub(({ url }) =>
      url.endsWith("/auth/login")
        ? json({ access_token: "tok" })
        : json({ ...SESSION, roles: ["night_cashier", "cashier", "  ", 42] }),
    );
    await signIn("+989121234567", "pw");
    assert.deepEqual(getState().session?.roles, ["night_cashier", "cashier"]);
  });

  it("reports rejected credentials as invalid and stays anonymous", async () => {
    stub(() => json({ error: "no" }, 401));
    await assert.rejects(
      signIn("+989121234567", "bad"),
      (error: unknown) =>
        error instanceof AuthError && error.kind === "invalid",
    );
    assert.notEqual(getState().status, "authenticated");
  });

  it("reports server failures as unavailable", async () => {
    stub(() => json({ error: "down" }, 502));
    await assert.rejects(
      signIn("+989121234567", "pw"),
      (error: unknown) =>
        error instanceof AuthError && error.kind === "unavailable",
    );
  });

  it("signs in with a token the API already bound, with no organization round trips", async () => {
    stub(({ url, init }) => {
      if (url.endsWith("/auth/login")) return json({ access_token: "tok-b" });
      if (url.endsWith("/auth/session")) {
        const token = new Headers(init?.headers).get("Authorization");
        return token === "Bearer tok-b"
          ? json({ ...SESSION, org: { id: "org-a", name: "Anabi" } })
          : json({ error: "org_required" }, 403);
      }
      return json({}, 404);
    });

    await signIn("+989121234567", "pw");

    const state = getState();
    assert.equal(state.status, "authenticated");
    if (state.status === "authenticated") {
      assert.equal(state.session.org?.id, "org-a");
      assert.deepEqual(state.session.roles, ["admin"]);
    }
    assert.deepEqual(
      calls.map((call) => new URL(call.url, "http://web.test").pathname),
      ["/api/v1/auth/login", "/api/v1/auth/session"],
    );
  });

  it("sends the tenant organization as org_id when the host names one", async () => {
    stub(({ url }) =>
      url.endsWith("/auth/login")
        ? json({ access_token: "tok" })
        : json({ ...SESSION, org: { id: "org-b", name: "Saffron" } }),
    );
    await signIn("+989121234567", "pw", "org-b");
    assert.deepEqual(JSON.parse(String(calls[0]?.init?.body)), {
      identifier: "+989121234567",
      password: "pw",
      org_id: "org-b",
    });
    assert.equal(getState().status, "authenticated");
  });

  it("reports a missing organization without looking up the list", async () => {
    stub(({ url, init }) => {
      if (url.endsWith("/auth/login")) return json({ access_token: "tok-a" });
      if (url.endsWith("/orgs")) return json({ organizations: [] });
      if (url.endsWith("/auth/session")) {
        const token = new Headers(init?.headers).get("Authorization");
        return token === "Bearer tok-a"
          ? json({ error: "org_required" }, 403)
          : json(SESSION);
      }
      return json({}, 404);
    });

    await assert.rejects(
      signIn("+989121234567", "pw"),
      (error: unknown) => error instanceof AuthError && error.kind === "org",
    );
    assert.notEqual(getState().status, "authenticated");
    assert.equal(
      calls.some((call) => call.url.endsWith("/orgs")),
      false,
    );
  });

  it("does not bind when the account has several organizations", async () => {
    stub(({ url, init }) => {
      if (url.endsWith("/auth/login")) return json({ access_token: "tok-a" });
      if (url.endsWith("/orgs"))
        return json({
          organizations: [
            { id: "org-a", name: "Anabi" },
            { id: "org-b", name: "Saffron" },
          ],
        });
      if (url.endsWith("/auth/session")) {
        const token = new Headers(init?.headers).get("Authorization");
        return token === "Bearer tok-a"
          ? json({ error: "org_required" }, 403)
          : json(SESSION);
      }
      return json({}, 404);
    });

    await assert.rejects(
      signIn("+989121234567", "pw"),
      (error: unknown) => error instanceof AuthError && error.kind === "org",
    );
    assert.equal(
      calls.some((call) => call.url.endsWith("/session/org")),
      false,
    );
  });
});

describe("refresh", () => {
  it("shares one request between concurrent callers", async () => {
    stub(({ url }) =>
      url.endsWith("/auth/refresh")
        ? json({ access_token: "tok" })
        : json(SESSION),
    );
    const results = await Promise.all([refresh(), refresh(), refresh()]);
    assert.deepEqual(results, [true, true, true]);
    assert.equal(
      calls.filter((c) => c.url.endsWith("/auth/refresh")).length,
      1,
    );
  });

  it("goes anonymous when the cookie is missing or expired", async () => {
    stub(() => json({ error: "expired" }, 401));
    assert.equal(await refresh(), false);
    assert.equal(getState().status, "anonymous");
  });

  it("clears an established session only when the refresh is rejected", async () => {
    stub(({ url }) =>
      url.endsWith("/auth/login")
        ? json({ access_token: "tok" })
        : json(SESSION),
    );
    await signIn("+989121234567", "pw");
    assert.equal(getState().status, "authenticated");

    stub(() => json({ error: "expired" }, 401));
    assert.equal(await refresh(), false);
    assert.equal(getState().status, "anonymous");
  });

  it("keeps the session and reports unavailable on a server failure", async () => {
    stub(({ url }) =>
      url.endsWith("/auth/login")
        ? json({ access_token: "tok" })
        : json(SESSION),
    );
    await signIn("+989121234567", "pw");
    assert.equal(getState().status, "authenticated");

    stub(() => json({ error: "down" }, 500));
    assert.equal(await refresh(), false);
    const state = getState();
    assert.equal(state.status, "unavailable");
    if (state.status === "unavailable") {
      assert.equal(state.reason, "unreachable");
    }
  });

  it("reports a boot timeout as unavailable instead of hanging", async () => {
    const timer = fakeTimer();
    try {
      stub(() => new Promise<Response>(() => {}));
      const pending = refresh();
      timer.trigger();
      assert.equal(await pending, false);
      const state = getState();
      assert.equal(state.status, "unavailable");
      if (state.status === "unavailable") {
        assert.equal(state.reason, "timeout");
      }
    } finally {
      timer.restore();
    }
  });

  it("retries after an unavailable boot and reaches the authenticated state", async () => {
    stub(() => json({ error: "down" }, 500));
    assert.equal(await refresh(), false);
    assert.equal(getState().status, "unavailable");

    stub(({ url }) =>
      url.endsWith("/auth/refresh")
        ? json({ access_token: "tok" })
        : json(SESSION),
    );
    assert.equal(await retry(), true);
    assert.equal(getState().status, "authenticated");
  });

  it("uses an 8 s boot budget and a 15 s request budget", () => {
    assert.equal(BOOT_TIMEOUT_MS, 8_000);
    assert.equal(REQUEST_TIMEOUT_MS, 15_000);
  });
});

describe("authenticatedRequest", () => {
  it("adds the bearer token and retries once after a refresh on 401", async () => {
    let apiHits = 0;
    stub(({ url, init }) => {
      if (url.endsWith("/auth/login")) return json({ access_token: "old" });
      if (url.endsWith("/auth/refresh")) return json({ access_token: "new" });
      if (url.endsWith("/auth/session")) return json(SESSION);
      apiHits += 1;
      const token = new Headers(init?.headers).get("Authorization");
      return token === "Bearer new" ? json({ ok: true }) : json({}, 401);
    });
    await signIn("+989121234567", "pw");
    const response = await authenticatedRequest("/balances");
    assert.equal(response.status, 200);
    assert.equal(apiHits, 2);
  });

  it("rejects a hung API call when the budget expires", async () => {
    stub(() => new Promise<Response>(() => {}));
    const timer = fakeTimer();
    try {
      const pending = authenticatedRequest("/balances");
      timer.trigger();
      await assert.rejects(
        pending,
        (error: unknown) =>
          (error as { name?: string }).name === "TimeoutError",
      );
    } finally {
      timer.restore();
    }
  });
});

describe("signOut", () => {
  it("drops the session immediately even if logout fails", async () => {
    stub(({ url }) =>
      url.endsWith("/auth/login")
        ? json({ access_token: "tok" })
        : json(SESSION),
    );
    await signIn("+989121234567", "pw");
    stub(() => {
      throw new Error("offline");
    });
    await signOut();
    assert.equal(getState().status, "anonymous");
  });
});

describe("organization session", () => {
  const ORGS = [
    { id: "org-a", name: "Anabi" },
    { id: "org-b", name: "Saffron" },
  ];

  function stubSession(orgs: unknown) {
    stub(({ url }) => {
      if (url.endsWith("/auth/login")) return json({ access_token: "tok" });
      if (url.endsWith("/auth/session")) return json(SESSION);
      if (url.endsWith("/orgs")) return json(orgs);
      return json({}, 404);
    });
  }

  it("auto-selects the only organization", async () => {
    stubSession({ orgs: [ORGS[0]], active_org_id: "org-a" });
    await signIn("+989121234567", "pw");
    await loadOrgs();

    const state = getState();
    assert.equal(state.status, "authenticated");
    if (state.status === "authenticated") {
      assert.equal(state.session.orgs.length, 1);
      assert.equal(state.session.org?.id, "org-a");
      assert.equal(state.session.orgsLoaded, true);
    }
  });

  it("keeps the organization the session names without a switch on boot", async () => {
    stub(({ url }) => {
      if (url.endsWith("/auth/login")) return json({ access_token: "tok" });
      if (url.endsWith("/auth/session"))
        return json({ ...SESSION, org_id: "org-a" });
      if (url.endsWith("/orgs")) return json({ orgs: [ORGS[0]] });
      return json({}, 404);
    });
    await signIn("+989121234567", "pw");
    await loadOrgs();

    const state = getState();
    assert.equal(state.status, "authenticated");
    if (state.status === "authenticated") {
      assert.equal(state.session.org?.id, "org-a");
      assert.equal(state.session.orgsLoaded, true);
    }
    assert.equal(
      calls.some((call) => call.url.endsWith("/session/org")),
      false,
    );
  });

  it("binds the token silently when a single organization has no active claim", async () => {
    const calls: string[] = [];
    stub(({ url }) => {
      calls.push(url);
      if (url.endsWith("/auth/login")) return json({ access_token: "tok" });
      if (url.endsWith("/session/org"))
        return json({ access_token: "tok-org" });
      if (url.endsWith("/auth/session")) return json(SESSION);
      if (url.endsWith("/orgs")) return json({ orgs: [ORGS[0]] });
      return json({}, 404);
    });
    await signIn("+989121234567", "pw");
    await loadOrgs();

    const state = getState();
    assert.equal(state.status, "authenticated");
    if (state.status === "authenticated") {
      assert.equal(state.session.org?.id, "org-a");
    }
    assert.equal(
      calls.some((url) => url.endsWith("/session/org")),
      true,
    );
  });

  it("stores the new access token after a switch", async () => {
    let probeAuth: string | null = null;
    stub(({ url, init }) => {
      if (url.endsWith("/auth/login")) return json({ access_token: "tok" });
      if (url.endsWith("/auth/session")) return json(SESSION);
      if (url.endsWith("/session/org"))
        return json({ access_token: "tok-org" });
      if (url.endsWith("/probe")) {
        probeAuth = new Headers(init?.headers).get("Authorization");
        return json({ ok: true });
      }
      return json({}, 404);
    });
    await signIn("+989121234567", "pw");
    assert.equal(await switchOrg("org-b"), true);

    await authenticatedRequest("/probe");
    assert.equal(probeAuth, "Bearer tok-org");
  });

  it("keeps the current token when the switch is rejected", async () => {
    let probeAuth: string | null = null;
    stub(({ url, init }) => {
      if (url.endsWith("/auth/login")) return json({ access_token: "tok" });
      if (url.endsWith("/auth/session")) return json(SESSION);
      if (url.endsWith("/session/org")) return json({ error: "nope" }, 404);
      if (url.endsWith("/probe")) {
        probeAuth = new Headers(init?.headers).get("Authorization");
        return json({ ok: true });
      }
      return json({}, 404);
    });
    await signIn("+989121234567", "pw");
    assert.equal(await switchOrg("org-b"), false);

    await authenticatedRequest("/probe");
    assert.equal(probeAuth, "Bearer tok");
  });

  it("keeps the picker pending for several organizations with no active one", async () => {
    stubSession({ orgs: ORGS });
    await signIn("+989121234567", "pw");
    await loadOrgs();

    const state = getState();
    assert.equal(state.status, "authenticated");
    if (state.status === "authenticated") {
      assert.equal(state.session.orgs.length, 2);
      assert.equal(state.session.org, null);
      assert.equal(state.session.orgsLoaded, true);
    }
  });

  it("accepts a session with no organizations as the fallback account", async () => {
    stubSession({ orgs: [] });
    await signIn("+989121234567", "pw");
    await loadOrgs();

    const state = getState();
    assert.equal(state.status, "authenticated");
    if (state.status === "authenticated") {
      assert.equal(state.session.orgs.length, 0);
      assert.equal(state.session.org, null);
    }
  });
});

describe("organization rejection", () => {
  it("maps an unprovisioned organization from the session endpoint", async () => {
    stub(({ url }) =>
      url.endsWith("/auth/login")
        ? json({ access_token: "tok" })
        : json({ error: "org_not_provisioned" }, 403),
    );
    await signIn("+989121234567", "pw");

    const state = getState();
    assert.equal(state.status, "blocked");
    if (state.status === "blocked") {
      assert.deepEqual(state.block, { kind: "org" });
    }
  });

  it("reports a disabled module from a data call without ending the session", async () => {
    stub(({ url }) => {
      if (url.endsWith("/auth/login")) return json({ access_token: "tok" });
      if (url.endsWith("/auth/session")) return json(SESSION);
      return json({ error: "module_not_enabled", module: "inventory" }, 403);
    });
    await signIn("+989121234567", "pw");

    const response = await authenticatedRequest("/balances");
    assert.equal(response.status, 403);
    assert.equal(getState().status, "authenticated");
    assert.deepEqual(getAccessBlock(), {
      kind: "module",
      module: "inventory",
    });
  });
});

describe("tenant host", () => {
  const ORGS = [
    { id: "org-a", name: "Anabi" },
    { id: "org-b", name: "Saffron" },
  ];
  const realWindow = (globalThis as { window?: unknown }).window;

  function onHost(host: string | null) {
    (globalThis as { window?: unknown }).window =
      host === null ? undefined : { location: { host } };
  }

  function tenantBody(orgId: string, slug: string) {
    return {
      org_id: orgId,
      slug,
      name: slug,
      retired: false,
      branding: {
        display_name: slug,
        primary: "#B82132",
        accent: null,
        primary_foreground: "#FFFFFF",
        logo_url: null,
        icon_url: null,
      },
    };
  }

  /** The API as seen from a page on a tenant host. */
  function stubHostSession(options: {
    orgs: unknown;
    claimOrg?: string | null;
    tenant: unknown;
    tenantStatus?: number;
    switched?: string[];
  }) {
    let scopedOrg = options.claimOrg ?? null;
    stub(({ url, init }) => {
      if (url.endsWith("/auth/login")) return json({ access_token: "tok" });
      if (url.endsWith("/auth/session")) {
        // The claim follows the token: the switched token names the new org.
        const bearer = new Headers(init?.headers).get("Authorization");
        const claim =
          bearer === "Bearer tok-org" ? scopedOrg : options.claimOrg;
        return json({
          ...SESSION,
          org: claim ? { id: claim } : undefined,
        });
      }
      if (url.endsWith("/orgs")) return json(options.orgs);
      if (url.includes("/public/tenants/")) {
        return json(options.tenant, options.tenantStatus ?? 200);
      }
      if (url.endsWith("/session/org")) {
        const body = JSON.parse(String(init?.body ?? "{}")) as {
          org_id?: string;
        };
        options.switched?.push(body.org_id ?? "");
        scopedOrg = body.org_id ?? null;
        return json({ access_token: "tok-org" });
      }
      return json({}, 404);
    });
  }

  afterEach(() => {
    (globalThis as { window?: unknown }).window = realWindow;
  });

  it("marks a non-member of the host's organization and selects nothing", async () => {
    onHost("saffron.falak.manova.space");
    stubHostSession({
      orgs: { orgs: [ORGS[0]], active_org_id: "org-a" },
      tenant: tenantBody("org-b", "saffron"),
    });
    await signIn("+989121234567", "pw");
    await loadOrgs();

    const state = getState();
    assert.equal(state.status, "authenticated");
    if (state.status === "authenticated") {
      assert.deepEqual(state.session.hostMismatch, {
        slug: "saffron",
        name: "saffron",
      });
      assert.equal(state.session.org, null);
      assert.equal(state.session.orgsLoaded, true);
    }
  });

  it("switches the token to the host's organization for a member of several", async () => {
    onHost("saffron.falak.manova.space");
    const switched: string[] = [];
    stubHostSession({
      orgs: { orgs: ORGS, active_org_id: "org-a" },
      claimOrg: "org-a",
      tenant: tenantBody("org-b", "saffron"),
      switched,
    });
    await signIn("+989121234567", "pw");
    await loadOrgs();

    assert.deepEqual(switched, ["org-b"]);
    const state = getState();
    assert.equal(state.status, "authenticated");
    if (state.status === "authenticated") {
      assert.equal(state.session.org?.id, "org-b");
      assert.equal(state.session.hostMismatch ?? null, null);
    }
  });

  it("keeps a token that is already scoped to the host's organization", async () => {
    onHost("anabi.falak.manova.space");
    const switched: string[] = [];
    stubHostSession({
      orgs: { orgs: ORGS, active_org_id: "org-a" },
      claimOrg: "org-a",
      tenant: tenantBody("org-a", "anabi"),
      switched,
    });
    await signIn("+989121234567", "pw");
    await loadOrgs();

    assert.deepEqual(switched, []);
    const state = getState();
    if (state.status === "authenticated") {
      assert.equal(state.session.org?.id, "org-a");
      assert.equal(state.session.hostMismatch ?? null, null);
    }
  });

  it("does not offer the picker on a tenant host: the host decides", async () => {
    onHost("anabi.falak.manova.space");
    stubHostSession({
      orgs: { orgs: ORGS },
      tenant: tenantBody("org-a", "anabi"),
    });
    await signIn("+989121234567", "pw");
    await loadOrgs();

    const state = getState();
    if (state.status === "authenticated") {
      assert.equal(state.session.org?.id, "org-a");
    }
  });

  it("behaves as before on a host that names no tenant", async () => {
    onHost("legacy.demo.manova.space");
    const seen: string[] = [];
    stub(({ url }) => {
      seen.push(url);
      if (url.endsWith("/auth/login")) return json({ access_token: "tok" });
      if (url.endsWith("/auth/session")) return json(SESSION);
      if (url.endsWith("/orgs")) return json({ orgs: ORGS });
      return json({}, 404);
    });
    await signIn("+989121234567", "pw");
    await loadOrgs();

    assert.equal(
      seen.some((url) => url.includes("/public/tenants/")),
      false,
    );
    const state = getState();
    if (state.status === "authenticated") {
      assert.equal(state.session.org, null);
      assert.equal(state.session.hostMismatch ?? null, null);
    }
  });

  it("falls back to the account's own organization when the lookup fails", async () => {
    onHost("saffron.falak.manova.space");
    stubHostSession({
      orgs: { orgs: [ORGS[0]], active_org_id: "org-a" },
      claimOrg: "org-a",
      tenant: { error: "down" },
      tenantStatus: 503,
    });
    await signIn("+989121234567", "pw");
    await loadOrgs();

    const state = getState();
    if (state.status === "authenticated") {
      assert.equal(state.session.org?.id, "org-a");
      assert.equal(state.session.hostMismatch ?? null, null);
    }
  });
});
