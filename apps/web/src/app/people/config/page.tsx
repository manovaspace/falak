"use client";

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
} from "@manovaspace/ui";
import Link from "next/link";
import { useAuth } from "@/components/auth/auth-provider";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import { usePeople } from "@/components/people/people-provider";
import { localeToBcp47 } from "@/lib/locale-tag";

export default function PeopleConfigPage() {
  const { canManagePeople } = useAuth();
  const { state, ready, setState } = usePeople();
  const { locale } = useLocale();
  const t = useT();

  if (!canManagePeople) {
    return (
      <AppShell>
        <p className="rounded-lg border border-border bg-card p-4 text-sm text-muted-foreground">
          {t("people.staffDenied")}
        </p>
      </AppShell>
    );
  }
  if (!ready || !state)
    return (
      <AppShell>
        <p>{t("common.loading")}</p>
      </AppShell>
    );

  return (
    <AppShell>
      <div className="mx-auto max-w-5xl space-y-5">
        <div className="flex items-center justify-between gap-3">
          <div>
            <Button asChild size="sm" variant="ghost">
              <Link href="/people">{t("common.backHome")}</Link>
            </Button>
            <h1 className="mt-2 text-2xl font-semibold">
              {t("people.config")}
            </h1>
          </div>
        </div>
        <Card>
          <CardHeader>
            <CardTitle>{t("people.kpiRubric")}</CardTitle>
            <CardDescription>
              {locale === "fa"
                ? "امتیاز هر معیار ۰، ۰٫۵ یا ۱ است؛ پاداش هر دسته از میانگین امتیازها محاسبه می‌شود."
                : "Score each metric 0, 0.5, or 1. Category bonuses use the average metric score."}
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            {state.categories.map((category) => (
              <section
                key={category.id}
                className="space-y-3 rounded-lg border border-border p-4"
              >
                <div className="grid gap-3 sm:grid-cols-2">
                  <div className="space-y-1.5">
                    <Label htmlFor={`${category.id}-en`}>
                      {t("people.labelEn")}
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
                      {t("people.labelFa")}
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
                  <div className="space-y-1.5">
                    <Label htmlFor={`${category.id}-cap`}>
                      {t("people.maxBonus")}
                    </Label>
                    <DecimalInput
                      id={`${category.id}-cap`}
                      integer
                      min="0"
                      locale={localeToBcp47(locale)}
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
                <div className="space-y-2 border-t border-border pt-3">
                  <p className="text-sm font-medium">
                    {t("people.kpi")} ·{" "}
                    <DataValue
                      value={category.metrics.length}
                      locale={localeToBcp47(locale)}
                    />
                  </p>
                  {category.metrics.map((metric) => (
                    <div key={metric.id} className="grid gap-2 sm:grid-cols-2">
                      <Input
                        aria-label={`${t("people.labelEn")}: ${metric.labelEn}`}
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
                      <Input
                        aria-label={`${t("people.labelFa")}: ${metric.labelFa}`}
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
                  ))}
                </div>
              </section>
            ))}
            <p className="text-xs text-muted-foreground">
              {locale === "fa"
                ? "تغییرات فوراً در همین مرورگر ذخیره می‌شوند."
                : "Changes are saved immediately in this browser."}
            </p>
          </CardContent>
        </Card>
      </div>
    </AppShell>
  );
}
