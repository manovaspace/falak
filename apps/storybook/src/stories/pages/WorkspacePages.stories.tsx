import OpsLayout from "@falak/web/app/(ops)/layout";
import HomeRoute from "@falak/web/app/(ops)/page";
import type { Meta, StoryObj } from "@storybook/react-vite";

const meta: Meta = {
  title: "Pages/Workspace/Launcher",
  parameters: {
    layout: "fullscreen",
    falakStandaloneLayout: true,
    falakRouter: { pathname: "/" },
  },
};

export default meta;

export const Default: StoryObj = {
  render: () => (
    <OpsLayout>
      <HomeRoute />
    </OpsLayout>
  ),
};

export const Fryto: StoryObj = {
  parameters: {
    falakMock: { brand: "fryto" },
  },
  render: () => (
    <OpsLayout>
      <HomeRoute />
    </OpsLayout>
  ),
};
