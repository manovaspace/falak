/**
 * The first element of every TanStack Query key, one per data area.
 *
 * Each feature builds its key factory on its own roots. Another feature that
 * must refresh this data after a write invalidates the root, never a deeper
 * key, so it does not depend on how the owning feature shapes its keys.
 */
export const queryRoots = {
  // org
  accounts: ["accounts"],
  branding: ["branding"],
  iam: ["iam"],
  members: ["members"],
  modules: ["modules"],
  planStatus: ["plan-status"],
  tenantData: ["tenant-data"],
  // me
  auth: ["auth"],
  capabilities: ["capabilities"],
  notifications: ["notifications"],
  // inventory
  inventory: ["inventory"],
  // finance
  currentAccounts: ["current-accounts"],
  transactionCategories: ["transaction-categories"],
  transactions: ["transactions"],
  financeAccounts: ["finance-accounts"],
  financePayments: ["finance-payments"],
  financeReports: ["finance-reports"],
  cheques: ["cheques"],
  guarantees: ["guarantees"],
  imports: ["imports"],
  moneyAccounts: ["money-accounts"],
  parties: ["parties"],
  people: ["people"],
  providers: ["providers"],
  sales: ["sales"],
  // assets
  assets: ["assets"],
  discrepancies: ["discrepancies"],
} as const satisfies Record<string, readonly [string]>;

export type QueryRoot = keyof typeof queryRoots;
