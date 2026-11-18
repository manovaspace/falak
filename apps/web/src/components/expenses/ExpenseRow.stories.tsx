import { RowList } from "@manovaspace/ui";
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
    onOpen: fn(),
  },
  decorators: [
    (Story) => (
      <RowList variant="flush" className="[--page-gutter:0px]">
        <Story />
      </RowList>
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

export const AllStates: Story = {
  render: (args) => (
    <RowList variant="flush" className="[--page-gutter:0px]">
      <ExpenseRow {...args} expense={expenseUnpaid} />
      <ExpenseRow {...args} expense={expensePartial} />
      <ExpenseRow {...args} expense={expensePaid} />
      <ExpenseRow {...args} expense={expenseOverdue} />
      <ExpenseRow {...args} expense={expenseWithoutTitle} />
    </RowList>
  ),
  decorators: [],
};
