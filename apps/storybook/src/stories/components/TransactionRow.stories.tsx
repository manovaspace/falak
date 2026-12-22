import { TransactionRow } from "@falak/web/features/finance/transactions/TransactionRow";
import { RowList } from "@manovaspace/ui";
import type { Meta, StoryObj } from "@storybook/react-vite";
import {
  TRANSACTION_ADJUSTMENT_IN,
  TRANSACTION_ADJUSTMENT_OUT,
  TRANSACTION_INCOME,
  TRANSACTION_LONG_TITLE,
  TRANSACTION_OPENING,
  TRANSACTION_PAID,
  TRANSACTION_PARTIAL,
  TRANSACTION_REVERSAL,
  TRANSACTION_TRANSFER_DIFF,
  TRANSACTION_TRANSFER_SHARED,
  TRANSACTION_UNPAID,
  TRANSACTION_VOIDED,
  TRANSACTION_WITH_ATTACHMENTS,
} from "../../mocks/fixtures";

const meta: Meta<typeof TransactionRow> = {
  title: "Components/TransactionRow",
  component: TransactionRow,
  parameters: { layout: "padded" },
  decorators: [
    (Story) => (
      <div className="mx-auto max-w-2xl">
        <RowList variant="inset">
          <Story />
        </RowList>
      </div>
    ),
  ],
};

export default meta;
type Story = StoryObj<typeof TransactionRow>;

export const AllScenarios: Story = {
  render: () => (
    <RowList variant="flush">
      <TransactionRow transaction={TRANSACTION_UNPAID} onOpen={() => {}} />
      <TransactionRow
        transaction={{ ...TRANSACTION_PARTIAL, isOverdue: false }}
        onOpen={() => {}}
      />
      <TransactionRow
        transaction={{
          ...TRANSACTION_UNPAID,
          id: "exp-out-overdue",
          isOverdue: true,
        }}
        onOpen={() => {}}
      />
      <TransactionRow transaction={TRANSACTION_PARTIAL} onOpen={() => {}} />
      <TransactionRow transaction={TRANSACTION_PAID} onOpen={() => {}} />
      <TransactionRow transaction={TRANSACTION_INCOME} onOpen={() => {}} />
      <TransactionRow
        transaction={TRANSACTION_TRANSFER_SHARED}
        onOpen={() => {}}
      />
      <TransactionRow transaction={TRANSACTION_OPENING} onOpen={() => {}} />
      <TransactionRow
        transaction={TRANSACTION_ADJUSTMENT_IN}
        onOpen={() => {}}
      />
      <TransactionRow
        transaction={TRANSACTION_ADJUSTMENT_OUT}
        onOpen={() => {}}
      />
      <TransactionRow transaction={TRANSACTION_REVERSAL} onOpen={() => {}} />
      <TransactionRow transaction={TRANSACTION_VOIDED} onOpen={() => {}} />
      <TransactionRow transaction={TRANSACTION_LONG_TITLE} onOpen={() => {}} />
      <TransactionRow
        transaction={TRANSACTION_WITH_ATTACHMENTS}
        onOpen={() => {}}
      />
    </RowList>
  ),
  decorators: [
    (Story) => (
      <div className="mx-auto max-w-2xl">
        <Story />
      </div>
    ),
  ],
};

export const Unpaid: Story = {
  args: {
    transaction: TRANSACTION_UNPAID,
    onOpen: () => {},
  },
};

export const OutPartial: Story = {
  args: {
    transaction: { ...TRANSACTION_PARTIAL, isOverdue: false },
    onOpen: () => {},
  },
};

export const OutOverdue: Story = {
  args: {
    transaction: { ...TRANSACTION_UNPAID, isOverdue: true },
    onOpen: () => {},
  },
};

export const PartialOverdue: Story = {
  args: {
    transaction: TRANSACTION_PARTIAL,
    onOpen: () => {},
  },
};

export const Paid: Story = {
  args: {
    transaction: TRANSACTION_PAID,
    onOpen: () => {},
  },
};

export const WithoutTitle: Story = {
  args: {
    transaction: { ...TRANSACTION_UNPAID, title: undefined },
    onOpen: () => {},
  },
};

export const Income: Story = {
  args: {
    transaction: TRANSACTION_INCOME,
    onOpen: () => {},
  },
};

export const TransferSharedHead: Story = {
  args: {
    transaction: TRANSACTION_TRANSFER_SHARED,
    onOpen: () => {},
  },
};

export const TransferDifferentHeads: Story = {
  args: {
    transaction: TRANSACTION_TRANSFER_DIFF,
    onOpen: () => {},
  },
};

export const OpeningBalance: Story = {
  args: {
    transaction: TRANSACTION_OPENING,
    onOpen: () => {},
  },
};

export const AdjustmentIn: Story = {
  args: {
    transaction: TRANSACTION_ADJUSTMENT_IN,
    onOpen: () => {},
  },
};

export const AdjustmentOut: Story = {
  args: {
    transaction: TRANSACTION_ADJUSTMENT_OUT,
    onOpen: () => {},
  },
};

export const Reversal: Story = {
  args: {
    transaction: TRANSACTION_REVERSAL,
    onOpen: () => {},
  },
};

export const Voided: Story = {
  args: {
    transaction: TRANSACTION_VOIDED,
    onOpen: () => {},
  },
};

export const LongTitle: Story = {
  args: {
    transaction: TRANSACTION_LONG_TITLE,
    onOpen: () => {},
  },
};

export const WithAttachments: Story = {
  args: {
    transaction: TRANSACTION_WITH_ATTACHMENTS,
    onOpen: () => {},
  },
};
