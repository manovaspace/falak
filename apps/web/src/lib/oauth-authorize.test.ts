import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  buildOAuthCallbackUrl,
  defaultMcpResource,
  parseOAuthAuthorizeParams,
} from "./oauth-authorize";

const VALID_CHALLENGE = "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM";

describe("oauth authorize parameter parsing", () => {
  it("accepts a valid PKCE S256 request and defaults mcp:read + resource", () => {
    const params = new URLSearchParams({
      response_type: "code",
      client_id: "chatgpt-mcp",
      redirect_uri: "https://chatgpt.com/connector_platform_oauth_redirect",
      code_challenge: VALID_CHALLENGE,
      code_challenge_method: "S256",
      state: "xyz",
    });
    const parsed = parseOAuthAuthorizeParams(
      params,
      "https://auth.falak.demo.manova.space",
    );
    assert.ok(parsed);
    assert.equal(parsed.clientId, "chatgpt-mcp");
    assert.deepEqual(parsed.scopes, ["mcp:read"]);
    assert.equal(parsed.resource, "https://mcp.falak.demo.manova.space/mcp");
    assert.equal(parsed.state, "xyz");
  });

  it("maps prod auth host to prod mcp host", () => {
    assert.equal(
      defaultMcpResource("https://auth.falak.manova.space"),
      "https://mcp.falak.manova.space/mcp",
    );
  });

  it("accepts a Gemini Connected Apps PKCE S256 request", () => {
    const params = new URLSearchParams({
      response_type: "code",
      client_id: "gemini-mcp",
      redirect_uri: "https://oauth-redirect.googleusercontent.com/r/falak-demo",
      code_challenge: VALID_CHALLENGE,
      code_challenge_method: "S256",
      resource: "https://mcp.falak.demo.manova.space/mcp",
      state: "gem-1",
    });
    const parsed = parseOAuthAuthorizeParams(
      params,
      "https://auth.falak.demo.manova.space",
    );
    assert.ok(parsed);
    assert.equal(parsed.clientId, "gemini-mcp");
    assert.equal(
      parsed.redirectUri,
      "https://oauth-redirect.googleusercontent.com/r/falak-demo",
    );
    assert.equal(parsed.resource, "https://mcp.falak.demo.manova.space/mcp");
  });

  it("rejects missing S256, plain method, non-https redirects, or fragments", () => {
    const base = {
      response_type: "code",
      client_id: "chatgpt-mcp",
      redirect_uri: "https://chatgpt.com/connector_platform_oauth_redirect",
      code_challenge: VALID_CHALLENGE,
      code_challenge_method: "S256",
    };
    assert.equal(
      parseOAuthAuthorizeParams(
        new URLSearchParams({ ...base, code_challenge_method: "plain" }),
      ),
      null,
    );
    assert.equal(
      parseOAuthAuthorizeParams(
        new URLSearchParams({
          ...base,
          redirect_uri: "http://evil.example.com/cb",
        }),
      ),
      null,
    );
    assert.equal(
      parseOAuthAuthorizeParams(
        new URLSearchParams({
          ...base,
          redirect_uri: "https://chatgpt.com/cb#frag",
        }),
      ),
      null,
    );
    assert.ok(
      parseOAuthAuthorizeParams(
        new URLSearchParams({
          ...base,
          redirect_uri: "http://127.0.0.1:4321/cb",
        }),
      ),
    );
  });

  it("builds callback URLs preserving state", () => {
    assert.equal(
      buildOAuthCallbackUrl("https://chatgpt.com/cb", {
        code: "abc",
        state: "s1",
      }),
      "https://chatgpt.com/cb?code=abc&state=s1",
    );
    assert.equal(
      buildOAuthCallbackUrl("https://chatgpt.com/cb", {
        error: "access_denied",
        state: "s1",
      }),
      "https://chatgpt.com/cb?error=access_denied&state=s1",
    );
  });
});
