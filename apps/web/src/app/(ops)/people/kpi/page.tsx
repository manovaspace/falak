"use client";

import { DataValue, DecimalInput, Input, Label } from "@manovaspace/ui";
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
              <div className="space-y-1.5">
                <Label htmlFor={`${category.id}-en`}>
                  {t("peopleLabelEn")}
                </Label>
                <Input
                  id={`${category.id}-en`}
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
              </div>
              <div className="space-y-1.5">
                <Label htmlFor={`${category.id}-fa`}>
                  {t("peopleLabelFa")}
                </Label>
                <Input
                  id={`${category.id}-fa`}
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
              </div>
              <div className="space-y-1.5 sm:col-span-2">
                <Label htmlFor={`${category.id}-cap`}>
                  {t("peopleMaxBonus")}
                </Label>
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
              </div>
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
                  <div className="space-y-1.5">
                    <Label htmlFor={`${metric.id}-en`}>
                      {t("peopleLabelEn")}
                    </Label>
                    <Input
                      id={`${metric.id}-en`}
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
                  </div>
                  <div className="space-y-1.5">
                    <Label htmlFor={`${metric.id}-fa`}>
                      {t("peopleLabelFa")}
                    </Label>
                    <Input
                      id={`${metric.id}-fa`}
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
                  </div>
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
