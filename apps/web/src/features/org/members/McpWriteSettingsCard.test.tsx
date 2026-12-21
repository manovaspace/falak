import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { fireEvent, screen, waitFor } from "@testing-library/react";
import { messages } from "../../../lib/i18n";
import { queryClient } from "../../../shared/query-client";
import {
  cleanup,
  renderWithProviders,
  resetTestSession,
  seedTestSession,
} from "../../../test/render";
import { McpWriteSettingsCard } from "./McpWriteSettingsCard";

const SETTINGS = {
  writes_enabled: false,
  max_write_amount_minor_units: 5_000_000,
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

describe("McpWriteSettingsCard", () => {
  afterEach(() => {
    cleanup();
    resetTestSession();
    queryClient.clear();
  });

  it("shows a delayed skeleton while settings load and hides Save", async () => {
    seedTestSession(["iam.assignments.manage"]);
    let resolveGet!: (response: Response) => void;
    const pending = new Promise<Response>((resolve) => {
      resolveGet = resolve;
    });
    const restore = installFetch((url) => {
      if (url.pathname === "/api/v1/iam/mcp-settings") return pending;
      return new Response("{}", { status: 404 });
    });

    try {
      const { container } = renderWithProviders(
        <McpWriteSettingsCard canManage />,
      );
      assert.equal(container.querySelector('[data-slot="skeleton"]'), null);
      assert.equal(
        screen.queryByRole("button", {
          name: messages.fa.orgMcpSettingsSave,
        }),
        null,
      );
      await waitFor(() => {
        assert.ok(container.querySelector('[data-slot="skeleton"]'));
      });

      resolveGet(json(SETTINGS));
      assert.ok(
        await screen.findByRole("switch", {
          name: messages.fa.orgMcpWritesEnabledLabel,
        }),
      );
    } finally {
      restore();
    }
  });

  it("shows a localized load error with retry when GET fails", async () => {
    seedTestSession(["iam.assignments.manage"]);
    let calls = 0;
    const restore = installFetch((url) => {
      if (url.pathname === "/api/v1/iam/mcp-settings") {
        calls += 1;
        return calls === 1
          ? json({ error: "internal_error" }, 500)
          : json(SETTINGS);
      }
      return new Response("{}", { status: 404 });
    });

    try {
      renderWithProviders(<McpWriteSettingsCard canManage />);
      assert.ok(await screen.findByText(messages.fa.orgMcpSettingsLoadFailed));
      assert.equal(
        screen.queryByRole("button", {
          name: messages.fa.orgMcpSettingsSave,
        }),
        null,
      );

      fireEvent.click(screen.getByRole("button", { name: messages.fa.retry }));
      assert.ok(
        await screen.findByRole("switch", {
          name: messages.fa.orgMcpWritesEnabledLabel,
        }),
      );
      assert.equal(calls, 2);
    } finally {
      restore();
    }
  });

  it("saves the toggled draft and shows the saved state in the badge", async () => {
    seedTestSession(["iam.assignments.manage"]);
    let putBody: unknown = null;
    const restore = installFetch((url, init) => {
      if (url.pathname === "/api/v1/iam/mcp-settings") {
        if (init?.method === "PUT") {
          putBody = JSON.parse(String(init.body));
          return json({ ...SETTINGS, writes_enabled: true });
        }
        return json(SETTINGS);
      }
      return new Response("{}", { status: 404 });
    });

    try {
      renderWithProviders(<McpWriteSettingsCard canManage />);
      const toggle = await screen.findByRole("switch", {
        name: messages.fa.orgMcpWritesEnabledLabel,
      });
      assert.equal(toggle.getAttribute("aria-checked"), "false");
      assert.ok(screen.getByText(messages.fa.orgMcpWritesDisabledBadge));

      fireEvent.click(toggle);
      assert.equal(toggle.getAttribute("aria-checked"), "true");
      // The badge follows the saved state, not the unsaved draft.
      assert.ok(screen.getByText(messages.fa.orgMcpWritesDisabledBadge));
      assert.equal(
        screen.queryByText(messages.fa.orgMcpWritesEnabledBadge),
        null,
      );

      fireEvent.click(
        screen.getByRole("button", { name: messages.fa.orgMcpSettingsSave }),
      );
      await waitFor(() => {
        assert.deepEqual(putBody, {
          writes_enabled: true,
          max_write_amount_minor_units: 5_000_000,
        });
      });
      assert.ok(await screen.findByText(messages.fa.orgMcpSettingsSaved));
      assert.ok(await screen.findByText(messages.fa.orgMcpWritesEnabledBadge));
    } finally {
      restore();
    }
  });

  it("shows a field error and does not save when the amount overflows", async () => {
    seedTestSession(["iam.assignments.manage"]);
    let putCalls = 0;
    const restore = installFetch((url, init) => {
      if (url.pathname === "/api/v1/iam/mcp-settings") {
        if (init?.method === "PUT") {
          putCalls += 1;
          return json(SETTINGS);
        }
        return json(SETTINGS);
      }
      return new Response("{}", { status: 404 });
    });

    try {
      renderWithProviders(<McpWriteSettingsCard canManage />);
      const amount = await screen.findByLabelText(
        messages.fa.orgMcpMaxWriteAmountLabel,
      );
      fireEvent.change(amount, { target: { value: "9007199254740991" } });
      fireEvent.click(
        screen.getByRole("button", { name: messages.fa.orgMcpSettingsSave }),
      );
      assert.ok(
        await screen.findByText(messages.fa.orgMcpSettingsInvalidAmount),
      );
      assert.equal(putCalls, 0);
    } finally {
      restore();
    }
  });

  it("accepts Persian digits and saves them as minor units", async () => {
    seedTestSession(["iam.assignments.manage"]);
    let putBody: unknown = null;
    const restore = installFetch((url, init) => {
      if (url.pathname === "/api/v1/iam/mcp-settings") {
        if (init?.method === "PUT") {
          putBody = JSON.parse(String(init.body));
          return json({
            writes_enabled: false,
            max_write_amount_minor_units: 123_450,
          });
        }
        return json({
          writes_enabled: false,
          max_write_amount_minor_units: null,
        });
      }
      return new Response("{}", { status: 404 });
    });

    try {
      renderWithProviders(<McpWriteSettingsCard canManage />);
      const amount = await screen.findByLabelText(
        messages.fa.orgMcpMaxWriteAmountLabel,
      );
      fireEvent.change(amount, { target: { value: "۱۲۳۴۵" } });
      fireEvent.click(
        screen.getByRole("button", { name: messages.fa.orgMcpSettingsSave }),
      );
      await waitFor(() => {
        assert.deepEqual(putBody, {
          writes_enabled: false,
          max_write_amount_minor_units: 123_450,
        });
      });
    } finally {
      restore();
    }
  });
});
