import type { Meta, StoryObj } from "@storybook/react-vite";
import { fn } from "storybook/test";
import {
  expensePaid,
  expensePartial,
  expenseUnpaid,
} from "../../stories/fixtures";
import { ExpenseDetailDialog } from "./ExpenseDetailDialog";

const meta = {
  title: "Falak/Expenses/ExpenseDetailDialog",
  component: ExpenseDetailDialog,
  args: {
    expense: expensePartial,
    open: true,
    categoryName: "میوه و سبزیجات",
    uploaderName: "علی",
    canRecord: true,
    canEdit: true,
    canReadHistory: true,
    canRestore: true,
    detailStatus: "ready",
    onClose: fn(),
    onClosed: fn(),
    onRetryDetail: fn(),
    onRecordPayment: fn(),
    onVoid: fn(),
  },
} satisfies Meta<typeof ExpenseDetailDialog>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Partial: Story = {};
export const Unpaid: Story = {
  args: { expense: expenseUnpaid, categoryName: "مواد اولیه" },
};
export const Paid: Story = { args: { expense: expensePaid } };
export const Loading: Story = { args: { detailStatus: "loading" } };
export const LoadFailed: Story = { args: { detailStatus: "error" } };
export const ReadOnly: Story = {
  args: {
    canRecord: false,
    canEdit: false,
    canReadHistory: false,
    canRestore: false,
  },
};
