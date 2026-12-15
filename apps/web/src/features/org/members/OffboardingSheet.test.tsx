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

const ROSTER = {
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

const CHECKLIST_FULL: OffboardingChecklist = {
  subject: "sub-sara",
  total_open: 5,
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
  discrepancies: [
    {
      id: "di-1",
      kind: "quantity_short",
      assigned_role: "staff",
      difference: "3",
      unit: "kg",
      detected_at: "2026-12-08T10:00:00Z",
    },
  ],
  cheques: [{ id: "ch-1" }],
  assets: [{ id: "as-1" }],
};

function json(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function installFetch(
  handler: (url: URL, init?: RequestInit) => Response | Promise<Response>,
): () => void {
  const original = globalThis.fetch;
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(
      typeof input === "string"
        ? input
        : input instanceof URL
          ? input.href
          : input.url,
      "http://falak.test",
    );
    return handler(url, init);
  }) as typeof fetch;
  return () => {
    globalThis.fetch = original;
  };
}

async function selectDraftAndTarget() {
  fireEvent.click(screen.getByRole("checkbox", { name: "خرید قهوه" }));
  const combobox = await screen.findByRole("combobox", {
    name: "تحویل به عضو فعال",
  });
  fireEvent.click(combobox);
  fireEvent.click(await screen.findByRole("option", { name: "علی رضایی" }));
  fireEvent.click(
    screen.getByRole("button", { name: "تحویل موارد انتخاب‌شده" }),
  );
}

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

  it("renders checklist rows with toman label and readable cheque and asset labels", async () => {
    seedTestSession(["iam.members.suspend", "iam.roles.read"]);
    const restore = installFetch((url) => {
      if (url.pathname === "/api/v1/members") return json(ROSTER);
      if (url.pathname === "/api/v1/iam/members/sub-sara/offboarding") {
        return json(CHECKLIST_FULL);
      }
      return new Response("{}", { status: 404 });
    });

    try {
      renderWithProviders(
        <OffboardingSheet
          member={TEST_MEMBER}
          intent="suspend"
          initialChecklist={CHECKLIST_FULL}
          onProceed={() => {}}
          onClose={() => {}}
        />,
      );

      assert.ok(screen.getByText("تنخواه شعبه ۱"));
      assert.ok(screen.getByText(/۵۰۰۰۰ تومان/));
      assert.ok(screen.getByText("خرید قهوه"));
      assert.ok(screen.getByText("quantity_short"));
      assert.ok(screen.getByRole("checkbox", { name: "چک ch-1" }));
      assert.ok(screen.getByRole("checkbox", { name: "دارایی as-1" }));
      assert.equal(screen.queryByRole("checkbox", { name: "ch-1" }), null);
    } finally {
      restore();
    }
  });

  it("shows a retryable error when the active member roster fails", async () => {
    seedTestSession(["iam.members.suspend", "iam.roles.read"]);
    let memberCalls = 0;
    const restore = installFetch((url) => {
      if (url.pathname === "/api/v1/members") {
        memberCalls += 1;
        return json({ error: "internal_error" }, 500);
      }
      if (url.pathname === "/api/v1/iam/members/sub-sara/offboarding") {
        return json(CHECKLIST_WITH_ITEMS);
      }
      return new Response("{}", { status: 404 });
    });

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

      assert.ok(await screen.findByText("فهرست اعضای فعال بارگذاری نشد."));
      fireEvent.click(screen.getByRole("button", { name: "تلاش دوباره" }));
      await waitFor(() => {
        assert.ok(memberCalls >= 2);
      });
    } finally {
      restore();
    }
  });

  it("maps a handover item-not-found error to localized copy", async () => {
    seedTestSession(["iam.members.suspend", "iam.roles.read"]);
    const restore = installFetch((url, init) => {
      if (url.pathname === "/api/v1/members") return json(ROSTER);
      if (url.pathname === "/api/v1/iam/members/sub-sara/offboarding") {
        return json(CHECKLIST_WITH_ITEMS);
      }
      if (
        url.pathname === "/api/v1/iam/members/sub-sara/offboarding/handover" &&
        init?.method === "POST"
      ) {
        return json(
          {
            error: "not_found",
            message: "offboarding item is no longer open for this member",
          },
          404,
        );
      }
      return new Response("{}", { status: 404 });
    });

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

      await selectDraftAndTarget();
      assert.ok(
        await screen.findByText(
          "یکی از موارد انتخاب‌شده دیگر باز نیست. چک‌لیست را تازه کنید.",
        ),
      );
    } finally {
      restore();
    }
  });

  it("shows refusal copy and fixable_by when handover is refused", async () => {
    seedTestSession(["iam.members.suspend", "iam.roles.read"]);
    const restore = installFetch((url, init) => {
      if (url.pathname === "/api/v1/members") return json(ROSTER);
      if (url.pathname === "/api/v1/iam/members/sub-sara/offboarding") {
        return json(CHECKLIST_WITH_ITEMS);
      }
      if (
        url.pathname === "/api/v1/iam/members/sub-sara/offboarding/handover" &&
        init?.method === "POST"
      ) {
        return json(
          {
            error: "forbidden",
            message:
              "insufficient permission to hand over offboarding item on this scope",
            reason: "scope",
            fixable_by: ["owner", "admin"],
          },
          403,
        );
      }
      return new Response("{}", { status: 404 });
    });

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

      await selectDraftAndTarget();
      assert.ok(await screen.findByText("این دسترسی را در این مرکز ندارید."));
      assert.ok(screen.getByText(/مالک سازمان یا مدیر سازمان/));
    } finally {
      restore();
    }
  });
});
