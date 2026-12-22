import type {
  GetCurrentAccountData,
  ListCurrentAccountsData,
  ListFinancePaymentsData,
  ListImportBatchesData,
  ListPartiesData,
  LookupPartiesData,
} from "@falak/core/api/generated";
import type { TransactionId } from "../../../lib/list";
import { queryRoots } from "../../../shared/query-keys";
import type { TransactionFilterParams } from "../model/transaction-list";

/** Keep `list` as the prefix so `transactionKeys.list` invalidations refresh it. */
export const transactionKeys = {
  all: queryRoots.transactions,
  list: [...queryRoots.transactions, "list"] as const,
  /** One page of a category's transactions, under `list` so list invalidation refreshes it. */
  byCategory: (categoryId: string, page: number) =>
    [...queryRoots.transactions, "list", "category", categoryId, page] as const,
  /** Infinite pages of a category's transactions, under `list` so list invalidation refreshes it. */
  byCategoryInfinite: (categoryId: string) =>
    [
      ...queryRoots.transactions,
      "list",
      "category",
      categoryId,
      "infinite",
    ] as const,
  listInfinite: (filters: TransactionFilterParams) =>
    [...queryRoots.transactions, "list", "infinite", filters] as const,
  detail: (id: TransactionId) =>
    [...queryRoots.transactions, "detail", id] as const,
  file: (id: string) => [...queryRoots.transactions, "file", id] as const,
  attachmentFile: (entryId: string, attachmentId: string) =>
    [
      ...queryRoots.transactions,
      "attachment-file",
      entryId,
      attachmentId,
    ] as const,
  drafts: [...queryRoots.transactions, "drafts"] as const,
  latestDraft: [...queryRoots.transactions, "drafts", "latest"] as const,
  draftFile: (id: string) =>
    [...queryRoots.transactions, "drafts", "file", id] as const,
  draftAttachmentFile: (draftId: string, attachmentId: string) =>
    [
      ...queryRoots.transactions,
      "drafts",
      "attachment-file",
      draftId,
      attachmentId,
    ] as const,
  /** Paged revision list of one transaction. */
  revisions: (id: TransactionId) =>
    [...queryRoots.transactions, "revisions", id] as const,
  /** Every loaded revision snapshot of one transaction. */
  revisionsOf: (id: TransactionId) =>
    [...queryRoots.transactions, "revision", id] as const,
  /** One revision with its snapshot. */
  revision: (id: TransactionId, revision: number) =>
    [...queryRoots.transactions, "revision", id, revision] as const,
  /** All receipt links queries for one transaction. */
  receiptLinksOf: (entryId: string) =>
    [...queryRoots.transactions, "receipt-links", entryId] as const,
  /** Active receipt links of one bill line. */
  receiptLinks: (entryId: string, lineId: string) =>
    [...queryRoots.transactions, "receipt-links", entryId, lineId] as const,
  /** Root key for all unbilled receipts queries. */
  unbilledReceiptsRoot: [
    ...queryRoots.transactions,
    "unbilled-receipts",
  ] as const,
  /** Unbilled inventory receipts list. */
  unbilledReceipts: (query?: { site_id?: string; limit?: number }) =>
    [...queryRoots.transactions, "unbilled-receipts", query ?? {}] as const,
};

export const transactionCategoryKeys = {
  all: queryRoots.transactionCategories,
  /** Every category, inactive ones included, for the settings editor. */
  admin: [...queryRoots.transactionCategories, "all"] as const,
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
