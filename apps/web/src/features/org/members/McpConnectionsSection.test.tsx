import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { fireEvent, screen, waitFor } from "@testing-library/react";
import { queryClient } from "../../../shared/query-client";
import {
  cleanup,
  renderWithProviders,
  resetTestSession,
  seedTestSession,
} from "../../../test/render";
import { McpConnectionsSection } from "./McpConnectionsSection";

describe("McpConnectionsSection on /org/members", () => {
  const originalFetch = globalThis.fetch;

  afterEach(() => {
    cleanup();
    resetTestSession();
    queryClient.clear();
    globalThis.fetch = originalFetch;
  });

  it("enforces hierarchy when revoking and lists MCP audit log entries", async () => {
    seedTestSession(
      ["iam.roles.read", "iam.audit.read", "iam.members.suspend"],
      { subject: "admin-1" },
    );
    let lastRevokedId = "";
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
      if (url.pathname === "/api/v1/members/admin-1") {
        return new Response(
          JSON.stringify({
            subject: "admin-1",
            tier: "admin",
            status: "active",
            roles: ["admin"],
          }),
          { status: 200, headers: { "Content-Type": "application/json" } },
        );
      }
      if (url.pathname === "/api/v1/members") {
        return new Response(
          JSON.stringify({
            items: [
              {
                subject: "owner-1",
                display_name: "Owner User",
                tier: "owner",
                status: "active",
                roles: ["owner"],
              },
              {
                subject: "admin-1",
                display_name: "Admin User",
                tier: "admin",
                status: "active",
                roles: ["admin"],
              },
              {
                subject: "staff-1",
                display_name: "Staff User",
                tier: "member",
                status: "active",
                roles: ["staff", "mcp_user"],
              },
            ],
            page: 1,
            page_size: 100,
            total: 3,
          }),
          { status: 200, headers: { "Content-Type": "application/json" } },
        );
      }
      if (
        url.pathname === "/api/v1/oauth/connections" &&
        url.searchParams.get("scope") === "org"
      ) {
        return new Response(
          JSON.stringify({
            connections: [
              {
                id: "conn-owner",
                user_id: "owner-1",
                org_id: "org-1",
                client_id: "chatgpt-mcp",
                client_name: "ChatGPT",
                scopes: ["mcp:read"],
                created_at: "2026-12-14T10:00:00Z",
              },
              {
                id: "conn-staff",
                user_id: "staff-1",
                org_id: "org-1",
                client_id: "gemini-mcp",
                client_name: "Gemini",
                scopes: ["mcp:read"],
                created_at: "2026-12-14T10:05:00Z",
              },
            ],
          }),
          { status: 200, headers: { "Content-Type": "application/json" } },
        );
      }
      if (
        url.pathname === "/api/v1/oauth/connections/conn-staff" &&
        init?.method === "DELETE"
      ) {
        lastRevokedId = "conn-staff";
        return new Response(JSON.stringify({ status: "revoked" }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        });
      }
      if (url.pathname === "/api/v1/iam/mcp-audit") {
        return new Response(
          JSON.stringify({
            items: [
              {
                id: "audit-1",
                org_id: "org-1",
                subject: "staff-1",
                client_id: "gemini-mcp",
                connection_id: "conn-staff",
                tool_name: "stock_levels",
                arguments_digest: "abc",
                scopes: ["location:l1"],
                decision: "allowed",
                unmasked_categories: [],
                row_count: 5,
                duration_ms: 12,
                created_at: "2026-12-14T10:10:00Z",
              },
            ],
            page: 1,
            page_size: 20,
            total: 1,
          }),
          { status: 200, headers: { "Content-Type": "application/json" } },
        );
      }
      return new Response("not found", { status: 404 });
    }) as typeof fetch;

    renderWithProviders(<McpConnectionsSection />);

    // Both owner and staff connections show, plus the audit tool call.
    await screen.findByText("ChatGPT");
    await screen.findByText("Gemini");
    await screen.findByText("stock_levels");

    // Admin sees only ONE revoke button (for staff-1, NOT owner-1).
    const revokeBtns = await screen.findAllByRole("button", {
      name: /لغو دسترسی|Revoke access/i,
    });
    assert.equal(revokeBtns.length, 1);
    const firstRevokeBtn = revokeBtns[0];
    assert.ok(firstRevokeBtn);

    fireEvent.click(firstRevokeBtn);
    const confirmBtns = await screen.findAllByRole("button", {
      name: /لغو دسترسی|Revoke access/i,
    });
    const confirmBtn = confirmBtns[confirmBtns.length - 1];
    assert.ok(confirmBtn);
    fireEvent.click(confirmBtn);

    await waitFor(() => {
      assert.equal(lastRevokedId, "conn-staff");
    });
  });
});
