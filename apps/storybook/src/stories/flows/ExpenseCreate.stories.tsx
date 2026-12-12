import ExpensesRoute from "@falak/web/app/(ops)/finance/expenses/page";
import OpsLayout from "@falak/web/app/(ops)/layout";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, userEvent, waitFor, within } from "storybook/test";
import { ALL_MODULES, ALL_PERMISSIONS } from "../../mocks/fixtures";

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

    const continueTypeBtn = await body.findByRole("button", {
      name: /^(ادامه|Continue)$/i,
    });
    await userEvent.click(continueTypeBtn);

    const categoryTrigger = await waitFor(() => {
      const el = document.getElementById("wizard-expense-category");
      expect(el).not.toBeNull();
      return el!;
    });
    await userEvent.click(categoryTrigger);
    const pickerEl = await waitFor(
      () => {
        const dialogs = document.querySelectorAll('[role="dialog"]');
        const top = dialogs[dialogs.length - 1] as HTMLElement | undefined;
        expect(top).toBeDefined();
        expect(top).not.toBe(categoryTrigger.closest('[role="dialog"]'));
        return top!;
      },
      { timeout: 3000 },
    );
    const pickerDialog = within(pickerEl);
    const categoryChoice = await pickerDialog.findByRole("button", {
      name: /مواد اولیه|Ingredients/i,
    });
    await userEvent.click(categoryChoice);

    await waitFor(
      () => {
        expect(pickerEl.isConnected).toBe(false);
        const el = body.getByLabelText(/عنوان خرید|Expense Title/i);
        expect(getComputedStyle(el).pointerEvents).not.toBe("none");
      },
      { timeout: 4000 },
    );

    const titleInput = body.getByLabelText(/عنوان خرید|Expense Title/i);
    await userEvent.type(titleInput, "خرید مرغ تازه");

    const amountInput = await waitFor(
      () => {
        const el = document.getElementById(
          "wizard-expense-amount",
        ) as HTMLInputElement | null;
        expect(el).not.toBeNull();
        expect(getComputedStyle(el!).pointerEvents).not.toBe("none");
        return el!;
      },
      { timeout: 3000 },
    );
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

async function openStep2AndAddLine() {
  const body = within(document.body);
  const skipPhotoBtn = await body.findByRole("button", {
    name: /ادامه بدون تصویر|Continue without image/i,
  });
  await userEvent.click(skipPhotoBtn);

  const continueTypeBtn = await body.findByRole("button", {
    name: /^(ادامه|Continue)$/i,
  });
  await userEvent.click(continueTypeBtn);

  const addLineBtn = await body.findByRole("button", {
    name: /افزودن قلم|Add line/i,
  });
  await userEvent.click(addLineBtn);
  return body;
}

export const TypeSelectionStep: StoryObj = {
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

    await waitFor(() => {
      expect(
        body.getByRole("radio", { name: /هزینه \/ خرید|Expense \/ Out/i }),
      ).toBeInTheDocument();
      expect(
        body.getByRole("radio", { name: /جابه‌جایی|Transfer/i }),
      ).toBeInTheDocument();
    });
  },
};

export const ItemLinesWithCatalog: StoryObj = {
  render: () => (
    <OpsLayout>
      <ExpensesRoute />
    </OpsLayout>
  ),
  play: async () => {
    const body = await openStep2AndAddLine();
    await waitFor(() => {
      expect(body.getByText(/کالای انبار|Inventory item/i)).toBeInTheDocument();
      expect(
        body.getByText(/بدون کالای انبار|No inventory item/i),
      ).toBeInTheDocument();
    });
  },
};

export const ItemLinesWithoutCatalogRead: StoryObj = {
  parameters: {
    falakMock: {
      permissions: ALL_PERMISSIONS.filter(
        (p) => p !== "inventory.catalog.read",
      ),
    },
  },
  render: () => (
    <OpsLayout>
      <ExpensesRoute />
    </OpsLayout>
  ),
  play: async () => {
    const body = await openStep2AndAddLine();
    await waitFor(() => {
      expect(
        body.getByLabelText(/شرح قلم|Line description/i),
      ).toBeInTheDocument();
      expect(
        body.queryByText(/کالای انبار|Inventory item/i),
      ).not.toBeInTheDocument();
    });
  },
};

export const ItemLinesInventoryDisabled: StoryObj = {
  parameters: {
    falakMock: {
      modules: ALL_MODULES.filter((m) => m !== "inventory"),
    },
  },
  render: () => (
    <OpsLayout>
      <ExpensesRoute />
    </OpsLayout>
  ),
  play: async () => {
    const body = await openStep2AndAddLine();
    await waitFor(() => {
      expect(
        body.getByLabelText(/شرح قلم|Line description/i),
      ).toBeInTheDocument();
      expect(
        body.queryByText(/کالای انبار|Inventory item/i),
      ).not.toBeInTheDocument();
    });
  },
};
