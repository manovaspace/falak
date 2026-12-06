"use client";

import type { SortOption } from "../../components/ListToolbar";
import type {
  AppListPageFilters,
  AppListPageProps,
} from "../../components/page/AppListPage";
import {
  MONEY_ACCOUNT_KINDS,
  type MoneyAccountKindFilter,
} from "../../lib/data/money-accounts";
import { useI18n } from "../../lib/i18n";
import { singleField } from "../../lib/list/filter-fields";
import { MONEY_ACCOUNT_KIND_LABEL_KEYS } from "./money-account-helpers";
import type { PartyStatusFilter } from "./party-list-url";

/**
 * Search and status (plus optional account kind) filters of the accounts and
 * providers lists, in the AppListPage shape.
 */
export function usePartyListControls({
  id,
  placeholder,
  searchInput,
  onSearchChange,
  status,
  onStatusChange,
  kind,
  onKindChange,
  resultCount,
}: {
  id: string;
  placeholder: string;
  searchInput: string;
  onSearchChange: (value: string) => void;
  status: PartyStatusFilter;
  onStatusChange: (status: PartyStatusFilter) => void;
  kind?: MoneyAccountKindFilter;
  onKindChange?: (kind: MoneyAccountKindFilter) => void;
  /** Rows matching the current filters; shown on the filter sheet's apply button. */
  resultCount?: number;
}): Pick<AppListPageProps, "search" | "filters"> {
  const { t } = useI18n();
  const statusOptions: SortOption<PartyStatusFilter>[] = [
    { value: "all", label: t("allStatuses") },
    { value: "active", label: t("active") },
    { value: "inactive", label: t("inactive") },
  ];
  const hasKindFilter = kind !== undefined && onKindChange !== undefined;
  const kindOptions: SortOption<MoneyAccountKindFilter>[] = [
    { value: "all", label: t("allAccountKinds") },
    ...MONEY_ACCOUNT_KINDS.map((k) => ({
      value: k,
      label: t(MONEY_ACCOUNT_KIND_LABEL_KEYS[k]),
    })),
  ];

  const activeCount =
    (status === "all" ? 0 : 1) + (hasKindFilter && kind !== "all" ? 1 : 0);
  const chips: AppListPageFilters["chips"] = [];
  if (status !== "all") {
    chips.push({
      id: "status",
      label: status === "active" ? t("active") : t("inactive"),
      onRemove: () => onStatusChange("all"),
    });
  }
  if (hasKindFilter && kind !== "all") {
    chips.push({
      id: "kind",
      label: t(MONEY_ACCOUNT_KIND_LABEL_KEYS[kind]),
      onRemove: () => onKindChange("all"),
    });
  }

  const fields = [
    singleField<PartyStatusFilter>({
      id: "status",
      label: t("status"),
      options: statusOptions,
      value: status,
      allValue: "all",
      onChange: onStatusChange,
    }),
    ...(hasKindFilter
      ? [
          singleField<MoneyAccountKindFilter>({
            id: "kind",
            label: t("accountKind"),
            options: kindOptions,
            value: kind,
            allValue: "all",
            onChange: onKindChange,
          }),
        ]
      : []),
  ];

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
      onClearChips: () => {
        onStatusChange("all");
        onKindChange?.("all");
      },
      sheet: {
        fields,
        onReset: () => {
          onStatusChange("all");
          onKindChange?.("all");
        },
        resetDisabled: activeCount === 0,
      },
    },
  };
}
