import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { fireEvent, screen, waitFor } from "@testing-library/react";
import {
  cleanup,
  renderWithProviders,
  resetTestSession,
  seedTestSession,
} from "../../../test/render";
import { AccessRequestsSection } from "./AccessRequestsSection";

describe("AccessRequestsSection", () => {
  afterEach(() => {
    cleanup();
    resetTestSession();
  });

  it("renders pending requests for iam.assignments.manage and resolves them", async () => {
    seedTestSession(["iam.assignments.manage", "iam.roles.read"]);
    const originalFetch = globalThis.fetch;
    let resolved = false;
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
      if (url.pathname === "/api/v1/iam/access-requests") {
        return new Response(
          JSON.stringify({
            items: resolved
              ? []
              : [
                  {
                    id: "ar-1",
                    subject: "سارا محمدی",
                    permission: "finance.entries.write",
                    note: "نیاز به ثبت خرید",
                    status: "pending",
                    created_at: "2026-12-08T10:00:00Z",
                  },
                ],
            page: 1,
            page_size: 20,
            total: resolved ? 0 : 1,
          }),
          { status: 200, headers: { "Content-Type": "application/json" } },
        );
      }
      if (
        url.pathname === "/api/v1/iam/access-requests/ar-1/resolve" &&
        init?.method === "POST"
      ) {
        resolved = true;
        return new Response(
          JSON.stringify({
            id: "ar-1",
            subject: "سارا محمدی",
            permission: "finance.entries.write",
            status: "approved",
            created_at: "2026-12-08T10:00:00Z",
          }),
          { status: 200, headers: { "Content-Type": "application/json" } },
        );
      }
      return new Response("{}", { status: 404 });
    }) as typeof fetch;

    try {
      renderWithProviders(<AccessRequestsSection />);
      await waitFor(() => {
        assert.ok(screen.getAllByText("سارا محمدی").length > 0);
      });
      const approveButtons = screen.getAllByRole("button", { name: "تأیید" });
      fireEvent.click(approveButtons[0]!);
      await waitFor(() => {
        assert.ok(screen.getByText("درخواست بررسی شد."));
      });
    } finally {
      globalThis.fetch = originalFetch;
    }
  });
});
