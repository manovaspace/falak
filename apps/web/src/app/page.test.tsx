import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { waitFor } from "@testing-library/react";
import InventoryHomeScreen from "../features/inventory/InventoryHomeScreen";
import { messages } from "../lib/i18n";
import { queryClient } from "../shared/query-client";
import OpsFrame from "../shell/OpsFrame";
import {
  cleanup,
  fireEvent,
  renderWithNavigation,
  resetTestSession,
  screen,
  seedTestSession,
} from "../test/render";

describe("OpsFrame integration: logout, wizards, and InventoryHomeScreen actions", () => {
  const originalFetch = globalThis.fetch;

  afterEach(() => {
    cleanup();
    resetTestSession();
    queryClient.clear();
    globalThis.fetch = originalFetch;
  });

  it("logs out, clears the session cache, and redirects to /login from AppShell", async () => {
    let logoutCalled = false;
    globalThis.fetch = (async (input: RequestInfo | URL) => {
      const url = typeof input === "string" ? input : input.toString();
      if (url.includes("/auth/logout")) logoutCalled = true;
      return new Response(null, { status: 204 });
    }) as typeof fetch;

    queryClient.setQueryData(["ops-frame-test"], "cached");
    const replaced: string[] = [];

    seedTestSession(["inventory.balance.read"]);
    renderWithNavigation(
      <OpsFrame>
        <div>home</div>
      </OpsFrame>,
      {
        pathname: "/inventory",
        router: { replace: (url) => replaced.push(url) },
      },
    );

    const meButtons = screen.getAllByRole("button", { name: messages.fa.me });
    assert.ok(meButtons[0]);
    fireEvent.click(meButtons[0]);

    const logoutBtn = await screen.findByRole("button", {
      name: messages.fa.logout,
    });
    fireEvent.click(logoutBtn);

    await waitFor(() => {
      assert.equal(logoutCalled, true);
      assert.ok(replaced.includes("/login"));
    });
    assert.equal(queryClient.getQueryData(["ops-frame-test"]), undefined);
  });

  it("mounts AdjustWizard and MovementWizard centrally when op search param is set", () => {
    seedTestSession([
      "inventory.balance.read",
      "inventory.adjustment.create",
      "inventory.movement.in.create",
    ]);

    renderWithNavigation(
      <OpsFrame>
        <div>home</div>
      </OpsFrame>,
      { pathname: "/inventory", searchParams: "action=adjust" },
    );
    assert.ok(screen.getByRole("dialog"));
    cleanup();

    renderWithNavigation(
      <OpsFrame>
        <div>home</div>
      </OpsFrame>,
      { pathname: "/inventory", searchParams: "action=receive" },
    );
    assert.ok(screen.getByRole("dialog"));
  });

  it("routes InventoryHomeScreen action card clicks through OperationsContext to router.push", () => {
    const pushed: string[] = [];
    seedTestSession(["inventory.balance.read", "inventory.movement.in.create"]);

    renderWithNavigation(
      <OpsFrame>
        <InventoryHomeScreen />
      </OpsFrame>,
      {
        pathname: "/inventory",
        router: { push: (url) => pushed.push(url) },
      },
    );

    const receiveButton = screen.getByRole("button", {
      name: new RegExp(messages.fa.receiveAction),
    });
    fireEvent.click(receiveButton);

    assert.equal(pushed.length, 1);
    assert.ok(pushed[0]?.includes("action=receive"));
  });
});
