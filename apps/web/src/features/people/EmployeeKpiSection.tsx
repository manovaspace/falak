"use client";

import { type calculatePay, normalizeScore } from "@falak/people";
import { Button, DataValue } from "@manovaspace/ui";
import type { useI18n } from "../../lib/i18n";
import type { usePeople } from "./people-provider";
import { localeTag } from "./people-provider";

type Translate = ReturnType<typeof useI18n>["t"];
type Categories = Parameters<typeof calculatePay>[1];
type Evaluation = Parameters<typeof calculatePay>[2];

export function EmployeeKpiSection({
  employeeId,
  categories,
  evaluation,
  pay,
  setScore,
  locale,
  t,
}: {
  employeeId: string;
  categories: Categories;
  evaluation: Evaluation;
  pay: ReturnType<typeof calculatePay>;
  setScore: ReturnType<typeof usePeople>["setScore"];
  locale: ReturnType<typeof useI18n>["locale"];
  t: Translate;
}) {
  return (
    <section className="space-y-4 rounded-xl border border-border bg-card p-4">
      <header className="space-y-0.5">
        <h2 className="text-sm font-semibold text-foreground">
          {t("peopleKpi")}
        </h2>
        <p className="text-xs text-muted-foreground">{t("peoplePayPeriod")}</p>
      </header>
      {categories.map((category) => {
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
                <h3 className="text-sm font-semibold">
                  {locale === "fa" ? category.labelFa : category.labelEn}
                </h3>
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
                          className="min-h-11"
                          variant={score === option ? "default" : "outline"}
                          aria-pressed={score === option}
                          onClick={() =>
                            setScore(
                              employeeId,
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
    </section>
  );
}
