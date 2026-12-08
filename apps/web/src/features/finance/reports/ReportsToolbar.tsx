"use client";

import {
  Badge,
  Button,
  EntityFilterBar,
  type EntityFilterChip,
  Field,
  FilterSheet,
  type FilterSheetField,
  SegmentedControl,
} from "@manovaspace/ui";
import { useState } from "react";
import Icon from "../../../components/Icon";
import { OptionalWheelDatePicker } from "../../../components/OptionalWheelDatePicker";
import { useI18n } from "../../../lib/i18n";
import type { SiteOption } from "../../org";
import {
  formatReportDate,
  groupByLabelKey,
  unitLabelKey,
} from "./model/format";
import type {
  ReportsUrlState,
  ReportUnit,
  TotalsGroupBy,
} from "./model/report-query";

export function ReportsToolbar({
  state,
  units,
  sites,
  exporting,
  onUpdate,
  onExportCsv,
}: {
  state: ReportsUrlState;
  units: readonly ReportUnit[];
  sites: readonly SiteOption[];
  exporting: boolean;
  onUpdate: (patch: Partial<ReportsUrlState>) => void;
  onExportCsv: () => void;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const [filterOpen, setFilterOpen] = useState(false);

  const siteName = sites.find((s) => s.id === state.siteId)?.name;
  const chips: EntityFilterChip[] = [];
  if (state.tab === "cash") {
    if (state.at) {
      chips.push({
        key: "at",
        label: `${t("reportsFilterAsOf")}: ${formatReportDate(state.at, locale, localizeDigits)}`,
        onRemove: () => onUpdate({ at: "" }),
      });
    }
  } else {
    if (state.from) {
      chips.push({
        key: "from",
        label: `${t("reportsFilterFrom")}: ${formatReportDate(state.from, locale, localizeDigits)}`,
        onRemove: () => onUpdate({ from: "" }),
      });
    }
    if (state.to) {
      chips.push({
        key: "to",
        label: `${t("reportsFilterTo")}: ${formatReportDate(state.to, locale, localizeDigits)}`,
        onRemove: () => onUpdate({ to: "" }),
      });
    }
  }
  if (state.siteId && siteName) {
    chips.push({
      key: "site",
      label: `${t("reportsFilterSite")}: ${siteName}`,
      onRemove: () => onUpdate({ siteId: "" }),
    });
  }

  const filterFields: FilterSheetField[] = [
    ...(state.tab === "cash"
      ? [
          {
            id: "at",
            kind: "page" as const,
            label: t("reportsFilterAsOf"),
            summary: state.at
              ? formatReportDate(state.at, locale, localizeDigits)
              : undefined,
            active: Boolean(state.at),
            children: (
              <Field label={t("reportsFilterAsOf")}>
                <OptionalWheelDatePicker
                  value={state.at}
                  onChange={(next) => onUpdate({ at: next })}
                  placeholder={t("reportsFilterAsOf")}
                />
              </Field>
            ),
          },
        ]
      : [
          {
            id: "from",
            kind: "page" as const,
            label: t("reportsFilterFrom"),
            summary: state.from
              ? formatReportDate(state.from, locale, localizeDigits)
              : undefined,
            active: Boolean(state.from),
            children: (
              <Field label={t("reportsFilterFrom")}>
                <OptionalWheelDatePicker
                  value={state.from}
                  onChange={(next) => onUpdate({ from: next })}
                  placeholder={t("reportsFilterFrom")}
                />
              </Field>
            ),
          },
          {
            id: "to",
            kind: "page" as const,
            label: t("reportsFilterTo"),
            summary: state.to
              ? formatReportDate(state.to, locale, localizeDigits)
              : undefined,
            active: Boolean(state.to),
            children: (
              <Field label={t("reportsFilterTo")}>
                <OptionalWheelDatePicker
                  value={state.to}
                  onChange={(next) => onUpdate({ to: next })}
                  placeholder={t("reportsFilterTo")}
                />
              </Field>
            ),
          },
        ]),
    {
      id: "site",
      kind: "single" as const,
      label: t("reportsFilterSite"),
      allLabel: t("reportsAllSites"),
      options: sites.map((site) => ({
        value: site.id,
        label: site.name,
      })),
      value: state.siteId || null,
      onValueChange: (next: string | null) => onUpdate({ siteId: next ?? "" }),
      summary: siteName ?? t("reportsAllSites"),
    },
  ];

  return (
    <div className="space-y-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex flex-wrap items-center gap-2">
          {state.tab === "totals" && (
            <SegmentedControl
              aria-label={t("reportsGroupColumn")}
              value={state.groupBy}
              onChange={(next) => onUpdate({ groupBy: next as TotalsGroupBy })}
              options={(
                ["site", "category", "recorder", "nature"] as const
              ).map((group) => ({
                value: group,
                label: t(groupByLabelKey(group)),
              }))}
            />
          )}
          {state.tab !== "cash" && (
            <SegmentedControl
              aria-label={t("reportsCurrencyColumn")}
              value={state.unit}
              onChange={(next) => onUpdate({ unit: next as ReportUnit })}
              options={units.map((unit) => ({
                value: unit,
                label: t(unitLabelKey(unit)),
              }))}
            />
          )}
        </div>

        <div className="flex items-center gap-2">
          <Button
            type="button"
            variant="outline"
            size="touch"
            onClick={() => setFilterOpen(true)}
            aria-label={t("filters")}
          >
            <Icon name="filter" />
            <span>{t("filters")}</span>
            {chips.length > 0 && (
              <Badge variant="secondary">
                {localizeDigits(String(chips.length))}
              </Badge>
            )}
          </Button>
          <Button
            type="button"
            variant="outline"
            size="touch"
            disabled={exporting}
            onClick={onExportCsv}
          >
            <Icon name="arrowIn" />
            <span>{t("reportsExportCsv")}</span>
          </Button>
        </div>
      </div>

      {chips.length > 0 && (
        <EntityFilterBar
          chips={chips}
          clearAllLabel={t("clearAllFilters")}
          removeChipLabel={t("clearFilter")}
          onClearAll={() =>
            onUpdate(
              state.tab === "cash"
                ? { at: "", siteId: "" }
                : { from: "", to: "", siteId: "" },
            )
          }
        >
          {null}
        </EntityFilterBar>
      )}

      <FilterSheet
        open={filterOpen}
        onOpenChange={setFilterOpen}
        title={t("filters")}
        closeLabel={t("close")}
        backLabel={t("back")}
        fields={filterFields}
        resetLabel={t("clearAllFilters")}
        onReset={() =>
          onUpdate(
            state.tab === "cash"
              ? { at: "", siteId: "" }
              : { from: "", to: "", siteId: "" },
          )
        }
        applyLabel={t("done")}
        doneLabel={t("done")}
      />
    </div>
  );
}
