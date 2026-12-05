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
      extraPermissions: [
        "finance.entries.read.own",
        "finance.accounts.read",
        "finance.categories.manage",
        "parties.read",
      ],
      icon: "home",
      pinned: 1,
    },
    {
      key: "expenses",
      path: "/finance/expenses",
      labelKey: "expenses",
      permission: "finance.entries.read",
      extraPermissions: ["finance.entries.read.own"],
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
      extraPermissions: ["parties.read"],
      icon: "truck",
    },
    {
      key: "categories",
      path: "/finance/categories",
      labelKey: "expenseCategories",
      permission: "finance.categories.manage",
      icon: "list",
    },
    {
      key: "payments",
      path: "/finance/payments",
      labelKey: "payments",
      permission: "finance.entries.read",
      icon: "wallet",
    },
    {
      key: "currentAccounts",
      path: "/finance/current-accounts",
      labelKey: "sectionCurrentAccounts",
      permission: "finance.entries.read",
      icon: "chart",
    },
    {
      key: "periods",
      path: "/finance/periods",
      labelKey: "financePeriods",
      permission: "finance.periods.close",
      extraPermissions: ["finance.periods.reopen"],
      icon: "chart",
    },
    {
      key: "tips",
      path: "/finance/tips",
      labelKey: "financeTips",
      permission: "sales.tips.payout",
      extraPermissions: ["sales.day_close.read"],
      icon: "wallet",
    },
  ],
};

export default finance;
