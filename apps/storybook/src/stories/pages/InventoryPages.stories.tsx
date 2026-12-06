import InventoryItemsRoute from "@falak/web/app/(ops)/inventory/items/page";
import InventoryLocationsRoute from "@falak/web/app/(ops)/inventory/locations/page";
import InventoryOverviewRoute from "@falak/web/app/(ops)/inventory/page";
import OpsLayout from "@falak/web/app/(ops)/layout";
import type { Decorator, Meta, StoryObj } from "@storybook/react-vite";
import { useEffect } from "react";

type InventoryStoryOverride = {
  pendingPath?: string;
  disableInventoryModule?: boolean;
};

let baseFetch: typeof fetch | null = null;
let activeStoryId: string | null = null;
let activeOverride: InventoryStoryOverride = {};

function ensureFetchOverride() {
  if (baseFetch) return;
  baseFetch = globalThis.fetch;
  globalThis.fetch = async (input, init) => {
    const rawUrl =
      typeof input === "string"
        ? input
        : input instanceof URL
          ? input.href
          : input.url;
    const url = new URL(rawUrl, "http://falak.storybook.local");
    if (
      activeOverride.pendingPath &&
      url.pathname === activeOverride.pendingPath
    ) {
      return new Promise<Response>(() => {});
    }
    const res = await baseFetch!(input, init);
    if (
      activeOverride.disableInventoryModule &&
      url.pathname === "/api/v1/auth/session"
    ) {
      const data = (await res.json()) as { modules?: string[] };
      return new Response(
        JSON.stringify({
          ...data,
          modules: (data.modules ?? []).filter((m) => m !== "inventory"),
        }),
        { status: res.status, headers: res.headers },
      );
    }
    return res;
  };
}

function withInventoryStoryOverride(
  override: InventoryStoryOverride,
): Decorator {
  return (Story, context) => {
    ensureFetchOverride();
    activeStoryId = context.id;
    activeOverride = override;

    useEffect(() => {
      const storyId = context.id;
      return () => {
        if (activeStoryId === storyId) {
          activeStoryId = null;
          activeOverride = {};
        }
      };
    }, [context.id]);

    return <Story />;
  };
}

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

export const HomeEmpty: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/inventory" },
    falakMock: { mode: "empty" },
  },
  render: () => (
    <OpsLayout>
      <InventoryOverviewRoute />
    </OpsLayout>
  ),
};

export const HomeBlocked: StoryObj = {
  decorators: [withInventoryStoryOverride({ disableInventoryModule: true })],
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

export const ItemsLoading: StoryObj = {
  decorators: [withInventoryStoryOverride({ pendingPath: "/api/v1/items" })],
  parameters: { falakRouter: { pathname: "/inventory/items" } },
  render: () => (
    <OpsLayout>
      <InventoryItemsRoute />
    </OpsLayout>
  ),
};

export const ItemsEmpty: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/inventory/items" },
    falakMock: { mode: "empty" },
  },
  render: () => (
    <OpsLayout>
      <InventoryItemsRoute />
    </OpsLayout>
  ),
};

export const ItemsError: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/inventory/items" },
    falakMock: { mode: "error" },
  },
  render: () => (
    <OpsLayout>
      <InventoryItemsRoute />
    </OpsLayout>
  ),
};

export const ItemsBlocked: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/inventory/items" },
    falakMock: { permissions: [] },
  },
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

export const LocationsLoading: StoryObj = {
  decorators: [
    withInventoryStoryOverride({ pendingPath: "/api/v1/locations" }),
  ],
  parameters: { falakRouter: { pathname: "/inventory/locations" } },
  render: () => (
    <OpsLayout>
      <InventoryLocationsRoute />
    </OpsLayout>
  ),
};

export const LocationsEmpty: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/inventory/locations" },
    falakMock: { mode: "empty" },
  },
  render: () => (
    <OpsLayout>
      <InventoryLocationsRoute />
    </OpsLayout>
  ),
};

export const LocationsError: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/inventory/locations" },
    falakMock: { mode: "error" },
  },
  render: () => (
    <OpsLayout>
      <InventoryLocationsRoute />
    </OpsLayout>
  ),
};

export const LocationsBlocked: StoryObj = {
  parameters: {
    falakRouter: { pathname: "/inventory/locations" },
    falakMock: { permissions: [] },
  },
  render: () => (
    <OpsLayout>
      <InventoryLocationsRoute />
    </OpsLayout>
  ),
};
