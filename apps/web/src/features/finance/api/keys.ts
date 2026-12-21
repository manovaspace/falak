import type {
  GetCurrentAccountData,
  ListCurrentAccountsData,
  ListFinancePaymentsData,
  ListImportBatchesData,
  ListPartiesData,
  LookupPartiesData,
} from "@falak/core/api/generated";
import type { ExpenseId } from "../../../lib/list";
import { queryRoots } from "../../../shared/query-keys";
import type { ExpenseFilterParams } from "../model/expense-list";

/** Keep `list` as the prefix so `expenseKeys.list` invalidations refresh it. */
export const expenseKeys = {
  all: queryRoots.expenses,
  list: [...queryRoots.expenses, "list"] as const,
  /** One page of a category's expenses, under `list` so list invalidation refreshes it. */
  byCategory: (categoryId: string, page: number) =>
    [...queryRoots.expenses, "list", "category", categoryId, page] as const,
  /** Infinite pages of a category's expenses, under `list` so list invalidation refreshes it. */
  byCategoryInfinite: (categoryId: string) =>
    [
      ...queryRoots.expenses,
      "list",
      "category",
      categoryId,
      "infinite",
    ] as const,
  listInfinite: (filters: ExpenseFilterParams) =>
    [...queryRoots.expenses, "list", "infinite", filters] as const,
  detail: (id: ExpenseId) => [...queryRoots.expenses, "detail", id] as const,
  file: (id: string) => [...queryRoots.expenses, "file", id] as const,
  attachmentFile: (entryId: string, attachmentId: string) =>
    [...queryRoots.expenses, "attachment-file", entryId, attachmentId] as const,
  drafts: [...queryRoots.expenses, "drafts"] as const,
  latestDraft: [...queryRoots.expenses, "drafts", "latest"] as const,
  draftFile: (id: string) =>
    [...queryRoots.expenses, "drafts", "file", id] as const,
  draftAttachmentFile: (draftId: string, attachmentId: string) =>
    [
      ...queryRoots.expenses,
      "drafts",
      "attachment-file",
      draftId,
      attachmentId,
    ] as const,
  /** Paged revision list of one expense. */
  revisions: (id: ExpenseId) =>
    [...queryRoots.expenses, "revisions", id] as const,
  /** Every loaded revision snapshot of one expense. */
  revisionsOf: (id: ExpenseId) =>
    [...queryRoots.expenses, "revision", id] as const,
  /** One revision with its snapshot. */
  revision: (id: ExpenseId, revision: number) =>
    [...queryRoots.expenses, "revision", id, revision] as const,
  /** All receipt links queries for one expense. */
  receiptLinksOf: (entryId: string) =>
    [...queryRoots.expenses, "receipt-links", entryId] as const,
  /** Active receipt links of one bill line. */
  receiptLinks: (entryId: string, lineId: string) =>
    [...queryRoots.expenses, "receipt-links", entryId, lineId] as const,
  /** Root key for all unbilled receipts queries. */
  unbilledReceiptsRoot: [...queryRoots.expenses, "unbilled-receipts"] as const,
  /** Unbilled inventory receipts list. */
  unbilledReceipts: (query?: { site_id?: string; limit?: number }) =>
    [...queryRoots.expenses, "unbilled-receipts", query ?? {}] as const,
};

export const expenseCategoryKeys = {
  all: queryRoots.expenseCategories,
  /** Every category, inactive ones included, for the settings editor. */
  admin: [...queryRoots.expenseCategories, "all"] as const,
};

export const moneyAccountKeys = {
  all: queryRoots.moneyAccounts,
  list: (
    q: string,
    includeInactive: boolean,
    filters: { staleDays?: number; sort?: string } = {},
  ) =>
    [
      ...queryRoots.moneyAccounts,
      "list",
      q,
      includeInactive,
      filters.staleDays ?? null,
      filters.sort ?? null,
    ] as const,
  detail: (id: string) => [...queryRoots.moneyAccounts, "detail", id] as const,
  reconciliations: (id: string) =>
    [...queryRoots.moneyAccounts, "reconciliations", id] as const,
};

export const financeAccountKeys = {
  all: queryRoots.financeAccounts,
  list: (q: string, includeInactive: boolean) =>
    [...queryRoots.financeAccounts, "list", q, includeInactive] as const,
  detail: (id: string) =>
    [...queryRoots.financeAccounts, "detail", id] as const,
};

export const providerKeys = {
  all: queryRoots.providers,
  list: (q: string, includeInactive: boolean) =>
    [...queryRoots.providers, "list", q, includeInactive] as const,
  detail: (id: string) => [...queryRoots.providers, "detail", id] as const,
};

export const partyDirectoryKeys = {
  all: queryRoots.parties,
  options: (includeInactive: boolean) =>
    [...queryRoots.parties, "options", includeInactive] as const,
  lookup: (query: NonNullable<LookupPartiesData["query"]>) =>
    [...queryRoots.parties, "lookup", query] as const,
  list: (query: NonNullable<ListPartiesData["query"]>) =>
    [...queryRoots.parties, "list", query] as const,
  detail: (id: string) => [...queryRoots.parties, "detail", id] as const,
  paymentDetails: (id: string, includeInactive: boolean) =>
    [...queryRoots.parties, "payment-details", id, includeInactive] as const,
};

export const financePaymentKeys = {
  all: queryRoots.financePayments,
  list: (query: NonNullable<ListFinancePaymentsData["query"]>) =>
    [...queryRoots.financePayments, "list", query] as const,
  detail: (id: string) =>
    [...queryRoots.financePayments, "detail", id] as const,
  attachmentFile: (paymentId: string, attachmentId: string) =>
    [
      ...queryRoots.financePayments,
      "attachment-file",
      paymentId,
      attachmentId,
    ] as const,
  partyDetails: (partyId: string) =>
    [...queryRoots.financePayments, "party-details", partyId] as const,
};

export const currentAccountKeys = {
  all: queryRoots.currentAccounts,
  list: (query: NonNullable<ListCurrentAccountsData["query"]>) =>
    [...queryRoots.currentAccounts, "list", query] as const,
  detail: (partyId: string, query?: GetCurrentAccountData["query"]) =>
    [...queryRoots.currentAccounts, "detail", partyId, query ?? {}] as const,
};

export const importKeys = {
  all: queryRoots.imports,
  list: (query: NonNullable<ListImportBatchesData["query"]>) =>
    [...queryRoots.imports, "list", query] as const,
  detail: (id: string) => [...queryRoots.imports, "detail", id] as const,
};
