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

const PERMISSIONS = [
  "iam.assignments.manage",
  "iam.roles.read",
  "structure.sites.read",
  "inventory.catalog.read",
];

const MEMBERS = [
  {
    subject: "sub-sara",
    display_name: "سارا محمدی",
    tier: "member",
    status: "active",
    joined_at: "2026-01-01T00:00:00Z",
    roles: [],
  },
];

const PERMISSION_CATALOG = [
  {
    module: "finance",
    permissions: [
      {
        key: "finance.entries.write",
        module: "finance",
        title_fa: "ثبت و ویرایش خرید",
        title_en: "Write entries",
        description: "",
        description_fa: "",
        description_en: "",
        risk: "medium",
        scopes: ["org", "site"],
        implies: [],
        privileged: false,
      },
    ],
  },
];

const SITES = [{ id: "site-1", name: "شعبه مرکزی", active: true }];

const LOCATIONS = [
  { id: "loc-1", name_fa: "انبار اصلی", name_en: "Main warehouse" },
];

function json(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function requestUrl(input: RequestInfo | URL) {
  return new URL(
    typeof input === "string"
      ? input
      : input instanceof URL
        ? input.href
        : input.url,
    "http://falak.test",
  );
}

function accessRequest(overrides: Record<string, unknown> = {}) {
  return {
    id: "ar-1",
    subject: "sub-sara",
    permission: "finance.entries.write",
    note: "نیاز به ثبت خرید",
    status: "pending",
    created_at: "2026-12-08T10:00:00Z",
    ...overrides,
  };
}

function installFetch({
  requests,
  resolve,
}: {
  requests: (url: URL) => Response;
  resolve?: (url: URL, init?: RequestInit) => Response;
}) {
  const originalFetch = globalThis.fetch;
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = requestUrl(input);
    if (url.pathname === "/api/v1/members") {
      return json({
        items: MEMBERS,
        page: 1,
        page_size: 100,
        total: MEMBERS.length,
      });
    }
    if (url.pathname === "/api/v1/iam/permissions") {
      return json(PERMISSION_CATALOG);
    }
    if (url.pathname === "/api/v1/structure/sites") {
      return json(SITES);
    }
    if (url.pathname === "/api/v1/locations") {
      return json({
        items: LOCATIONS,
        page: 1,
        page_size: 100,
        total: LOCATIONS.length,
      });
    }
    if (url.pathname === "/api/v1/iam/access-requests") {
      return requests(url);
    }
    if (
      url.pathname.startsWith("/api/v1/iam/access-requests/") &&
      url.pathname.endsWith("/resolve") &&
      init?.method === "POST"
    ) {
      return resolve
        ? resolve(url, init)
        : json(accessRequest({ status: "approved" }));
    }
    return new Response("{}", { status: 404 });
  }) as typeof fetch;
  return () => {
    globalThis.fetch = originalFetch;
  };
}

describe("AccessRequestsSection", () => {
  afterEach(() => {
    cleanup();
    resetTestSession();
  });

  it("renders valid table markup with resolved requester, permission and scope names", async () => {
    seedTestSession(PERMISSIONS);
    const restore = installFetch({
      requests: () =>
        json({
          items: [
            accessRequest({
              id: "ar-1",
              scope: { type: "site", id: "site-1" },
            }),
            accessRequest({
              id: "ar-2",
              scope: { type: "location", id: "loc-1" },
              note: "درخواست دوم",
            }),
          ],
          page: 1,
          page_size: 20,
          total: 2,
        }),
    });
    try {
      renderWithProviders(<AccessRequestsSection />);
      await waitFor(() => {
        assert.ok(screen.getAllByText("سارا محمدی").length > 0);
      });
      const table = screen.getByRole("table");
      const headerRow = table.querySelector("thead > tr");
      assert.ok(headerRow);
      assert.ok(headerRow.querySelector("th"));
      assert.equal(screen.queryByText("sub-sara"), null);
      assert.ok(screen.getAllByText(/شعبه مرکزی/).length > 0);
      assert.ok(screen.getAllByText(/انبار اصلی/).length > 0);
      assert.equal(screen.queryByText(/site-1/), null);
      assert.equal(screen.queryByText(/loc-1/), null);
      assert.ok(screen.getAllByText("ثبت و ویرایش خرید").length > 0);
      assert.equal(screen.queryByText("finance.entries.write"), null);
    } finally {
      restore();
    }
  });

  it("shows a localized error notice and keeps the row when resolve fails", async () => {
    seedTestSession(PERMISSIONS);
    const restore = installFetch({
      requests: () =>
        json({
          items: [accessRequest()],
          page: 1,
          page_size: 20,
          total: 1,
        }),
      resolve: () => json({ error: "internal_error", message: "boom" }, 500),
    });
    try {
      renderWithProviders(<AccessRequestsSection />);
      await waitFor(() => {
        assert.ok(screen.getAllByText("سارا محمدی").length > 0);
      });
      fireEvent.click(screen.getAllByRole("button", { name: "تأیید" })[0]!);
      await waitFor(() => {
        assert.ok(screen.getByText("کارش جور ونشد. یه دفه دیگه امتحان کنین."));
      });
      assert.ok(screen.getAllByText("سارا محمدی").length > 0);
      assert.equal(screen.queryByText("درخواست بررسی شد."), null);
    } finally {
      restore();
    }
  });

  it("pages the queue and requests the next page", async () => {
    seedTestSession(PERMISSIONS);
    const requestedPages: number[] = [];
    const restore = installFetch({
      requests: (url) => {
        const page = Number(url.searchParams.get("page") ?? "1");
        requestedPages.push(page);
        return json({
          items: [
            accessRequest({
              id: `ar-${page}`,
              note: page === 2 ? "درخواست دوم" : "درخواست اول",
            }),
          ],
          page,
          page_size: 20,
          total: 21,
        });
      },
    });
    try {
      renderWithProviders(<AccessRequestsSection />);
      await waitFor(() => {
        assert.ok(screen.getByText("درخواست اول"));
      });
      assert.ok(screen.getByRole("navigation", { name: "صفحه‌بندی" }));
      fireEvent.click(screen.getByRole("button", { name: "صفحه بعد" }));
      await waitFor(() => {
        assert.ok(screen.getByText("درخواست دوم"));
      });
      assert.ok(requestedPages.includes(2));
      assert.equal(screen.queryByText("درخواست اول"), null);
    } finally {
      restore();
    }
  });

  it("clamps the page when the total shrinks after a resolve", async () => {
    seedTestSession(PERMISSIONS);
    let total = 21;
    const restore = installFetch({
      requests: (url) => {
        const page = Number(url.searchParams.get("page") ?? "1");
        if (page === 2) {
          return json({
            items:
              total > 20
                ? [accessRequest({ id: "ar-21", note: "درخواست صفحه دوم" })]
                : [],
            page: 2,
            page_size: 20,
            total,
          });
        }
        return json({
          items: [accessRequest({ id: "ar-1", note: "درخواست صفحه اول" })],
          page: 1,
          page_size: 20,
          total,
        });
      },
      resolve: () => {
        total = 20;
        return json(accessRequest({ id: "ar-21", status: "approved" }));
      },
    });
    try {
      renderWithProviders(<AccessRequestsSection />);
      await waitFor(() => {
        assert.ok(screen.getByText("درخواست صفحه اول"));
      });
      fireEvent.click(screen.getByRole("button", { name: "صفحه بعد" }));
      await waitFor(() => {
        assert.ok(screen.getByText("درخواست صفحه دوم"));
      });
      fireEvent.click(screen.getAllByRole("button", { name: "تأیید" })[0]!);
      await waitFor(() => {
        assert.ok(screen.getByText("درخواست صفحه اول"));
      });
      assert.equal(screen.queryByText("درخواست صفحه دوم"), null);
    } finally {
      restore();
    }
  });
});
