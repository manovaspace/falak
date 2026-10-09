"use client";

import type { Employee } from "@fryto/ops-people";
import { calculatePay, normalizeScore } from "@fryto/ops-people";
import {
  Button,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
  DataValue,
  DecimalInput,
  Input,
  Label,
  toast,
} from "@manovaspace/ui";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import { useAuth } from "@/components/auth/auth-provider";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import { usePeople } from "@/components/people/people-provider";
import { localeToBcp47 } from "@/lib/locale-tag";

function numberValue(value: string) {
  const parsed = Number(value);
  return Number.isFinite(parsed) && parsed >= 0 ? Math.trunc(parsed) : 0;
}

export default function EmployeePage() {
  const params = useParams<{ id: string }>();
  const employeeId = params.id;
  const { canManagePeople } = useAuth();
  const {
    state,
    ready,
    period,
    setPeriod,
    evaluationFor,
    setScore,
    saveEmployee,
  } = usePeople();
  const { locale } = useLocale();
  const t = useT();
  const employee = state?.employees.find((row) => row.id === employeeId);
  const [draft, setDraft] = useState<Employee | null>(employee ?? null);

  useEffect(() => setDraft(employee ?? null), [employee]);

  if (!canManagePeople) {
    return (
      <AppShell>
        <p className="rounded-lg border border-border bg-card p-4 text-sm text-muted-foreground">
          {t("people.staffDenied")}
        </p>
      </AppShell>
    );
  }
  if (!ready)
    return (
      <AppShell>
        <p>{t("common.loading")}</p>
      </AppShell>
    );
  if (!employee || !draft || !state) {
    return (
      <AppShell>
        <p className="rounded-lg border border-border bg-card p-4">
          {t("people.notFound")}
        </p>
      </AppShell>
    );
  }

  const evaluation = evaluationFor(employee.id);
  const pay = calculatePay(employee, state.categories, evaluation);
  const moneyInput = (
    label: string,
    value: number,
    onChange: (value: number) => void,
    id: string,
  ) => (
    <div className="space-y-1.5">
      <Label htmlFor={id}>{label}</Label>
      <DecimalInput
        id={id}
        integer
        min="0"
        value={String(value)}
        locale={localeToBcp47(locale)}
        onValueChange={(next) => onChange(numberValue(next))}
      />
    </div>
  );

  return (
    <AppShell>
      <div className="mx-auto max-w-5xl space-y-5">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <Button asChild size="sm" variant="ghost">
              <Link href="/people">{t("common.backHome")}</Link>
            </Button>
            <h1 className="mt-2 text-2xl font-semibold">
              {locale === "fa"
                ? employee.nameFa || employee.name
                : employee.name}
            </h1>
            <p className="text-sm text-muted-foreground">
              {locale === "fa"
                ? employee.positionFa || employee.position
                : employee.position}
            </p>
          </div>
          <div className="w-full max-w-48 space-y-1.5">
            <Label htmlFor="employee-period">{t("people.payPeriod")}</Label>
            <Input
              id="employee-period"
              type="month"
              value={period}
              onChange={(event) => setPeriod(event.target.value)}
            />
          </div>
        </div>

        <Card>
          <CardHeader>
            <CardTitle>{t("people.profile")}</CardTitle>
            <CardDescription>
              {t("people.allowances")} · {t("people.insurance")}
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-5">
            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
              <div className="space-y-1.5">
                <Label htmlFor="employee-name">{t("people.name")}</Label>
                <Input
                  id="employee-name"
                  value={draft.name}
                  onChange={(event) =>
                    setDraft({ ...draft, name: event.target.value })
                  }
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="employee-name-fa">{t("people.nameFa")}</Label>
                <Input
                  id="employee-name-fa"
                  value={draft.nameFa}
                  dir="rtl"
                  onChange={(event) =>
                    setDraft({ ...draft, nameFa: event.target.value })
                  }
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="employee-position">
                  {t("people.jobPosition")}
                </Label>
                <Input
                  id="employee-position"
                  value={draft.position}
                  onChange={(event) =>
                    setDraft({ ...draft, position: event.target.value })
                  }
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="employee-position-fa">
                  {t("people.jobPositionFa")}
                </Label>
                <Input
                  id="employee-position-fa"
                  value={draft.positionFa}
                  dir="rtl"
                  onChange={(event) =>
                    setDraft({ ...draft, positionFa: event.target.value })
                  }
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="employee-level">{t("people.jobLevel")}</Label>
                <DecimalInput
                  id="employee-level"
                  integer
                  min="1"
                  value={String(draft.level)}
                  locale={localeToBcp47(locale)}
                  onValueChange={(next) =>
                    setDraft({
                      ...draft,
                      level: Math.max(1, numberValue(next)),
                    })
                  }
                />
              </div>
              {moneyInput(
                t("people.baseWage"),
                draft.baseWageToman,
                (value) => setDraft({ ...draft, baseWageToman: value }),
                "base-wage",
              )}
            </div>
            <section className="space-y-3">
              <h2 className="font-semibold">{t("people.allowances")}</h2>
              <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
                {(
                  [
                    ["food", "people.allowanceFood"],
                    ["housing", "people.allowanceHousing"],
                    ["seniority", "people.allowanceSeniority"],
                    ["overtime", "people.allowanceOvertime"],
                    ["night", "people.allowanceNight"],
                    ["holiday", "people.allowanceHoliday"],
                    ["child", "people.allowanceChild"],
                    ["marriage", "people.allowanceMarriage"],
                  ] as const
                ).map(([key, message]) =>
                  moneyInput(
                    t(message),
                    draft.allowances[key],
                    (value) =>
                      setDraft({
                        ...draft,
                        allowances: { ...draft.allowances, [key]: value },
                      }),
                    `allowance-${key}`,
                  ),
                )}
              </div>
            </section>
            <section className="space-y-3">
              <h2 className="font-semibold">{t("people.deductions")}</h2>
              <div className="grid gap-3 sm:grid-cols-2">
                {moneyInput(
                  t("people.insurance"),
                  draft.deductions.insurance,
                  (value) =>
                    setDraft({
                      ...draft,
                      deductions: { ...draft.deductions, insurance: value },
                    }),
                  "insurance",
                )}
                {moneyInput(
                  t("people.otherDeductions"),
                  draft.deductions.other,
                  (value) =>
                    setDraft({
                      ...draft,
                      deductions: { ...draft.deductions, other: value },
                    }),
                  "other-deductions",
                )}
              </div>
            </section>
            <div className="flex flex-wrap items-center justify-between gap-3 border-t border-border pt-4">
              <Button
                type="button"
                variant="outline"
                onClick={() => {
                  const next = { ...draft, active: !draft.active };
                  setDraft(next);
                  saveEmployee(next);
                  toast({
                    title: next.active
                      ? t("people.saved")
                      : t("people.deactivated"),
                    variant: "success",
                  });
                }}
              >
                {draft.active ? t("common.deactivate") : t("people.reactivate")}
              </Button>
              <Button
                type="button"
                disabled={!draft.name.trim()}
                onClick={() => {
                  saveEmployee(draft);
                  toast({ title: t("people.saved"), variant: "success" });
                }}
              >
                {t("common.save")}
              </Button>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>{t("people.kpi")}</CardTitle>
            <CardDescription>{t("people.payPeriod")}</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            {state.categories.map((category) => {
              const result = pay.categories.find(
                (row) => row.categoryId === category.id,
              );
              return (
                <section
                  key={category.id}
                  className="space-y-3 rounded-lg border border-border p-3 sm:p-4"
                >
                  <div className="flex flex-wrap items-start justify-between gap-2">
                    <div>
                      <h2 className="font-semibold">
                        {locale === "fa" ? category.labelFa : category.labelEn}
                      </h2>
                      <p className="text-xs text-muted-foreground">
                        {t("people.maxBonus")}{" "}
                        <DataValue
                          value={category.maxBonusToman}
                          locale={localeToBcp47(locale)}
                        />
                      </p>
                    </div>
                    <p className="text-sm font-semibold">
                      <DataValue
                        value={result?.bonusToman ?? 0}
                        locale={localeToBcp47(locale)}
                      />
                    </p>
                  </div>
                  <div className="divide-y divide-border">
                    {category.metrics.map((metric) => {
                      const score = evaluation?.scores[metric.id] ?? 0;
                      return (
                        <div
                          key={metric.id}
                          className="flex flex-wrap items-center justify-between gap-3 py-2.5"
                        >
                          <span className="text-sm">
                            {locale === "fa" ? metric.labelFa : metric.labelEn}
                          </span>
                          <fieldset className="flex gap-2">
                            <legend className="sr-only">
                              {locale === "fa"
                                ? metric.labelFa
                                : metric.labelEn}
                            </legend>
                            {([0, 0.5, 1] as const).map((option) => (
                              <Button
                                key={option}
                                type="button"
                                size="sm"
                                variant={
                                  score === option ? "default" : "outline"
                                }
                                aria-pressed={score === option}
                                onClick={() =>
                                  setScore(
                                    employee.id,
                                    metric.id,
                                    normalizeScore(option),
                                  )
                                }
                              >
                                {t(
                                  option === 0
                                    ? "people.score0"
                                    : option === 0.5
                                      ? "people.scoreHalf"
                                      : "people.scoreFull",
                                )}
                              </Button>
                            ))}
                          </fieldset>
                        </div>
                      );
                    })}
                  </div>
                </section>
              );
            })}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>{t("people.periodPay")}</CardTitle>
          </CardHeader>
          <CardContent className="grid gap-3 sm:grid-cols-2 lg:grid-cols-6">
            {[
              [t("people.baseWage"), employee.baseWageToman],
              [t("people.allowanceTotal"), pay.allowanceTotal],
              [t("people.kpiTotal"), pay.kpiBonusTotal],
              [t("people.insurance"), employee.deductions.insurance],
              [t("people.otherDeductions"), employee.deductions.other],
              [t("people.netPay"), pay.netPay],
            ].map(([label, amount]) => (
              <div
                key={String(label)}
                className="rounded-lg border border-border p-3"
              >
                <p className="text-xs text-muted-foreground">{label}</p>
                <DataValue
                  value={Number(amount)}
                  locale={localeToBcp47(locale)}
                  className="mt-1 block font-semibold"
                />
              </div>
            ))}
          </CardContent>
        </Card>
      </div>
    </AppShell>
  );
}
