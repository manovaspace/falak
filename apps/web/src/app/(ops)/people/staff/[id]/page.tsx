"use client";

import type { Employee } from "@falak/people";
import { calculatePay, normalizeScore } from "@falak/people";
import {
  Alert,
  AlertDescription,
  AlertTitle,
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
} from "@manovaspace/ui";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import Icon from "../../../../../components/Icon";
import EmployeeAccountField from "../../../../../components/people/EmployeeAccountField";
import {
  localeTag,
  useCanManagePeople,
  usePeople,
} from "../../../../../components/people/people-provider";
import { useSavedNotice } from "../../../../../components/people/saved-notice";
import { shouldAdoptEmployee } from "../../../../../lib/employee-draft";
import { useI18n } from "../../../../../lib/i18n";
import { useShellTitle } from "../../../../../lib/shell-title";

function numberValue(value: string) {
  const parsed = Number(value);
  return Number.isFinite(parsed) && parsed >= 0 ? Math.trunc(parsed) : 0;
}

export default function EmployeePage() {
  const params = useParams<{ id: string }>();
  const employeeId = params.id;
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
  const [draft, setDraft] = useState<Employee | null>(employee ?? null);
  const [dirty, setDirty] = useState(false);
  const draftId = draft?.id;

  // Adopt the stored employee only when the form has no unsaved edits for the
  // same person, so unrelated saves do not wipe what the user is typing.
  useEffect(() => {
    if (!employee) {
      setDraft(null);
      return;
    }
    if (shouldAdoptEmployee({ dirty, draftId, incomingId: employee.id })) {
      setDraft(employee);
      setDirty(false);
    }
  }, [employee, dirty, draftId]);

  /** Field edits hide the previous confirmation before the next save. */
  const editDraft = (next: Employee) => {
    saved.clear();
    setDirty(true);
    setDraft(next);
  };

  if (!canManagePeople) {
    return (
      <p className="rounded-lg border border-border bg-card p-4 text-sm text-muted-foreground">
        {t("peopleStaffDenied")}
      </p>
    );
  }
  if (!ready) return <p>{t("commonLoading")}</p>;
  if (!employee || !draft || !state) {
    return (
      <p className="rounded-lg border border-border bg-card p-4">
        {t("peopleNotFound")}
      </p>
    );
  }

  const evaluation = evaluationFor(employee.id);
  const pay = calculatePay(employee, state.categories, evaluation, period);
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
        locale={localeTag(locale)}
        onValueChange={(next) => onChange(numberValue(next))}
      />
    </div>
  );

  return (
    <div className="mx-auto max-w-5xl space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <Button asChild size="sm" variant="ghost">
            <Link href="/people/staff">{t("commonBackHome")}</Link>
          </Button>
          <p className="text-sm text-muted-foreground">
            {locale === "fa"
              ? employee.positionFa || employee.position
              : employee.position}
          </p>
        </div>
        <div className="w-full max-w-48 space-y-1.5">
          <Label htmlFor="employee-period">{t("peoplePayPeriod")}</Label>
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
          <CardTitle>{t("peopleProfile")}</CardTitle>
          <CardDescription>
            {t("peopleAllowances")} · {t("peopleInsurance")}
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-5">
          <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
            <div className="space-y-1.5">
              <Label htmlFor="employee-name">{t("peopleName")}</Label>
              <Input
                id="employee-name"
                value={draft.name}
                onChange={(event) =>
                  editDraft({ ...draft, name: event.target.value })
                }
              />
            </div>
            <EmployeeAccountField
              subject={draft.subject}
              onChange={(subject) => {
                const { subject: _previous, ...rest } = draft;
                editDraft(subject ? { ...rest, subject } : rest);
              }}
            />
            <div className="space-y-1.5">
              <Label htmlFor="employee-name-fa">{t("peopleNameFa")}</Label>
              <Input
                id="employee-name-fa"
                value={draft.nameFa}
                dir="rtl"
                onChange={(event) =>
                  editDraft({ ...draft, nameFa: event.target.value })
                }
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="employee-position">
                {t("peopleJobPosition")}
              </Label>
              <Input
                id="employee-position"
                value={draft.position}
                onChange={(event) =>
                  editDraft({ ...draft, position: event.target.value })
                }
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="employee-position-fa">
                {t("peopleJobPositionFa")}
              </Label>
              <Input
                id="employee-position-fa"
                value={draft.positionFa}
                dir="rtl"
                onChange={(event) =>
                  editDraft({ ...draft, positionFa: event.target.value })
                }
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="employee-level">{t("peopleJobLevel")}</Label>
              <DecimalInput
                id="employee-level"
                integer
                min="1"
                value={String(draft.level)}
                locale={localeTag(locale)}
                onValueChange={(next) =>
                  editDraft({
                    ...draft,
                    level: Math.max(1, numberValue(next)),
                  })
                }
              />
            </div>
            {moneyInput(
              t("peopleBaseWage"),
              draft.baseWageToman,
              (value) => editDraft({ ...draft, baseWageToman: value }),
              "base-wage",
            )}
          </div>
          <section className="space-y-3">
            <h2 className="font-semibold">{t("peopleAllowances")}</h2>
            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
              {(
                [
                  ["food", "peopleAllowanceFood"],
                  ["housing", "peopleAllowanceHousing"],
                  ["seniority", "peopleAllowanceSeniority"],
                  ["overtime", "peopleAllowanceOvertime"],
                  ["night", "peopleAllowanceNight"],
                  ["holiday", "peopleAllowanceHoliday"],
                  ["child", "peopleAllowanceChild"],
                  ["marriage", "peopleAllowanceMarriage"],
                ] as const
              ).map(([key, message]) =>
                moneyInput(
                  t(message),
                  draft.allowances[key],
                  (value) =>
                    editDraft({
                      ...draft,
                      allowances: { ...draft.allowances, [key]: value },
                    }),
                  `allowance-${key}`,
                ),
              )}
            </div>
          </section>
          <section className="space-y-3">
            <h2 className="font-semibold">{t("peopleDeductions")}</h2>
            <div className="grid gap-3 sm:grid-cols-2">
              {moneyInput(
                t("peopleInsurance"),
                draft.deductions.insurance,
                (value) =>
                  editDraft({
                    ...draft,
                    deductions: { ...draft.deductions, insurance: value },
                  }),
                "insurance",
              )}
              {moneyInput(
                t("peopleOtherDeductions"),
                draft.deductions.other,
                (value) =>
                  editDraft({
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
                setDirty(false);
                saveEmployee(next);
                saved.show(
                  next.active ? t("peopleSaved") : t("peopleDeactivated"),
                );
              }}
            >
              {draft.active ? t("commonDeactivate") : t("peopleReactivate")}
            </Button>
            <div className="flex flex-wrap items-center gap-3">
              <p
                role="status"
                aria-live="polite"
                className="text-xs font-medium text-success-ink"
              >
                {saved.notice ? (
                  <span className="inline-flex items-center gap-1.5">
                    <Icon name="check" className="size-4" />
                    {saved.notice.message}
                  </span>
                ) : null}
              </p>
              <Button
                type="button"
                disabled={!draft.name.trim()}
                onClick={() => {
                  saveEmployee(draft);
                  setDirty(false);
                  saved.show(t("peopleSaved"));
                }}
              >
                {t("commonSave")}
              </Button>
            </div>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>{t("peopleKpi")}</CardTitle>
          <CardDescription>{t("peoplePayPeriod")}</CardDescription>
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
                      {t("peopleMaxBonus")}{" "}
                      <DataValue
                        value={category.maxBonusToman}
                        locale={localeTag(locale)}
                      />
                    </p>
                  </div>
                  <p className="text-sm font-semibold">
                    <DataValue
                      value={result?.bonusToman ?? 0}
                      locale={localeTag(locale)}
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
                            {locale === "fa" ? metric.labelFa : metric.labelEn}
                          </legend>
                          {([0, 0.5, 1] as const).map((option) => (
                            <Button
                              key={option}
                              type="button"
                              size="sm"
                              variant={score === option ? "default" : "outline"}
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
                                  ? "peopleScore0"
                                  : option === 0.5
                                    ? "peopleScoreHalf"
                                    : "peopleScoreFull",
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
          <CardTitle>{t("peoplePeriodPay")}</CardTitle>
        </CardHeader>
        <CardContent className="space-y-3">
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
        </CardContent>
      </Card>
    </div>
  );
}
