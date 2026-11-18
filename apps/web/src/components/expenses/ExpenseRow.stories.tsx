import type { Meta, StoryObj } from "@storybook/react-vite";
import { fn } from "storybook/test";
import {
  expenseOverdue,
  expensePaid,
  expensePartial,
  expenseUnpaid,
  expenseWithoutTitle,
} from "../../stories/fixtures";
import { ExpenseRow } from "./ExpenseRow";

const meta = {
  title: "Falak/Expenses/ExpenseRow",
  component: ExpenseRow,
  args: {
    expense: expensePartial,
    selected: false,
    canRecord: true,
    onOpen: fn(),
    onQuickPayment: fn(),
  },
  decorators: [
    (Story) => (
      <ul className="m-0 grid w-[22rem] max-w-full list-none gap-3 p-0">
        <li>
          <Story />
        </li>
      </ul>
    ),
  ],
} satisfies Meta<typeof ExpenseRow>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Partial: Story = {};
export const Unpaid: Story = { args: { expense: expenseUnpaid } };
export const Paid: Story = { args: { expense: expensePaid } };
export const Overdue: Story = { args: { expense: expenseOverdue } };
export const WithoutTitle: Story = { args: { expense: expenseWithoutTitle } };
export const Selected: Story = { args: { selected: true } };
export const ReadOnly: Story = { args: { canRecord: false } };

export const AllStates: Story = {
  render: (args) => (
    <ul className="m-0 grid w-[min(92vw,72rem)] list-none gap-3 p-0 sm:grid-cols-2 xl:grid-cols-3">
      <li>
        <ExpenseRow {...args} expense={expenseUnpaid} />
      </li>
      <li>
        <ExpenseRow {...args} expense={expensePartial} />
      </li>
      <li>
        <ExpenseRow {...args} expense={expensePaid} />
      </li>
      <li>
        <ExpenseRow {...args} expense={expenseOverdue} />
      </li>
      <li>
        <ExpenseRow {...args} expense={expenseWithoutTitle} />
      </li>
    </ul>
  ),
  decorators: [],
};
