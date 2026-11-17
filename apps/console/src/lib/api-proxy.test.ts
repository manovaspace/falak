import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  apiOrigin,
  DEFAULT_API_ORIGIN,
  forwardedHeaders,
  upstreamPath,
  upstreamUrl,
} from "./api-proxy";

describe("upstreamPath", () => {
  it("maps the proxy prefix onto the upstream path", () => {
    assert.equal(
      upstreamPath("/api-proxy/api/v1/meta/version"),
      "/api/v1/meta/version",
    );
  });

  it("keeps percent-encoded segments as sent", () => {
    assert.equal(
      upstreamPath("/api-proxy/api/v1/items/a%2Fb%20c"),
      "/api/v1/items/a%2Fb%20c",
    );
  });

  it("rejects a missing prefix", () => {
    assert.equal(upstreamPath("/api/v1/meta/version"), null);
    assert.equal(upstreamPath("/api-proxyx/api/v1/meta"), null);
  });

  it("rejects an empty proxy path or an empty segment", () => {
    assert.equal(upstreamPath("/api-proxy/"), null);
    assert.equal(upstreamPath("/api-proxy/api//v1"), null);
    assert.equal(upstreamPath("/api-proxy/api/v1/"), null);
  });

  it("rejects dot segments, raw or encoded, so the path cannot climb", () => {
    assert.equal(upstreamPath("/api-proxy/api/../secret"), null);
    assert.equal(upstreamPath("/api-proxy/api/./v1"), null);
    assert.equal(upstreamPath("/api-proxy/api/%2e%2e/secret"), null);
    assert.equal(upstreamPath("/api-proxy/api/%2E/v1"), null);
  });

  it("rejects segments that are not valid percent-encoding", () => {
    assert.equal(upstreamPath("/api-proxy/api/%E0%A4%A"), null);
  });
});

describe("upstreamUrl", () => {
  it("joins origin, upstream path and query string", () => {
    assert.equal(
      upstreamUrl(
        "http://api.internal:10101",
        "/api-proxy/api/v1/items",
        "?page=2&page_size=50",
      ),
      "http://api.internal:10101/api/v1/items?page=2&page_size=50",
    );
  });

  it("returns null when the path is not proxyable", () => {
    assert.equal(
      upstreamUrl("http://api.internal:10101", "/api-proxy/../x", ""),
      null,
    );
  });
});

describe("apiOrigin", () => {
  it("reads API_INTERNAL_URL and strips trailing slashes", () => {
    assert.equal(
      apiOrigin({ API_INTERNAL_URL: "http://falak-api:10101//" }),
      "http://falak-api:10101",
    );
  });

  it("falls back to the same default as next.config.ts", () => {
    assert.equal(apiOrigin({}), DEFAULT_API_ORIGIN);
    assert.equal(apiOrigin({ API_INTERNAL_URL: "" }), DEFAULT_API_ORIGIN);
  });
});

describe("forwardedHeaders", () => {
  it("never forwards the cookie, the host or a caller Authorization", () => {
    const incoming = new Headers({
      cookie: "falak_staff_session=secret",
      host: "console.example.test",
      authorization: "Bearer caller-supplied",
      "proxy-authorization": "Basic abc",
    });
    const out = forwardedHeaders(incoming, "access-token");
    assert.equal(out.get("cookie"), null);
    assert.equal(out.get("host"), null);
    assert.equal(out.get("proxy-authorization"), null);
    assert.equal(out.get("authorization"), "Bearer access-token");
  });

  it("keeps content-type, accept and the rest of the caller headers", () => {
    const incoming = new Headers({
      "content-type": "multipart/form-data; boundary=x",
      accept: "application/json",
      "accept-language": "fa",
      "idempotency-key": "k-1",
      connection: "keep-alive",
    });
    const out = forwardedHeaders(incoming, "access-token");
    assert.equal(out.get("content-type"), "multipart/form-data; boundary=x");
    assert.equal(out.get("accept"), "application/json");
    assert.equal(out.get("accept-language"), "fa");
    assert.equal(out.get("idempotency-key"), "k-1");
    assert.equal(out.get("connection"), null);
  });

  it("sets exactly one Authorization header even when the caller sent one in another case", () => {
    const incoming = new Headers({ Authorization: "Bearer caller" });
    const out = forwardedHeaders(incoming, "access-token");
    const entries = [...out.entries()].filter(
      ([name]) => name === "authorization",
    );
    assert.deepEqual(entries, [["authorization", "Bearer access-token"]]);
  });
});
