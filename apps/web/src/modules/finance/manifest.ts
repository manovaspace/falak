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
      permission: "finance.entries.read",
      icon: "home",
      pinned: 1,
    },
    {
      key: "expenses",
      path: "/finance/expenses",
      labelKey: "expenses",
      permission: "finance.entries.read",
      icon: "receipt",
      pinned: 2,
    },
    {
      key: "accounts",
      path: "/finance/accounts",
      labelKey: "financeAccounts",
      permission: "finance.accounts.read",
      icon: "wallet",
    },
    {
      key: "providers",
      path: "/finance/providers",
      labelKey: "providers",
      permission: "finance.entries.read",
      icon: "truck",
    },
    {
      key: "categories",
      path: "/finance/categories",
      labelKey: "expenseCategories",
      permission: "finance.categories.manage",
      icon: "list",
    },
  ],
};

export default finance;
