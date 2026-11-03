import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  handleOrgSwitch,
  REFRESH_COOKIE,
  REFRESH_COOKIE_MAX_AGE_SECONDS,
  REFRESH_COOKIE_PATH,
} from "./org-session";

type Call = { url: string; init?: RequestInit };

function stubFetch(handler: (call: Call) => Response | Promise<Response>) {
  const calls: Call[] = [];
  const fetchImpl = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const call = { url: String(input), init };
    calls.push(call);
    return handler(call);
  }) as typeof fetch;
  return { fetchImpl, calls };
}

const NOW = new Date("2026-11-03T10:00:00.000Z");

const input = {
  orgId: "org-b",
  refreshToken: "old-refresh",
  apiBase: "http://api.internal",
  secure: true,
  now: NOW,
};

describe("organization switch route logic", () => {
  it("forwards the org and refresh token, then rotates the cookie", async () => {
    const { fetchImpl, calls } = stubFetch(() =>
      Response.json({
        access_token: "new-access",
        refresh_token: "rotated-refresh",
        expires_at: "2026-11-03T10:15:00.000Z",
      }),
    );

    const outcome = await handleOrgSwitch({ ...input, fetchImpl });

    assert.equal(outcome.status, 200);
    assert.deepEqual(JSON.parse(String(calls[0]?.init?.body)), {
      org_id: "org-b",
      refresh_token: "old-refresh",
    });
    assert.equal(calls[0]?.url, "http://api.internal/api/v1/session/org");
    assert.equal(calls[0]?.init?.method, "POST");

    assert.deepEqual(outcome.body, {
      access_token: "new-access",
      expires_at: "2026-11-03T10:15:00.000Z",
    });
    assert.equal(outcome.cookie?.name, REFRESH_COOKIE);
    assert.equal(outcome.cookie?.value, "rotated-refresh");
    assert.equal(outcome.cookie?.options.path, REFRESH_COOKIE_PATH);
    assert.equal(outcome.cookie?.options.httpOnly, true);
    assert.equal(outcome.cookie?.options.secure, true);
    assert.equal(outcome.cookie?.options.sameSite, "strict");
    assert.equal(
      outcome.cookie?.options.expires.getTime(),
      NOW.getTime() + REFRESH_COOKIE_MAX_AGE_SECONDS * 1000,
    );
  });

  it("never returns the refresh token in the response body", async () => {
    const { fetchImpl } = stubFetch(() =>
      Response.json({
        access_token: "new-access",
        refresh_token: "rotated-refresh",
        expires_at: "2026-11-03T10:15:00.000Z",
      }),
    );

    const outcome = await handleOrgSwitch({ ...input, fetchImpl });
    assert.equal(
      JSON.stringify(outcome.body).includes("rotated-refresh"),
      false,
    );
  });

  it("refuses without a refresh cookie and does not call the gateway", async () => {
    const { fetchImpl, calls } = stubFetch(() => Response.json({}));
    const outcome = await handleOrgSwitch({
      ...input,
      refreshToken: null,
      fetchImpl,
    });
    assert.equal(outcome.status, 401);
    assert.deepEqual(outcome.body, { error: "session_expired" });
    assert.equal(outcome.cookie, undefined);
    assert.equal(calls.length, 0);
  });

  it("rejects a missing organization id", async () => {
    const { fetchImpl, calls } = stubFetch(() => Response.json({}));
    const outcome = await handleOrgSwitch({
      ...input,
      orgId: "",
      fetchImpl,
    });
    assert.equal(outcome.status, 400);
    assert.deepEqual(outcome.body, { error: "invalid_org" });
    assert.equal(calls.length, 0);
  });

  it("passes a module rejection through without a cookie", async () => {
    const fetchImpl = (async () =>
      new Response(
        JSON.stringify({ error: "module_not_enabled", module: "finance" }),
        {
          status: 403,
          headers: { "Content-Type": "application/json" },
        },
      )) as typeof fetch;
    const outcome = await handleOrgSwitch({ ...input, fetchImpl });
    assert.equal(outcome.status, 403);
    assert.deepEqual(outcome.body, {
      error: "module_not_enabled",
      module: "finance",
    });
    assert.equal(outcome.cookie, undefined);
  });

  it("reports an incomplete upstream response", async () => {
    const { fetchImpl } = stubFetch(() =>
      Response.json({ access_token: "new-access" }),
    );
    const outcome = await handleOrgSwitch({ ...input, fetchImpl });
    assert.equal(outcome.status, 502);
    assert.deepEqual(outcome.body, { error: "invalid_session_response" });
    assert.equal(outcome.cookie, undefined);
  });

  it("reports an unreachable gateway", async () => {
    const { fetchImpl } = stubFetch(() => {
      throw new Error("offline");
    });
    const outcome = await handleOrgSwitch({ ...input, fetchImpl });
    assert.equal(outcome.status, 502);
    assert.deepEqual(outcome.body, { error: "session_unavailable" });
  });

  it("marks the cookie secure only when asked", async () => {
    const { fetchImpl } = stubFetch(() =>
      Response.json({
        access_token: "new-access",
        refresh_token: "rotated-refresh",
      }),
    );
    const outcome = await handleOrgSwitch({
      ...input,
      secure: false,
      fetchImpl,
    });
    assert.equal(outcome.cookie?.options.secure, false);
  });
});
