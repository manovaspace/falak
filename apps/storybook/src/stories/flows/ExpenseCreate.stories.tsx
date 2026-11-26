import ExpensesRoute from "@falak/web/app/(ops)/finance/expenses/page";
import OpsLayout from "@falak/web/app/(ops)/layout";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, userEvent, waitFor, within } from "storybook/test";

const meta: Meta = {
  title: "Flows/Finance/ExpenseCreate",
  parameters: {
    layout: "fullscreen",
    falakStandaloneLayout: true,
    falakRouter: { pathname: "/finance/expenses", search: "action=expense" },
  },
};

export default meta;

export const CreateExpense: StoryObj = {
  render: () => (
    <OpsLayout>
      <ExpensesRoute />
    </OpsLayout>
  ),
  play: async () => {
    const body = within(document.body);
    const skipPhotoBtn = await body.findByRole("button", {
      name: /ادامه بدون تصویر|Continue without image/i,
    });
    await userEvent.click(skipPhotoBtn);

    const categoryTrigger = await waitFor(() => {
      const el = document.getElementById("wizard-expense-category");
      expect(el).not.toBeNull();
      return el!;
    });
    await userEvent.click(categoryTrigger);
    const dialogs = document.querySelectorAll('[role="dialog"]');
    const pickerDialog = within(dialogs[dialogs.length - 1] as HTMLElement);
    const categoryChoice = await pickerDialog.findByRole("button", {
      name: /مواد اولیه|Ingredients/i,
    });
    await userEvent.click(categoryChoice);

    const titleInput = await body.findByLabelText(/عنوان خرید|Expense Title/i);
    await userEvent.type(titleInput, "خرید مرغ تازه");

    const amountInput = await waitFor(() => {
      const el = document.getElementById(
        "wizard-expense-amount",
      ) as HTMLInputElement | null;
      expect(el).not.toBeNull();
      return el!;
    });
    await userEvent.click(amountInput);
    await userEvent.type(amountInput, "500000");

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
