import type { ModuleManifest } from "../types";

const finance: ModuleManifest = {
  key: "finance",
  entitlement: "finance",
  icon: "receipt",
  labelKey: "orgModuleFinance",
  descriptionKey: "moduleFinanceDescription",
  basePath: "/finance",
  sections: [
    {
      key: "overview",
      path: "/finance",
      labelKey: "overview",
      permission: "receipts.read",
      icon: "home",
      pinned: 1,
    },
    {
      key: "receipts",
      path: "/finance/receipts",
      labelKey: "receipts",
      permission: "receipts.read",
      icon: "receipt",
      pinned: 2,
    },
    {
      key: "categories",
      path: "/finance/categories",
      labelKey: "receiptCategories",
      permission: "receipts.categories.manage",
      icon: "list",
    },
  ],
};

export default finance;
