import { ExpenseRow } from "@falak/web/features/finance/expenses/ExpenseRow";
import { RowList } from "@manovaspace/ui";
import type { Meta, StoryObj } from "@storybook/react-vite";
import {
  EXPENSE_ADJUSTMENT_IN,
  EXPENSE_ADJUSTMENT_OUT,
  EXPENSE_INCOME,
  EXPENSE_LONG_TITLE,
  EXPENSE_OPENING,
  EXPENSE_PAID,
  EXPENSE_PARTIAL,
  EXPENSE_REVERSAL,
  EXPENSE_TRANSFER_DIFF,
  EXPENSE_TRANSFER_SHARED,
  EXPENSE_UNPAID,
  EXPENSE_VOIDED,
  EXPENSE_WITH_ATTACHMENTS,
} from "../../mocks/fixtures";

const meta: Meta<typeof ExpenseRow> = {
  title: "Components/ExpenseRow",
  component: ExpenseRow,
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
type Story = StoryObj<typeof ExpenseRow>;

export const AllScenarios: Story = {
  render: () => (
    <RowList variant="flush">
      <ExpenseRow expense={EXPENSE_UNPAID} onOpen={() => {}} />
      <ExpenseRow
        expense={{ ...EXPENSE_PARTIAL, isOverdue: false }}
        onOpen={() => {}}
      />
      <ExpenseRow
        expense={{ ...EXPENSE_UNPAID, id: "exp-out-overdue", isOverdue: true }}
        onOpen={() => {}}
      />
      <ExpenseRow expense={EXPENSE_PARTIAL} onOpen={() => {}} />
      <ExpenseRow expense={EXPENSE_PAID} onOpen={() => {}} />
      <ExpenseRow expense={EXPENSE_INCOME} onOpen={() => {}} />
      <ExpenseRow expense={EXPENSE_TRANSFER_SHARED} onOpen={() => {}} />
      <ExpenseRow expense={EXPENSE_OPENING} onOpen={() => {}} />
      <ExpenseRow expense={EXPENSE_ADJUSTMENT_IN} onOpen={() => {}} />
      <ExpenseRow expense={EXPENSE_ADJUSTMENT_OUT} onOpen={() => {}} />
      <ExpenseRow expense={EXPENSE_REVERSAL} onOpen={() => {}} />
      <ExpenseRow expense={EXPENSE_VOIDED} onOpen={() => {}} />
      <ExpenseRow expense={EXPENSE_LONG_TITLE} onOpen={() => {}} />
      <ExpenseRow expense={EXPENSE_WITH_ATTACHMENTS} onOpen={() => {}} />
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
    expense: EXPENSE_UNPAID,
    onOpen: () => {},
  },
};

export const OutPartial: Story = {
  args: {
    expense: { ...EXPENSE_PARTIAL, isOverdue: false },
    onOpen: () => {},
  },
};

export const OutOverdue: Story = {
  args: {
    expense: { ...EXPENSE_UNPAID, isOverdue: true },
    onOpen: () => {},
  },
};

export const PartialOverdue: Story = {
  args: {
    expense: EXPENSE_PARTIAL,
    onOpen: () => {},
  },
};

export const Paid: Story = {
  args: {
    expense: EXPENSE_PAID,
    onOpen: () => {},
  },
};

export const WithoutTitle: Story = {
  args: {
    expense: { ...EXPENSE_UNPAID, title: undefined },
    onOpen: () => {},
  },
};

export const Income: Story = {
  args: {
    expense: EXPENSE_INCOME,
    onOpen: () => {},
  },
};

export const TransferSharedHead: Story = {
  args: {
    expense: EXPENSE_TRANSFER_SHARED,
    onOpen: () => {},
  },
};

export const TransferDifferentHeads: Story = {
  args: {
    expense: EXPENSE_TRANSFER_DIFF,
    onOpen: () => {},
  },
};

export const OpeningBalance: Story = {
  args: {
    expense: EXPENSE_OPENING,
    onOpen: () => {},
  },
};

export const AdjustmentIn: Story = {
  args: {
    expense: EXPENSE_ADJUSTMENT_IN,
    onOpen: () => {},
  },
};

export const AdjustmentOut: Story = {
  args: {
    expense: EXPENSE_ADJUSTMENT_OUT,
    onOpen: () => {},
  },
};

export const Reversal: Story = {
  args: {
    expense: EXPENSE_REVERSAL,
    onOpen: () => {},
  },
};

export const Voided: Story = {
  args: {
    expense: EXPENSE_VOIDED,
    onOpen: () => {},
  },
};

export const LongTitle: Story = {
  args: {
    expense: EXPENSE_LONG_TITLE,
    onOpen: () => {},
  },
};

export const WithAttachments: Story = {
  args: {
    expense: EXPENSE_WITH_ATTACHMENTS,
    onOpen: () => {},
  },
};
