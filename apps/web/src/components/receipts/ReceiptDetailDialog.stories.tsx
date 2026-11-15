import type { Meta, StoryObj } from "@storybook/react-vite";
import { fn } from "storybook/test";
import {
  receiptPaid,
  receiptPartial,
  receiptUnpaid,
} from "../../stories/fixtures";
import { ReceiptDetailDialog } from "./ReceiptDetailDialog";

const meta = {
  title: "Falak/Receipts/ReceiptDetailDialog",
  component: ReceiptDetailDialog,
  args: {
    receipt: receiptPartial,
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
} satisfies Meta<typeof ReceiptDetailDialog>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Partial: Story = {};
export const Unpaid: Story = {
  args: { receipt: receiptUnpaid, categoryName: "مواد اولیه" },
};
export const Paid: Story = { args: { receipt: receiptPaid } };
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
