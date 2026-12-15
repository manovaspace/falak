import OpsLayout from "@falak/web/app/(ops)/layout";
import OrgAccessReviewRoute from "@falak/web/app/(ops)/org/access-review/page";
import BrandRoute from "@falak/web/app/(ops)/org/brand/page";
import OrgMcpRoute from "@falak/web/app/(ops)/org/mcp/page";
import OrgMembersRoute from "@falak/web/app/(ops)/org/members/page";
import OrgPartiesRoute from "@falak/web/app/(ops)/org/parties/page";
import OrgPlanRoute from "@falak/web/app/(ops)/org/plan/page";
import SettingsRolesRoute from "@falak/web/app/(ops)/org/roles/page";
import PeopleLayout from "@falak/web/app/(ops)/people/layout";
import { RefusalAlert } from "@falak/web/components/RefusalAlert";
import { AccountAccessSheet as AccountAccessSheetView } from "@falak/web/features/org/members/AccountAccessSheet";
import { InviteMemberDialog } from "@falak/web/features/org/members/InviteMemberDialog";
import { OffboardingSheet } from "@falak/web/features/org/members/OffboardingSheet";
import { PendingInvites as PendingInvitesSection } from "@falak/web/features/org/members/PendingInvites";
import { roleAssignmentFor } from "@falak/web/features/org/model/accounts";
import { PayrollPage } from "@falak/web/features/people/PayrollPage";
import { StaffPage } from "@falak/web/features/people/StaffPage";
import WorkLogsPage from "@falak/web/features/people/work-logs/WorkLogsPage";
import type { Decorator, Meta, StoryObj } from "@storybook/react-vite";
import { useEffect } from "react";
import {
  ALL_PERMISSIONS,
  MOCK_API_LOCATIONS,
  MOCK_IAM_ROLES,
  MOCK_MEMBERS,
} from "../../mocks/fixtures";

type OrgPeopleStoryOverride = {
  pendingPath?: string;
  errorPath?: string;
  emptyArrayPath?: string;
};

let baseFetch: typeof fetch | null = null;
let activeStoryId: string | null = null;
let activeOverride: OrgPeopleStoryOverride = {};

function ensureFetchOverride() {
  if (baseFetch) return;
  baseFetch = globalThis.fetch;
  globalThis.fetch = async (input, init) => {
    const rawUrl =
      typeof input === "string"
        ? input
        : input instanceof URL
          ? input.href
          : input.url;
    const url = new URL(rawUrl, "http://falak.storybook.local");
    if (
      activeOverride.pendingPath &&
      url.pathname === activeOverride.pendingPath
    ) {
      return new Promise<Response>(() => {});
    }
    if (activeOverride.errorPath && url.pathname === activeOverride.errorPath) {
      return new Response(
        JSON.stringify({
          code: "internal_error",
          message: "simulated error mode",
        }),
        { status: 500, headers: { "Content-Type": "application/json" } },
      );
    }
    if (
      activeOverride.emptyArrayPath &&
      url.pathname === activeOverride.emptyArrayPath
    ) {
      return new Response("[]", {
        status: 200,
        headers: { "Content-Type": "application/json" },
      });
    }
    return baseFetch!(input, init);
  };
}

function withOrgPeopleStoryOverride(
  override: OrgPeopleStoryOverride,
): Decorator {
  return (Story, context) => {
    ensureFetchOverride();
    activeStoryId = context.id;
    activeOverride = override;

    useEffect(() => {
      const storyId = context.id;
      return () => {
        if (activeStoryId === storyId) {
          activeStoryId = null;
          activeOverride = {};
        }
      };
    }, [context.id]);

    return <Story />;
  };
}

const renderStaff = () => (
  <OpsLayout>
    <PeopleLayout>
      <StaffPage />
    </PeopleLayout>
  </OpsLayout>
);
const renderBrand = () => (
  <OpsLayout>
    <BrandRoute />
  </OpsLayout>
);
const renderMembers = () => (
  <OpsLayout>
    <OrgMembersRoute />
  </OpsLayout>
);
const renderMcp = () => (
  <OpsLayout>
    <OrgMcpRoute />
  </OpsLayout>
);
const renderPlan = () => (
  <OpsLayout>
    <OrgPlanRoute />
  </OpsLayout>
);
const renderRoles = () => (
  <OpsLayout>
    <SettingsRolesRoute />
  </OpsLayout>
);
const renderParties = () => (
  <OpsLayout>
    <OrgPartiesRoute />
  </OpsLayout>
);

const meta: Meta = {
  title: "Pages/OrgAndPeople",
  parameters: {
    layout: "fullscreen",
    falakStandaloneLayout: true,
  },
};

export default meta;

export const PeopleStaff: StoryObj = {
  parameters: { falakRouter: { pathname: "/people/staff" } },
  render: renderStaff,
};

export const PeopleStaffLoading: StoryObj = {
  decorators: [
    withOrgPeopleStoryOverride({ pendingPath: "/api/v1/people/state" }),
  ],
  parameters: { falakRouter: { pathname: "/people/staff" } },
  render: renderStaff,
};

export const PeopleStaffEmpty: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/people/staff" },
    falakMock: { mode: "empty" },
  },
  render: renderStaff,
};

export const PeopleStaffError: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/people/staff" },
    falakMock: { mode: "error" },
  },
  render: renderStaff,
};

export const PeopleStaffBlocked: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/people/staff" },
    falakMock: { permissions: [] },
  },
  render: renderStaff,
};

export const BrandSettings: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/org/brand" },
    falakMock: { brand: "fryto" },
  },
  render: renderBrand,
};

export const BrandSettingsLoading: StoryObj = {
  decorators: [withOrgPeopleStoryOverride({ pendingPath: "/api/v1/branding" })],
  parameters: { falakRouter: { pathname: "/org/brand" } },
  render: renderBrand,
};

export const BrandSettingsError: StoryObj = {
  decorators: [withOrgPeopleStoryOverride({ errorPath: "/api/v1/branding" })],
  parameters: { falakRouter: { pathname: "/org/brand" } },
  render: renderBrand,
};

export const BrandSettingsBlocked: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/org/brand" },
    falakMock: { permissions: [] },
  },
  render: renderBrand,
};

export const Members: StoryObj = {
  parameters: { falakRouter: { pathname: "/org/members" } },
  render: renderMembers,
};

export const MembersLoading: StoryObj = {
  decorators: [withOrgPeopleStoryOverride({ pendingPath: "/api/v1/members" })],
  parameters: { falakRouter: { pathname: "/org/members" } },
  render: renderMembers,
};

export const MembersEmpty: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/org/members" },
    falakMock: { mode: "empty" },
  },
  render: renderMembers,
};

export const MembersError: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/org/members" },
    falakMock: { mode: "error" },
  },
  render: renderMembers,
};

export const MembersBlocked: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/org/members" },
    falakMock: { permissions: [] },
  },
  render: renderMembers,
};

export const McpGovernance: StoryObj = {
  parameters: { falakRouter: { pathname: "/org/mcp" } },
  render: renderMcp,
};

export const McpGovernanceEmpty: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/org/mcp" },
    falakMock: { mcpMode: "empty" },
  },
  render: renderMcp,
};

export const McpGovernanceError: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/org/mcp" },
    falakMock: { mcpMode: "error" },
  },
  render: renderMcp,
};

export const McpGovernanceLoading: StoryObj = {
  decorators: [
    withOrgPeopleStoryOverride({ pendingPath: "/api/v1/iam/mcp-settings" }),
  ],
  parameters: { falakRouter: { pathname: "/org/mcp" } },
  render: renderMcp,
};

const ADMIN_PERMISSIONS = ALL_PERMISSIONS.filter(
  (permission) =>
    permission !== "users.admins.manage" &&
    permission !== "settings.modules.manage",
);

export const MembersAdmin: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/org/members" },
    falakMock: { permissions: ADMIN_PERMISSIONS, roles: ["admin"] },
  },
  render: renderMembers,
};

export const MembersMcpEmpty: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/org/members" },
    falakMock: { mcpMode: "empty" },
  },
  render: renderMembers,
};

export const MembersMcpError: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/org/members" },
    falakMock: { mcpMode: "error" },
  },
  render: renderMembers,
};

export const PendingInvites: StoryObj = {
  parameters: { falakRouter: { pathname: "/org/members" } },
  render: () => (
    <OpsLayout>
      <div className="mx-auto max-w-2xl p-4">
        <PendingInvitesSection canManage tiers={["owner", "admin", "member"]} />
      </div>
    </OpsLayout>
  ),
};

export const InviteDialog: StoryObj = {
  parameters: { falakRouter: { pathname: "/org/members" } },
  render: () => (
    <OpsLayout>
      <InviteMemberDialog
        tiers={["owner", "admin", "member"]}
        onClose={() => {}}
      />
    </OpsLayout>
  ),
};

const accountMember = MOCK_MEMBERS[1]!;
const accountLocations = MOCK_API_LOCATIONS.slice(0, 2).map((location) => ({
  id: location.id,
  name: { fa: location.name_fa, en: location.name_en },
}));

export const AccountAccessSheet: StoryObj = {
  parameters: { falakRouter: { pathname: "/org/members" } },
  render: () => (
    <OpsLayout>
      <AccountAccessSheetView
        account={roleAssignmentFor(accountMember)}
        roles={MOCK_IAM_ROLES}
        locations={accountLocations}
        onClose={() => {}}
      />
    </OpsLayout>
  ),
};

export const Plan: StoryObj = {
  parameters: { falakRouter: { pathname: "/org/plan" } },
  render: renderPlan,
};

export const PlanLoading: StoryObj = {
  decorators: [withOrgPeopleStoryOverride({ pendingPath: "/api/v1/plan" })],
  parameters: { falakRouter: { pathname: "/org/plan" } },
  render: renderPlan,
};

export const PlanError: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/org/plan" },
    falakMock: { mode: "error" },
  },
  render: renderPlan,
};

export const Roles: StoryObj = {
  parameters: { falakRouter: { pathname: "/org/roles" } },
  render: renderRoles,
};

export const RolesLoading: StoryObj = {
  decorators: [
    withOrgPeopleStoryOverride({ pendingPath: "/api/v1/iam/roles" }),
  ],
  parameters: { falakRouter: { pathname: "/org/roles" } },
  render: renderRoles,
};

export const RolesEmpty: StoryObj = {
  decorators: [
    withOrgPeopleStoryOverride({ emptyArrayPath: "/api/v1/iam/roles" }),
  ],
  parameters: { falakRouter: { pathname: "/org/roles" } },
  render: renderRoles,
};

export const RolesError: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/org/roles" },
    falakMock: { mode: "error" },
  },
  render: renderRoles,
};

export const RolesBlocked: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/org/roles" },
    falakMock: { permissions: [] },
  },
  render: renderRoles,
};

export const Parties: StoryObj = {
  parameters: { falakRouter: { pathname: "/org/parties" } },
  render: renderParties,
};

export const PartiesLoading: StoryObj = {
  decorators: [withOrgPeopleStoryOverride({ pendingPath: "/api/v1/parties" })],
  parameters: { falakRouter: { pathname: "/org/parties" } },
  render: renderParties,
};

export const PartiesEmpty: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/org/parties" },
    falakMock: { mode: "empty" },
  },
  render: renderParties,
};

export const PartiesError: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/org/parties" },
    falakMock: { mode: "error" },
  },
  render: renderParties,
};

export const PartiesBlocked: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/org/parties" },
    falakMock: { permissions: [] },
  },
  render: renderParties,
};

export const PartyDetail: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/org/parties",
      search: "?open=aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaa02",
    },
  },
  render: renderParties,
};

const renderAccessReview = () => (
  <OpsLayout>
    <OrgAccessReviewRoute />
  </OpsLayout>
);

export const AccessReviewPermission: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/org/access-review",
      search: "?mode=permission&permission=finance.entries.void",
    },
  },
  render: renderAccessReview,
};

export const AccessReviewMember: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/org/access-review",
      search: "?mode=member&subject=sub-cashier-1",
    },
  },
  render: renderAccessReview,
};

export const OffboardingOpenItems: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/org/members" },
  },
  render: () => (
    <OpsLayout>
      <OffboardingSheet
        member={{
          subject: "sub-sara",
          display_name: "سارا محمدی",
          tier: "member",
          status: "active",
          joined_at: "2026-01-01T00:00:00Z",
          roles: [],
        }}
        intent="suspend"
        initialChecklist={{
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
        }}
        onProceed={() => {}}
        onClose={() => {}}
      />
    </OpsLayout>
  ),
};

const offboardingMember = MOCK_MEMBERS[1]!;
const offboardingPath = `/api/v1/iam/members/${offboardingMember.subject}/offboarding`;

export const OffboardingEmpty: StoryObj = {
  parameters: { falakRouter: { pathname: "/org/members" } },
  render: () => (
    <OpsLayout>
      <OffboardingSheet
        member={offboardingMember}
        intent="suspend"
        onProceed={() => {}}
        onClose={() => {}}
      />
    </OpsLayout>
  ),
};

export const OffboardingLoading: StoryObj = {
  decorators: [withOrgPeopleStoryOverride({ pendingPath: offboardingPath })],
  parameters: { falakRouter: { pathname: "/org/members" } },
  render: () => (
    <OpsLayout>
      <OffboardingSheet
        member={offboardingMember}
        intent="suspend"
        onProceed={() => {}}
        onClose={() => {}}
      />
    </OpsLayout>
  ),
};

export const OffboardingError: StoryObj = {
  decorators: [withOrgPeopleStoryOverride({ errorPath: offboardingPath })],
  parameters: { falakRouter: { pathname: "/org/members" } },
  render: () => (
    <OpsLayout>
      <OffboardingSheet
        member={offboardingMember}
        intent="suspend"
        onProceed={() => {}}
        onClose={() => {}}
      />
    </OpsLayout>
  ),
};

export const RefusalWithRequestAccess: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/org/members" },
  },
  render: () => (
    <OpsLayout>
      <div className="mx-auto max-w-2xl p-4">
        <RefusalAlert
          reason="scope"
          missingPermission="finance.entries.write"
          fixableBy={["owner", "admin"]}
        />
      </div>
    </OpsLayout>
  ),
};

export const PeoplePayroll: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/people/payroll" },
  },
  render: () => (
    <OpsLayout>
      <PeopleLayout>
        <PayrollPage />
      </PeopleLayout>
    </OpsLayout>
  ),
};

export const PeopleWorkLogs: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/people/work-logs" },
    falakMock: { permissions: ["people.work_logs.record"] },
  },
  render: () => (
    <OpsLayout>
      <PeopleLayout>
        <WorkLogsPage />
      </PeopleLayout>
    </OpsLayout>
  ),
};
