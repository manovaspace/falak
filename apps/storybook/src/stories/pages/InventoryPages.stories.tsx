import InventoryItemsRoute from "@falak/web/app/(ops)/inventory/items/page";
import InventoryLocationsRoute from "@falak/web/app/(ops)/inventory/locations/page";
import InventoryOverviewRoute from "@falak/web/app/(ops)/inventory/page";
import OpsLayout from "@falak/web/app/(ops)/layout";
import type { Meta, StoryObj } from "@storybook/react-vite";

const meta: Meta = {
  title: "Pages/Inventory",
  parameters: {
    layout: "fullscreen",
    falakStandaloneLayout: true,
  },
};

export default meta;

export const Home: StoryObj = {
  parameters: { falakRouter: { pathname: "/inventory" } },
  render: () => (
    <OpsLayout>
      <InventoryOverviewRoute />
    </OpsLayout>
  ),
};

export const Items: StoryObj = {
  parameters: { falakRouter: { pathname: "/inventory/items" } },
  render: () => (
    <OpsLayout>
      <InventoryItemsRoute />
    </OpsLayout>
  ),
};

export const Locations: StoryObj = {
  parameters: { falakRouter: { pathname: "/inventory/locations" } },
  render: () => (
    <OpsLayout>
      <InventoryLocationsRoute />
    </OpsLayout>
  ),
};
