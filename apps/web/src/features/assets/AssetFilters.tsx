"use client";

import type { AssetClass, AssetStatus } from "@falak/core/api/generated";
import type { AppListPageFilters } from "../../components/page/AppListPage";
import type { MessageKey } from "../../lib/i18n";
import { singleField } from "../../lib/list/filter-fields";
import type { SiteOption } from "../org";
import { ASSET_STATUSES, assetStatusLabelKey } from "./model/assets";

export type AssetListFilters = {
  siteId: string;
  classId: string;
  status: AssetStatus | "";
};

export function buildAssetFilters({
  filters,
  onChange,
  sites,
  classes,
  t,
  resultCount,
}: {
  filters: AssetListFilters;
  onChange: (next: AssetListFilters) => void;
  sites: readonly SiteOption[];
  classes: readonly AssetClass[];
  t: (key: MessageKey) => string;
  resultCount: number;
}): AppListPageFilters {
  const chips: AppListPageFilters["chips"] = [];

  if (filters.siteId) {
    const label =
      sites.find((s) => s.id === filters.siteId)?.name ?? filters.siteId;
    chips.push({
      id: "site",
      label: `${t("assetsFilterSite")}: ${label}`,
      onRemove: () => onChange({ ...filters, siteId: "" }),
    });
  }
  if (filters.classId) {
    const label =
      classes.find((c) => c.id === filters.classId)?.name ?? filters.classId;
    chips.push({
      id: "class",
      label: `${t("assetsFilterClass")}: ${label}`,
      onRemove: () => onChange({ ...filters, classId: "" }),
    });
  }
  if (filters.status) {
    chips.push({
      id: "status",
      label: `${t("assetsFilterStatus")}: ${t(assetStatusLabelKey(filters.status))}`,
      onRemove: () => onChange({ ...filters, status: "" }),
    });
  }

  const clearAll = () =>
    onChange({
      siteId: "",
      classId: "",
      status: "",
    });

  return {
    chips,
    activeCount: chips.length,
    onClearChips: clearAll,
    resultCount,
    sheet: {
      fields: [
        ...(sites.length > 0
          ? [
              singleField<string>({
                id: "site",
                label: t("assetsFilterSite"),
                options: [
                  { value: "", label: t("assetsFilterSiteAll") },
                  ...sites.map((site) => ({
                    value: site.id,
                    label: site.name,
                  })),
                ],
                value: filters.siteId,
                allValue: "",
                onChange: (siteId) => onChange({ ...filters, siteId }),
              }),
            ]
          : []),
        ...(classes.length > 0
          ? [
              singleField<string>({
                id: "class",
                label: t("assetsFilterClass"),
                options: [
                  { value: "", label: t("assetsFilterClassAll") },
                  ...classes.map((cls) => ({
                    value: cls.id,
                    label: cls.name,
                  })),
                ],
                value: filters.classId,
                allValue: "",
                onChange: (classId) => onChange({ ...filters, classId }),
              }),
            ]
          : []),
        singleField<AssetStatus | "">({
          id: "status",
          label: t("assetsFilterStatus"),
          options: [
            { value: "", label: t("assetsFilterStatusAll") },
            ...ASSET_STATUSES.map((status) => ({
              value: status,
              label: t(assetStatusLabelKey(status)),
            })),
          ],
          value: filters.status,
          allValue: "",
          onChange: (status) => onChange({ ...filters, status }),
        }),
      ],
      onReset: clearAll,
      resetDisabled: chips.length === 0,
    },
  };
}
