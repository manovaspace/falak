"use client";

import type { calculatePay, Employee } from "@falak/people";
import {
  Alert,
  AlertDescription,
  AlertTitle,
  DataValue,
} from "@manovaspace/ui";
import type { useI18n } from "../../lib/i18n";
import { localeTag } from "./people-provider";

type Translate = ReturnType<typeof useI18n>["t"];

export function EmployeePaySection({
  employee,
  pay,
  locale,
  t,
}: {
  employee: Employee;
  pay: ReturnType<typeof calculatePay>;
  locale: ReturnType<typeof useI18n>["locale"];
  t: Translate;
}) {
  return (
    <section className="space-y-3 rounded-xl border border-border bg-card p-4">
      <h2 className="text-sm font-semibold text-foreground">
        {t("peoplePeriodPay")}
      </h2>
      {pay.warnings.includes("negative_net_pay") ? (
        <Alert
          role="status"
          className="border-status-warning bg-status-warning/10 text-foreground"
        >
          <AlertTitle>{t("payrollNegativeNet")}</AlertTitle>
          <AlertDescription>{t("payrollNegativeNetHint")}</AlertDescription>
        </Alert>
      ) : null}
      {pay.status === "inactive" ? (
        <Alert role="status">
          <AlertDescription>{t("payrollInactiveHint")}</AlertDescription>
        </Alert>
      ) : null}
      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-6">
        {[
          [t("peopleBaseWage"), employee.baseWageToman],
          [t("peopleAllowanceTotal"), pay.allowanceTotal],
          [t("peopleKpiTotal"), pay.kpiBonusTotal],
          [t("peopleInsurance"), employee.deductions.insurance],
          [t("peopleOtherDeductions"), employee.deductions.other],
          [t("peopleNetPay"), pay.netPay],
        ].map(([label, amount]) => (
          <div
            key={String(label)}
            className="rounded-lg border border-border p-3"
          >
            <p className="text-xs text-muted-foreground">{label}</p>
            <DataValue
              value={Number(amount)}
              locale={localeTag(locale)}
              className="mt-1 block font-semibold"
            />
          </div>
        ))}
      </div>
    </section>
  );
}
