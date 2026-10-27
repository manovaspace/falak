import assert from "node:assert/strict";
import { afterEach, beforeEach, describe, it } from "node:test";
import {
  AuthError,
  authenticatedRequest,
  getState,
  refresh,
  resetForTests,
  signIn,
  signOut,
} from "./auth-client";

type Call = { url: string; init?: RequestInit };

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });

const SESSION = {
  subject: "u1",
  roles: ["admin", "bogus"],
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
