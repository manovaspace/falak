"use client";

import type { ProfitAndLossReport } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  EmptyState,
  Row,
  RowList,
  Skeleton,
  Stat,
} from "@manovaspace/ui";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { useI18n } from "../../../lib/i18n";
import { formatReportAmount, unitLabelKey } from "./model/format";
import type { ReportUnit } from "./model/report-query";
import {
  CategorySectionCard,
  renderStandardSection,
} from "./PnlCategorySection";

export function ProfitAndLossTab({
  report,
  unit,
  isLoading,
  isError,
  onRetry,
  onClearFilters,
}: {
  report: ProfitAndLossReport | undefined;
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
          {["k1", "k2", "k3", "k4"].map((id) => (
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

  const unitLabel = t(unitLabelKey(unit));
  const warnings = report.valuation_warnings;
  const hasWarnings = warnings.stale_count > 0 || warnings.missing_count > 0;
  const isEmpty =
    report.sales.net === "0" &&
    report.cost_of_sales.total === "0" &&
    report.staff.total === "0" &&
    report.operating.total === "0" &&
    report.other_income.total === "0" &&
    report.tax.total === "0";

  if (isEmpty) {
    return (
      <EmptyState
        title={t("reportsEmptyPeriod")}
        action={
          <Button type="button" variant="outline" onClick={onClearFilters}>
            {t("clearAllFilters")}
          </Button>
        }
      />
    );
  }

  const percentDesc = (
    key: "reportsFoodCostPercent" | "reportsLaborCostPercent",
    pct: string | null,
  ) =>
    pct
      ? `${t(key)}: ${locale === "fa" ? localizeDigits(pct) : pct}%`
      : undefined;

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
          label={t("reportsNetSales")}
          value={formatReportAmount(
            report.sales.net,
            locale,
            localizeDigits,
            unitLabel,
          )}
          locale={locale}
        />
        <Stat
          label={t("reportsGrossProfit")}
          value={formatReportAmount(
            report.gross_profit,
            locale,
            localizeDigits,
            unitLabel,
          )}
          description={percentDesc(
            "reportsFoodCostPercent",
            report.food_cost_percent,
          )}
          locale={locale}
        />
        <Stat
          label={t("reportsOperatingProfit")}
          value={formatReportAmount(
            report.operating_profit,
            locale,
            localizeDigits,
            unitLabel,
          )}
          description={percentDesc(
            "reportsLaborCostPercent",
            report.labor_cost_percent,
          )}
          locale={locale}
        />
        <Stat
          label={t("reportsNetProfit")}
          value={formatReportAmount(
            report.net_profit,
            locale,
            localizeDigits,
            unitLabel,
          )}
          locale={locale}
        />
      </div>

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <div className="space-y-4">
          <CategorySectionCard
            title={t("reportsSalesSection")}
            total={report.sales.net}
            rows={report.sales.rows}
            unitLabel={unitLabel}
            footer={
              <div className="mt-2 border-t border-border">
                <RowList variant="flush">
                  <Row
                    trailing={
                      <span className="tabular-nums">
                        {formatReportAmount(
                          report.sales.gross,
                          locale,
                          localizeDigits,
                          unitLabel,
                        )}
                      </span>
                    }
                  >
                    {t("reportsSalesGross")}
                  </Row>
                  <Row
                    trailing={
                      <span className="tabular-nums">
                        {formatReportAmount(
                          report.sales.refunds,
                          locale,
                          localizeDigits,
                          unitLabel,
                        )}
                      </span>
                    }
                  >
                    {t("reportsSalesRefunds")}
                  </Row>
                </RowList>
              </div>
            }
          />
          {renderStandardSection(
            t("reportsCostOfSalesSection"),
            report.cost_of_sales,
            unitLabel,
          )}
          <CategorySectionCard
            title={t("reportsStaffSection")}
            total={report.staff.total}
            rows={report.staff.rows}
            unitLabel={unitLabel}
            footer={
              report.staff.payroll_masked ? (
                <Alert className="mt-2">
                  <AlertDescription>
                    {t("reportsPayrollMasked")}
                  </AlertDescription>
                </Alert>
              ) : (
                report.staff.by_person &&
                report.staff.by_person.length > 0 && (
                  <div className="mt-2 border-t border-border">
                    <RowList variant="flush">
                      {report.staff.by_person.map((person) => (
                        <Row
                          key={person.person_party_id}
                          trailing={
                            <span className="tabular-nums">
                              {formatReportAmount(
                                person.amount,
                                locale,
                                localizeDigits,
                                unitLabel,
                              )}
                            </span>
                          }
                        >
                          {person.person_name}
                        </Row>
                      ))}
                    </RowList>
                  </div>
                )
              )
            }
          />
          {renderStandardSection(
            t("reportsOperatingSection"),
            report.operating,
            unitLabel,
          )}
        </div>

        <div className="space-y-4">
          {renderStandardSection(
            t("reportsOtherIncomeSection"),
            report.other_income,
            unitLabel,
          )}
          {renderStandardSection(t("reportsTaxSection"), report.tax, unitLabel)}
          <Card>
            <CardHeader>
              <CardTitle>
                <span className="text-base">{t("reportsOutsideProfit")}</span>
              </CardTitle>
            </CardHeader>
            <CardContent>
              <RowList variant="flush">
                {(
                  [
                    ["reportsAssetsBucket", report.outside_profit.assets.net],
                    ["reportsOwnerBucket", report.outside_profit.owner.net],
                    [
                      "reportsFinancingBucket",
                      report.outside_profit.financing.net,
                    ],
                    [
                      "reportsHeldForOthersBucket",
                      report.outside_profit.held_for_others.net,
                    ],
                  ] as const
                ).map(([labelKey, amount]) => (
                  <Row
                    key={labelKey}
                    trailing={
                      <span className="tabular-nums">
                        {formatReportAmount(
                          amount,
                          locale,
                          localizeDigits,
                          unitLabel,
                        )}
                      </span>
                    }
                  >
                    {t(labelKey)}
                  </Row>
                ))}
                <Row
                  trailing={
                    <span className="tabular-nums">
                      {formatReportAmount(
                        report.outside_profit.transfers.net,
                        locale,
                        localizeDigits,
                        unitLabel,
                      )}
                    </span>
                  }
                >
                  {t("reportsTransfersBucket")}
                </Row>
              </RowList>
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  );
}
