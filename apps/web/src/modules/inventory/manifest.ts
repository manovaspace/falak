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
      permission: "movements.read.own",
      extraPermissions: [
        "movements.read.all",
        "inventory.balance.read",
        "inventory.catalog.manage",
        "inventory.write",
        "inventory.receive",
        "inventory.adjust",
        "reports.read",
      ],
      icon: "home",
      pinned: 1,
    },
    {
      key: "items",
      path: "/inventory/items",
      labelKey: "items",
      permission: "inventory.balance.read",
      icon: "box",
      pinned: 2,
    },
    {
      key: "locations",
      path: "/inventory/locations",
      labelKey: "locations",
      permission: "inventory.balance.read",
      icon: "location",
    },
    {
      key: "history",
      path: "/inventory/history",
      labelKey: "history",
      permission: "movements.read.own",
      extraPermissions: ["movements.read.all"],
      icon: "history",
      pinned: 3,
    },
    {
      key: "catalog",
      path: "/inventory/catalog/items",
      scope: "/inventory/catalog",
      labelKey: "catalog",
      permission: "inventory.catalog.manage",
      icon: "tag",
    },
    {
      key: "reports",
      path: "/inventory/reports",
      labelKey: "reports",
      permission: "reports.read",
      icon: "chart",
      pinned: 4,
    },
    {
      key: "discrepancies",
      path: "/inventory/discrepancies",
      labelKey: "discrepancyNavTitle",
      permission: "discrepancies.read",
      icon: "warning",
    },
  ],
};

export default inventory;
