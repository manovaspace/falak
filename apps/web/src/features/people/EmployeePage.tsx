"use client";

import { calculatePay } from "@falak/people";
import { Button, Field, Input } from "@manovaspace/ui";
import Link from "next/link";
import Icon from "../../components/Icon";
import { useI18n } from "../../lib/i18n";
import { useShellTitle } from "../../lib/shell-title";
import { useSavedNotice } from "../../shared/saved-notice";
import { EmployeeKpiSection } from "./EmployeeKpiSection";
import { EmployeePaySection } from "./EmployeePaySection";
import { EmployeeProfileSection } from "./EmployeeProfileSection";
import { localeTag, useCanManagePeople, usePeople } from "./people-provider";

export function EmployeePage({ id }: { id: string }) {
  const employeeId = id;
  const canManagePeople = useCanManagePeople();
  const {
    state,
    ready,
    period,
    setPeriod,
    evaluationFor,
    setScore,
    saveEmployee,
  } = usePeople();
  const { locale, t } = useI18n();
  const saved = useSavedNotice();
  const employee = state?.employees.find((row) => row.id === employeeId);
  useShellTitle(
    employee
      ? locale === "fa"
        ? employee.nameFa || employee.name
        : employee.name
      : null,
  );

  if (!canManagePeople) {
    return (
      <p className="rounded-lg border border-border bg-card p-4 text-sm text-muted-foreground">
        {t("peopleStaffDenied")}
      </p>
    );
  }
  if (!ready) return <p>{t("commonLoading")}</p>;
  if (!employee || !state) {
    return (
      <p className="rounded-lg border border-border bg-card p-4">
        {t("peopleNotFound")}
      </p>
    );
  }

  const evaluation = evaluationFor(employee.id);
  const pay = calculatePay(employee, state.categories, evaluation, period);

  return (
    <div className="page !pt-1 !pb-28 lg:!pb-4">
      <div className="mx-auto max-w-5xl space-y-5">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div className="flex min-w-0 items-center gap-2">
            <Button
              asChild
              variant="ghost"
              size="icon"
              className="page-back size-11 shrink-0"
            >
              <Link
                href="/people/staff"
                aria-label={t("back")}
                title={t("back")}
              >
                <Icon name="back" className="size-5" />
              </Link>
            </Button>
            <p className="min-w-0 truncate text-sm text-muted-foreground">
              {locale === "fa"
                ? employee.positionFa || employee.position
                : employee.position}
            </p>
          </div>
          <Field
            label={t("peoplePayPeriod")}
            htmlFor="employee-period"
            className="w-full sm:max-w-48"
          >
            <Input
              id="employee-period"
              type="month"
              size="touch"
              lang={localeTag(locale)}
              value={period}
              onChange={(event) => setPeriod(event.target.value)}
            />
          </Field>
        </div>

        <EmployeeProfileSection
          employee={employee}
          saveEmployee={saveEmployee}
          saved={saved}
          locale={locale}
          t={t}
        />
        <EmployeeKpiSection
          employeeId={employee.id}
          categories={state.categories}
          evaluation={evaluation}
          pay={pay}
          setScore={setScore}
          locale={locale}
          t={t}
        />
        <EmployeePaySection
          employee={employee}
          pay={pay}
          locale={locale}
          t={t}
        />
      </div>
    </div>
  );
}
