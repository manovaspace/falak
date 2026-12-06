import { ExpenseRow } from "@falak/web/features/finance/expenses/ExpenseRow";
import { RowList } from "@manovaspace/ui";
import type { Meta, StoryObj } from "@storybook/react-vite";
import {
  EXPENSE_PAID,
  EXPENSE_PARTIAL,
  EXPENSE_UNPAID,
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
