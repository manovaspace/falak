import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { callbackUri, isSecureRequest } from "./oidc";

describe("request origin behind a TLS proxy", () => {
  it("uses the forwarded https scheme and host for the redirect URI", () => {
    const request = new Request("http://internal:10103/auth/login", {
      headers: {
        "x-forwarded-proto": "https",
        "x-forwarded-host": "console.falak.demo.manova.space",
      },
    });
    assert.equal(
      callbackUri(request),
      "https://console.falak.demo.manova.space/auth/callback",
    );
    assert.equal(isSecureRequest(request), true);
  });

  it("keeps the request's own origin when no forwarded headers are sent", () => {
    const request = new Request("http://localhost:10103/auth/login");
    assert.equal(callbackUri(request), "http://localhost:10103/auth/callback");
    assert.equal(isSecureRequest(request), false);
  });
});
