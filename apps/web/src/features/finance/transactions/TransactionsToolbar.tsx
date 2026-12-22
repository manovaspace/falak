"use client";

import { useState } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import type { SortOption } from "../../../components/ListToolbar";
import { PickerPagination } from "../../../components/PickerPagination";
import type {
  AppListPageFilters,
  AppListPageProps,
} from "../../../components/page/AppListPage";
import { useI18n } from "../../../lib/i18n";
import type { ListStatus } from "../../../lib/list";
import { singleField } from "../../../lib/list/filter-fields";
import { useTransactionCategories } from "../api/categories";
import { useMoneyAccounts } from "../api/money-accounts";
import { useProviders } from "../api/providers";
import type {
  EntryReceiptFilter,
  EntryTypeFilter,
  TransactionListQuery,
  TransactionSortKey,
  TransactionStatusFilter,
} from "../model/transaction-list";
import {
  PROVIDER_FILTER_PAGE_SIZE,
  providerFilterPage,
} from "./transaction-provider-filter";

/**
 * Search, sort, filter and chips of the transactions list, in the AppListPage
 * shape. The page spreads the result into `AppListPage`.
 */
export function useTransactionsListControls({
  query,
  searchInput,
  setSearchInput,
  typeFilter = "all",
  hasReceiptFilter = "all",
  statusFilter,
  categoryFilter,
  accountFilter,
  providerFilter,
  setSort,
  setType,
  setHasReceipt,
  setStatus,
  setCategory,
  setAccount,
  setProvider,
  list,
}: {
  query: TransactionListQuery;
  searchInput: string;
  setSearchInput: (value: string) => void;
  typeFilter?: EntryTypeFilter;
  hasReceiptFilter?: EntryReceiptFilter;
  statusFilter: TransactionStatusFilter;
  categoryFilter: string | undefined;
  accountFilter: string | undefined;
  providerFilter: string | undefined;
  setSort: (sort: TransactionSortKey) => void;
  setType?: (type: EntryTypeFilter) => void;
  setHasReceipt?: (hasReceipt: EntryReceiptFilter) => void;
  setStatus: (status: TransactionStatusFilter) => void;
  setCategory: (category: string) => void;
  setAccount: (account: string) => void;
  setProvider: (provider: string) => void;
  list: { total: number; status: ListStatus };
}): Pick<AppListPageProps, "search" | "sort" | "filters"> {
  const { locale, t, localizeDigits } = useI18n();
  const { data: categories = [] } = useTransactionCategories();
  const { data: accounts = [] } = useMoneyAccounts({ includeInactive: true });
  const {
    data: providers = [],
    isError: providersFailed,
    refetch: refetchProviders,
  } = useProviders({ includeInactive: true });
  // The provider filter is searched and paged over the list it already holds.
  const [providerSearch, setProviderSearch] = useState("");
  const [providerPage, setProviderPage] = useState(1);
  const providerRows = providerFilterPage({
    rows: providers,
    selectedId: providerFilter,
    search: providerSearch,
    page: providerPage,
  });

  const typeOptions: SortOption<EntryTypeFilter>[] = [
    { value: "all", label: t("allEntryTypes") },
    { value: "out", label: t("entryTypeOut") },
    { value: "in", label: t("entryTypeIn") },
    { value: "transfer", label: t("entryTypeTransfer") },
  ];

  const receiptOptions: SortOption<EntryReceiptFilter>[] = [
    { value: "all", label: t("allReceiptStates") },
    { value: "true", label: t("hasReceiptFilter") },
    { value: "false", label: t("noReceiptFilter") },
  ];

  const statusOptions: SortOption<TransactionStatusFilter>[] = [
    { value: "all", label: t("allStatuses") },
    { value: "unpaid", label: t("statusUnpaid") },
    { value: "partial", label: t("statusPartial") },
    { value: "paid", label: t("statusPaid") },
    { value: "overdue", label: t("transactionStatusOverdue") },
  ];

  // Inactive categories stay out of the picker, except the one already chosen.
  const categoryOptions: SortOption<string>[] = [
    { value: "all", label: t("allCategories") },
    ...categories
      .filter((cat) => cat.is_active || cat.slug === categoryFilter)
      .map((cat) => ({
        value: cat.slug,
        label: locale === "fa" ? cat.name_fa : cat.name_en,
      })),
  ];

  // Inactive accounts and providers stay out of the pickers, except the one
  // already chosen.
  const accountOptions: SortOption<string>[] = [
    { value: "all", label: t("allAccounts") },
    ...accounts
      .filter((row) => row.isActive || row.id === accountFilter)
      .map((row) => ({ value: row.id, label: row.label })),
  ];
  const providerOptions: SortOption<string>[] = [
    { value: "all", label: t("allProviders") },
    ...providerRows.items.map((row) => ({ value: row.id, label: row.name })),
  ];

  const activeCount =
    (typeFilter === "all" ? 0 : 1) +
    (hasReceiptFilter === "all" ? 0 : 1) +
    (statusFilter === "all" ? 0 : 1) +
    (categoryFilter ? 1 : 0) +
    (accountFilter ? 1 : 0) +
    (providerFilter ? 1 : 0);

  const resetFilters = () => {
    setType?.("all");
    setHasReceipt?.("all");
    setStatus("all");
    setCategory("all");
    setAccount("all");
    setProvider("all");
  };

  // One chip per active filter, each removes only its own filter.
  const chips: AppListPageFilters["chips"] = [];
  if (typeFilter !== "all") {
    const typeLabel =
      typeOptions.find((option) => option.value === typeFilter)?.label ??
      typeFilter;
    chips.push({
      id: "type",
      label: typeLabel,
      onRemove: () => setType?.("all"),
    });
  }
  if (hasReceiptFilter !== "all") {
    const receiptLabel =
      receiptOptions.find((option) => option.value === hasReceiptFilter)
        ?.label ?? hasReceiptFilter;
    chips.push({
      id: "has_receipt",
      label: receiptLabel,
      onRemove: () => setHasReceipt?.("all"),
    });
  }
  if (statusFilter !== "all") {
    const statusLabel =
      statusOptions.find((option) => option.value === statusFilter)?.label ??
      statusFilter;
    chips.push({
      id: "status",
      label: statusLabel,
      onRemove: () => setStatus("all"),
    });
  }
  if (categoryFilter) {
    const category = categories.find((cat) => cat.slug === categoryFilter);
    const categoryLabel = category
      ? locale === "fa"
        ? category.name_fa
        : category.name_en
      : t("transactionCategory");
    chips.push({
      id: "category",
      label: categoryLabel,
      onRemove: () => setCategory("all"),
    });
  }

  if (accountFilter) {
    const account = accounts.find((row) => row.id === accountFilter);
    chips.push({
      id: "account",
      label: account ? account.label : t("transactionAccount"),
      onRemove: () => setAccount("all"),
    });
  }
  if (providerFilter) {
    const provider = providers.find((row) => row.id === providerFilter);
    chips.push({
      id: "provider",
      label: provider ? provider.name : t("provider"),
      onRemove: () => setProvider("all"),
    });
  }

  const sortOptions: SortOption<TransactionSortKey>[] = [
    { value: "newest", label: t("sortNewest") },
    { value: "oldest", label: t("sortOldest") },
    { value: "amount_desc", label: t("sortAmountHigh") },
    { value: "amount_asc", label: t("sortAmountLow") },
    { value: "remaining_desc", label: t("sortRemainingHigh") },
    { value: "due_asc", label: t("sortDueSoon") },
  ];

  return {
    search: {
      id: "transactions",
      placeholder:
        list.status === "ready"
          ? t("searchTransactionsCount").replace(
              "{n}",
              localizeDigits(String(list.total)),
            )
          : t("searchTransactions"),
      value: searchInput,
      onValueChange: setSearchInput,
    },
    sort: {
      options: sortOptions,
      value: query.sort,
      // The kit reports the chosen value as a string; only option values are offered.
      onValueChange: (value) => {
        const option = sortOptions.find((item) => item.value === value);
        if (option) setSort(option.value);
      },
    },
    filters: {
      chips,
      activeCount,
      resultCount: list.status === "ready" ? list.total : undefined,
      onClearChips: resetFilters,
      sheet: {
        fields: [
          ...(setType
            ? [
                singleField<EntryTypeFilter>({
                  id: "type",
                  label: t("entryTypeLabel"),
                  options: typeOptions,
                  value: typeFilter,
                  allValue: "all",
                  onChange: setType,
                }),
              ]
            : []),
          ...(setHasReceipt
            ? [
                singleField<EntryReceiptFilter>({
                  id: "has_receipt",
                  label: t("entryReceiptFilterLabel"),
                  options: receiptOptions,
                  value: hasReceiptFilter,
                  allValue: "all",
                  onChange: setHasReceipt,
                }),
              ]
            : []),
          singleField<TransactionStatusFilter>({
            id: "status",
            label: t("status"),
            options: statusOptions,
            value: statusFilter,
            allValue: "all",
            onChange: setStatus,
          }),
          singleField<string>({
            id: "category",
            label: t("transactionCategory"),
            options: categoryOptions,
            value: categoryFilter ?? "all",
            allValue: "all",
            onChange: setCategory,
          }),
          singleField<string>({
            id: "account",
            label: t("transactionAccount"),
            options: accountOptions,
            value: accountFilter ?? "all",
            allValue: "all",
            onChange: setAccount,
          }),
          singleField<string>({
            id: "provider",
            label: t("provider"),
            options: providerOptions,
            value: providerFilter ?? "all",
            allValue: "all",
            onChange: setProvider,
            search: {
              placeholder: t("searchProviders"),
              value: providerSearch,
              onValueChange: (value) => {
                setProviderSearch(value);
                setProviderPage(1);
              },
            },
            after: (
              <PickerPagination
                page={providerRows.page}
                total={providerRows.total}
                pageSize={PROVIDER_FILTER_PAGE_SIZE}
                onPageChange={setProviderPage}
              />
            ),
            status: providersFailed ? (
              <InlineLoadError
                message={t("listLoadFailed")}
                onRetry={() => void refetchProviders()}
              />
            ) : undefined,
          }),
        ],
        onReset: resetFilters,
        resetDisabled: activeCount === 0,
      },
    },
  };
}
