"use client";

import {
  Card,
  CardContent,
  DataValue,
  Skeleton,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { getStaffTenantUsage, type StaffLimits } from "../../lib/api";
import { useI18n } from "../../lib/i18n";

interface TenantUsageSectionProps {
  orgID: string;
  limits: StaffLimits;
}

type RangeDays = 7 | 30 | 90;

export function TenantUsageSection({ orgID, limits }: TenantUsageSectionProps) {
  const { t, locale, localizeDigits } = useI18n();
  const [days, setDays] = useState<RangeDays>(30);

  const toDate = new Date();
  const fromDate = new Date(toDate.getTime() - days * 24 * 60 * 60 * 1000);
  const fromStr = fromDate.toISOString().slice(0, 10);
  const toStr = toDate.toISOString().slice(0, 10);

  const { data, isLoading } = useQuery({
    queryKey: ["staff", "tenant", orgID, "usage", days],
    queryFn: async () => {
      const res = await getStaffTenantUsage({
        path: { id: orgID },
        query: { from: fromStr, to: toStr },
      });
      return res.data;
    },
  });

  const dateLocale = locale === "fa" ? "fa-IR" : "en-US";
  const series = data?.series ?? [];
  const current = data?.current;

  const formatStorageMB = (bytes: number) => {
    const mb = bytes / (1024 * 1024);
    return `${localizeDigits(mb.toFixed(1))} MB`;
  };

  return (
    <div className="flex flex-col gap-6">
      {/* Current Projection vs Effective Limits */}
      {current && (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <Card className="border-border bg-card">
            <CardContent className="flex flex-col gap-1 p-4">
              <span className="text-xs text-muted-foreground">
                {t("seats")}
              </span>
              <span className="text-lg font-bold text-foreground">
                <DataValue value={current.seats} />
                {limits.seats != null && (
                  <span className="text-xs font-normal text-muted-foreground">
                    {" "}
                    / <DataValue value={limits.seats} />
                  </span>
                )}
              </span>
            </CardContent>
          </Card>
          <Card className="border-border bg-card">
            <CardContent className="flex flex-col gap-1 p-4">
              <span className="text-xs text-muted-foreground">
                {t("active_items")}
              </span>
              <span className="text-lg font-bold text-foreground">
                <DataValue value={current.active_items} />
                {limits.active_items != null && (
                  <span className="text-xs font-normal text-muted-foreground">
                    {" "}
                    / <DataValue value={limits.active_items} />
                  </span>
                )}
              </span>
            </CardContent>
          </Card>
          <Card className="border-border bg-card">
            <CardContent className="flex flex-col gap-1 p-4">
              <span className="text-xs text-muted-foreground">
                {t("expenses_per_month")}
              </span>
              <span className="text-lg font-bold text-foreground">
                <DataValue value={current.expenses} />
                {limits.expenses_per_month != null && (
                  <span className="text-xs font-normal text-muted-foreground">
                    {" "}
                    / <DataValue value={limits.expenses_per_month} />
                  </span>
                )}
              </span>
            </CardContent>
          </Card>
          <Card className="border-border bg-card">
            <CardContent className="flex flex-col gap-1 p-4">
              <span className="text-xs text-muted-foreground">
                {t("storage_bytes")}
              </span>
              <span className="text-lg font-bold text-foreground">
                {formatStorageMB(current.storage_bytes)}
                {limits.storage_bytes != null && (
                  <span className="text-xs font-normal text-muted-foreground">
                    {" "}
                    / {formatStorageMB(limits.storage_bytes)}
                  </span>
                )}
              </span>
            </CardContent>
          </Card>
        </div>
      )}

      {/* Time Series */}
      <Card className="border-border bg-card">
        <CardContent className="flex flex-col gap-4 p-6">
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <h2 className="text-base font-bold text-foreground">
              {t("usage_history_title")}
            </h2>
            <div className="flex items-center gap-0.5 rounded-lg bg-muted p-0.5">
              {([7, 30, 90] as const).map((r) => (
                <button
                  key={r}
                  type="button"
                  onClick={() => setDays(r)}
                  className={`min-h-8 rounded-md px-3 text-xs font-medium transition-colors cursor-pointer ${
                    days === r
                      ? "bg-card text-foreground shadow-xs"
                      : "text-muted-foreground hover:text-foreground"
                  }`}
                >
                  {r === 7
                    ? t("usage_range_7d")
                    : r === 30
                      ? t("usage_range_30d")
                      : t("usage_range_90d")}
                </button>
              ))}
            </div>
          </div>

          {isLoading ? (
            <div className="flex flex-col gap-2">
              <Skeleton className="h-10 w-full" />
              <Skeleton className="h-10 w-full" />
            </div>
          ) : series.length === 0 ? (
            <p className="py-8 text-center text-sm text-muted-foreground">
              {t("usage_empty_series")}
            </p>
          ) : (
            <div className="overflow-x-auto">
              <Table className="text-xs">
                <TableHeader>
                  <TableRow className="bg-muted/40">
                    <TableHead className="px-3 py-2 text-start font-semibold text-muted-foreground">
                      {t("usage_date_col")}
                    </TableHead>
                    <TableHead className="px-3 py-2 text-start font-semibold text-muted-foreground">
                      {t("seats")}
                    </TableHead>
                    <TableHead className="px-3 py-2 text-start font-semibold text-muted-foreground">
                      {t("active_items")}
                    </TableHead>
                    <TableHead className="px-3 py-2 text-start font-semibold text-muted-foreground">
                      {t("expenses_per_month")}
                    </TableHead>
                    <TableHead className="px-3 py-2 text-start font-semibold text-muted-foreground">
                      {t("storage_bytes")}
                    </TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {series.map((pt) => (
                    <TableRow key={pt.date}>
                      <TableCell className="px-3 py-2 font-medium text-foreground tabular-nums">
                        {new Date(pt.date).toLocaleDateString(dateLocale)}
                      </TableCell>
                      <TableCell className="px-3 py-2 tabular-nums">
                        <DataValue value={pt.seats} />
                      </TableCell>
                      <TableCell className="px-3 py-2 tabular-nums">
                        <DataValue value={pt.active_items} />
                      </TableCell>
                      <TableCell className="px-3 py-2 tabular-nums">
                        <DataValue value={pt.expenses} />
                      </TableCell>
                      <TableCell className="px-3 py-2 tabular-nums">
                        {formatStorageMB(pt.storage_bytes)}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
