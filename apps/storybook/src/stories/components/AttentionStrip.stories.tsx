import AttentionStrip from "@falak/web/components/AttentionStrip";
import type { AttentionEntry } from "@falak/web/lib/attention";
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

const DISCREPANCIES: AttentionEntry = {
  key: "discrepancies",
  labelKey: "openDiscrepancies",
  count: 3,
  href: "/finance/discrepancies?status=open",
};

const STALE_ACCOUNTS: AttentionEntry = {
  key: "unreconciledAccounts",
  labelKey: "unreconciledAccounts",
  count: 2,
  href: "/finance/accounts?staleDays=7",
};

export const WorkspaceRows: Story = {
  args: {
    entries: [
      DISCREPANCIES,
      STALE_ACCOUNTS,
      {
        key: "unclosedDayCloses",
        labelKey: "unclosedDayCloses",
        count: 1,
        href: "/sales/day-closes?status=open",
      },
      {
        key: "unpaidTransactions",
        labelKey: "unpaidTransactions",
        count: 4,
        href: "/finance/transactions?status=unpaid",
      },
    ],
  },
};

export const InventoryAlerts: Story = {
  args: {
    entries: [
      {
        key: "outOfStock",
        labelKey: "outOfStockItems",
        count: 2,
        href: "/inventory/items?filter=out",
      },
      {
        key: "lowStock",
        labelKey: "lowStockItems",
        count: 5,
        href: "/inventory/items?filter=low",
      },
    ],
  },
};

export const LoadFailed: Story = {
  args: {
    entries: [DISCREPANCIES],
    loadFailed: true,
    onRetry: () => undefined,
  },
};
