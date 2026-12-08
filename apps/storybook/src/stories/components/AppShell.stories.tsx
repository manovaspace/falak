import HomePage from "@falak/web/features/inventory/HomePage";
import { ALL_MODULES } from "@falak/web/lib/modules";
import AppShell from "@falak/web/shell/AppShell";
import type { Meta, StoryObj } from "@storybook/react-vite";
import {
  MOCK_ORG_FRYTO,
  MOCK_ORGS,
  MOCK_UI_STORE,
  MOCK_UI_USER,
} from "../../mocks/fixtures";

const meta: Meta<typeof AppShell> = {
  title: "Components/AppShell",
  component: AppShell,
  parameters: {
    layout: "fullscreen",
    falakRouter: { pathname: "/inventory" },
  },
};

export default meta;
type Story = StoryObj<typeof AppShell>;

const ATTENTION_ONE = {
  entries: [
    {
      key: "outOfStock",
      labelKey: "outOfStockItems" as const,
      count: 1,
      href: "/inventory/items?filter=out",
    },
    {
      key: "lowStock",
      labelKey: "lowStockItems" as const,
      count: 1,
      href: "/inventory/items?filter=low",
    },
  ],
  loadFailed: false,
  retry: () => undefined,
};

export const Default: Story = {
  render: () => (
    <AppShell
      user={MOCK_UI_USER}
      store={MOCK_UI_STORE}
      modules={new Set(ALL_MODULES)}
      org={MOCK_ORG_FRYTO}
      orgs={MOCK_ORGS}
      onSwitchOrg={() => true}
      onOpenInventory={() => {}}
      onLogout={() => {}}
    >
      <HomePage
        user={MOCK_UI_USER}
        onAction={() => {}}
        attention={ATTENTION_ONE}
      />
    </AppShell>
  ),
};

export const FrytoBranded: Story = {
  parameters: {
    falakMock: { brand: "fryto" },
  },
  render: () => (
    <AppShell
      user={MOCK_UI_USER}
      store={MOCK_UI_STORE}
      modules={new Set(ALL_MODULES)}
      org={MOCK_ORG_FRYTO}
      orgs={MOCK_ORGS}
      onSwitchOrg={() => true}
      onOpenInventory={() => {}}
      onLogout={() => {}}
    >
      <HomePage
        user={MOCK_UI_USER}
        onAction={() => {}}
        attention={ATTENTION_ONE}
      />
    </AppShell>
  ),
};
