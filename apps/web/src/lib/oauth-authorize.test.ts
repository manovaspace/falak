import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { renderHook, waitFor } from "@testing-library/react";
import { createElement, type ReactNode } from "react";
import {
  useOrgMcpAudit,
  useOrgMcpConnections,
  useOrgMcpSettings,
  useRevokeOrgMcpConnection,
  useUpdateOrgMcpSettings,
} from "../features/org/api/mcp";
import {
  buildOAuthCallbackUrl,
  defaultMcpResource,
  listOAuthConnections,
  parseOAuthAuthorizeParams,
  requestMcpAccess,
  revokeOAuthConnection,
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

describe("MCP endpoint URL", () => {
  const originalMcpUrl = process.env.NEXT_PUBLIC_MCP_URL;

  afterEach(() => {
    if (originalMcpUrl === undefined) {
      delete process.env.NEXT_PUBLIC_MCP_URL;
    } else {
      process.env.NEXT_PUBLIC_MCP_URL = originalMcpUrl;
    }
  });

  it("uses NEXT_PUBLIC_MCP_URL when set", () => {
    process.env.NEXT_PUBLIC_MCP_URL = "https://mcp.example.test/mcp";
    assert.equal(
      defaultMcpResource("https://auth.falak.manova.space"),
      "https://mcp.example.test/mcp",
    );
    assert.equal(
      defaultMcpResource("https://auth.falak.demo.manova.space"),
      "https://mcp.example.test/mcp",
    );
  });

  it("falls back to host mapping when NEXT_PUBLIC_MCP_URL is unset or blank", () => {
    delete process.env.NEXT_PUBLIC_MCP_URL;
    assert.equal(
      defaultMcpResource("https://auth.falak.manova.space"),
      "https://mcp.falak.manova.space/mcp",
    );
    process.env.NEXT_PUBLIC_MCP_URL = "   ";
    assert.equal(
      defaultMcpResource("https://auth.falak.demo.manova.space"),
      "https://mcp.falak.demo.manova.space/mcp",
    );
  });
});

type FetchCall = {
  path: string;
  method: string;
  body: unknown;
};

function stubFetch(handler: (call: FetchCall) => Response) {
  const calls: FetchCall[] = [];
  const originalFetch = globalThis.fetch;
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(String(input), "http://falak.test");
    const raw =
      init?.body instanceof ArrayBuffer
        ? new TextDecoder().decode(init.body)
        : init?.body
          ? String(init.body)
          : "";
    const call = {
      path: `${url.pathname}${url.search}`,
      method: init?.method ?? "GET",
      body: raw ? JSON.parse(raw) : undefined,
    };
    calls.push(call);
    return handler(call);
  }) as typeof fetch;
  return {
    calls,
    restore: () => {
      globalThis.fetch = originalFetch;
    },
  };
}

function jsonResponse(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

let testQueryClient: QueryClient;

function TestQueryWrapper({ children }: { children: ReactNode }) {
  return createElement(
    QueryClientProvider,
    { client: testQueryClient },
    children,
  );
}

function makeClient() {
  testQueryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return testQueryClient;
}

describe("typed MCP hooks", () => {
  let restoreFetch: (() => void) | null = null;

  afterEach(() => {
    restoreFetch?.();
    restoreFetch = null;
  });

  it("reads and updates organization MCP settings through the generated client", async () => {
    const stub = stubFetch((call) =>
      call.method === "PUT"
        ? jsonResponse({
            writes_enabled: true,
            max_write_amount_minor_units: 5000000,
          })
        : jsonResponse({
            writes_enabled: false,
            max_write_amount_minor_units: null,
          }),
    );
    restoreFetch = stub.restore;
    const client = makeClient();
    const wrapper = TestQueryWrapper;

    const settings = renderHook(() => useOrgMcpSettings(), { wrapper });
    await waitFor(() => assert.equal(settings.result.current.isSuccess, true));
    assert.equal(settings.result.current.data?.writes_enabled, false);
    assert.equal(
      settings.result.current.data?.max_write_amount_minor_units,
      null,
    );

    const update = renderHook(() => useUpdateOrgMcpSettings(), { wrapper });
    update.result.current.mutate({
      writes_enabled: true,
      max_write_amount_minor_units: 5000000,
      reason: "enable writes",
    });
    await waitFor(() => assert.equal(update.result.current.isSuccess, true));
    assert.equal(
      client.getQueryData<{ writes_enabled: boolean }>(["iam", "mcp-settings"])
        ?.writes_enabled,
      true,
    );

    const putCall = stub.calls.find((call) => call.method === "PUT");
    assert.ok(putCall);
    assert.equal(putCall.path, "/api/v1/iam/mcp-settings");
    assert.deepEqual(putCall.body, {
      writes_enabled: true,
      max_write_amount_minor_units: 5000000,
      reason: "enable writes",
    });
  });

  it("lists connections, revokes one, and reads the MCP audit log", async () => {
    const stub = stubFetch((call) => {
      if (call.method === "DELETE") return jsonResponse({ status: "revoked" });
      if (call.path.startsWith("/api/v1/oauth/connections")) {
        return jsonResponse({
          connections: [
            {
              id: "conn-1",
              user_id: "user-1",
              org_id: "org-1",
              client_id: "chatgpt-mcp",
              client_name: "ChatGPT",
              scopes: ["mcp:read"],
              created_at: "2026-12-14T10:00:00Z",
            },
          ],
        });
      }
      return jsonResponse({
        items: [
          {
            id: "audit-1",
            org_id: "org-1",
            subject: "user-1",
            client_id: "chatgpt-mcp",
            connection_id: "conn-1",
            tool_name: "stock_levels",
            arguments_digest: "abc",
            scopes: [],
            decision: "denied",
            deny_reason: "missing_permission",
            unmasked_categories: ["inventory_cost"],
            row_count: 0,
            duration_ms: 12,
            created_at: "2026-12-14T10:10:00Z",
          },
        ],
        page: 1,
        page_size: 20,
        total: 1,
      });
    });
    restoreFetch = stub.restore;
    makeClient();
    const wrapper = TestQueryWrapper;

    const connections = renderHook(() => useOrgMcpConnections(), { wrapper });
    await waitFor(() =>
      assert.equal(connections.result.current.isSuccess, true),
    );
    assert.equal(connections.result.current.data?.[0]?.client_name, "ChatGPT");

    const revoke = renderHook(() => useRevokeOrgMcpConnection(), { wrapper });
    revoke.result.current.mutate("conn-1");
    await waitFor(() => assert.equal(revoke.result.current.isSuccess, true));

    const audit = renderHook(
      () =>
        useOrgMcpAudit({
          decision: "denied",
          subject: "user-1",
          toolName: "stock_levels",
        }),
      { wrapper },
    );
    await waitFor(() => assert.equal(audit.result.current.isSuccess, true));
    assert.equal(
      audit.result.current.data?.pages[0]?.items[0]?.deny_reason,
      "missing_permission",
    );

    const paths = stub.calls.map((call) => `${call.method} ${call.path}`);
    assert.ok(paths.includes("GET /api/v1/oauth/connections?scope=org"));
    assert.ok(
      paths.includes(
        "DELETE /api/v1/oauth/connections/conn-1?reason=admin_revoked",
      ),
    );
    assert.ok(
      paths.includes(
        "GET /api/v1/iam/mcp-audit?decision=denied&subject=user-1&tool_name=stock_levels&page_size=20",
      ),
    );
  });

  it("keeps the self-service connection helpers on the generated client", async () => {
    const stub = stubFetch((call) => {
      if (call.method === "DELETE") return jsonResponse({ status: "revoked" });
      if (call.method === "POST") {
        return jsonResponse({}, 201);
      }
      return jsonResponse({ connections: [] });
    });
    restoreFetch = stub.restore;

    assert.deepEqual(await listOAuthConnections({ scope: "self" }), []);
    await revokeOAuthConnection("conn-1", "user_revoked");
    await requestMcpAccess("please");

    const paths = stub.calls.map((call) => `${call.method} ${call.path}`);
    assert.ok(paths.includes("GET /api/v1/oauth/connections"));
    assert.ok(
      paths.includes(
        "DELETE /api/v1/oauth/connections/conn-1?reason=user_revoked",
      ),
    );
    const post = stub.calls.find((call) => call.method === "POST");
    assert.ok(post);
    assert.equal(post.path, "/api/v1/me/access-requests");
    assert.equal(
      (post.body as { permission?: string }).permission,
      "settings.mcp.use",
    );
  });
});
