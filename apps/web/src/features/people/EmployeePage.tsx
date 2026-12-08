"use client";

import { calculatePay } from "@falak/people";
import {
  Button,
  Field,
  Input,
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from "@manovaspace/ui";
import Link from "next/link";
import Icon from "../../components/Icon";
import { useI18n } from "../../lib/i18n";
import { useShellTitle } from "../../lib/shell-title";
import { useCan } from "../../shared/capabilities";
import { useSavedNotice } from "../../shared/saved-notice";
import {
  useEmployeeAccount,
  useEmployeeEngagementRate,
  useEmployeeParty,
  useEmployeePayslips,
  useEmployeeWorkLogs,
} from "./api/employee-party";
import { EmployeeAccountBlock } from "./EmployeeAccountBlock";
import { EmployeeHoursBlock } from "./EmployeeHoursBlock";
import { EmployeeKpiSection } from "./EmployeeKpiSection";
import { EmployeePartyBlock } from "./EmployeePartyBlock";
import { EmployeePaySection } from "./EmployeePaySection";
import { EmployeeProfileSection } from "./EmployeeProfileSection";
import { localeTag, useCanManagePeople, usePeople } from "./people-provider";

export function EmployeePage({ id }: { id: string }) {
  const employeeId = id;
  const canManagePeople = useCanManagePeople();
  const can = useCan();
  const canPayroll = can("people.payroll.read");
  const canFinanceRead = can("finance.entries.read");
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
  const partyId = employee?.party_id ?? null;
  const engagementId = employee?.engagement_id ?? null;

  const partyQuery = useEmployeeParty(partyId, canManagePeople);
  const accountQuery = useEmployeeAccount(
    partyId,
    canManagePeople && canFinanceRead,
  );
  const payslipsQuery = useEmployeePayslips(
    period,
    canManagePeople && canPayroll,
  );
  const workLogsQuery = useEmployeeWorkLogs(period, canManagePeople);
  const rateQuery = useEmployeeEngagementRate(
    engagementId,
    canManagePeople && canPayroll,
  );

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
  const fallbackName =
    locale === "fa" ? employee.nameFa || employee.name : employee.name;
  const engagement =
    partyQuery.data?.engagements?.find((e) => e.id === engagementId) ??
    partyQuery.data?.engagements?.find((e) => e.is_active);
  const isHourlyOrDaily =
    engagement?.type === "hourly" || engagement?.type === "daily";
  const logsForEmployee = (workLogsQuery.data?.items ?? []).filter(
    (log) => !engagementId || log.engagement_id === engagementId,
  );
  const serverPayslip = (payslipsQuery.data?.payslips ?? []).find(
    (p) => p.employee_id === employee.id,
  );

  return (
    <div className="pt-1 pb-28 lg:pb-4">
      <div className="mx-auto max-w-5xl space-y-5">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div className="flex min-w-0 items-center gap-2">
            <Button
              asChild
              variant="ghost"
              size="icon"
              className="size-11 shrink-0"
            >
              <Link
                href="/people/staff"
                aria-label={t("back")}
                title={t("back")}
              >
                <Icon name="back" className="size-5 rtl:-scale-x-100" />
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

        <Tabs defaultValue="summary">
          <TabsList>
            <TabsTrigger value="summary">
              {t("employeePartyTabSummary")}
            </TabsTrigger>
            <TabsTrigger value="pay">{t("employeePartyTabPay")}</TabsTrigger>
            {isHourlyOrDaily && (
              <TabsTrigger value="hours">
                {t("employeePartyTabHours")}
              </TabsTrigger>
            )}
          </TabsList>

          <TabsContent value="summary" className="space-y-4">
            <div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
              <EmployeePartyBlock
                fallbackName={fallbackName}
                partyId={partyId}
                engagementId={engagementId}
                party={partyQuery.data}
                isLoading={partyQuery.isPending}
                isError={partyQuery.isError}
                onRetry={() => void partyQuery.refetch()}
              />
              <EmployeeAccountBlock
                partyId={partyId}
                employeeName={fallbackName}
                account={accountQuery.data}
                isLoading={accountQuery.isPending}
                isError={accountQuery.isError}
                onRetry={() => void accountQuery.refetch()}
              />
            </div>
            <EmployeeProfileSection
              employee={employee}
              saveEmployee={saveEmployee}
              saved={saved}
              locale={locale}
              t={t}
            />
          </TabsContent>

          <TabsContent value="pay" className="space-y-4">
            {!canPayroll ? (
              <p className="rounded-lg border border-border bg-card p-4 text-sm text-muted-foreground">
                {t("peopleStaffDenied")}
              </p>
            ) : (
              <>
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
                {serverPayslip && (
                  <p className="text-xs text-muted-foreground">
                    {t("employeePartyPayslipStatus")}: {serverPayslip.status}
                  </p>
                )}
              </>
            )}
          </TabsContent>

          {isHourlyOrDaily && (
            <TabsContent value="hours">
              <EmployeeHoursBlock
                partyLinked={Boolean(partyId)}
                rateMinorUnits={
                  rateQuery.data?.rate_in_effect?.rate_minor_units
                }
                logs={logsForEmployee}
                isLoading={workLogsQuery.isPending}
              />
            </TabsContent>
          )}
        </Tabs>
      </div>
    </div>
  );
}
