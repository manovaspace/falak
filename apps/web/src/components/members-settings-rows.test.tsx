import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import type {
  IamAuditEntry,
  IamRole,
  Member,
  MemberInvite,
} from "@falak/core/api/generated";
import { DialogProvider } from "../components/Dialog";
import { MemberListTable } from "../features/org/members/MemberListTable";
import { PendingInvites } from "../features/org/members/PendingInvites";
import { AuditPage } from "../features/org/settings/AuditPage";
import { RolesPage } from "../features/org/settings/RolesPage";
import { messages } from "../lib/i18n";
import { opsApi } from "../shared/api";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  resetTestSession,
  screen,
  seedTestSession,
  within,
} from "../test/render";

const SAMPLE_MEMBER: Member = {
  subject: "sub-1",
  display_name: "زهرا حسینی",
  tier: "member",
  status: "active",
  joined_at: "2026-11-01T00:00:00Z",
  roles: [{ key: "cashier", name: "Cashier" }],
};

const SAMPLE_INVITE: MemberInvite = {
  id: "inv-1",
  email: "sara@example.com",
  tier: "member",
  role: "cashier",
  status: "pending",
  created_at: "2026-11-01T00:00:00Z",
  expires_at: "2099-01-01T00:00:00Z",
};

const SAMPLE_AUDIT: IamAuditEntry = {
  id: "aud-1",
  action: "assignment.granted",
  actor_subject: "sub-1",
  target_type: "subject",
  target_id: "sub-1",
  created_at: "2026-11-01T10:00:00Z",
};

const SAMPLE_ROLE: IamRole = {
  key: "night_cashier",
  name: "صندوقدار شب",
  system: false,
  permissions: ["finance.entries.read.own"],
};

describe("members and settings row rendering", () => {
  const originalListMemberInvites = opsApi.listMemberInvites.bind(opsApi);
  const originalListIamAudit = opsApi.listIamAudit.bind(opsApi);
  const originalListMembers = opsApi.listMembers.bind(opsApi);
  const originalListIamRoles = opsApi.listIamRoles.bind(opsApi);

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.listMemberInvites = originalListMemberInvites;
    opsApi.listIamAudit = originalListIamAudit;
    opsApi.listMembers = originalListMembers;
    opsApi.listIamRoles = originalListIamRoles;
  });

  it("renders MemberListTable mobile items in a flush RowList with MemberCard Rows", () => {
    const selected: string[] = [];
    renderWithProviders(
      <MemberListTable
        items={[SAMPLE_MEMBER]}
        isLoading={false}
        hasActiveFilters={false}
        canInvite={true}
        onInvite={() => {}}
        onClearFilters={() => {}}
        onActions={(member) => selected.push(member.subject)}
        t={(key) => messages.fa[key]}
      />,
    );

    const list = screen.getByRole("list");
    assert.equal(list.getAttribute("data-variant"), "flush");
    const items = within(list).getAllByRole("listitem");
    assert.equal(items.length, 1);
    assert.ok(within(items[0]!).getByText("زهرا حسینی"));

    const actionsBtn = within(items[0]!).getByRole("button", {
      name: messages.fa.memberActionsFor.replace("{name}", "زهرا حسینی"),
    });
    fireEvent.click(actionsBtn);
    assert.deepEqual(selected, ["sub-1"]);
  });

  it("renders PendingInvites inside an inset RowList with resend and revoke actions", async () => {
    opsApi.listMemberInvites = async () => [SAMPLE_INVITE];

    renderWithProviders(
      <DialogProvider>
        <PendingInvites canManage={true} tiers={["member", "admin"]} />
      </DialogProvider>,
    );

    const emailNode = await screen.findByText("sara@example.com");
    const list = emailNode.closest('ul[data-slot="row-list"]');
    assert.ok(list);
    assert.equal(list.getAttribute("data-variant"), "inset");

    const row = emailNode.closest('[data-slot="row"]');
    assert.ok(row);
    assert.ok(
      within(row as HTMLElement).getByRole("button", {
        name: messages.fa.inviteResend,
      }),
    );
    assert.ok(
      within(row as HTMLElement).getByRole("button", {
        name: messages.fa.inviteRevoke,
      }),
    );
  });

  it("renders AuditPage mobile entries in a flush RowList", async () => {
    seedTestSession(["iam.audit.read"]);
    opsApi.listMembers = async () => ({
      items: [SAMPLE_MEMBER],
      total: 1,
      page: 1,
      page_size: 100,
    });
    opsApi.listIamAudit = async () => ({
      items: [SAMPLE_AUDIT],
      total: 1,
      page: 1,
      page_size: 20,
    });

    renderWithProviders(<AuditPage />);

    const badge = (
      await screen.findAllByText(messages.fa.auditActionAssignmentGranted)
    )[0]!;
    const list = badge.closest('ul[data-slot="row-list"]');
    assert.ok(list);
    assert.equal(list.getAttribute("data-variant"), "flush");
    const items = within(list as HTMLElement).getAllByRole("listitem");
    assert.equal(items.length, 1);
    assert.ok(within(items[0]!).getByText("زهرا حسینی"));
  });

  it("renders RolesPage mobile roles in a flush RowList with clone/edit/delete controls", async () => {
    seedTestSession(["iam.roles.read", "iam.roles.manage"]);
    opsApi.listIamRoles = async () => [SAMPLE_ROLE];

    renderWithProviders(<RolesPage />);

    const roleHeading = (await screen.findAllByText("صندوقدار شب"))[0]!;
    const list = roleHeading.closest('ul[data-slot="row-list"]');
    assert.ok(list);
    assert.equal(list.getAttribute("data-variant"), "flush");

    const row = roleHeading.closest('[data-slot="row"]') as HTMLElement;
    assert.ok(row);
    assert.ok(
      within(row).getByRole("button", { name: messages.fa.iamRoleClone }),
    );
    assert.ok(within(row).getByRole("button", { name: messages.fa.edit }));
    assert.ok(within(row).getByRole("button", { name: messages.fa.delete }));
  });
});
