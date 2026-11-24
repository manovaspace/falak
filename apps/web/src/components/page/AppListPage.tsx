"use client";

import {
  ListPage,
  type ListPageAddAction,
  type ListPageFilterChip,
  type ListPageFilters,
  type ListPageName,
  type ListPageSearch,
  type ListPageSort,
} from "@manovaspace/ui/experimental";
import type { ReactNode } from "react";
import { useI18n } from "../../lib/i18n";

export type AppListPageSearch = Omit<ListPageSearch, "label" | "clearLabel"> & {
  /** Defaults to the placeholder. */
  label?: string;
};

export type AppListPageSort = Omit<ListPageSort, "label" | "closeLabel"> & {
  /** Defaults to t("sortBy"). */
  label?: string;
};

export type AppListPageFilters = {
  chips: ListPageFilterChip[];
  activeCount?: number;
  onOpenChange?: (open: boolean) => void;
  /** Called by the clear-all control; the control shows only with 2+ chips. */
  onClearChips?: () => void;
  /** Matching rows, shown on the sheet's apply button. Undefined shows t("showResults"). */
  resultCount?: number;
  sheet: Omit<
    ListPageFilters["sheet"],
    "closeLabel" | "backLabel" | "resetLabel" | "doneLabel" | "applyLabel"
  >;
};

export type AppListPageProps = ListPageName & {
  description?: string;
  addAction?: ListPageAddAction;
  search: AppListPageSearch;
  sort?: AppListPageSort;
  filters?: AppListPageFilters;
  children: ReactNode;
  footer?: ReactNode;
  className?: string;
};

/**
 * Falak list page. Wraps the kit experimental `ListPage` with the Falak
 * strings, digit formatting and shell gutter. Pages render through this
 * wrapper so the kit props stay in one place.
 */
export function AppListPage({
  description,
  addAction,
  search,
  sort,
  filters,
  children,
  footer,
  className,
  ...name
}: AppListPageProps) {
  const { t, localizeDigits } = useI18n();

  const kitSearch: ListPageSearch = {
    ...search,
    label: search.label ?? search.placeholder,
    clearLabel: t("clearFilter"),
  };

  const kitSort: ListPageSort | undefined = sort
    ? {
        ...sort,
        label: sort.label ?? t("sortBy"),
        closeLabel: t("close"),
      }
    : undefined;

  const kitFilters: ListPageFilters | undefined = filters
    ? {
        label: t("filters"),
        chips: filters.chips,
        removeChipLabel: t("clearFilter"),
        ...(filters.onClearChips
          ? {
              clearAll: {
                label: t("clearAllShort"),
                onClear: filters.onClearChips,
              },
            }
          : {}),
        activeCount: filters.activeCount,
        formatCount: (count: number) => localizeDigits(String(count)),
        onOpenChange: filters.onOpenChange,
        sheet: {
          ...filters.sheet,
          closeLabel: t("close"),
          backLabel: t("back"),
          resetLabel: t("resetFilters"),
          doneLabel: t("confirm"),
          applyLabel:
            filters.resultCount === undefined
              ? t("showResults")
              : t("showResultsCount").replace(
                  "{count}",
                  localizeDigits(String(filters.resultCount)),
                ),
        },
      }
    : undefined;

  return (
    <div className="page list-page-frame !pt-0 !pb-0">
      <ListPage
        {...name}
        description={description}
        addAction={addAction}
        search={kitSearch}
        sort={kitSort}
        filters={kitFilters}
        variant="framed"
        inset="shell"
        className={className}
        footer={footer}
      >
        {children}
      </ListPage>
    </div>
  );
}
