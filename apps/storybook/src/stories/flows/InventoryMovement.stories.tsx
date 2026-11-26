import InventoryOverviewRoute from "@falak/web/app/(ops)/inventory/page";
import OpsLayout from "@falak/web/app/(ops)/layout";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, userEvent, waitFor, within } from "storybook/test";

const meta: Meta = {
  title: "Flows/Inventory/Receive",
  parameters: {
    layout: "fullscreen",
    falakStandaloneLayout: true,
    falakRouter: { pathname: "/inventory", search: "action=receive" },
  },
};

export default meta;

export const ReceiveStock: StoryObj = {
  render: () => (
    <OpsLayout>
      <InventoryOverviewRoute />
    </OpsLayout>
  ),
  play: async () => {
    const body = within(document.body);
    const itemOption = await body.findByText(
      /فیله مرغ تازه|Fresh Chicken Fillet/i,
    );
    await userEvent.click(itemOption);

    const continueBtn = await body.findByRole("button", {
      name: /^(ادامه|Continue)$/i,
    });
    await waitFor(() => expect(continueBtn).toBeEnabled());
    await userEvent.click(continueBtn);

    const qtyInput = await body.findByPlaceholderText(/^[0۰]$/);
    await userEvent.click(qtyInput);
    await userEvent.type(qtyInput, "10");

    const destinationTrigger = await body.findByRole("combobox");
    await userEvent.click(destinationTrigger);
    const destOption = await body.findByText(
      /آشپزخانه آماده‌سازی|Prep Kitchen/i,
    );
    await userEvent.click(destOption);

    const reviewContinueBtn = await body.findByRole("button", {
      name: /^(ادامه|Continue)$/i,
    });
    await waitFor(() => expect(reviewContinueBtn).toBeEnabled());
    await userEvent.click(reviewContinueBtn);

    const submitBtn = await body.findByRole("button", {
      name: /^(ثبت|Record)$/i,
    });
    await waitFor(() => expect(submitBtn).toBeEnabled());
    await userEvent.click(submitBtn);

    await waitFor(() =>
      expect(body.getByText(/انجام شد|Done/i)).toBeInTheDocument(),
    );
  },
};
