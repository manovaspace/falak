import { ExpenseDetailDialog } from "@falak/web/features/finance/expenses/ExpenseDetailDialog";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { EXPENSE_PAID, EXPENSE_PARTIAL } from "../../mocks/fixtures";

const meta: Meta<typeof ExpenseDetailDialog> = {
  title: "Components/ExpenseDetailDialog",
  component: ExpenseDetailDialog,
  parameters: { layout: "fullscreen" },
};

export default meta;
type Story = StoryObj<typeof ExpenseDetailDialog>;

export const PartialExpense: Story = {
  args: {
    expense: EXPENSE_PARTIAL,
    open: true,
    onClose: () => {},
    categoryName: "بسته‌بندی",
    uploaderName: "علیرضای جعفرتاش",
    canEdit: true,
    canReadHistory: true,
    canRecord: true,
    canRestore: true,
    detailStatus: "ready",
    onRetryDetail: () => {},
    onRecordPayment: () => {},
    onVoid: () => {},
  },
};

export const ReadOnly: Story = {
  args: {
    expense: EXPENSE_PAID,
    open: true,
    onClose: () => {},
    categoryName: "قبوض و نگهداری",
    uploaderName: "علیرضای جعفرتاش",
    canEdit: false,
    canReadHistory: false,
    canRecord: false,
    canRestore: false,
    detailStatus: "ready",
    onRetryDetail: () => {},
    onRecordPayment: () => {},
    onVoid: () => {},
  },
};
