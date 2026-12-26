import DiscrepanciesRoute from "@falak/web/app/(ops)/finance/discrepancies/page";
import OpsLayout from "@falak/web/app/(ops)/layout";
import type { Meta, StoryObj } from "@storybook/react-vite";
import {
  DISCREPANCY_CASH_ID,
  DISCREPANCY_DISMISSED_ID,
  DISCREPANCY_DUE_TODAY_ID,
  DISCREPANCY_OVERDUE_ID,
  DISCREPANCY_RESOLVED_ID,
  DISCREPANCY_SELF_CLOSED_ID,
} from "../../mocks/discrepancy-fixtures";
import { ALL_PERMISSIONS } from "../../mocks/fixtures";

const WRITE_PERMISSIONS = [
  ...ALL_PERMISSIONS,
  "discrepancies.read",
  "discrepancies.resolve",
];
const READ_ONLY_PERMISSIONS = [...ALL_PERMISSIONS, "discrepancies.read"];

const renderDiscrepancies = () => (
  <OpsLayout>
    <DiscrepanciesRoute />
  </OpsLayout>
);

const detailSearch = (id: string) => `?open=${id}`;

const meta: Meta = {
  title: "Pages/Discrepancies",
  parameters: {
    layout: "fullscreen",
    falakStandaloneLayout: true,
  },
};

export default meta;

export const Inbox: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/discrepancies" },
    falakMock: { permissions: WRITE_PERMISSIONS },
  },
  render: renderDiscrepancies,
};

export const InboxAll: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/discrepancies", search: "?status=all" },
    falakMock: { permissions: WRITE_PERMISSIONS },
  },
  render: renderDiscrepancies,
};

export const InboxEmpty: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/discrepancies" },
    falakMock: { mode: "empty", permissions: WRITE_PERMISSIONS },
  },
  render: renderDiscrepancies,
};

export const InboxNoMatch: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/discrepancies",
      search: "?q=zz-no-match",
    },
    falakMock: { permissions: WRITE_PERMISSIONS },
  },
  render: renderDiscrepancies,
};

export const InboxReadOnly: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/finance/discrepancies", search: "?status=all" },
    falakMock: { permissions: READ_ONLY_PERMISSIONS },
  },
  render: renderDiscrepancies,
};

export const DetailVariance: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/discrepancies",
      search: detailSearch(DISCREPANCY_OVERDUE_ID),
    },
    falakMock: { permissions: WRITE_PERMISSIONS },
  },
  render: renderDiscrepancies,
};

export const DetailDueToday: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/discrepancies",
      search: detailSearch(DISCREPANCY_DUE_TODAY_ID),
    },
    falakMock: { permissions: WRITE_PERMISSIONS },
  },
  render: renderDiscrepancies,
};

export const DetailCash: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/discrepancies",
      search: detailSearch(DISCREPANCY_CASH_ID),
    },
    falakMock: { permissions: WRITE_PERMISSIONS },
  },
  render: renderDiscrepancies,
};

export const DetailResolved: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/discrepancies",
      search: detailSearch(DISCREPANCY_RESOLVED_ID),
    },
    falakMock: { permissions: WRITE_PERMISSIONS },
  },
  render: renderDiscrepancies,
};

export const DetailDismissed: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/discrepancies",
      search: detailSearch(DISCREPANCY_DISMISSED_ID),
    },
    falakMock: { permissions: WRITE_PERMISSIONS },
  },
  render: renderDiscrepancies,
};

export const DetailSelfClosed: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/discrepancies",
      search: detailSearch(DISCREPANCY_SELF_CLOSED_ID),
    },
    falakMock: { permissions: WRITE_PERMISSIONS },
  },
  render: renderDiscrepancies,
};

export const DetailReadOnly: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/finance/discrepancies",
      search: detailSearch(DISCREPANCY_OVERDUE_ID),
    },
    falakMock: { permissions: READ_ONLY_PERMISSIONS },
  },
  render: renderDiscrepancies,
};
