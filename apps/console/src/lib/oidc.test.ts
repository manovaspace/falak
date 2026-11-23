import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  buildAuthorizeUrl,
  decideCallback,
  decodeClaims,
  expireCookie,
  failedResponse,
  homeResponse,
  idTokenNonceMatches,
  oidcConfig,
  parseDiscovery,
  parseSessionCookie,
  parseTokenResponse,
  parseTxCookie,
  pkceChallenge,
  publicUrl,
  randomToken,
  readCookie,
  serializeCookie,
  sessionFromTokens,
  tokenExpiresAt,
} from "./oidc";

function unsignedJwt(payload: Record<string, unknown>): string {
  const encode = (value: unknown) =>
    Buffer.from(JSON.stringify(value)).toString("base64url");
  return `${encode({ alg: "none", typ: "JWT" })}.${encode(payload)}.c2ln`;
}

describe("randomToken and PKCE", () => {
  it("builds a 64-character verifier from the 43-128 range using the unreserved charset", () => {
    const verifier = randomToken(48);
    assert.equal(verifier.length, 64);
    assert.match(verifier, /^[A-Za-z0-9\-._~]{43,128}$/);
  });

  it("produces different values on each call", () => {
    assert.notEqual(randomToken(16), randomToken(16));
  });

  it("matches the RFC 7636 appendix B S256 vector", async () => {
    const challenge = await pkceChallenge(
      "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk",
    );
    assert.equal(challenge, "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM");
  });
});

describe("buildAuthorizeUrl", () => {
  const url = new URL(
    buildAuthorizeUrl("https://idp.example/auth", {
      clientId: "falak-console",
      redirectUri: "https://console.example/auth/callback",
      state: "s1",
      nonce: "n1",
      codeChallenge: "c1",
    }),
  );

  it("sets the code flow parameters", () => {
    assert.equal(url.searchParams.get("response_type"), "code");
    assert.equal(url.searchParams.get("client_id"), "falak-console");
    assert.equal(
      url.searchParams.get("redirect_uri"),
      "https://console.example/auth/callback",
    );
    assert.equal(url.searchParams.get("state"), "s1");
    assert.equal(url.searchParams.get("nonce"), "n1");
    assert.equal(url.searchParams.get("code_challenge"), "c1");
  });

  it("uses S256 and the openid profile email scope", () => {
    assert.equal(url.searchParams.get("code_challenge_method"), "S256");
    assert.equal(url.searchParams.get("scope"), "openid profile email");
  });
});

describe("parseTokenResponse", () => {
  it("rejects a missing access_token", () => {
    assert.equal(parseTokenResponse({ expires_in: 300 }), null);
  });

  it("rejects a non-numeric expires_in", () => {
    assert.equal(
      parseTokenResponse({ access_token: "a", expires_in: "300" }),
      null,
    );
  });

  it("rejects non-object input without throwing", () => {
    assert.equal(parseTokenResponse(null), null);
    assert.equal(parseTokenResponse("text"), null);
  });

  it("accepts a minimal response and keeps optional fields", () => {
    assert.deepEqual(
      parseTokenResponse({
        access_token: "a",
        expires_in: 300,
        refresh_token: "r",
        id_token: "i",
      }),
      {
        accessToken: "a",
        expiresIn: 300,
        refreshToken: "r",
        idToken: "i",
      },
    );
    assert.deepEqual(parseTokenResponse({ access_token: "a", expires_in: 1 }), {
      accessToken: "a",
      expiresIn: 1,
    });
  });
});

describe("tokenExpiresAt", () => {
  it("subtracts a 30 second safety margin", () => {
    assert.equal(tokenExpiresAt(1_000_000, 300), 1_000_000 + 300_000 - 30_000);
  });
});

describe("sessionFromTokens", () => {
  it("keeps the previous refresh token when the response does not rotate it", () => {
    const session = sessionFromTokens(
      { accessToken: "new", expiresIn: 60 },
      0,
      "old-refresh",
    );
    assert.equal(session.accessToken, "new");
    assert.equal(session.refreshToken, "old-refresh");
    assert.equal(session.expiresAt, 30_000);
  });
});

describe("decodeClaims", () => {
  it("reads sub, name, email and isStaff from an unsigned JWT", () => {
    const token = unsignedJwt({
      sub: "user-1",
      name: "Ada Admin",
      email: "ada@example.test",
      realm_access: { roles: ["staff"] },
    });
    assert.deepEqual(decodeClaims(token), {
      subject: "user-1",
      name: "Ada Admin",
      email: "ada@example.test",
      isStaff: true,
    });
  });

  it("reports isStaff false without the staff role", () => {
    const claims = decodeClaims(
      unsignedJwt({ sub: "user-2", realm_access: { roles: ["viewer"] } }),
    );
    assert.equal(claims?.isStaff, false);
    assert.equal(claims?.name, null);
    assert.equal(claims?.email, null);
  });

  it("returns null for malformed input", () => {
    assert.equal(decodeClaims("not-a-jwt"), null);
    assert.equal(decodeClaims("a.!!!.c"), null);
    assert.equal(decodeClaims(unsignedJwt({ name: "no sub" })), null);
  });
});

describe("idTokenNonceMatches", () => {
  it("compares the nonce claim", () => {
    const token = unsignedJwt({ sub: "u", nonce: "expected" });
    assert.equal(idTokenNonceMatches(token, "expected"), true);
    assert.equal(idTokenNonceMatches(token, "other"), false);
    assert.equal(idTokenNonceMatches("garbage", "expected"), false);
  });
});

describe("decideCallback", () => {
  const tx = { state: "s", nonce: "n", verifier: "v" };

  it("accepts a matching state and code", () => {
    assert.deepEqual(
      decideCallback({ code: "c", state: "s", error: null }, tx),
      { ok: true, code: "c", tx },
    );
  });

  it("fails on an error parameter", () => {
    assert.deepEqual(
      decideCallback({ code: "c", state: "s", error: "access_denied" }, tx),
      { ok: false },
    );
  });

  it("fails on a missing code or state", () => {
    assert.deepEqual(
      decideCallback({ code: null, state: "s", error: null }, tx),
      { ok: false },
    );
    assert.deepEqual(
      decideCallback({ code: "c", state: null, error: null }, tx),
      { ok: false },
    );
  });

  it("fails on a state mismatch or a missing transaction cookie", () => {
    assert.deepEqual(
      decideCallback({ code: "c", state: "other", error: null }, tx),
      { ok: false },
    );
    assert.deepEqual(
      decideCallback({ code: "c", state: "s", error: null }, null),
      { ok: false },
    );
  });
});

describe("cookie helpers", () => {
  it("parses a transaction cookie and rejects malformed values", () => {
    assert.deepEqual(
      parseTxCookie(JSON.stringify({ state: "s", nonce: "n", verifier: "v" })),
      { state: "s", nonce: "n", verifier: "v" },
    );
    assert.equal(parseTxCookie("{bad json"), null);
    assert.equal(parseTxCookie(JSON.stringify({ state: "s" })), null);
    assert.equal(parseTxCookie(null), null);
  });

  it("parses a session cookie and rejects malformed values", () => {
    assert.deepEqual(
      parseSessionCookie(
        JSON.stringify({ accessToken: "a", refreshToken: "r", expiresAt: 5 }),
      ),
      { accessToken: "a", refreshToken: "r", expiresAt: 5 },
    );
    assert.deepEqual(
      parseSessionCookie(JSON.stringify({ accessToken: "a", expiresAt: 5 })),
      { accessToken: "a", refreshToken: null, expiresAt: 5 },
    );
    assert.equal(
      parseSessionCookie(JSON.stringify({ accessToken: "", expiresAt: 5 })),
      null,
    );
    assert.equal(
      parseSessionCookie(JSON.stringify({ accessToken: "a", expiresAt: "5" })),
      null,
    );
  });

  it("reads one named cookie from a Cookie header", () => {
    const header = "other=1; falak_oidc_tx=%7B%7D; x=y";
    assert.equal(readCookie(header, "falak_oidc_tx"), "{}");
    assert.equal(readCookie(header, "missing"), null);
    assert.equal(readCookie(null, "falak_oidc_tx"), null);
  });

  it("serializes httpOnly SameSite=Lax cookies with Secure only when asked", () => {
    const plain = serializeCookie("c", "v", {
      maxAgeSeconds: 600,
      secure: false,
    });
    assert.match(plain, /^c=v; Path=\/; Max-Age=600; HttpOnly; SameSite=Lax$/);

    const secure = serializeCookie("c", "v", {
      maxAgeSeconds: 600,
      secure: true,
    });
    assert.ok(secure.endsWith("; Secure"));
  });

  it("expires a cookie with max-age=0", () => {
    assert.match(expireCookie("c", false), /^c=; Path=\/; Max-Age=0; HttpOnly/);
  });
});

describe("parseDiscovery and oidcConfig", () => {
  it("requires authorization and token endpoints", () => {
    assert.equal(parseDiscovery({ authorization_endpoint: "https://a" }), null);
    const doc = parseDiscovery({
      authorization_endpoint: "https://idp.example/auth",
      token_endpoint: "https://idp.example/token",
      end_session_endpoint: "https://idp.example/logout",
    });
    assert.equal(doc?.tokenEndpoint, "https://idp.example/token");
    assert.equal(doc?.endSessionEndpoint, "https://idp.example/logout");
  });

  it("uses the defaults when the env values are unset", () => {
    assert.deepEqual(oidcConfig({}), {
      issuer: "https://identity.internal.manova.space/realms/staff",
      clientId: "falak-console",
    });
  });

  it("throws a clear error for an invalid issuer", () => {
    assert.throws(
      () => oidcConfig({ FALAK_OIDC_ISSUER: "not a url" }),
      /FALAK_OIDC_ISSUER/,
    );
  });
});

describe("public redirects", () => {
  const forwarded = (host: string) =>
    new Request("http://0.0.0.0:10103/auth/callback?error=x", {
      headers: {
        "x-forwarded-host": host,
        "x-forwarded-proto": "https",
      },
    });

  it("sends the home redirect to the forwarded public origin, not the bind address", () => {
    const response = homeResponse(
      forwarded("console.falak.demo.manova.space"),
      [],
    );
    assert.equal(
      response.headers.get("location"),
      "https://console.falak.demo.manova.space/",
    );
  });

  it("sends the failed-auth redirect to the forwarded public origin", () => {
    const response = failedResponse(
      forwarded("console.falak.demo.manova.space"),
    );
    assert.equal(
      response.headers.get("location"),
      "https://console.falak.demo.manova.space/?auth=failed",
    );
  });

  it("builds a public path from the request origin", () => {
    assert.equal(
      publicUrl(forwarded("console.falak.demo.manova.space"), "/settings"),
      "https://console.falak.demo.manova.space/settings",
    );
  });
});
