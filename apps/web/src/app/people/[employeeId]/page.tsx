"use client";

import type {
  Employee,
  EmployeeAllowances,
  KpiScore,
  PeopleState,
  PeriodEvaluation,
} from "@fryto/ops-people";
import { computePeriodPay, upsertEmployee } from "@fryto/ops-people";
import { Button, ToggleGroup, ToggleGroupItem, toast } from "@manovaspace/ui";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useEffect, useMemo, useState } from "react";

import { useAuth } from "@/components/auth/auth-provider";
import { TomanAmount } from "@/components/currency";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import { PEOPLE_DEMO_PERIOD } from "@/components/people/demo-period";
import { usePeople } from "@/components/people/people-provider";
import type { MessageKey } from "@/i18n";

const SCORE_OPTIONS: {
  value: KpiScore;
  labelKey: "people.score0" | "people.scoreHalf" | "people.scoreFull";
}[] = [
  { value: 0, labelKey: "people.score0" },
  { value: 0.5, labelKey: "people.scoreHalf" },
  { value: 1, labelKey: "people.scoreFull" },
];

const ALLOWANCE_FIELDS: {
  key: keyof EmployeeAllowances;
  labelKey: MessageKey;
}[] = [
  { key: "foodGoodsToman", labelKey: "people.allowanceFood" },
  { key: "housingToman", labelKey: "people.allowanceHousing" },
  { key: "seniorityToman", labelKey: "people.allowanceSeniority" },
  { key: "overtimeToman", labelKey: "people.allowanceOvertime" },
  { key: "nightToman", labelKey: "people.allowanceNight" },
  { key: "holidayToman", labelKey: "people.allowanceHoliday" },
  { key: "childToman", labelKey: "people.allowanceChild" },
  { key: "marriageToman", labelKey: "people.allowanceMarriage" },
];

const chipClass = [
  "h-auto flex-1 px-2 py-2 text-sm font-medium",
  "data-[state=on]:border-primary data-[state=on]:bg-primary data-[state=on]:text-primary-foreground",
  "data-[state=on]:hover:border-primary data-[state=on]:hover:bg-[var(--primary-hover)] data-[state=on]:hover:text-[var(--primary-foreground)]",
].join(" ");

const fieldClass =
  "mt-1 w-full rounded-md border px-3 py-2 text-base outline-none focus:ring-2";
const fieldStyle = {
  borderColor: "var(--fryto-steel)",
  color: "var(--fryto-charcoal)",
  background: "var(--fryto-white)",
} as const;

function findEvaluation(
  state: PeopleState,
  employeeId: string,
  periodKey: string,
): PeriodEvaluation | undefined {
  return state.evaluations.find(
    (e) => e.employeeId === employeeId && e.periodKey === periodKey,
  );
}

function parseMoney(raw: string): number {
  const n = Number(raw);
  return Number.isFinite(n) && n >= 0 ? Math.round(n) : 0;
}

export default function PeopleEmployeePage() {
  const params = useParams<{ employeeId: string }>();
  const employeeId = params.employeeId;
  const { canManagePeople } = useAuth();
  const { state, ready, setState } = usePeople();
  const { locale } = useLocale();
  const t = useT();
  const router = useRouter();
  const [draft, setDraft] = useState<Employee | null>(null);
  const [draftScores, setDraftScores] = useState<Record<
    string,
    KpiScore
  > | null>(null);
  // Stable id if we must create the period evaluation on first save.
  const [newEvalId] = useState(() => `eval-${crypto.randomUUID()}`);

  const stored = useMemo(
    () => state.employees.find((e) => e.id === employeeId),
    [state.employees, employeeId],
  );

  useEffect(() => {
    if (stored) setDraft({ ...stored, allowances: { ...stored.allowances } });
  }, [stored]);

  const employee = draft ?? stored ?? null;

  const evaluation = useMemo(() => {
    if (!employee) return null;
    const existing = findEvaluation(state, employee.id, PEOPLE_DEMO_PERIOD);
    const base: PeriodEvaluation = existing ?? {
      id: newEvalId,
      employeeId: employee.id,
      periodKey: PEOPLE_DEMO_PERIOD,
      scores: {},
    };
    if (draftScores) return { ...base, scores: draftScores };
    return base;
  }, [state, employee, draftScores, newEvalId]);

  const pay = useMemo(() => {
    if (!employee || !evaluation) return null;
    return computePeriodPay(employee, state.kpiRubric, evaluation);
  }, [employee, evaluation, state.kpiRubric]);

  if (!canManagePeople) {
    return (
      <AppShell>
        <p style={{ color: "var(--fryto-charcoal)" }}>
          {t("people.staffDenied")}
        </p>
        <Link
          href="/"
          className="underline"
          style={{ color: "var(--fryto-anabi)" }}
        >
          {t("common.backHome")}
        </Link>
      </AppShell>
    );
  }

  if (!ready) {
    return (
      <AppShell>
        <p style={{ color: "var(--fryto-steel)" }}>{t("common.loading")}</p>
      </AppShell>
    );
  }

  if (!employee || !evaluation || !pay) {
    return (
      <AppShell>
        <p style={{ color: "var(--fryto-charcoal)" }}>{t("people.notFound")}</p>
        <Link
          href="/people"
          className="underline"
          style={{ color: "var(--fryto-anabi)" }}
        >
          {t("people.title")}
        </Link>
      </AppShell>
    );
  }

  function patch(partial: Partial<Employee>) {
    setDraft((prev) => (prev ? { ...prev, ...partial } : prev));
  }

  function patchAllowance(key: keyof EmployeeAllowances, raw: string) {
    setDraft((prev) =>
      prev
        ? {
            ...prev,
            allowances: { ...prev.allowances, [key]: parseMoney(raw) },
          }
        : prev,
    );
  }

  function setScore(metricId: string, score: KpiScore) {
    setDraftScores((prev) => {
      const current = prev ?? evaluation!.scores;
      return { ...current, [metricId]: score };
    });
  }

  function save() {
    if (!employee || !evaluation) return;
    const scores = draftScores ?? evaluation.scores;
    const nextEmployee: Employee = {
      ...employee,
      name: employee.name.trim() || t("people.newEmployee"),
      nameFa: employee.nameFa?.trim() || undefined,
      jobPosition: employee.jobPosition.trim() || "Staff",
      jobPositionFa: employee.jobPositionFa?.trim() || undefined,
      allowances: { ...employee.allowances },
    };
    setState((prev) => {
      const withEmp = upsertEmployee(prev, nextEmployee);
      const existing = findEvaluation(
        withEmp,
        nextEmployee.id,
        PEOPLE_DEMO_PERIOD,
      );
      const nextEval: PeriodEvaluation = existing
        ? { ...existing, scores }
        : {
            id: evaluation.id,
            employeeId: nextEmployee.id,
            periodKey: PEOPLE_DEMO_PERIOD,
            scores,
          };
      return {
        ...withEmp,
        evaluations: existing
          ? withEmp.evaluations.map((e) =>
              e.id === existing.id ? nextEval : e,
            )
          : [...withEmp.evaluations, nextEval],
      };
    });
    setDraftScores(null);
    toast({ title: t("people.saved"), variant: "success" });
  }

  function deactivate() {
    if (!employee) return;
    const next = { ...employee, active: false };
    setDraft(next);
    setState((prev) => upsertEmployee(prev, next));
    toast({ title: t("people.deactivated"), variant: "success" });
    router.push("/people");
  }

  return (
    <AppShell>
      <div className="space-y-5">
        <header className="space-y-1">
          <p className="text-sm" style={{ color: "var(--fryto-steel)" }}>
            {t("people.period", { period: PEOPLE_DEMO_PERIOD })}
          </p>
        </header>

        <section className="space-y-3">
          <h3
            className="text-base font-semibold"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            {t("people.profile")}
          </h3>
          <label
            className="block text-sm font-medium"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            {t("people.name")}
            <input
              className={fieldClass}
              style={fieldStyle}
              value={employee.name}
              onChange={(e) => patch({ name: e.target.value })}
            />
          </label>
          <label
            className="block text-sm font-medium"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            {t("people.nameFa")}
            <input
              className={fieldClass}
              style={fieldStyle}
              value={employee.nameFa ?? ""}
              onChange={(e) => patch({ nameFa: e.target.value })}
            />
          </label>
          <label
            className="block text-sm font-medium"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            {t("people.jobPosition")}
            <input
              className={fieldClass}
              style={fieldStyle}
              value={employee.jobPosition}
              onChange={(e) => patch({ jobPosition: e.target.value })}
            />
          </label>
          <label
            className="block text-sm font-medium"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            {t("people.jobPositionFa")}
            <input
              className={fieldClass}
              style={fieldStyle}
              value={employee.jobPositionFa ?? ""}
              onChange={(e) => patch({ jobPositionFa: e.target.value })}
            />
          </label>
          <label
            className="block text-sm font-medium"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            {t("people.jobLevel")}
            <input
              className={fieldClass}
              style={fieldStyle}
              type="number"
              min={0}
              step={1}
              inputMode="numeric"
              value={employee.jobLevel}
              onChange={(e) =>
                patch({
                  jobLevel: Math.max(
                    0,
                    Math.round(Number(e.target.value) || 0),
                  ),
                })
              }
            />
          </label>
          <label
            className="flex items-center gap-2 text-sm"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            <input
              type="checkbox"
              checked={employee.active}
              onChange={(e) => patch({ active: e.target.checked })}
            />
            {t("people.active")}
          </label>
          <label
            className="block text-sm font-medium"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            {t("people.baseWage")}
            <input
              className={fieldClass}
              style={fieldStyle}
              type="number"
              min={0}
              step={1}
              inputMode="numeric"
              value={employee.baseWageToman}
              onChange={(e) =>
                patch({ baseWageToman: parseMoney(e.target.value) })
              }
            />
          </label>
          <label
            className="block text-sm font-medium"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            {t("people.insurance")}
            <input
              className={fieldClass}
              style={fieldStyle}
              type="number"
              min={0}
              step={1}
              inputMode="numeric"
              value={employee.insuranceDeductionToman}
              onChange={(e) =>
                patch({
                  insuranceDeductionToman: parseMoney(e.target.value),
                })
              }
            />
          </label>
        </section>

        <section className="space-y-3">
          <h3
            className="text-base font-semibold"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            {t("people.allowances")}
          </h3>
          {ALLOWANCE_FIELDS.map(({ key, labelKey }) => (
            <label
              key={key}
              className="block text-sm font-medium"
              style={{ color: "var(--fryto-charcoal)" }}
            >
              {t(labelKey)}
              <input
                className={fieldClass}
                style={fieldStyle}
                type="number"
                min={0}
                step={1}
                inputMode="numeric"
                value={employee.allowances[key]}
                onChange={(e) => patchAllowance(key, e.target.value)}
              />
            </label>
          ))}
          <div className="flex items-center justify-between gap-3 text-sm font-medium">
            <span style={{ color: "var(--fryto-charcoal)" }}>
              {t("people.allowanceTotal")}
            </span>
            <TomanAmount amountToman={pay.allowanceTotal} />
          </div>
        </section>

        <section className="space-y-4">
          <h3
            className="text-base font-semibold"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            {t("people.kpi")}
          </h3>
          {state.kpiRubric.map((cat) => {
            const catPay = pay.categories.find((c) => c.slug === cat.slug);
            const label = locale === "fa" ? cat.labelFa : cat.labelEn;
            return (
              <div
                key={cat.slug}
                className="space-y-3 rounded-md border px-3 py-3"
                style={{ borderColor: "var(--fryto-steel)" }}
              >
                <div className="flex items-start justify-between gap-2">
                  <div>
                    <p
                      className="font-medium"
                      style={{ color: "var(--fryto-charcoal)" }}
                    >
                      {label}
                    </p>
                    <p
                      className="text-xs"
                      style={{ color: "var(--fryto-steel)" }}
                    >
                      {t("people.maxBonus")}
                    </p>
                  </div>
                  <TomanAmount amountToman={cat.maxBonusToman} />
                </div>
                <ul className="space-y-3">
                  {cat.metrics.map((metric) => {
                    const score = evaluation.scores[metric.id] ?? 0;
                    const metricLabel =
                      locale === "fa" ? metric.labelFa : metric.labelEn;
                    return (
                      <li key={metric.id} className="space-y-1.5">
                        <p
                          className="text-sm"
                          style={{ color: "var(--fryto-charcoal)" }}
                        >
                          {metricLabel}
                        </p>
                        <ToggleGroup
                          type="single"
                          value={String(score)}
                          onValueChange={(value) => {
                            if (
                              value === "0" ||
                              value === "0.5" ||
                              value === "1"
                            ) {
                              setScore(metric.id, Number(value) as KpiScore);
                            }
                          }}
                          variant="outline"
                          spacing={2}
                          className="grid w-full grid-cols-3"
                          aria-label={metricLabel}
                        >
                          {SCORE_OPTIONS.map((opt) => (
                            <ToggleGroupItem
                              key={opt.value}
                              value={String(opt.value)}
                              className={chipClass}
                            >
                              {t(opt.labelKey)}
                            </ToggleGroupItem>
                          ))}
                        </ToggleGroup>
                      </li>
                    );
                  })}
                </ul>
                <div className="flex items-center justify-between gap-2 text-sm">
                  <span style={{ color: "var(--fryto-steel)" }}>
                    {t("people.categoryBonus")}
                  </span>
                  <TomanAmount amountToman={catPay?.bonusToman ?? 0} />
                </div>
              </div>
            );
          })}
        </section>

        <section className="space-y-2">
          <h3
            className="text-base font-semibold"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            {t("people.periodPay")}
          </h3>
          <dl className="space-y-2 text-sm">
            <div className="flex items-center justify-between gap-3">
              <dt style={{ color: "var(--fryto-steel)" }}>
                {t("people.kpiTotal")}
              </dt>
              <dd>
                <TomanAmount amountToman={pay.kpiBonusTotal} />
              </dd>
            </div>
            <div className="flex items-center justify-between gap-3 font-semibold">
              <dt style={{ color: "var(--fryto-charcoal)" }}>
                {t("people.netPay")}
              </dt>
              <dd>
                <TomanAmount amountToman={pay.netPayToman} />
              </dd>
            </div>
          </dl>
        </section>

        <div className="space-y-2">
          <Button type="button" className="w-full" onClick={save}>
            {t("common.save")}
          </Button>
          {employee.active ? (
            <Button
              type="button"
              variant="outline"
              className="w-full"
              onClick={deactivate}
            >
              {t("common.deactivate")}
            </Button>
          ) : null}
        </div>
      </div>
    </AppShell>
  );
}
