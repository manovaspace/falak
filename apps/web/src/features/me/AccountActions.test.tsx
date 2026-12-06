import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { waitFor } from "@testing-library/react";
import { ShellOrgProvider } from "../../components/shell-org";
import { messages } from "../../lib/i18n";
import { opsApi } from "../../shared/api";
import { queryClient } from "../../shared/query-client";
import {
  cleanup,
  fireEvent,
  renderWithNavigation,
  resetTestSession,
  screen,
  seedTestSession,
} from "../../test/render";
import { AccountActions } from "./AccountActions";

describe("AccountActions sign-out and workspace leave", () => {
  const originalRevoke = opsApi.revokeSessions.bind(opsApi);
  const originalRemoveMember = opsApi.removeMember.bind(opsApi);
  const originalFetch = globalThis.fetch;

  afterEach(() => {
    cleanup();
    resetTestSession();
    queryClient.clear();
    opsApi.revokeSessions = originalRevoke;
    opsApi.removeMember = originalRemoveMember;
    globalThis.fetch = originalFetch;
  });

  it("revokes other sessions and keeps this device signed in by default", async () => {
    let revokeKeepThis: boolean | undefined;
    opsApi.revokeSessions = async (keepThis) => {
      revokeKeepThis = keepThis;
    };
    queryClient.setQueryData(["account-actions-test"], "still-here");
    const pushed: string[] = [];

    seedTestSession([], { subject: "user-1" });
    renderWithNavigation(
      <ShellOrgProvider
        org={{ id: "org-1", name: "Org 1" }}
        orgs={[{ id: "org-1", name: "Org 1" }]}
      >
        <AccountActions subject="user-1" />
      </ShellOrgProvider>,
      { router: { push: (url) => pushed.push(url) } },
    );

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.signOutEverywhere }),
    );
    const dialog = screen.getByRole("alertdialog");
    const confirmBtn = Array.from(dialog.querySelectorAll("button")).find(
      (btn) => btn.textContent?.includes(messages.fa.signOutEverywhere),
    );
    assert.ok(confirmBtn);
    fireEvent.click(confirmBtn);

    await waitFor(() => {
      assert.equal(revokeKeepThis, true);
      assert.ok(screen.getByText(messages.fa.sessionsSignedOut));
    });
    assert.equal(
      queryClient.getQueryData(["account-actions-test"]),
      "still-here",
    );
    assert.deepEqual(pushed, []);
  });

  it("signs out, clears the session cache, and navigates to /login when revoking all devices", async () => {
    let revokeKeepThis: boolean | undefined;
    opsApi.revokeSessions = async (keepThis) => {
      revokeKeepThis = keepThis;
    };
    let logoutCalled = false;
    globalThis.fetch = (async (input: RequestInfo | URL) => {
      const url = typeof input === "string" ? input : input.toString();
      if (url.includes("/auth/logout")) logoutCalled = true;
      return new Response(null, { status: 204 });
    }) as typeof fetch;

    queryClient.setQueryData(["account-actions-test"], "secret");
    const pushed: string[] = [];

    seedTestSession([], { subject: "user-1" });
    renderWithNavigation(
      <ShellOrgProvider
        org={{ id: "org-1", name: "Org 1" }}
        orgs={[{ id: "org-1", name: "Org 1" }]}
      >
        <AccountActions subject="user-1" />
      </ShellOrgProvider>,
      { router: { push: (url) => pushed.push(url) } },
    );

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.signOutEverywhere }),
    );
    const checkbox = screen.getByRole("checkbox", {
      name: messages.fa.keepThisDevice,
    });
    fireEvent.click(checkbox);

    const dialog = screen.getByRole("alertdialog");
    const confirmBtn = Array.from(dialog.querySelectorAll("button")).find(
      (btn) => btn.textContent?.includes(messages.fa.signOutEverywhere),
    );
    assert.ok(confirmBtn);
    fireEvent.click(confirmBtn);

    await waitFor(() => {
      assert.equal(revokeKeepThis, false);
      assert.equal(logoutCalled, true);
      assert.deepEqual(pushed, ["/login"]);
    });
    assert.equal(queryClient.getQueryData(["account-actions-test"]), undefined);
  });

  it("signs out, clears the session cache, and navigates to /login when leaving the only workspace", async () => {
    let removedSubject: string | undefined;
    opsApi.removeMember = async (subject) => {
      removedSubject = subject;
      return { subject, status: "removed" };
    };
    let logoutCalled = false;
    globalThis.fetch = (async (input: RequestInfo | URL) => {
      const url = typeof input === "string" ? input : input.toString();
      if (url.includes("/auth/logout")) logoutCalled = true;
      return new Response(null, { status: 204 });
    }) as typeof fetch;

    queryClient.setQueryData(["account-actions-test"], "secret");
    const pushed: string[] = [];

    seedTestSession([], { subject: "user-1" });
    renderWithNavigation(
      <ShellOrgProvider
        org={{ id: "org-1", name: "Org 1" }}
        orgs={[{ id: "org-1", name: "Org 1" }]}
      >
        <AccountActions subject="user-1" />
      </ShellOrgProvider>,
      { router: { push: (url) => pushed.push(url) } },
    );

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.leaveWorkspace }),
    );
    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.leaveConfirm }),
    );

    await waitFor(() => {
      assert.equal(removedSubject, "user-1");
      assert.equal(logoutCalled, true);
      assert.deepEqual(pushed, ["/login"]);
    });
    assert.equal(queryClient.getQueryData(["account-actions-test"]), undefined);
  });

  it("switches to the next workspace instead of signing out when leaving one of multiple orgs", async () => {
    opsApi.removeMember = async (subject) => ({ subject, status: "removed" });
    const switchedTo: string[] = [];
    const pushed: string[] = [];

    seedTestSession([], { subject: "user-1" });
    renderWithNavigation(
      <ShellOrgProvider
        org={{ id: "org-1", name: "Org 1" }}
        orgs={[
          { id: "org-1", name: "Org 1" },
          { id: "org-2", name: "Org 2" },
        ]}
        onSwitchOrg={async (id) => {
          switchedTo.push(id);
          return true;
        }}
      >
        <AccountActions subject="user-1" />
      </ShellOrgProvider>,
      { router: { push: (url) => pushed.push(url) } },
    );

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.leaveWorkspace }),
    );
    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.leaveConfirm }),
    );

    await waitFor(() => {
      assert.deepEqual(switchedTo, ["org-2"]);
    });
    assert.deepEqual(pushed, []);
  });
});
