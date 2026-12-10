import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { screen, waitFor } from "@testing-library/react";
import {
  cleanup,
  renderWithNavigation,
  resetTestSession,
  seedTestSession,
} from "../../../test/render";
import { AccessReviewPage } from "./AccessReviewPage";

describe("AccessReviewPage", () => {
  afterEach(() => {
    cleanup();
    resetTestSession();
  });

  it("renders NotAllowed without iam.review.read", () => {
    seedTestSession(["iam.roles.read"]);
    renderWithNavigation(<AccessReviewPage />, {
      pathname: "/org/access-review",
    });
    assert.ok(screen.getByText(/به این بخش دسترسی ندارید/));
  });

  it("renders permission review results from deep link", async () => {
    seedTestSession(["iam.review.read", "iam.roles.read"]);
    const originalFetch = globalThis.fetch;
    globalThis.fetch = (async (input: RequestInfo | URL) => {
      const url = new URL(
        typeof input === "string"
          ? input
          : input instanceof URL
            ? input.href
            : input.url,
        "http://falak.test",
      );
      if (url.pathname === "/api/v1/iam/permissions") {
        return new Response(
          JSON.stringify([
            {
              module: "finance",
              permissions: [
                {
                  key: "finance.entries.void",
                  module: "finance",
                  title_fa: "باطل کردن سند",
                  title_en: "Void entry",
                  description: "",
                  description_fa: "",
                  description_en: "",
                  risk: "high",
                  scopes: ["org", "site"],
                  implies: [],
                },
              ],
            },
          ]),
          { status: 200, headers: { "Content-Type": "application/json" } },
        );
      }
      if (
        url.pathname === "/api/v1/iam/review/permissions/finance.entries.void"
      ) {
        return new Response(
          JSON.stringify({
            permission: "finance.entries.void",
            members: [
              {
                subject: "sub-1",
                display_name: "علی رضایی",
                role: "cashier",
                role_name: "صندوقدار",
                source_type: "direct",
                source: "role:cashier",
                scope: { type: "site", id: "s1" },
                via_implies: false,
              },
            ],
          }),
          { status: 200, headers: { "Content-Type": "application/json" } },
        );
      }
      return new Response("[]", {
        status: 200,
        headers: { "Content-Type": "application/json" },
      });
    }) as typeof fetch;

    try {
      renderWithNavigation(<AccessReviewPage />, {
        pathname: "/org/access-review",
        searchParams: "mode=permission&permission=finance.entries.void",
      });
      await waitFor(() => {
        assert.ok(screen.getAllByText("علی رضایی").length > 0);
      });
      assert.ok(screen.getAllByText("صندوقدار").length > 0);
    } finally {
      globalThis.fetch = originalFetch;
    }
  });
});
