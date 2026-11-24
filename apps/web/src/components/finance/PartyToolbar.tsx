"use client";

import { useI18n } from "../../lib/i18n";
import { singleField } from "../../lib/list/filter-fields";
import type { SortOption } from "../ListToolbar";
import type { AppListPageFilters, AppListPageProps } from "../page/AppListPage";
import type { PartyStatusFilter } from "./party-list-url";

/**
 * Search and status filter of the accounts and providers lists, in the
 * AppListPage shape. The search placeholder carries the count; the filter
 * sheet holds the status.
 */
export function usePartyListControls({
  id,
  placeholder,
  searchInput,
  onSearchChange,
  status,
  onStatusChange,
  resultCount,
}: {
  id: string;
  placeholder: string;
  searchInput: string;
  onSearchChange: (value: string) => void;
  status: PartyStatusFilter;
  onStatusChange: (status: PartyStatusFilter) => void;
  /** Rows matching the current filters; shown on the filter sheet's apply button. */
  resultCount?: number;
}): Pick<AppListPageProps, "search" | "filters"> {
  const { t } = useI18n();
  const statusOptions: SortOption<PartyStatusFilter>[] = [
    { value: "all", label: t("allStatuses") },
    { value: "active", label: t("active") },
    { value: "inactive", label: t("inactive") },
  ];
  const activeCount = status === "all" ? 0 : 1;
  const chips: AppListPageFilters["chips"] = [];
  if (status !== "all") {
    chips.push({
      id: "status",
      label: status === "active" ? t("active") : t("inactive"),
      onRemove: () => onStatusChange("all"),
    });
  }

  return {
    search: {
      id,
      placeholder,
      value: searchInput,
      onValueChange: onSearchChange,
    },
    filters: {
      chips,
      activeCount,
      resultCount,
      onClearChips: () => onStatusChange("all"),
      sheet: {
        fields: [
          singleField<PartyStatusFilter>({
            id: "status",
            label: t("status"),
            options: statusOptions,
            value: status,
            allValue: "all",
            onChange: onStatusChange,
          }),
        ],
        onReset: () => onStatusChange("all"),
        resetDisabled: activeCount === 0,
      },
    },
  };
}
