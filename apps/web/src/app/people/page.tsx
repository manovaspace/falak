"use client";

import { calculatePay } from "@fryto/ops-people";
import {
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  DataValue,
  DecimalInput,
  EntityBrowser,
  EntityDataTable,
  EntityFilterBar,
  type EntityFilterChip,
  EntitySearchField,
  Input,
  Label,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
  toast,
} from "@manovaspace/ui";
import Link from "next/link";
import { useMemo, useState } from "react";
import { useAuth } from "@/components/auth/auth-provider";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import { usePeople } from "@/components/people/people-provider";
import { localeToBcp47 } from "@/lib/locale-tag";

export default function PeoplePage() {
  const { canManagePeople } = useAuth();
  const { state, ready, period, setPeriod, evaluationFor, addEmployee } =
    usePeople();
  const { locale } = useLocale();
  const t = useT();
  const [name, setName] = useState("");
  const [position, setPosition] = useState("");
  const [level, setLevel] = useState("1");
  const [query, setQuery] = useState("");
  const [includeInactive, setIncludeInactive] = useState(false);

  const employees = useMemo(
    () =>
      (state?.employees ?? []).filter((employee) => {
        if (!includeInactive && !employee.active) return false;
        const normalizedQuery = query.trim().toLocaleLowerCase();
        if (!normalizedQuery) return true;
        return `${employee.name} ${employee.nameFa} ${employee.position} ${employee.positionFa}`
          .toLocaleLowerCase()
          .includes(normalizedQuery);
      }),
    [state, includeInactive, query],
  );
  const activeChips: EntityFilterChip[] = [
    ...(includeInactive
      ? [
          {
            key: "inactive",
            label: t("people.showInactive"),
            onRemove: () => setIncludeInactive(false),
          },
        ]
      : []),
    ...(query
      ? [{ key: "q", label: query, onRemove: () => setQuery("") }]
      : []),
  ];
  const listState = {
    isLoading: !ready,
    isError: false,
    isEmpty: employees.length === 0,
    hasActiveFilters: activeChips.length > 0,
    loadErrorMessage: "",
    emptyMessage: t("people.empty"),
    emptyFilteredMessage: t("people.noMatch"),
    clearFiltersLabel: t("common.all"),
    onClearFilters: () => {
      setIncludeInactive(false);
      setQuery("");
    },
    loadingRows: 3,
  };

  const submit = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!name.trim() || !ready || !state) return;
    addEmployee({ name: name.trim(), position, level: Number(level) || 1 });
    toast({ title: t("people.saved"), variant: "success" });
    setName("");
    setPosition("");
    setLevel("1");
  };

  return (
    <AppShell>
      {!canManagePeople ? (
        <p className="mx-auto max-w-3xl rounded-lg border border-border bg-card p-4 text-sm text-muted-foreground">
          {t("people.staffDenied")}
        </p>
      ) : (
        <EntityBrowser
          title={t("people.title")}
          description={
            locale === "fa"
              ? "مدیریت کارکنان، ارزیابی و حقوق دوره‌ای"
              : "Manage employees, KPI evaluations, and period pay."
          }
          primaryAction={
            <Button asChild variant="outline">
              <Link href="/people/config">{t("people.config")}</Link>
            </Button>
          }
          toolbar={
            <EntityFilterBar
              chips={activeChips}
              clearAllLabel={t("common.all")}
              removeChipLabel={t("common.all")}
              onClearAll={() => {
                setIncludeInactive(false);
                setQuery("");
              }}
            >
              <EntitySearchField
                id="people-search"
                label={t("people.name")}
                placeholder={t("people.searchPlaceholder")}
                value={query}
                onValueChange={setQuery}
                onClear={() => setQuery("")}
                clearLabel={t("common.all")}
              />
              <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
                <div className="w-full max-w-48 space-y-1.5">
                  <Label htmlFor="people-period">{t("people.payPeriod")}</Label>
                  <Input
                    id="people-period"
                    type="month"
                    value={period}
                    onChange={(event) => setPeriod(event.target.value)}
                  />
                </div>
                <Button
                  type="button"
                  variant={includeInactive ? "default" : "outline"}
                  aria-pressed={includeInactive}
                  onClick={() => setIncludeInactive((value) => !value)}
                >
                  {t("people.showInactive")}
                </Button>
              </div>
            </EntityFilterBar>
          }
        >
          <EntityDataTable
            colSpan={4}
            state={listState}
            mobile={
              <ul className="divide-y divide-border">
                {employees.map((employee) => {
                  const evaluation = evaluationFor(employee.id);
                  const pay = state
                    ? calculatePay(employee, state.categories, evaluation)
                    : null;
                  return (
                    <li key={employee.id} className="p-4">
                      <Link
                        href={`/people/${employee.id}`}
                        className="block rounded-md focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                      >
                        <div className="flex items-start justify-between gap-3">
                          <div>
                            <p className="font-semibold">
                              {locale === "fa"
                                ? employee.nameFa || employee.name
                                : employee.name}
                            </p>
                            <p className="text-sm text-muted-foreground">
                              {locale === "fa"
                                ? employee.positionFa || employee.position
                                : employee.position}{" "}
                              · {t("people.levelLabel")}{" "}
                              <DataValue
                                value={employee.level}
                                locale={localeToBcp47(locale)}
                              />
                            </p>
                          </div>
                          {pay ? (
                            <DataValue
                              value={pay.netPay}
                              locale={localeToBcp47(locale)}
                              className="font-semibold"
                            />
                          ) : null}
                        </div>
                      </Link>
                    </li>
                  );
                })}
              </ul>
            }
            header={
              <TableHeader>
                <TableRow>
                  <TableHead>{t("people.name")}</TableHead>
                  <TableHead>{t("people.jobPosition")}</TableHead>
                  <TableHead>{t("people.jobLevel")}</TableHead>
                  <TableHead>{t("people.netPay")}</TableHead>
                </TableRow>
              </TableHeader>
            }
          >
            {employees.map((employee) => {
              const evaluation = evaluationFor(employee.id);
              const pay = state
                ? calculatePay(employee, state.categories, evaluation)
                : null;
              return (
                <TableRow key={employee.id}>
                  <TableCell>
                    <Link
                      className="font-medium text-primary hover:underline"
                      href={`/people/${employee.id}`}
                    >
                      {locale === "fa"
                        ? employee.nameFa || employee.name
                        : employee.name}
                    </Link>
                  </TableCell>
                  <TableCell>
                    {locale === "fa"
                      ? employee.positionFa || employee.position
                      : employee.position}
                  </TableCell>
                  <TableCell>
                    {t("people.levelLabel")}{" "}
                    <DataValue
                      value={employee.level}
                      locale={localeToBcp47(locale)}
                    />
                  </TableCell>
                  <TableCell>
                    {pay ? (
                      <DataValue
                        value={pay.netPay}
                        locale={localeToBcp47(locale)}
                      />
                    ) : (
                      "—"
                    )}
                  </TableCell>
                </TableRow>
              );
            })}
          </EntityDataTable>

          <Card className="mt-5 border-0 shadow-none">
            <CardHeader className="px-0 pb-3">
              <CardTitle className="text-base">
                {t("people.addEmployee")}
              </CardTitle>
            </CardHeader>
            <CardContent className="px-0">
              <form
                onSubmit={submit}
                className="grid gap-3 sm:grid-cols-4 sm:items-end"
              >
                <div className="space-y-1.5">
                  <Label htmlFor="employee-name">{t("people.name")}</Label>
                  <Input
                    id="employee-name"
                    value={name}
                    onChange={(event) => setName(event.target.value)}
                    required
                  />
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="employee-position">
                    {t("people.jobPosition")}
                  </Label>
                  <Input
                    id="employee-position"
                    value={position}
                    onChange={(event) => setPosition(event.target.value)}
                  />
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="employee-level">{t("people.jobLevel")}</Label>
                  <DecimalInput
                    id="employee-level"
                    integer
                    min="1"
                    value={level}
                    locale={localeToBcp47(locale)}
                    onValueChange={setLevel}
                  />
                </div>
                <Button
                  type="submit"
                  disabled={!ready || !state || !name.trim()}
                >
                  {t("people.addEmployee")}
                </Button>
              </form>
            </CardContent>
          </Card>
        </EntityBrowser>
      )}
    </AppShell>
  );
}
