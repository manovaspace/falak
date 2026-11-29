import LoginRoutePage from "@falak/web/app/(auth)/login/page";
import type { Meta, StoryObj } from "@storybook/react-vite";

const meta: Meta = {
  title: "Pages/Auth/Login",
  parameters: {
    layout: "fullscreen",
    falakStandaloneLayout: true,
    falakRouter: { pathname: "/login" },
    falakMock: { signedOut: true, brand: "fryto" },
  },
};

export default meta;

export const FrytoTenant: StoryObj = {
  render: () => <LoginRoutePage />,
};

export const PlatformDefault: StoryObj = {
  parameters: {
    falakMock: { signedOut: true, brand: "default" },
  },
  render: () => <LoginRoutePage />,
};
