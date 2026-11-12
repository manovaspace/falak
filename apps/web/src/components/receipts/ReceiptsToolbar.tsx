"use client";

import type {
  ReceiptListQuery,
  ReceiptSortKey,
  ReceiptStatusFilter,
} from "../../lib/data/receipts";
import { useI18n } from "../../lib/i18n";
import { RECEIPT_CATEGORIES, type ReceiptCategory } from "../../lib/store";
import ListToolbar, { FilterGroup, type ListToolbarChip } from "../ListToolbar";

export function ReceiptsToolbar({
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
  query: ReceiptListQuery;
  searchInput: string;
  setSearchInput: (value: string) => void;
  statusFilter: ReceiptStatusFilter;
  categoryFilter: string | undefined;
  setSort: (sort: ReceiptSortKey) => void;
  setStatus: (status: ReceiptStatusFilter) => void;
  setCategory: (category: string) => void;
  clearFilters: () => void;
}) {
  const { locale, t } = useI18n();

  const chips: ListToolbarChip[] = [];
  if (categoryFilter && categoryFilter !== "all") {
    const cat = RECEIPT_CATEGORIES.find((c) => c.id === categoryFilter);
    chips.push({
      id: "category",
      label: cat ? cat.name[locale] : categoryFilter,
      onRemove: () => setCategory("all"),
    });
  }
  if (statusFilter !== "all") {
    const statusLabels: Record<ReceiptStatusFilter, string> = {
      all: t("allStatuses"),
      unpaid: t("receiptStatusUnpaid"),
      partial: t("receiptStatusPartial"),
      paid: t("receiptStatusPaid"),
      overdue: t("receiptStatusOverdue"),
    };
    chips.push({
      id: "status",
      label: statusLabels[statusFilter],
      onRemove: () => setStatus("all"),
    });
  }

  return (
    <ListToolbar
      id="receipts"
      search={{
        value: searchInput,
        onChange: setSearchInput,
        placeholder: t("searchReceipts"),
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
              label={t("receiptCategory")}
              options={[
                { value: "all", label: t("allCategories") },
                ...RECEIPT_CATEGORIES.map((cat: ReceiptCategory) => ({
                  value: cat.id,
                  label: cat.name[locale],
                })),
              ]}
              value={categoryFilter ?? "all"}
              onChange={setCategory}
            />
            <FilterGroup<ReceiptStatusFilter>
              label={t("status")}
              options={[
                { value: "all", label: t("allStatuses") },
                { value: "unpaid", label: t("receiptStatusUnpaid") },
                { value: "partial", label: t("receiptStatusPartial") },
                { value: "paid", label: t("receiptStatusPaid") },
                { value: "overdue", label: t("receiptStatusOverdue") },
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
