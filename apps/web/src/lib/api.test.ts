import assert from "node:assert/strict";
import { afterEach, beforeEach, describe, it } from "node:test";
import { apiErrorCode, OpsApiError } from "@falak/core";
import { requestJson } from "./api";
import { resetForTests, signIn } from "./auth-client";

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });

const SESSION = { subject: "u1", roles: ["admin"], permissions: ["x"] };
const realFetch = globalThis.fetch;

function stub(handler: (url: string) => Response) {
  globalThis.fetch = (async (input: RequestInfo | URL) =>
    handler(String(input))) as typeof fetch;
}

beforeEach(() => {
  resetForTests();
});
afterEach(() => {
  globalThis.fetch = realFetch;
});

describe("requestJson errors", () => {
  it("carries the envelope code and details on the thrown OpsApiError", async () => {
    stub((url) => {
      if (url.endsWith("/auth/login")) return json({ access_token: "tok" });
      if (url.endsWith("/auth/session")) return json(SESSION);
      return json(
        {
          statusCode: 403,
          error: "subscription_expired",
          message: "subscription has ended",
          requestId: "req-9",
          details: { subscription_state: "expired" },
        },
        403,
      );
    });
    await signIn("+989121234567", "pw");

    const failure = await requestJson("/receivers").then(
      () => null,
      (error: unknown) => error,
    );
    assert.ok(failure instanceof OpsApiError);
    assert.equal(failure.status, 403);
    assert.equal(failure.requestId, "req-9");
    assert.equal(apiErrorCode(failure), "subscription_expired");
    assert.deepEqual(failure.details, { subscription_state: "expired" });
  });
});
