import AttentionStrip from "@falak/web/components/AttentionStrip";
import { financeAttention, inventoryAttention } from "@falak/web/lib/attention";
import type { Meta, StoryObj } from "@storybook/react-vite";

const meta: Meta<typeof AttentionStrip> = {
  title: "Components/AttentionStrip",
  component: AttentionStrip,
  parameters: { layout: "padded" },
  decorators: [
    (Story) => (
      <div className="mx-auto max-w-xl">
        <Story />
      </div>
    ),
  ],
};

export default meta;
type Story = StoryObj<typeof AttentionStrip>;

export const InventoryAlerts: Story = {
  args: {
    entries: inventoryAttention({ permitted: true, out: 2, low: 5 }),
  },
};

export const FinanceUnpaid: Story = {
  args: {
    entries: financeAttention({ permitted: true, unpaid: 4 }),
  },
};
