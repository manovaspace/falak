"use client";

import type { FilterSheetField } from "@manovaspace/ui";
import type { ReactNode } from "react";
import { OptionalWheelDatePicker } from "../../components/OptionalWheelDatePicker";
import type { AppListPageProps } from "../../components/page/AppListPage";
import { useI18n } from "../../lib/i18n";
import { type FieldOption, singleField } from "../../lib/list/filter-fields";
import { activeFilterCount, type DayCloseUrlState } from "./day-close-url";

type DayCloseListControlsInput = {
  state: DayCloseUrlState;
  setState: (next: DayCloseUrlState) => void;
  search: string;
  setSearch: (value: string) => void;
  sites: { id: string; name: string; active: boolean }[];
  /** The site filter is offered only when the caller reads more than one site. */
  showSiteFilter: boolean;
  /** Matching day closes, or null while they load. */
  total: number | null;
};

/** Search field, filter sheet and filter chips of the day close list. */
export function useDayCloseListControls({
  state,
  setState,
  search,
  setSearch,
  sites,
  showSiteFilter,
  total,
}: DayCloseListControlsInput): Pick<AppListPageProps, "search" | "filters"> {
  const { t, localizeDigits } = useI18n();
  const activeCount = activeFilterCount(state);
  const resetFilters = () =>
    setState({ ...state, siteId: "", status: "", from: "", to: "" });

  const siteOptions = sites
    .filter((site) => site.active || site.id === state.siteId)
    .map((site) => ({ value: site.id, label: site.name }));
  const siteName = sites.find((site) => site.id === state.siteId)?.name;
  type StatusFilter = "" | "open" | "closed";
  const statusOptions: FieldOption<StatusFilter>[] = [
    { value: "", label: t("dayCloseFilterStatusAll") },
    { value: "open", label: t("dayCloseStatusOpen") },
    { value: "closed", label: t("dayCloseStatusClosed") },
  ];
  const statusLabel = statusOptions.find(
    (o) => o.value === state.status,
  )?.label;

  const chips: NonNullable<AppListPageProps["filters"]>["chips"] = [];
  if (showSiteFilter && state.siteId) {
    chips.push({
      id: "site",
      label: siteName ?? state.siteId,
      onRemove: () => setState({ ...state, siteId: "" }),
    });
  }
  if (state.status) {
    chips.push({
      id: "status",
      label: statusLabel ?? state.status,
      onRemove: () => setState({ ...state, status: "" }),
    });
  }
  if (state.from || state.to) {
    chips.push({
      id: "date",
      label: [state.from, state.to].filter(Boolean).join(" → "),
      onRemove: () => setState({ ...state, from: "", to: "" }),
    });
  }

  const fields: FilterSheetField[] = [];
  if (showSiteFilter) {
    fields.push(
      singleField<string>({
        id: "site",
        label: t("dayCloseFilterSite"),
        options: siteOptions,
        value: state.siteId,
        allValue: "",
        onChange: (siteId) => setState({ ...state, siteId }),
      }),
    );
  }
  fields.push(
    singleField<StatusFilter>({
      id: "status",
      label: t("dayCloseFilterStatus"),
      options: statusOptions,
      value: state.status,
      allValue: "",
      onChange: (status) => setState({ ...state, status }),
    }),
  );
  fields.push(
    datePageField("from", t("dayCloseFilterFrom"), state.from, (from) =>
      setState({ ...state, from }),
    ),
    datePageField("to", t("dayCloseFilterTo"), state.to, (to) =>
      setState({ ...state, to }),
    ),
  );

  return {
    search: {
      id: "day-closes-search",
      placeholder:
        total === null
          ? t("dayCloseSearchPlaceholder")
          : `${t("dayCloseSearchPlaceholder")} · ${t("dayCloseCount").replace(
              "{count}",
              localizeDigits(String(total)),
            )}`,
      value: search,
      onValueChange: setSearch,
    },
    filters: {
      chips,
      activeCount,
      resultCount: total ?? undefined,
      onClearChips: resetFilters,
      sheet: {
        fields,
        onReset: resetFilters,
        resetDisabled: activeCount === 0,
      },
    },
  };
}

/** A date-range row of the filter sheet: a sub-page holding the Jalali wheel picker. */
function datePageField(
  id: string,
  label: string,
  value: string,
  onChange: (value: string) => void,
): FilterSheetField {
  const content: ReactNode = (
    <OptionalWheelDatePicker
      id={`day-close-${id}`}
      value={value}
      onChange={onChange}
      placeholder={label}
      className="max-lg:min-h-11"
    />
  );
  return {
    kind: "page",
    id,
    label,
    active: value !== "",
    summary: value || undefined,
    children: content,
  };
}
