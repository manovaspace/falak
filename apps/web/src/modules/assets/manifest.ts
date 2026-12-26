import type { ModuleManifest } from "../types";

const assets: ModuleManifest = {
  key: "assets",
  entitlement: "assets",
  icon: "box",
  labelKey: "assetsModuleLabel",
  descriptionKey: "assetsModuleDescription",
  basePath: "/assets",
  sections: [
    {
      key: "overview",
      path: "/assets",
      labelKey: "assetsListTitle",
      permission: "assets.read",
      icon: "box",
    },
    {
      key: "counts",
      path: "/assets/counts",
      labelKey: "assetsCountsTitle",
      permission: "assets.read",
      icon: "list",
    },
    {
      key: "discrepancies",
      path: "/assets/discrepancies",
      labelKey: "discrepancyNavTitle",
      permission: "discrepancies.read",
      icon: "warning",
    },
  ],
};

export default assets;
