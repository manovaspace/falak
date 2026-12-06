import AppShell from "@falak/web/components/AppShell";
import HomePage from "@falak/web/features/inventory/HomePage";
import { inventoryAttention } from "@falak/web/lib/attention";
import { ALL_MODULES } from "@falak/web/lib/modules";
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
        attention={inventoryAttention({ permitted: true, out: 1, low: 1 })}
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
        attention={inventoryAttention({ permitted: true, out: 1, low: 1 })}
      />
    </AppShell>
  ),
};
