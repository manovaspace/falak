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

export const Unpaid: Story = {
  args: {
    expense: EXPENSE_UNPAID,
    selected: false,
    onOpen: () => {},
  },
};

export const OutPartial: Story = {
  args: {
    expense: { ...EXPENSE_PARTIAL, isOverdue: false },
    selected: false,
    onOpen: () => {},
  },
};

export const OutOverdue: Story = {
  args: {
    expense: { ...EXPENSE_UNPAID, isOverdue: true },
    selected: false,
    onOpen: () => {},
  },
};

export const PartialOverdue: Story = {
  args: {
    expense: EXPENSE_PARTIAL,
    selected: true,
    onOpen: () => {},
  },
};

export const Paid: Story = {
  args: {
    expense: EXPENSE_PAID,
    selected: false,
    onOpen: () => {},
  },
};

export const WithoutTitle: Story = {
  args: {
    expense: { ...EXPENSE_UNPAID, title: undefined },
    selected: false,
    onOpen: () => {},
  },
};

export const Income: Story = {
  args: {
    expense: EXPENSE_INCOME,
    selected: false,
    onOpen: () => {},
  },
};

export const TransferSharedHead: Story = {
  args: {
    expense: EXPENSE_TRANSFER_SHARED,
    selected: false,
    onOpen: () => {},
  },
};

export const TransferDifferentHeads: Story = {
  args: {
    expense: EXPENSE_TRANSFER_DIFF,
    selected: false,
    onOpen: () => {},
  },
};

export const OpeningBalance: Story = {
  args: {
    expense: EXPENSE_OPENING,
    selected: false,
    onOpen: () => {},
  },
};

export const AdjustmentIn: Story = {
  args: {
    expense: EXPENSE_ADJUSTMENT_IN,
    selected: false,
    onOpen: () => {},
  },
};

export const AdjustmentOut: Story = {
  args: {
    expense: EXPENSE_ADJUSTMENT_OUT,
    selected: false,
    onOpen: () => {},
  },
};

export const Reversal: Story = {
  args: {
    expense: EXPENSE_REVERSAL,
    selected: false,
    onOpen: () => {},
  },
};

export const Voided: Story = {
  args: {
    expense: EXPENSE_VOIDED,
    selected: false,
    onOpen: () => {},
  },
};

export const LongTitle: Story = {
  args: {
    expense: EXPENSE_LONG_TITLE,
    selected: false,
    onOpen: () => {},
  },
};

export const WithAttachments: Story = {
  args: {
    expense: EXPENSE_WITH_ATTACHMENTS,
    selected: false,
    onOpen: () => {},
  },
};
