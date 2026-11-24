"use client";

import { useState } from "react";
import { useExpenseCategories } from "../../lib/data/expense-categories";
import type {
  ExpenseListQuery,
  ExpenseSortKey,
  ExpenseStatusFilter,
} from "../../lib/data/expenses";
import {
  financeAccountLabel,
  useFinanceAccounts,
} from "../../lib/data/finance-accounts";
import { useProviders } from "../../lib/data/providers";
import { useI18n } from "../../lib/i18n";
import type { ListStatus } from "../../lib/list";
import { singleField } from "../../lib/list/filter-fields";
import { InlineLoadError } from "../InlineLoadError";
import type { SortOption } from "../ListToolbar";
import { PickerPagination } from "../PickerPagination";
import type { AppListPageFilters, AppListPageProps } from "../page/AppListPage";
import {
  PROVIDER_FILTER_PAGE_SIZE,
  providerFilterPage,
} from "./expense-provider-filter";

/**
 * Search, sort, filter and chips of the expenses list, in the AppListPage
 * shape. The page spreads the result into `AppListPage`.
 */
export function useExpensesListControls({
  query,
  searchInput,
  setSearchInput,
  statusFilter,
  categoryFilter,
  accountFilter,
  providerFilter,
  setSort,
  setStatus,
  setCategory,
  setAccount,
  setProvider,
  list,
}: {
  query: ExpenseListQuery;
  searchInput: string;
  setSearchInput: (value: string) => void;
  statusFilter: ExpenseStatusFilter;
  categoryFilter: string | undefined;
  accountFilter: string | undefined;
  providerFilter: string | undefined;
  setSort: (sort: ExpenseSortKey) => void;
  setStatus: (status: ExpenseStatusFilter) => void;
  setCategory: (category: string) => void;
  setAccount: (account: string) => void;
  setProvider: (provider: string) => void;
  list: { total: number; status: ListStatus };
}): Pick<AppListPageProps, "search" | "sort" | "filters"> {
  const { locale, t, localizeDigits } = useI18n();
  const { data: categories = [] } = useExpenseCategories();
  const { data: accounts = [] } = useFinanceAccounts({ includeInactive: true });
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

  const statusOptions: SortOption<ExpenseStatusFilter>[] = [
    { value: "all", label: t("allStatuses") },
    { value: "unpaid", label: t("expenseStatusUnpaid") },
    { value: "partial", label: t("expenseStatusPartial") },
    { value: "paid", label: t("expenseStatusPaid") },
    { value: "overdue", label: t("expenseStatusOverdue") },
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
  // already chosen. The label is "holder · bank" for an account.
  const accountOptions: SortOption<string>[] = [
    { value: "all", label: t("allAccounts") },
    ...accounts
      .filter((row) => row.isActive || row.id === accountFilter)
      .map((row) => ({ value: row.id, label: financeAccountLabel(row) })),
  ];
  const providerOptions: SortOption<string>[] = [
    { value: "all", label: t("allProviders") },
    ...providerRows.items.map((row) => ({ value: row.id, label: row.name })),
  ];

  const activeCount =
    (statusFilter === "all" ? 0 : 1) +
    (categoryFilter ? 1 : 0) +
    (accountFilter ? 1 : 0) +
    (providerFilter ? 1 : 0);

  const resetFilters = () => {
    setStatus("all");
    setCategory("all");
    setAccount("all");
    setProvider("all");
  };

  // One chip per active filter, each removes only its own filter.
  const chips: AppListPageFilters["chips"] = [];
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
      : t("expenseCategory");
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
      label: account ? financeAccountLabel(account) : t("expenseAccount"),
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

  const sortOptions: SortOption<ExpenseSortKey>[] = [
    { value: "newest", label: t("sortNewest") },
    { value: "oldest", label: t("sortOldest") },
    { value: "amount_desc", label: t("sortAmountHigh") },
    { value: "amount_asc", label: t("sortAmountLow") },
    { value: "remaining_desc", label: t("sortRemainingHigh") },
    { value: "due_asc", label: t("sortDueSoon") },
  ];

  return {
    search: {
      id: "expenses",
      placeholder:
        list.status === "ready"
          ? t("searchExpensesCount").replace(
              "{n}",
              localizeDigits(String(list.total)),
            )
          : t("searchExpenses"),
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
          singleField<ExpenseStatusFilter>({
            id: "status",
            label: t("status"),
            options: statusOptions,
            value: statusFilter,
            allValue: "all",
            onChange: setStatus,
          }),
          singleField<string>({
            id: "category",
            label: t("expenseCategory"),
            options: categoryOptions,
            value: categoryFilter ?? "all",
            allValue: "all",
            onChange: setCategory,
          }),
          singleField<string>({
            id: "account",
            label: t("expenseAccount"),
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
