"use client";

import { calculatePay } from "@falak/people";
import {
  Button,
  DataValue,
  EmptyState,
  Input,
  Label,
  Row,
  RowList,
} from "@manovaspace/ui";
import Link from "next/link";
import { ListPage } from "../../../../components/page/ListPage";
import {
  localeTag,
  useCanManagePeople,
  usePeople,
} from "../../../../components/people/people-provider";
import { ToneBadge } from "../../../../components/ui";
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
      pay: calculatePay(
        employee,
        state.categories,
        evaluationFor(employee.id),
        period,
      ),
    }));

  return (
    <ListPage
      aria-label={t("sectionPayroll")}
      toolbar={
        <div className="w-full space-y-1.5 sm:max-w-64">
          <Label htmlFor="payroll-period">{t("peoplePayPeriod")}</Label>
          <Input
            id="payroll-period"
            type="month"
            lang={localeTag(locale)}
            value={period}
            onChange={(event) => setPeriod(event.target.value)}
          />
        </div>
      }
    >
      {rows.length === 0 ? (
        <EmptyState
          title={t("peopleEmpty")}
          description={t("peopleEmptyHint")}
          action={
            <Button asChild className="min-h-11">
              <Link href="/people/staff">{t("peopleAddEmployee")}</Link>
            </Button>
          }
        />
      ) : (
        <RowList variant="flush">
          {rows.map(({ employee, pay }) => (
            <Row
              key={employee.id}
              trailing={
                <span className="shrink-0 text-sm font-semibold">
                  <DataValue value={pay.netPay} locale={localeTag(locale)} />
                </span>
              }
            >
              <span className="flex min-w-0 items-center gap-2">
                <span className="min-w-0 truncate text-sm font-medium">
                  {locale === "fa"
                    ? employee.nameFa || employee.name
                    : employee.name}
                </span>
                {pay.warnings.includes("negative_net_pay") ? (
                  <ToneBadge tone="warning">
                    {t("payrollNegativeNet")}
                  </ToneBadge>
                ) : null}
              </span>
            </Row>
          ))}
        </RowList>
      )}
    </ListPage>
  );
}
