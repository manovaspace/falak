import OpsLayout from "@falak/web/app/(ops)/layout";
import BrandRoute from "@falak/web/app/(ops)/org/brand/page";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, userEvent, waitFor, within } from "storybook/test";

const meta: Meta = {
  title: "Flows/Org/BrandSettings",
  parameters: {
    layout: "fullscreen",
    falakStandaloneLayout: true,
    falakRouter: { pathname: "/org/brand" },
    falakMock: { brand: "default" },
  },
};

export default meta;

export const ContrastGuardAndSave: StoryObj = {
  render: () => (
    <OpsLayout>
      <BrandRoute />
    </OpsLayout>
  ),
  play: async () => {
    const body = within(document.body);
    const primaryInput = await body.findByLabelText(/رنگ اصلی|Primary color/i, {
      selector: 'input:not([type="color"])',
    });

    await userEvent.clear(primaryInput);
    await userEvent.type(primaryInput, "#777777");
    const saveBtn = await body.findByRole("button", {
      name: /ذخیره برند|Save branding/i,
    });
    await waitFor(() => expect(saveBtn).toBeDisabled());

    await userEvent.clear(primaryInput);
    await userEvent.type(primaryInput, "#b82132");
    await waitFor(() => expect(saveBtn).toBeEnabled());
    await userEvent.click(saveBtn);

    await waitFor(() =>
      expect(
        body.getByText(/برند ذخیره شد|Branding saved/i),
      ).toBeInTheDocument(),
    );
  },
};
