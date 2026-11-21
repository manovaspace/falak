"use client";

import { useI18n } from "../../lib/i18n";
import { singleField } from "../../lib/list/filter-fields";
import ListToolbar, {
  type ListToolbarChip,
  type SortOption,
} from "../ListToolbar";
import type { PartyStatusFilter } from "./party-list-url";

/**
 * Search and status filter of the accounts and providers lists. The search
 * placeholder carries the count; the filter sheet holds the status.
 */
export function PartyToolbar({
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
}) {
  const { t } = useI18n();
  const statusOptions: SortOption<PartyStatusFilter>[] = [
    { value: "all", label: t("allStatuses") },
    { value: "active", label: t("active") },
    { value: "inactive", label: t("inactive") },
  ];
  const chips: ListToolbarChip[] = [];
  if (status !== "all") {
    chips.push({
      id: "status",
      label: status === "active" ? t("active") : t("inactive"),
      onRemove: () => onStatusChange("all"),
    });
  }

  return (
    <ListToolbar
      id={id}
      variant="framed"
      search={{
        value: searchInput,
        onChange: onSearchChange,
        placeholder,
      }}
      filter={{
        activeCount: status === "all" ? 0 : 1,
        onReset: () => onStatusChange("all"),
        resultCount,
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
      }}
      chips={chips}
      onClearChips={() => onStatusChange("all")}
    />
  );
}
