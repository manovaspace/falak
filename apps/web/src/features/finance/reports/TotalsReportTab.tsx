"use client";

import type { TotalsReport } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Badge,
  Button,
  EmptyState,
  type EntityListQueryState,
  entityTableCellClass,
  entityTableEndEdgeCellClass,
  entityTableHeaderRowClass,
  entityTableStartEdgeCellClass,
  Row,
  RowList,
  Skeleton,
  Stat,
  TableCell,
  TableHead,
  TableRow,
} from "@manovaspace/ui";
import { AdaptiveEntityTable } from "../../../components/AdaptiveEntityTable";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { useI18n } from "../../../lib/i18n";
import { formatReportAmount, unitLabelKey } from "./model/format";
import type { ReportUnit } from "./model/report-query";

export function TotalsReportTab({
  report,
  unit,
  isLoading,
  isError,
  onRetry,
  onClearFilters,
}: {
  report: TotalsReport | undefined;
  unit: ReportUnit;
  isLoading: boolean;
  isError: boolean;
  onRetry: () => void;
  onClearFilters: () => void;
}) {
  const { t, locale, localizeDigits } = useI18n();

  if (isLoading) {
    return (
      <div className="space-y-4">
        <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
          {["t1", "t2", "t3", "t4"].map((id) => (
            <div key={id} className="h-24 w-full">
              <Skeleton className="w-full" />
            </div>
          ))}
        </div>
        <div className="h-48 w-full">
          <Skeleton className="w-full" />
        </div>
      </div>
    );
  }

  if (isError || !report) {
    return <InlineLoadError message={t("listLoadFailed")} onRetry={onRetry} />;
  }

  if (report.groups.length === 0) {
    return (
      <EmptyState
        title={t("reportsEmptyTotals")}
        action={
          <Button type="button" variant="outline" onClick={onClearFilters}>
            {t("clearAllFilters")}
          </Button>
        }
      />
    );
  }

  const unitLabel = t(unitLabelKey(unit));
  const warnings = report.valuation_warnings;
  const hasWarnings = warnings.stale_count > 0 || warnings.missing_count > 0;
  const tableState: EntityListQueryState = {
    isLoading: false,
    isError: false,
    isEmpty: false,
    hasActiveFilters: false,
    loadErrorMessage: t("listLoadFailed"),
    emptyMessage: t("reportsEmptyTotals"),
  };

  const rowLabel = (row: TotalsReport["groups"][number]) =>
    (locale === "fa" ? row.label_fa : row.label_en) || row.label;

  return (
    <div className="space-y-4">
      {hasWarnings && (
        <Alert>
          <AlertDescription>
            {t("reportsValuationWarning")
              .replace("{stale}", localizeDigits(String(warnings.stale_count)))
              .replace(
                "{missing}",
                localizeDigits(String(warnings.missing_count)),
              )}
          </AlertDescription>
        </Alert>
      )}

      <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <Stat
          label={t("reportsTotalIn")}
          value={formatReportAmount(
            report.total_in,
            locale,
            localizeDigits,
            unitLabel,
          )}
          locale={locale}
        />
        <Stat
          label={t("reportsTotalOut")}
          value={formatReportAmount(
            report.total_out,
            locale,
            localizeDigits,
            unitLabel,
          )}
          locale={locale}
        />
        <Stat
          label={t("reportsTotalNet")}
          value={formatReportAmount(
            report.total_net,
            locale,
            localizeDigits,
            unitLabel,
          )}
          locale={locale}
        />
        <Stat
          label={t("reportsEntryCount")}
          value={localizeDigits(String(report.entry_count))}
          locale={locale}
        />
      </div>

      <AdaptiveEntityTable
        colSpan={7}
        state={tableState}
        header={
          <TableRow className={entityTableHeaderRowClass}>
            <TableHead className={entityTableStartEdgeCellClass}>
              {t("reportsGroupColumn")}
            </TableHead>
            <TableHead className={entityTableCellClass}>
              {t("reportsTotalIn")}
            </TableHead>
            <TableHead className={entityTableCellClass}>
              {t("reportsTotalOut")}
            </TableHead>
            <TableHead className={entityTableCellClass}>
              {t("reportsTotalNet")}
            </TableHead>
            <TableHead className={entityTableCellClass}>
              {t("reportsEntryCount")}
            </TableHead>
            <TableHead className={entityTableCellClass}>
              {t("reportsNatureColumn")}
            </TableHead>
            <TableHead className={entityTableEndEdgeCellClass}>
              {t("reportsRateAlertColumn")}
            </TableHead>
          </TableRow>
        }
        mobile={
          <RowList
            variant="flush"
            className="grid grid-cols-1 gap-0 md:grid-cols-2"
          >
            {report.groups.map((row) => (
              <Row
                key={row.key}
                trailing={
                  <span className="tabular-nums font-medium">
                    {formatReportAmount(
                      row.net_amount,
                      locale,
                      localizeDigits,
                      unitLabel,
                    )}
                  </span>
                }
              >
                <div className="min-w-0">
                  <div className="flex flex-wrap items-center gap-1.5">
                    <span>{rowLabel(row)}</span>
                    {row.nature && (
                      <Badge variant="outline">{row.nature}</Badge>
                    )}
                    {row.masked && (
                      <Badge variant="secondary">
                        {t("reportsMaskedBadge")}
                      </Badge>
                    )}
                  </div>
                  <p className="text-xs text-muted-foreground">
                    {[
                      `${t("reportsTotalIn")}: ${formatReportAmount(row.in_amount, locale, localizeDigits)}`,
                      `${t("reportsTotalOut")}: ${formatReportAmount(row.out_amount, locale, localizeDigits)}`,
                      `${localizeDigits(String(row.entry_count))} ${t("reportsEntryCount")}`,
                    ].join(" · ")}
                  </p>
                </div>
              </Row>
            ))}
          </RowList>
        }
      >
        {report.groups.map((row) => (
          <TableRow key={row.key}>
            <TableCell className={entityTableStartEdgeCellClass}>
              <span className="flex items-center gap-1.5">
                <span>{rowLabel(row)}</span>
                {row.masked && (
                  <Badge variant="secondary">{t("reportsMaskedBadge")}</Badge>
                )}
              </span>
            </TableCell>
            <TableCell className={entityTableCellClass}>
              <span className="tabular-nums">
                {formatReportAmount(
                  row.in_amount,
                  locale,
                  localizeDigits,
                  unitLabel,
                )}
              </span>
            </TableCell>
            <TableCell className={entityTableCellClass}>
              <span className="tabular-nums">
                {formatReportAmount(
                  row.out_amount,
                  locale,
                  localizeDigits,
                  unitLabel,
                )}
              </span>
            </TableCell>
            <TableCell className={entityTableCellClass}>
              <span className="tabular-nums">
                {formatReportAmount(
                  row.net_amount,
                  locale,
                  localizeDigits,
                  unitLabel,
                )}
              </span>
            </TableCell>
            <TableCell className={entityTableCellClass}>
              <span className="tabular-nums">
                {localizeDigits(String(row.entry_count))}
              </span>
            </TableCell>
            <TableCell className={entityTableCellClass}>
              {row.nature ? <Badge variant="outline">{row.nature}</Badge> : "—"}
            </TableCell>
            <TableCell className={entityTableEndEdgeCellClass}>
              <span className="tabular-nums">
                {row.stale_count + row.missing_count > 0
                  ? localizeDigits(String(row.stale_count + row.missing_count))
                  : "—"}
              </span>
            </TableCell>
          </TableRow>
        ))}
      </AdaptiveEntityTable>
    </div>
  );
}
