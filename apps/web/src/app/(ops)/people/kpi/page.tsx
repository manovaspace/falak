"use client";

import { DataValue, DecimalInput, Field, Input } from "@manovaspace/ui";
import {
  localeTag,
  useCanManagePeople,
  usePeople,
} from "../../../../components/people/people-provider";
import { useI18n } from "../../../../lib/i18n";
import { useShellTitle } from "../../../../lib/shell-title";

export default function PeopleConfigPage() {
  const canManagePeople = useCanManagePeople();
  const { state, ready, setState } = usePeople();
  const { locale, t } = useI18n();
  useShellTitle(t("peopleConfig"));

  if (!canManagePeople) {
    return (
      <p className="rounded-lg border border-border bg-card p-4 text-sm text-muted-foreground">
        {t("peopleStaffDenied")}
      </p>
    );
  }
  if (!ready || !state) return <p>{t("commonLoading")}</p>;

  return (
    <div className="page !pt-1 !pb-28 lg:!pb-4">
      <div className="mx-auto max-w-2xl space-y-5">
        <p className="text-sm text-muted-foreground">{t("kpiScoringHint")}</p>

        {state.categories.map((category) => (
          <section
            key={category.id}
            className="space-y-4 rounded-xl border border-border bg-card p-4"
          >
            <h2 className="text-sm font-semibold text-foreground">
              {locale === "fa" ? category.labelFa : category.labelEn}
            </h2>
            <div className="grid gap-4 sm:grid-cols-2">
              <Field label={t("peopleLabelEn")} htmlFor={`${category.id}-en`}>
                <Input
                  id={`${category.id}-en`}
                  size="touch"
                  value={category.labelEn}
                  onChange={(event) =>
                    setState((previous) => ({
                      ...previous,
                      categories: previous.categories.map((item) =>
                        item.id === category.id
                          ? { ...item, labelEn: event.target.value }
                          : item,
                      ),
                    }))
                  }
                />
              </Field>
              <Field label={t("peopleLabelFa")} htmlFor={`${category.id}-fa`}>
                <Input
                  id={`${category.id}-fa`}
                  size="touch"
                  dir="rtl"
                  value={category.labelFa}
                  onChange={(event) =>
                    setState((previous) => ({
                      ...previous,
                      categories: previous.categories.map((item) =>
                        item.id === category.id
                          ? { ...item, labelFa: event.target.value }
                          : item,
                      ),
                    }))
                  }
                />
              </Field>
              <Field
                label={t("peopleMaxBonus")}
                htmlFor={`${category.id}-cap`}
                className="sm:col-span-2"
              >
                <DecimalInput
                  id={`${category.id}-cap`}
                  integer
                  min="0"
                  locale={localeTag(locale)}
                  value={String(category.maxBonusToman)}
                  onValueChange={(next) => {
                    const value = Number(next);
                    setState((previous) => ({
                      ...previous,
                      categories: previous.categories.map((item) =>
                        item.id === category.id
                          ? {
                              ...item,
                              maxBonusToman: Number.isFinite(value)
                                ? Math.max(0, Math.trunc(value))
                                : 0,
                            }
                          : item,
                      ),
                    }));
                  }}
                />
              </Field>
            </div>

            <div className="space-y-3 border-t border-border pt-4">
              <p className="text-sm font-semibold text-foreground">
                {t("peopleKpi")} ·{" "}
                <DataValue
                  value={category.metrics.length}
                  locale={localeTag(locale)}
                />
              </p>
              {category.metrics.map((metric) => (
                <div key={metric.id} className="grid gap-4 sm:grid-cols-2">
                  <Field label={t("peopleLabelEn")} htmlFor={`${metric.id}-en`}>
                    <Input
                      id={`${metric.id}-en`}
                      size="touch"
                      value={metric.labelEn}
                      onChange={(event) =>
                        setState((previous) => ({
                          ...previous,
                          categories: previous.categories.map((item) =>
                            item.id === category.id
                              ? {
                                  ...item,
                                  metrics: item.metrics.map((row) =>
                                    row.id === metric.id
                                      ? {
                                          ...row,
                                          labelEn: event.target.value,
                                        }
                                      : row,
                                  ),
                                }
                              : item,
                          ),
                        }))
                      }
                    />
                  </Field>
                  <Field label={t("peopleLabelFa")} htmlFor={`${metric.id}-fa`}>
                    <Input
                      id={`${metric.id}-fa`}
                      size="touch"
                      dir="rtl"
                      value={metric.labelFa}
                      onChange={(event) =>
                        setState((previous) => ({
                          ...previous,
                          categories: previous.categories.map((item) =>
                            item.id === category.id
                              ? {
                                  ...item,
                                  metrics: item.metrics.map((row) =>
                                    row.id === metric.id
                                      ? {
                                          ...row,
                                          labelFa: event.target.value,
                                        }
                                      : row,
                                  ),
                                }
                              : item,
                          ),
                        }))
                      }
                    />
                  </Field>
                </div>
              ))}
            </div>
          </section>
        ))}

        <p className="text-xs text-muted-foreground">{t("kpiSavedLocally")}</p>
      </div>
    </div>
  );
}
