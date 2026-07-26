"use client";

import type {
  EmployeeAllowances,
  KpiCategoryDef,
  PayDefaults,
} from "@fryto/ops-people";
import { Button, toast } from "@manovaspace/ui";
import Link from "next/link";
import { useEffect, useState } from "react";

import { useAuth } from "@/components/auth/auth-provider";
import { useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import { usePeople } from "@/components/people/people-provider";
import type { MessageKey } from "@/i18n";

const fieldClass =
  "mt-1 w-full rounded-md border px-3 py-2 text-base outline-none focus:ring-2";
const fieldStyle = {
  borderColor: "var(--fryto-steel)",
  color: "var(--fryto-charcoal)",
  background: "var(--fryto-white)",
} as const;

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

function parseMoney(raw: string): number {
  const n = Number(raw);
  return Number.isFinite(n) && n >= 0 ? Math.round(n) : 0;
}

function slugFromLabel(label: string): string {
  const kebab = label
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "");
  return kebab || `cat-${crypto.randomUUID().slice(0, 8)}`;
}

function uniqueSlug(base: string, existing: string[]): string {
  if (!existing.includes(base)) return base;
  return `${base}-${crypto.randomUUID().slice(0, 6)}`;
}

export default function PeopleConfigPage() {
  const { canManagePeople } = useAuth();
  const { state, ready, setState } = usePeople();
  const t = useT();
  const [payDefaults, setPayDefaults] = useState<PayDefaults | null>(null);
  const [rubric, setRubric] = useState<KpiCategoryDef[] | null>(null);

  useEffect(() => {
    if (!ready) return;
    setPayDefaults({
      baseWageToman: state.payDefaults.baseWageToman,
      insuranceDeductionToman: state.payDefaults.insuranceDeductionToman,
      allowances: { ...state.payDefaults.allowances },
    });
    setRubric(
      state.kpiRubric.map((c) => ({
        ...c,
        metrics: c.metrics.map((m) => ({ ...m })),
      })),
    );
  }, [ready, state.payDefaults, state.kpiRubric]);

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

  if (!ready || !payDefaults || !rubric) {
    return (
      <AppShell>
        <p style={{ color: "var(--fryto-steel)" }}>{t("common.loading")}</p>
      </AppShell>
    );
  }

  function patchDefaults(partial: Partial<PayDefaults>) {
    setPayDefaults((prev) => (prev ? { ...prev, ...partial } : prev));
  }

  function patchAllowance(key: keyof EmployeeAllowances, raw: string) {
    setPayDefaults((prev) =>
      prev
        ? {
            ...prev,
            allowances: { ...prev.allowances, [key]: parseMoney(raw) },
          }
        : prev,
    );
  }

  function updateCategory(
    slug: string,
    patch: Partial<
      Pick<KpiCategoryDef, "labelEn" | "labelFa" | "maxBonusToman">
    >,
  ) {
    setRubric((prev) =>
      prev ? prev.map((c) => (c.slug === slug ? { ...c, ...patch } : c)) : prev,
    );
  }

  function addCategory() {
    setRubric((prev) => {
      if (!prev) return prev;
      const labelEn = t("people.newCategory");
      const slug = uniqueSlug(
        slugFromLabel(labelEn),
        prev.map((c) => c.slug),
      );
      return [
        ...prev,
        {
          slug,
          labelEn,
          labelFa: labelEn,
          maxBonusToman: 1_000_000,
          metrics: [],
        },
      ];
    });
  }

  function removeCategory(slug: string) {
    setRubric((prev) => (prev ? prev.filter((c) => c.slug !== slug) : prev));
  }

  function addMetric(categorySlug: string) {
    setRubric((prev) => {
      if (!prev) return prev;
      return prev.map((c) => {
        if (c.slug !== categorySlug) return c;
        const labelEn = t("people.newMetric");
        const id = uniqueSlug(
          slugFromLabel(labelEn),
          c.metrics.map((m) => m.id),
        );
        return {
          ...c,
          metrics: [...c.metrics, { id, labelEn, labelFa: labelEn }],
        };
      });
    });
  }

  function removeMetric(categorySlug: string, metricId: string) {
    setRubric((prev) =>
      prev
        ? prev.map((c) =>
            c.slug === categorySlug
              ? { ...c, metrics: c.metrics.filter((m) => m.id !== metricId) }
              : c,
          )
        : prev,
    );
  }

  function updateMetric(
    categorySlug: string,
    metricId: string,
    patch: Partial<{ labelEn: string; labelFa: string }>,
  ) {
    setRubric((prev) =>
      prev
        ? prev.map((c) =>
            c.slug === categorySlug
              ? {
                  ...c,
                  metrics: c.metrics.map((m) =>
                    m.id === metricId ? { ...m, ...patch } : m,
                  ),
                }
              : c,
          )
        : prev,
    );
  }

  function save() {
    if (!payDefaults || !rubric) return;
    setState((prev) => ({
      ...prev,
      payDefaults: {
        baseWageToman: payDefaults.baseWageToman,
        insuranceDeductionToman: payDefaults.insuranceDeductionToman,
        allowances: { ...payDefaults.allowances },
      },
      kpiRubric: rubric.map((c) => ({
        ...c,
        metrics: c.metrics.map((m) => ({ ...m })),
      })),
    }));
    toast({ title: t("people.configSaved"), variant: "success" });
  }

  return (
    <AppShell>
      <div className="space-y-6">
        <section className="space-y-3">
          <h3
            className="text-base font-semibold"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            {t("people.payDefaults")}
          </h3>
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
              value={payDefaults.baseWageToman}
              onChange={(e) =>
                patchDefaults({ baseWageToman: parseMoney(e.target.value) })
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
              value={payDefaults.insuranceDeductionToman}
              onChange={(e) =>
                patchDefaults({
                  insuranceDeductionToman: parseMoney(e.target.value),
                })
              }
            />
          </label>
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
                value={payDefaults.allowances[key]}
                onChange={(e) => patchAllowance(key, e.target.value)}
              />
            </label>
          ))}
        </section>

        <section className="space-y-4">
          <div className="flex items-center justify-between gap-2">
            <h3
              className="text-base font-semibold"
              style={{ color: "var(--fryto-charcoal)" }}
            >
              {t("people.kpiRubric")}
            </h3>
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={addCategory}
            >
              {t("people.addCategory")}
            </Button>
          </div>

          {rubric.map((cat) => (
            <div
              key={cat.slug}
              className="space-y-3 rounded-md border px-3 py-3"
              style={{ borderColor: "var(--fryto-steel)" }}
            >
              <label
                className="block text-sm font-medium"
                style={{ color: "var(--fryto-charcoal)" }}
              >
                {t("people.labelEn")}
                <input
                  className={fieldClass}
                  style={fieldStyle}
                  value={cat.labelEn}
                  onChange={(e) =>
                    updateCategory(cat.slug, { labelEn: e.target.value })
                  }
                />
              </label>
              <label
                className="block text-sm font-medium"
                style={{ color: "var(--fryto-charcoal)" }}
              >
                {t("people.labelFa")}
                <input
                  className={fieldClass}
                  style={fieldStyle}
                  value={cat.labelFa}
                  onChange={(e) =>
                    updateCategory(cat.slug, { labelFa: e.target.value })
                  }
                />
              </label>
              <label
                className="block text-sm font-medium"
                style={{ color: "var(--fryto-charcoal)" }}
              >
                {t("people.maxBonus")}
                <input
                  className={fieldClass}
                  style={fieldStyle}
                  type="number"
                  min={0}
                  step={1}
                  inputMode="numeric"
                  value={cat.maxBonusToman}
                  onChange={(e) =>
                    updateCategory(cat.slug, {
                      maxBonusToman: parseMoney(e.target.value),
                    })
                  }
                />
              </label>

              <ul className="space-y-3">
                {cat.metrics.map((metric) => (
                  <li
                    key={metric.id}
                    className="space-y-2 border-t pt-3"
                    style={{ borderColor: "var(--fryto-steel)" }}
                  >
                    <label
                      className="block text-sm font-medium"
                      style={{ color: "var(--fryto-charcoal)" }}
                    >
                      {t("people.labelEn")}
                      <input
                        className={fieldClass}
                        style={fieldStyle}
                        value={metric.labelEn}
                        onChange={(e) =>
                          updateMetric(cat.slug, metric.id, {
                            labelEn: e.target.value,
                          })
                        }
                      />
                    </label>
                    <label
                      className="block text-sm font-medium"
                      style={{ color: "var(--fryto-charcoal)" }}
                    >
                      {t("people.labelFa")}
                      <input
                        className={fieldClass}
                        style={fieldStyle}
                        value={metric.labelFa}
                        onChange={(e) =>
                          updateMetric(cat.slug, metric.id, {
                            labelFa: e.target.value,
                          })
                        }
                      />
                    </label>
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      onClick={() => removeMetric(cat.slug, metric.id)}
                    >
                      {t("people.removeMetric")}
                    </Button>
                  </li>
                ))}
              </ul>

              <div className="flex flex-wrap gap-2">
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() => addMetric(cat.slug)}
                >
                  {t("people.addMetric")}
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() => removeCategory(cat.slug)}
                >
                  {t("people.removeCategory")}
                </Button>
              </div>
            </div>
          ))}
        </section>

        <Button type="button" className="w-full" onClick={save}>
          {t("common.save")}
        </Button>
      </div>
    </AppShell>
  );
}
