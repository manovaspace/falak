"use client";

import type { FilterPillGroup } from "@manovaspace/ui";
import { useReceiptCategories } from "../../lib/data/receipt-categories";
import {
  type ReceiptListQuery,
  type ReceiptSortKey,
  type ReceiptStatusFilter,
  toReceiptStatusFilter,
} from "../../lib/data/receipts";
import { useI18n } from "../../lib/i18n";
import ListToolbar from "../ListToolbar";

export function ReceiptsToolbar({
  query,
  searchInput,
  setSearchInput,
  statusFilter,
  categoryFilter,
  setSort,
  setStatus,
  setCategory,
}: {
  query: ReceiptListQuery;
  searchInput: string;
  setSearchInput: (value: string) => void;
  statusFilter: ReceiptStatusFilter;
  categoryFilter: string | undefined;
  setSort: (sort: ReceiptSortKey) => void;
  setStatus: (status: ReceiptStatusFilter) => void;
  setCategory: (category: string) => void;
}) {
  const { locale, t } = useI18n();
  const { data: categories = [] } = useReceiptCategories();

  // Inactive categories stay out of the picker, except the one already chosen.
  const categoryOptions = categories
    .filter((cat) => cat.is_active || cat.id === categoryFilter)
    .map((cat) => ({
      value: cat.id,
      label: locale === "fa" ? cat.name_fa : cat.name_en,
    }));

  const pillGroups: FilterPillGroup[] = [
    {
      kind: "toggle",
      id: "status",
      label: t("status"),
      allLabel: t("all"),
      options: [
        { value: "unpaid", label: t("receiptStatusUnpaid") },
        { value: "partial", label: t("receiptStatusPartial") },
        { value: "paid", label: t("receiptStatusPaid") },
        { value: "overdue", label: t("receiptStatusOverdue") },
      ],
      value: statusFilter === "all" ? null : statusFilter,
      onChange: (value) =>
        setStatus(value === null ? "all" : toReceiptStatusFilter(value)),
    },
    {
      kind: "menu",
      id: "category",
      label: t("receiptCategory"),
      allLabel: t("allCategories"),
      searchPlaceholder: t("searchCategories"),
      options: categoryOptions,
      value: categoryFilter ?? null,
      onChange: (value) => setCategory(value ?? "all"),
    },
  ];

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
      pills={{
        "aria-label": t("receiptFiltersLabel"),
        groups: pillGroups,
        onClearAll: () => {
          setStatus("all");
          setCategory("all");
        },
      }}
    />
  );
}
