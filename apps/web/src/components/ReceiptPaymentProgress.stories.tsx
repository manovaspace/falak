import type { Meta, StoryObj } from "@storybook/react-vite";
import { ReceiptPaymentProgress } from "./ReceiptPaymentProgress";

const meta = {
  title: "Falak/Receipts/ReceiptPaymentProgress",
  component: ReceiptPaymentProgress,
  args: { paid: 3_000_000, total: 10_000_000, locale: "fa" },
  decorators: [
    (Story) => (
      <div className="max-w-md">
        <Story />
      </div>
    ),
  ],
} satisfies Meta<typeof ReceiptPaymentProgress>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Compact: Story = { args: { variant: "compact" } };
export const Complete: Story = { args: { paid: 10_000_000 } };
export const Empty: Story = { args: { paid: 0 } };
export const EnglishCompact: Story = {
  args: { variant: "compact", locale: "en" },
};
