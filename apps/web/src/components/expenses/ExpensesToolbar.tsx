"use client";

import { useExpenseCategories } from "../../lib/data/expense-categories";
import type {
  ExpenseListQuery,
  ExpenseSortKey,
  ExpenseStatusFilter,
} from "../../lib/data/expenses";
import { useI18n } from "../../lib/i18n";
import type { ListStatus } from "../../lib/list";
import { singleField } from "../../lib/list/filter-fields";
import ListToolbar, {
  type ListToolbarChip,
  type SortOption,
} from "../ListToolbar";

export function ExpensesToolbar({
  query,
  searchInput,
  setSearchInput,
  statusFilter,
  categoryFilter,
  setSort,
  setStatus,
  setCategory,
  list,
}: {
  query: ExpenseListQuery;
  searchInput: string;
  setSearchInput: (value: string) => void;
  statusFilter: ExpenseStatusFilter;
  categoryFilter: string | undefined;
  setSort: (sort: ExpenseSortKey) => void;
  setStatus: (status: ExpenseStatusFilter) => void;
  setCategory: (category: string) => void;
  list: { total: number; status: ListStatus };
}) {
  const { locale, t, localizeDigits } = useI18n();
  const { data: categories = [] } = useExpenseCategories();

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

  const activeCount =
    (statusFilter === "all" ? 0 : 1) + (categoryFilter ? 1 : 0);

  const resetFilters = () => {
    setStatus("all");
    setCategory("all");
  };

  // One chip per active filter, each removes only its own filter.
  const chips: ListToolbarChip[] = [];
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

  return (
    <ListToolbar
      id="expenses"
      variant="framed"
      search={{
        value: searchInput,
        onChange: setSearchInput,
        placeholder:
          list.status === "ready"
            ? t("searchExpensesCount").replace(
                "{n}",
                localizeDigits(String(list.total)),
              )
            : t("searchExpenses"),
      }}
      sort={{
        options: [
          { value: "newest", label: t("sortNewest") },
          { value: "oldest", label: t("sortOldest") },
          { value: "amount_desc", label: t("sortAmountHigh") },
          { value: "amount_asc", label: t("sortAmountLow") },
          { value: "remaining_desc", label: t("sortRemainingHigh") },
          { value: "due_asc", label: t("sortDueSoon") },
        ],
        value: query.sort,
        onChange: setSort,
      }}
      filter={{
        activeCount,
        onReset: resetFilters,
        resultCount: list.status === "ready" ? list.total : undefined,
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
        ],
      }}
      chips={chips}
      onClearChips={resetFilters}
    />
  );
}
