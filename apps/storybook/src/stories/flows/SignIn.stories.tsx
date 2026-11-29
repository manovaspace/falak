import LoginRoutePage from "@falak/web/app/(auth)/login/page";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, userEvent, waitFor, within } from "storybook/test";

const meta: Meta = {
  title: "Flows/Auth/SignIn",
  parameters: {
    layout: "fullscreen",
    falakStandaloneLayout: true,
    falakRouter: { pathname: "/login" },
    falakMock: { signedOut: true, brand: "fryto" },
  },
};

export default meta;

export const SwitchToMobileMethod: StoryObj = {
  render: () => <LoginRoutePage />,
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    const mobileBtn = await canvas.findByRole("button", {
      name: /شماره موبایل|Mobile number/i,
    });
    await userEvent.click(mobileBtn);
    await waitFor(() =>
      expect(
        canvas.getByRole("textbox", { name: /شماره موبایل|Mobile/i }),
      ).toBeInTheDocument(),
    );
  },
};
