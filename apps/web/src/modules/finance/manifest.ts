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
      permission: "expenses.read",
      icon: "home",
      pinned: 1,
    },
    {
      key: "expenses",
      path: "/finance/expenses",
      labelKey: "expenses",
      permission: "expenses.read",
      icon: "receipt",
      pinned: 2,
    },
    {
      key: "categories",
      path: "/finance/categories",
      labelKey: "expenseCategories",
      permission: "expenses.categories.manage",
      icon: "list",
    },
  ],
};

export default finance;
