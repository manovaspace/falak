import OpsLayout from "@falak/web/app/(ops)/layout";
import DayClosesRoute from "@falak/web/app/(ops)/sales/day-closes/page";
import SalesRoute from "@falak/web/app/(ops)/sales/page";
import type { Meta, StoryObj } from "@storybook/react-vite";

const OPEN_DAY_ID = "66666666-6666-4666-8666-666666666601";
const CLOSED_DAY_ID = "66666666-6666-4666-8666-666666666602";

const renderDayCloses = () => (
  <OpsLayout>
    <DayClosesRoute />
  </OpsLayout>
);

const meta: Meta = {
  title: "Pages/Sales",
  parameters: {
    layout: "fullscreen",
    falakStandaloneLayout: true,
  },
};

export default meta;

export const Module: StoryObj = {
  parameters: { falakRouter: { pathname: "/sales" } },
  render: () => (
    <OpsLayout>
      <SalesRoute />
    </OpsLayout>
  ),
};

export const DayCloses: StoryObj = {
  parameters: { falakRouter: { pathname: "/sales/day-closes" } },
  render: renderDayCloses,
};

export const DayClosesEmpty: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/sales/day-closes" },
    falakMock: { mode: "empty" },
  },
  render: renderDayCloses,
};

export const DayClosesError: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/sales/day-closes" },
    falakMock: { mode: "error" },
  },
  render: renderDayCloses,
};

export const DayCloseOpen: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/sales/day-closes",
      search: `?open=${OPEN_DAY_ID}`,
    },
  },
  render: renderDayCloses,
};

export const DayCloseClosed: StoryObj = {
  parameters: {
    falakRouter: {
      pathname: "/sales/day-closes",
      search: `?open=${CLOSED_DAY_ID}`,
    },
  },
  render: renderDayCloses,
};
