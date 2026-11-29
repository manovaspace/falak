"use client";

import { calculatePay } from "@falak/people";
import {
  Button,
  DataValue,
  EmptyState,
  Field,
  Input,
  Row,
  RowList,
} from "@manovaspace/ui";
import Link from "next/link";
import { useMemo, useState } from "react";
import { AppListPage } from "../../../../components/page/AppListPage";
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
  const { locale, t, localizeDigits } = useI18n();
  const [query, setQuery] = useState("");

  const normalizedQuery = query.trim().toLocaleLowerCase();

  const rows = useMemo(
    () =>
      (state?.employees ?? [])
        .filter((employee) => employee.active)
        .filter((employee) => {
          if (!normalizedQuery) return true;
          return `${employee.name} ${employee.nameFa ?? ""}`
            .toLocaleLowerCase()
            .includes(normalizedQuery);
        })
        .map((employee) => ({
          employee,
          pay: calculatePay(
            employee,
            state?.categories ?? [],
            evaluationFor(employee.id),
            period,
          ),
        })),
    [state, evaluationFor, period, normalizedQuery],
  );

  if (!canManagePeople) {
    return (
      <p className="mx-auto max-w-3xl rounded-lg border border-border bg-card p-4 text-sm text-muted-foreground">
        {t("peopleStaffDenied")}
      </p>
    );
  }
  if (!ready || !state) return <p>{t("commonLoading")}</p>;

  const placeholder = t("searchPeopleCount").replace(
    "{n}",
    localizeDigits(String(rows.length)),
  );

  return (
    <AppListPage
      aria-label={t("sectionPayroll")}
      search={{
        id: "payroll",
        placeholder,
        value: query,
        onValueChange: setQuery,
      }}
      filters={{
        chips: [],
        activeCount: 0,
        sheet: {
          onReset: () => {},
          resetDisabled: true,
          fields: [
            {
              kind: "page",
              id: "period",
              label: t("peoplePayPeriod"),
              summary: localizeDigits(period),
              active: false,
              children: (
                <Field
                  label={t("peoplePayPeriod")}
                  htmlFor="payroll-period"
                  className="w-full max-w-64"
                >
                  <Input
                    id="payroll-period"
                    type="month"
                    size="touch"
                    lang={localeTag(locale)}
                    value={period}
                    onChange={(event) => setPeriod(event.target.value)}
                  />
                </Field>
              ),
            },
          ],
        },
      }}
    >
      {rows.length === 0 ? (
        query.trim() !== "" ? (
          <EmptyState title={t("peopleNoMatch")} />
        ) : (
          <EmptyState
            title={t("peopleEmpty")}
            description={t("peopleEmptyHint")}
            action={
              <Button asChild size="touch">
                <Link href="/people/staff">{t("peopleAddEmployee")}</Link>
              </Button>
            }
          />
        )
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
    </AppListPage>
  );
}
