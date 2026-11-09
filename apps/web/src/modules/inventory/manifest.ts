import type { ModuleManifest } from "../types";

const inventory: ModuleManifest = {
  key: "inventory",
  entitlement: "inventory",
  icon: "box",
  labelKey: "orgModuleInventory",
  descriptionKey: "moduleInventoryDescription",
  basePath: "/inventory",
  sections: [
    {
      key: "overview",
      path: "/inventory",
      labelKey: "overview",
      permission: null,
    },
    {
      key: "items",
      path: "/inventory/items",
      labelKey: "items",
      permission: "inventory.balance.read",
    },
    {
      key: "locations",
      path: "/inventory/locations",
      labelKey: "locations",
      permission: "inventory.balance.read",
      hidden: true,
    },
    {
      key: "history",
      path: "/inventory/history",
      labelKey: "history",
      permission: null,
    },
    {
      key: "catalog",
      path: "/inventory/catalog/items",
      scope: "/inventory/catalog",
      labelKey: "catalog",
      permission: "inventory.catalog.manage",
    },
    {
      key: "reports",
      path: "/inventory/reports",
      labelKey: "reports",
      permission: "reports.read",
    },
  ],
};

export default inventory;
