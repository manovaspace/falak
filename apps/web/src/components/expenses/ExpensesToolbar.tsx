"use client";

import type {
  ExpenseListQuery,
  ExpenseSortKey,
  ExpenseStatusFilter,
} from "../../lib/data/expenses";
import { useI18n } from "../../lib/i18n";
import { EXPENSE_CATEGORIES, type ExpenseCategory } from "../../lib/store";
import ListToolbar, { FilterGroup, type ListToolbarChip } from "../ListToolbar";

export function ExpensesToolbar({
  query,
  searchInput,
  setSearchInput,
  statusFilter,
  categoryFilter,
  setSort,
  setStatus,
  setCategory,
  clearFilters,
}: {
  query: ExpenseListQuery;
  searchInput: string;
  setSearchInput: (value: string) => void;
  statusFilter: ExpenseStatusFilter;
  categoryFilter: string | undefined;
  setSort: (sort: ExpenseSortKey) => void;
  setStatus: (status: ExpenseStatusFilter) => void;
  setCategory: (category: string) => void;
  clearFilters: () => void;
}) {
  const { locale, t } = useI18n();

  const chips: ListToolbarChip[] = [];
  if (categoryFilter && categoryFilter !== "all") {
    const cat = EXPENSE_CATEGORIES.find((c) => c.id === categoryFilter);
    chips.push({
      id: "category",
      label: cat ? cat.name[locale] : categoryFilter,
      onRemove: () => setCategory("all"),
    });
  }
  if (statusFilter !== "all") {
    const statusLabels: Record<ExpenseStatusFilter, string> = {
      all: t("allStatuses"),
      unpaid: t("expenseStatusUnpaid"),
      partial: t("expenseStatusPartial"),
      paid: t("expenseStatusPaid"),
      overdue: t("expenseStatusOverdue"),
    };
    chips.push({
      id: "status",
      label: statusLabels[statusFilter],
      onRemove: () => setStatus("all"),
    });
  }

  return (
    <ListToolbar
      id="expenses"
      search={{
        value: searchInput,
        onChange: setSearchInput,
        placeholder: t("searchExpenses"),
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
        activeCount:
          (categoryFilter ? 1 : 0) + (statusFilter !== "all" ? 1 : 0),
        onReset: clearFilters,
        children: (
          <>
            <FilterGroup
              label={t("expenseCategory")}
              options={[
                { value: "all", label: t("allCategories") },
                ...EXPENSE_CATEGORIES.map((cat: ExpenseCategory) => ({
                  value: cat.id,
                  label: cat.name[locale],
                })),
              ]}
              value={categoryFilter ?? "all"}
              onChange={setCategory}
            />
            <FilterGroup<ExpenseStatusFilter>
              label={t("status")}
              options={[
                { value: "all", label: t("allStatuses") },
                { value: "unpaid", label: t("expenseStatusUnpaid") },
                { value: "partial", label: t("expenseStatusPartial") },
                { value: "paid", label: t("expenseStatusPaid") },
                { value: "overdue", label: t("expenseStatusOverdue") },
              ]}
              value={statusFilter}
              onChange={setStatus}
            />
          </>
        ),
      }}
      chips={chips.length > 0 ? chips : undefined}
      onClearChips={chips.length > 1 ? clearFilters : undefined}
    />
  );
}
