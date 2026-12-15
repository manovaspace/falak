import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import type {
  IamAssignment,
  IamRole,
  RoleAssignment,
} from "@falak/core/api/generated";
import { fireEvent, screen, within } from "@testing-library/react";
import { DialogProvider } from "../../../components/Dialog";
import { messages } from "../../../lib/i18n";
import {
  cleanup,
  renderWithProviders,
  resetTestSession,
  seedTestSession,
} from "../../../test/render";
import { AccountAccessSheet } from "./AccountAccessSheet";
import type { LocationOption } from "./location-options";

function role(key: string, name: string, system = true): IamRole {
  return { key, name, system, permissions: [] };
}

function account(roles: RoleAssignment["roles"]): RoleAssignment {
  return {
    subject: "sub-sara",
    display_name: "سارا محمدی",
    roles,
    first_seen_at: "2026-01-01T00:00:00Z",
    last_seen_at: "2026-01-01T00:00:00Z",
  };
}

function mockAssignments(assignments: IamAssignment[]) {
  const originalFetch = globalThis.fetch;
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(
      typeof input === "string"
        ? input
        : input instanceof URL
          ? input.href
          : input.url,
      "http://falak.test",
    );
    if (
      url.pathname === "/api/v1/iam/assignments" &&
      (!init?.method || init.method === "GET")
    ) {
      return new Response(JSON.stringify(assignments), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      });
    }
    return new Response("{}", { status: 404 });
  }) as typeof fetch;
  return () => {
    globalThis.fetch = originalFetch;
  };
}

function renderSheet(
  target: RoleAssignment,
  roles: readonly IamRole[],
  options: {
    sites?: readonly { id: string; name: string; active: boolean }[];
    locations?: readonly LocationOption[];
  } = {},
) {
  return renderWithProviders(
    <DialogProvider>
      <AccountAccessSheet
        account={target}
        roles={roles}
        sites={options.sites ?? []}
        locations={options.locations ?? []}
        onClose={() => {}}
      />
    </DialogProvider>,
  );
}

function revokeButton(label: string): HTMLButtonElement {
  const row = screen.getByText(label, { selector: "strong" }).closest("li");
  assert.ok(row);
  return within(row).getByRole("button", {
    name: messages.fa.iamAssignmentRevoke,
  }) as HTMLButtonElement;
}

describe("AccountAccessSheet", () => {
  afterEach(() => {
    cleanup();
    resetTestSession();
  });

  it("disables revoke for admin and owner grants when caller lacks users.admins.manage", async () => {
    seedTestSession(["iam.roles.read", "iam.assignments.manage"]);
    const restore = mockAssignments([
      { id: "g-admin", subject: "sub-sara", role: "admin" },
      { id: "g-owner", subject: "sub-sara", role: "owner" },
      { id: "g-staff", subject: "sub-sara", role: "staff" },
    ]);
    try {
      renderSheet(account(["admin"]), [
        role("admin", "admin"),
        role("owner", "owner"),
        role("staff", "staff"),
      ]);

      await screen.findAllByRole("button", {
        name: messages.fa.iamAssignmentRevoke,
      });

      assert.equal(revokeButton(messages.fa.admin).disabled, true);
      assert.equal(revokeButton(messages.fa.roleOwner).disabled, true);
      assert.equal(revokeButton(messages.fa.staff).disabled, false);
    } finally {
      restore();
    }
  });

  it("allows revoking an admin grant when caller has users.admins.manage", async () => {
    seedTestSession([
      "iam.roles.read",
      "iam.assignments.manage",
      "users.admins.manage",
    ]);
    const restore = mockAssignments([
      { id: "g-admin", subject: "sub-sara", role: "admin" },
    ]);
    try {
      renderSheet(account(["admin"]), [role("admin", "admin")]);

      await screen.findAllByRole("button", {
        name: messages.fa.iamAssignmentRevoke,
      });

      assert.equal(revokeButton(messages.fa.admin).disabled, false);
    } finally {
      restore();
    }
  });

  it("shows translated system role labels, keeps custom names, hides developer, and renders grants", async () => {
    seedTestSession([
      "iam.roles.read",
      "iam.assignments.manage",
      "users.admins.manage",
    ]);
    const roles = [
      role("developer", "Developer"),
      role("owner", "Owner"),
      role("admin", "Admin"),
      role("site_manager", "Site manager"),
      role("accountant", "Accountant"),
      role("cashier", "Cashier"),
      role("supervisor", "Supervisor"),
      role("staff", "Staff"),
      role("warehouse_lead", "Warehouse lead", false),
    ];
    const restore = mockAssignments([
      { id: "g-staff", subject: "sub-sara", role: "staff" },
      { id: "g-custom", subject: "sub-sara", role: "warehouse_lead" },
      {
        id: "g-site",
        subject: "sub-sara",
        role: "site_manager",
        scope: { type: "site", id: "site-1" },
      },
      {
        id: "g-location",
        subject: "sub-sara",
        role: "accountant",
        scope: { type: "location", id: "loc-1" },
      },
    ]);
    try {
      renderSheet(account(["staff"]), roles, {
        sites: [{ id: "site-1", name: "مرکز اصلی", active: true }],
        locations: [
          { id: "loc-1", name: { fa: "انبار مرکزی", en: "Main store" } },
        ],
      });

      await screen.findAllByRole("button", {
        name: messages.fa.iamAssignmentRevoke,
      });

      assert.ok(screen.getByText(messages.fa.staff, { selector: "strong" }));
      assert.ok(screen.getByText("Warehouse lead", { selector: "strong" }));
      assert.ok(
        screen.getByText(`${messages.fa.iamAssignmentScopeSite}: مرکز اصلی`),
      );
      assert.ok(
        screen.getByText(
          `${messages.fa.iamAssignmentScopeLocation}: انبار مرکزی`,
        ),
      );
      assert.equal(screen.queryByText("staff"), null);
      assert.equal(screen.queryByText("site_manager"), null);

      fireEvent.click(
        screen.getByRole("combobox", { name: messages.fa.iamAssignmentRole }),
      );
      await screen.findByRole("option", { name: messages.fa.roleOwner });

      const options = screen
        .getAllByRole("option")
        .map((option) => option.textContent?.trim());
      for (const label of [
        messages.fa.roleOwner,
        messages.fa.admin,
        messages.fa.roleSiteManager,
        messages.fa.roleAccountant,
        messages.fa.roleCashier,
        messages.fa.supervisor,
        messages.fa.staff,
        "Warehouse lead",
      ]) {
        assert.ok(options.includes(label), label);
      }
      assert.equal(options.includes(messages.fa.developer), false);
      assert.equal(options.includes("Developer"), false);
      assert.equal(options.includes("site_manager"), false);
      assert.equal(options.includes("staff"), false);
    } finally {
      restore();
    }
  });
});
