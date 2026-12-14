import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { fireEvent, screen, waitFor } from "@testing-library/react";
import { queryClient } from "../../shared/query-client";
import {
  cleanup,
  renderWithProviders,
  resetTestSession,
  seedTestSession,
} from "../../test/render";
import { ConnectedAssistants } from "./ConnectedAssistants";

describe("ConnectedAssistants on /me", () => {
  const originalFetch = globalThis.fetch;

  afterEach(() => {
    cleanup();
    resetTestSession();
    queryClient.clear();
    globalThis.fetch = originalFetch;
  });

  it("lists connected AI assistants and lets user revoke one immediately", async () => {
    seedTestSession(["settings.mcp.use"], { subject: "user-1" });
    let revoked = false;
    globalThis.fetch = (async (
      input: RequestInfo | URL,
      init?: RequestInit,
    ) => {
      const url = new URL(
        typeof input === "string"
          ? input
          : input instanceof URL
            ? input.href
            : input.url,
        "http://falak.test",
      );
      if (
        url.pathname === "/api/v1/oauth/connections" &&
        (!init?.method || init.method === "GET")
      ) {
        return new Response(
          JSON.stringify({
            connections: revoked
              ? []
              : [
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
          }),
          { status: 200, headers: { "Content-Type": "application/json" } },
        );
      }
      if (
        url.pathname === "/api/v1/oauth/connections/conn-1" &&
        init?.method === "DELETE"
      ) {
        revoked = true;
        return new Response(JSON.stringify({ status: "revoked" }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        });
      }
      return new Response("not found", { status: 404 });
    }) as typeof fetch;

    renderWithProviders(<ConnectedAssistants />);

    await screen.findByText("ChatGPT");
    fireEvent.click(
      screen.getByRole("button", { name: /لغو دسترسی|Revoke access/i }),
    );
    const confirmBtns = await screen.findAllByRole("button", {
      name: /لغو دسترسی|Revoke access/i,
    });
    const confirmBtn = confirmBtns[confirmBtns.length - 1];
    assert.ok(confirmBtn);
    fireEvent.click(confirmBtn);

    await waitFor(() => {
      assert.equal(revoked, true);
    });
  });

  it("shows access request path when settings.mcp.use is missing", async () => {
    seedTestSession(["inventory.catalog.read"], { subject: "user-2" });
    let requestedPermission = "";
    globalThis.fetch = (async (
      input: RequestInfo | URL,
      init?: RequestInit,
    ) => {
      const url = new URL(
        typeof input === "string"
          ? input
          : input instanceof URL
            ? input.href
            : input.url,
        "http://falak.test",
      );
      if (url.pathname === "/api/v1/oauth/connections") {
        return new Response(JSON.stringify({ connections: [] }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        });
      }
      if (
        url.pathname === "/api/v1/me/access-requests" &&
        init?.method === "POST"
      ) {
        const body = JSON.parse(String(init.body ?? "{}")) as {
          permission?: string;
        };
        requestedPermission = body.permission ?? "";
        return new Response(
          JSON.stringify({
            id: "req-1",
            subject: "user-2",
            permission: requestedPermission,
            status: "pending",
          }),
          { status: 201, headers: { "Content-Type": "application/json" } },
        );
      }
      return new Response("not found", { status: 404 });
    }) as typeof fetch;

    renderWithProviders(<ConnectedAssistants />);

    const reqBtn = await screen.findByRole("button", {
      name: /درخواست دسترسی|Request access/i,
    });
    fireEvent.click(reqBtn);

    await waitFor(() => {
      assert.equal(requestedPermission, "settings.mcp.use");
    });
    assert.equal(
      screen.queryByText("https://mcp.falak.demo.manova.space/mcp"),
      null,
    );
  });

  it("displays the MCP server URL when the user has settings.mcp.use", async () => {
    seedTestSession(["settings.mcp.use"], { subject: "user-1" });
    globalThis.fetch = (async () =>
      new Response(JSON.stringify({ connections: [] }), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      })) as typeof fetch;

    renderWithProviders(<ConnectedAssistants />);

    await screen.findByText("https://mcp.falak.demo.manova.space/mcp");
    assert.ok(screen.getByRole("button", { name: /کپی نشانی|Copy URL/i }));
  });
});
