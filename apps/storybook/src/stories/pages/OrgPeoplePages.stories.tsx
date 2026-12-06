import OpsLayout from "@falak/web/app/(ops)/layout";
import BrandRoute from "@falak/web/app/(ops)/org/brand/page";
import OrgMembersRoute from "@falak/web/app/(ops)/org/members/page";
import OrgPartiesRoute from "@falak/web/app/(ops)/org/parties/page";
import OrgPlanRoute from "@falak/web/app/(ops)/org/plan/page";
import SettingsRolesRoute from "@falak/web/app/(ops)/org/roles/page";
import PeopleLayout from "@falak/web/app/(ops)/people/layout";
import { StaffPage } from "@falak/web/features/people/StaffPage";
import type { Meta, StoryObj } from "@storybook/react-vite";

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
  render: () => (
    <OpsLayout>
      <PeopleLayout>
        <StaffPage />
      </PeopleLayout>
    </OpsLayout>
  ),
};

export const BrandSettings: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/org/brand" },
    falakMock: { brand: "fryto" },
  },
  render: () => (
    <OpsLayout>
      <BrandRoute />
    </OpsLayout>
  ),
};

export const Members: StoryObj = {
  parameters: { falakRouter: { pathname: "/org/members" } },
  render: () => (
    <OpsLayout>
      <OrgMembersRoute />
    </OpsLayout>
  ),
};

export const Plan: StoryObj = {
  parameters: { falakRouter: { pathname: "/org/plan" } },
  render: () => (
    <OpsLayout>
      <OrgPlanRoute />
    </OpsLayout>
  ),
};

export const Roles: StoryObj = {
  parameters: { falakRouter: { pathname: "/org/roles" } },
  render: () => (
    <OpsLayout>
      <SettingsRolesRoute />
    </OpsLayout>
  ),
};

export const Parties: StoryObj = {
  parameters: { falakRouter: { pathname: "/org/parties" } },
  render: () => (
    <OpsLayout>
      <OrgPartiesRoute />
    </OpsLayout>
  ),
};

export const PartyDetail: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/org/parties",
      search: "?open=aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaa02",
    },
  },
  render: () => (
    <OpsLayout>
      <OrgPartiesRoute />
    </OpsLayout>
  ),
};
