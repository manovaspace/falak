import NotificationsSheet from "@falak/web/shell/NotificationsSheet";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { MOCK_ORG_FRYTO } from "../../mocks/fixtures";

const meta: Meta<typeof NotificationsSheet> = {
  title: "Components/NotificationsSheet",
  component: NotificationsSheet,
  parameters: {
    layout: "fullscreen",
  },
  args: {
    orgId: MOCK_ORG_FRYTO.id,
    stockEnabled: false,
    onClose: () => {},
    onOpenInventory: () => {},
    onNavigate: () => {},
  },
};

export default meta;
type Story = StoryObj<typeof NotificationsSheet>;

export const Phone: Story = {
  args: { variant: "bottom" },
};

export const DesktopWithStockAlerts: Story = {
  args: { variant: "drawer", stockEnabled: true },
};
