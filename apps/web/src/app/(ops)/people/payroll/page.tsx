"use client";

import { calculatePay } from "@falak/people";
import { Card, CardContent, DataValue, Input, Label } from "@manovaspace/ui";
import {
  localeTag,
  useCanManagePeople,
  usePeople,
} from "../../../../components/people/people-provider";
import { useI18n } from "../../../../lib/i18n";

/** Net pay for every active employee in the chosen pay period. */
export default function PeoplePayrollPage() {
  const canManagePeople = useCanManagePeople();
  const { state, ready, period, setPeriod, evaluationFor } = usePeople();
  const { locale, t } = useI18n();

  if (!canManagePeople) {
    return (
      <p className="mx-auto max-w-3xl rounded-lg border border-border bg-card p-4 text-sm text-muted-foreground">
        {t("peopleStaffDenied")}
      </p>
    );
  }
  if (!ready || !state) return <p>{t("commonLoading")}</p>;

  const rows = state.employees
    .filter((employee) => employee.active)
    .map((employee) => ({
      employee,
      pay: calculatePay(employee, state.categories, evaluationFor(employee.id)),
    }));

  return (
    <div className="mx-auto max-w-3xl space-y-5">
      <div className="w-full max-w-48 space-y-1.5">
        <Label htmlFor="payroll-period">{t("peoplePayPeriod")}</Label>
        <Input
          id="payroll-period"
          type="month"
          value={period}
          onChange={(event) => setPeriod(event.target.value)}
        />
      </div>
      <Card>
        <CardContent className="p-0">
          {rows.length === 0 ? (
            <p className="p-4 text-sm text-muted-foreground">
              {t("peopleEmpty")}
            </p>
          ) : (
            <ul className="divide-y divide-border">
              {rows.map(({ employee, pay }) => (
                <li
                  key={employee.id}
                  className="flex items-center justify-between gap-3 p-4"
                >
                  <span className="min-w-0 truncate text-sm font-medium">
                    {locale === "fa"
                      ? employee.nameFa || employee.name
                      : employee.name}
                  </span>
                  <span className="shrink-0 text-sm font-semibold">
                    <DataValue value={pay.netPay} locale={localeTag(locale)} />
                  </span>
                </li>
              ))}
            </ul>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
