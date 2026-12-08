"use client";

import type { CashReport } from "@falak/core/api/generated";
import {
  Badge,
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
import { formatReportAmount, formatReportDate } from "./model/format";
import { visibleCashAccounts } from "./model/report-query";

export function CashReportTab({
  report,
  isLoading,
  isError,
  onRetry,
}: {
  report: CashReport | undefined;
  isLoading: boolean;
  isError: boolean;
  onRetry: () => void;
}) {
  const { t, locale, localizeDigits } = useI18n();

  if (isLoading) {
    return (
      <div className="space-y-4">
        <div className="grid grid-cols-2 gap-3">
          <div className="h-24 w-full">
            <Skeleton className="w-full" />
          </div>
          <div className="h-24 w-full">
            <Skeleton className="w-full" />
          </div>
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

  const accounts = visibleCashAccounts(report.accounts);
  if (accounts.length === 0) {
    return <EmptyState title={t("reportsEmptyCash")} />;
  }

  const unitLabel = t("reportsUnitToman");
  const tableState: EntityListQueryState = {
    isLoading: false,
    isError: false,
    isEmpty: false,
    hasActiveFilters: false,
    loadErrorMessage: t("listLoadFailed"),
    emptyMessage: t("reportsEmptyCash"),
  };

  return (
    <div className="space-y-4">
      <div className="grid grid-cols-2 gap-3">
        <Stat
          label={t("reportsTotalCash")}
          value={formatReportAmount(
            report.total_balance_minor,
            locale,
            localizeDigits,
            unitLabel,
          )}
          locale={locale}
        />
        <Stat
          label={t("reportsAccountCount")}
          value={localizeDigits(String(accounts.length))}
          locale={locale}
        />
      </div>

      <AdaptiveEntityTable
        colSpan={7}
        state={tableState}
        header={
          <TableRow className={entityTableHeaderRowClass}>
            <TableHead className={entityTableStartEdgeCellClass}>
              {t("reportsAccountColumn")}
            </TableHead>
            <TableHead className={entityTableCellClass}>
              {t("reportsKindColumn")}
            </TableHead>
            <TableHead className={entityTableCellClass}>
              {t("reportsSiteColumn")}
            </TableHead>
            <TableHead className={entityTableCellClass}>
              {t("reportsBalanceColumn")}
            </TableHead>
            <TableHead className={entityTableCellClass}>
              {t("reportsCurrencyColumn")}
            </TableHead>
            <TableHead className={entityTableCellClass}>
              {t("reportsLastReconciled")}
            </TableHead>
            <TableHead className={entityTableEndEdgeCellClass}>
              {t("reportsStatusColumn")}
            </TableHead>
          </TableRow>
        }
        mobile={
          <RowList
            variant="flush"
            className="grid grid-cols-1 gap-0 md:grid-cols-2"
          >
            {accounts.map((acc) => (
              <Row
                key={acc.account_id}
                trailing={
                  <span className="tabular-nums font-medium">
                    {formatReportAmount(
                      acc.balance_minor_units,
                      locale,
                      localizeDigits,
                      unitLabel,
                    )}
                  </span>
                }
              >
                <div className="min-w-0">
                  <div className="flex flex-wrap items-center gap-1.5">
                    <span>{acc.label}</span>
                    <Badge variant="outline">{acc.kind}</Badge>
                    {acc.is_tip_box && (
                      <Badge variant="secondary">{t("reportsTipBox")}</Badge>
                    )}
                  </div>
                  <p className="text-xs text-muted-foreground">
                    {[
                      acc.site_name,
                      acc.last_reconciled_at
                        ? `${t("reportsLastReconciled")}: ${formatReportDate(acc.last_reconciled_at, locale, localizeDigits)}`
                        : t("reportsNeverReconciled"),
                    ]
                      .filter(Boolean)
                      .join(" · ")}
                  </p>
                </div>
              </Row>
            ))}
          </RowList>
        }
      >
        {accounts.map((acc) => (
          <TableRow key={acc.account_id}>
            <TableCell className={entityTableStartEdgeCellClass}>
              <span className="flex items-center gap-1.5">
                <span>{acc.label}</span>
                {acc.is_tip_box && (
                  <Badge variant="secondary">{t("reportsTipBox")}</Badge>
                )}
              </span>
            </TableCell>
            <TableCell className={entityTableCellClass}>
              <Badge variant="outline">{acc.kind}</Badge>
            </TableCell>
            <TableCell className={entityTableCellClass}>
              {acc.site_name ?? "—"}
            </TableCell>
            <TableCell className={entityTableCellClass}>
              <span className="tabular-nums">
                {formatReportAmount(
                  acc.balance_minor_units,
                  locale,
                  localizeDigits,
                  unitLabel,
                )}
              </span>
            </TableCell>
            <TableCell className={entityTableCellClass}>
              {acc.currency}
            </TableCell>
            <TableCell className={entityTableCellClass}>
              {acc.last_reconciled_at
                ? formatReportDate(
                    acc.last_reconciled_at,
                    locale,
                    localizeDigits,
                  )
                : t("reportsNeverReconciled")}
            </TableCell>
            <TableCell className={entityTableEndEdgeCellClass}>
              {acc.is_active ? t("active") : t("reportsInactiveStatus")}
            </TableCell>
          </TableRow>
        ))}
      </AdaptiveEntityTable>
    </div>
  );
}
