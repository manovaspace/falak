import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import type { Member, OffboardingChecklist } from "@falak/core/api/generated";
import { fireEvent, screen, waitFor } from "@testing-library/react";
import {
  cleanup,
  renderWithProviders,
  resetTestSession,
  seedTestSession,
} from "../../../test/render";
import { OffboardingSheet } from "./OffboardingSheet";

const TEST_MEMBER: Member = {
  subject: "sub-sara",
  display_name: "سارا محمدی",
  tier: "member",
  status: "active",
  joined_at: "2026-01-01T00:00:00Z",
  roles: [],
};

const CHECKLIST_WITH_ITEMS: OffboardingChecklist = {
  subject: "sub-sara",
  total_open: 2,
  petty_cash_accounts: [
    {
      id: "pc-1",
      label: "تنخواه شعبه ۱",
      currency: "IRR",
      balance_minor_units: 500000,
    },
  ],
  drafts: [
    {
      id: "dr-1",
      title: "خرید قهوه",
      entered_amount: "120000",
      updated_at: "2026-12-08T10:00:00Z",
    },
  ],
  discrepancies: [],
  cheques: [],
  assets: [],
};

describe("OffboardingSheet", () => {
  afterEach(() => {
    cleanup();
    resetTestSession();
  });

  it("keeps Select all unchecked by default and updates total_open after handover", async () => {
    seedTestSession(["iam.members.suspend", "iam.roles.read"]);
    const originalFetch = globalThis.fetch;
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
      if (url.pathname === "/api/v1/members") {
        return new Response(
          JSON.stringify({
            items: [
              TEST_MEMBER,
              {
                subject: "sub-ali",
                display_name: "علی رضایی",
                tier: "admin",
                status: "active",
              },
            ],
            page: 1,
            page_size: 100,
            total: 2,
          }),
          { status: 200, headers: { "Content-Type": "application/json" } },
        );
      }
      if (
        url.pathname === "/api/v1/iam/members/sub-sara/offboarding/handover" &&
        init?.method === "POST"
      ) {
        return new Response(
          JSON.stringify({
            ...CHECKLIST_WITH_ITEMS,
            total_open: 1,
            drafts: [],
          }),
          { status: 200, headers: { "Content-Type": "application/json" } },
        );
      }
      return new Response("{}", { status: 404 });
    }) as typeof fetch;

    try {
      renderWithProviders(
        <OffboardingSheet
          member={TEST_MEMBER}
          intent="suspend"
          initialChecklist={CHECKLIST_WITH_ITEMS}
          onProceed={() => {}}
          onClose={() => {}}
        />,
      );

      assert.ok(screen.getByText("تنخواه شعبه ۱"));
      assert.ok(screen.getByText("خرید قهوه"));
      const selectAll = screen.getByRole("checkbox", {
        name: /انتخاب همه/,
      });
      assert.equal(selectAll.getAttribute("aria-checked"), "false");

      const draftBox = screen.getByRole("checkbox", { name: "خرید قهوه" });
      fireEvent.click(draftBox);
      assert.equal(draftBox.getAttribute("aria-checked"), "true");

      await waitFor(() => {
        assert.ok(screen.getByText(/تحویل موارد انتخاب‌شده/));
      });
    } finally {
      globalThis.fetch = originalFetch;
    }
  });
});
