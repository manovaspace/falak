"use client";

import { useReceiptCategories } from "../../lib/data/receipt-categories";
import type {
  ReceiptListQuery,
  ReceiptSortKey,
  ReceiptStatusFilter,
} from "../../lib/data/receipts";
import { useI18n } from "../../lib/i18n";
import type { ListStatus } from "../../lib/list";
import ListToolbar, {
  FilterGroup,
  type ListToolbarChip,
  type SortOption,
} from "../ListToolbar";

export function ReceiptsToolbar({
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
  query: ReceiptListQuery;
  searchInput: string;
  setSearchInput: (value: string) => void;
  statusFilter: ReceiptStatusFilter;
  categoryFilter: string | undefined;
  setSort: (sort: ReceiptSortKey) => void;
  setStatus: (status: ReceiptStatusFilter) => void;
  setCategory: (category: string) => void;
  list: { total: number; status: ListStatus };
}) {
  const { locale, t, localizeDigits } = useI18n();
  const { data: categories = [] } = useReceiptCategories();

  const statusOptions: SortOption<ReceiptStatusFilter>[] = [
    { value: "all", label: t("allStatuses") },
    { value: "unpaid", label: t("receiptStatusUnpaid") },
    { value: "partial", label: t("receiptStatusPartial") },
    { value: "paid", label: t("receiptStatusPaid") },
    { value: "overdue", label: t("receiptStatusOverdue") },
  ];

  // Inactive categories stay out of the picker, except the one already chosen.
  const categoryOptions: SortOption<string>[] = [
    { value: "all", label: t("allCategories") },
    ...categories
      .filter((cat) => cat.is_active || cat.id === categoryFilter)
      .map((cat) => ({
        value: cat.id,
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
    const category = categories.find((cat) => cat.id === categoryFilter);
    const categoryLabel = category
      ? locale === "fa"
        ? category.name_fa
        : category.name_en
      : t("receiptCategory");
    chips.push({
      id: "category",
      label: categoryLabel,
      onRemove: () => setCategory("all"),
    });
  }

  const placeholder =
    list.status === "ready"
      ? t("searchReceiptsCount").replace(
          "{n}",
          localizeDigits(String(list.total)),
        )
      : t("searchReceipts");

  return (
    <ListToolbar
      id="receipts"
      search={{
        value: searchInput,
        onChange: setSearchInput,
        placeholder,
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
        children: (
          <>
            <FilterGroup<ReceiptStatusFilter>
              label={t("status")}
              options={statusOptions}
              value={statusFilter}
              onChange={setStatus}
            />
            <FilterGroup<string>
              label={t("receiptCategory")}
              options={categoryOptions}
              value={categoryFilter ?? "all"}
              onChange={setCategory}
            />
          </>
        ),
      }}
      chips={chips}
      onClearChips={resetFilters}
    />
  );
}
