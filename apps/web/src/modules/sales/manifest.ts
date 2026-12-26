import type { ModuleManifest } from "../types";

const sales: ModuleManifest = {
  key: "sales",
  entitlement: "sales",
  icon: "receipt",
  labelKey: "salesModuleLabel",
  descriptionKey: "salesModuleDescription",
  basePath: "/sales",
  sections: [
    {
      // The module opens on the day closes list; the overview is hidden so the
      // navigation lists the section once.
      key: "overview",
      path: "/sales",
      labelKey: "salesDayClosesTitle",
      permission: "sales.day_close.read",
      hidden: true,
    },
    {
      key: "dayCloses",
      path: "/sales/day-closes",
      labelKey: "salesDayCloses",
      permission: "sales.day_close.read",
      icon: "list",
      pinned: 1,
    },
    {
      key: "settings",
      path: "/sales/settings",
      labelKey: "salesSettings",
      permission: "sales.channels.read",
      icon: "settings",
    },
    {
      key: "discrepancies",
      path: "/sales/discrepancies",
      labelKey: "discrepancyNavTitle",
      permission: "discrepancies.read",
      icon: "warning",
    },
  ],
};

export default sales;
