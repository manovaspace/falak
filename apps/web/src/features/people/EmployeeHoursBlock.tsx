"use client";

import type { WorkLog } from "@falak/core/api/generated";
import {
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  Row,
  RowList,
} from "@manovaspace/ui";
import { PriceValue } from "../../components/PriceValue";
import { useI18n } from "../../lib/i18n";
import { minorUnitsToToman } from "../../lib/payment-rules";
import { useCan } from "../../shared/capabilities";
import { formatDateTime } from "../../shared/format-date";

export type EmployeeHoursBlockProps = {
  partyLinked: boolean;
  rateMinorUnits: string | null | undefined;
  logs: readonly WorkLog[];
  isLoading: boolean;
};

/** Rate and monthly work logs (hours and shifts only; requires `people.manage`). */
export function EmployeeHoursBlock({
  partyLinked,
  rateMinorUnits,
  logs,
  isLoading,
}: EmployeeHoursBlockProps) {
  const { locale, t, localizeDigits } = useI18n();
  const can = useCan();
  if (!can("people.manage")) return null;

  const canPayroll = can("people.payroll.read");
  const rateToman = rateMinorUnits ? minorUnitsToToman(rateMinorUnits) : null;

  return (
    <div className="flex flex-col gap-4">
      <Card>
        <CardHeader className="flex flex-row items-center justify-between gap-2">
          <CardTitle>{t("employeePartyRateTitle")}</CardTitle>
          <Button type="button" size="touch" disabled={!partyLinked}>
            {t("employeePartySetRate")}
          </Button>
        </CardHeader>
        <CardContent>
          {canPayroll && rateToman !== null ? (
            <p className="m-0 text-base font-semibold">
              <PriceValue amount={rateToman} locale={locale} /> {t("toman")}
            </p>
          ) : (
            <p className="m-0 text-sm text-muted-foreground">—</p>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>{t("employeePartyHours")}</CardTitle>
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <div className="h-20 w-full rounded-md bg-muted" aria-busy="true" />
          ) : logs.length === 0 ? (
            <p className="m-0 text-sm text-muted-foreground">
              {t("employeePartyNoHours")}
            </p>
          ) : (
            <RowList variant="inset">
              {logs.map((log) => (
                <Row
                  key={log.id}
                  trailing={
                    <span className="text-sm font-semibold">
                      {log.minutes
                        ? `${localizeDigits(String(log.minutes))} ${t("employeePartyMinutes")}`
                        : log.shifts
                          ? `${localizeDigits(String(log.shifts))} ${t("employeePartyShifts")}`
                          : "—"}
                    </span>
                  }
                >
                  <div className="min-w-0">
                    <p className="text-sm font-semibold">
                      {formatDateTime(log.log_date, locale)}
                    </p>
                    {log.note && (
                      <p className="text-xs text-muted-foreground">
                        {log.note}
                      </p>
                    )}
                  </div>
                </Row>
              ))}
            </RowList>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
