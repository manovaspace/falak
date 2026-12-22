import { TransactionDetailDialog } from "@falak/web/features/finance/transactions/TransactionDetailDialog";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { TRANSACTION_PAID, TRANSACTION_PARTIAL } from "../../mocks/fixtures";

const meta: Meta<typeof TransactionDetailDialog> = {
  title: "Components/TransactionDetailDialog",
  component: TransactionDetailDialog,
  parameters: { layout: "fullscreen" },
};

export default meta;
type Story = StoryObj<typeof TransactionDetailDialog>;

export const PartialTransaction: Story = {
  args: {
    transaction: TRANSACTION_PARTIAL,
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
    transaction: TRANSACTION_PAID,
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
