import { RowList } from "@manovaspace/ui";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { fn } from "storybook/test";
import {
  receiptOverdue,
  receiptPaid,
  receiptPartial,
  receiptUnpaid,
  receiptWithoutTitle,
} from "../../stories/fixtures";
import { ReceiptRow } from "./ReceiptRow";

const meta = {
  title: "Falak/Receipts/ReceiptRow",
  component: ReceiptRow,
  args: {
    receipt: receiptPartial,
    selected: false,
    canRecord: true,
    onOpen: fn(),
    onQuickPayment: fn(),
  },
  decorators: [
    (Story) => (
      <RowList variant="flush" className="[--page-gutter:0px]">
        <Story />
      </RowList>
    ),
  ],
} satisfies Meta<typeof ReceiptRow>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Partial: Story = {};
export const Unpaid: Story = { args: { receipt: receiptUnpaid } };
export const Paid: Story = { args: { receipt: receiptPaid } };
export const Overdue: Story = { args: { receipt: receiptOverdue } };
export const WithoutTitle: Story = { args: { receipt: receiptWithoutTitle } };
export const Selected: Story = { args: { selected: true } };
export const ReadOnly: Story = { args: { canRecord: false } };

export const AllStates: Story = {
  render: (args) => (
    <RowList variant="flush" className="[--page-gutter:0px]">
      <ReceiptRow {...args} receipt={receiptUnpaid} />
      <ReceiptRow {...args} receipt={receiptPartial} />
      <ReceiptRow {...args} receipt={receiptPaid} />
      <ReceiptRow {...args} receipt={receiptOverdue} />
      <ReceiptRow {...args} receipt={receiptWithoutTitle} />
    </RowList>
  ),
  decorators: [],
};
