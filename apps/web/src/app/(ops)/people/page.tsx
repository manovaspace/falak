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
} from "@manovaspace/ui";
import Link from "next/link";
import { useMemo, useState } from "react";
import Icon from "../../../components/Icon";
import {
  localeTag,
  useCanManagePeople,
  usePeople,
} from "../../../components/people/people-provider";
import { useSavedNotice } from "../../../components/people/saved-notice";
import { useI18n } from "../../../lib/i18n";

export default function PeoplePage() {
  const canManagePeople = useCanManagePeople();
  const { state, ready, period, setPeriod, evaluationFor, addEmployee } =
    usePeople();
  const { locale, t } = useI18n();
  const saved = useSavedNotice();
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
            label: t("peopleShowInactive"),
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
    emptyMessage: t("peopleEmpty"),
    emptyFilteredMessage: t("peopleNoMatch"),
    clearFiltersLabel: t("commonAll"),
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
    saved.show(t("peopleSaved"));
    setName("");
    setPosition("");
    setLevel("1");
  };

  return (
    <>
      <div
        role="alert"
        className="mb-4 flex items-start gap-2 rounded-xl border border-status-warning/30 bg-status-warning/10 p-3 text-xs font-medium text-status-warning"
      >
        <Icon name="warning" className="mt-0.5 size-4 shrink-0" />
        <p className="m-0 leading-relaxed">{t("peopleLocalOnlyWarning")}</p>
      </div>
      {!canManagePeople ? (
        <p className="mx-auto max-w-3xl rounded-lg border border-border bg-card p-4 text-sm text-muted-foreground">
          {t("peopleStaffDenied")}
        </p>
      ) : (
        <EntityBrowser
          title={t("peopleTitle")}
          description={
            locale === "fa"
              ? "مدیریت کارکنان، ارزیابی و حقوق دوره‌ای"
              : "Manage employees, KPI evaluations, and period pay."
          }
          primaryAction={
            <Button asChild variant="outline" className="touch-target">
              <Link href="/people/config">{t("peopleConfig")}</Link>
            </Button>
          }
          toolbar={
            <EntityFilterBar
              className="touch-target-field touch-target-group"
              chips={activeChips}
              clearAllLabel={t("commonAll")}
              removeChipLabel={t("commonAll")}
              onClearAll={() => {
                setIncludeInactive(false);
                setQuery("");
              }}
            >
              <EntitySearchField
                id="people-search"
                label={t("peopleName")}
                placeholder={t("peopleSearchPlaceholder")}
                value={query}
                onValueChange={setQuery}
                onClear={() => setQuery("")}
                clearLabel={t("commonAll")}
              />
              <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
                <div className="w-full max-w-48 space-y-1.5">
                  <Label htmlFor="people-period">{t("peoplePayPeriod")}</Label>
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
                  className="touch-target"
                  aria-pressed={includeInactive}
                  onClick={() => setIncludeInactive((value) => !value)}
                >
                  {t("peopleShowInactive")}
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
                              · {t("peopleLevelLabel")}{" "}
                              <DataValue
                                value={employee.level}
                                locale={localeTag(locale)}
                              />
                            </p>
                          </div>
                          {pay ? (
                            <DataValue
                              value={pay.netPay}
                              locale={localeTag(locale)}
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
                  <TableHead>{t("peopleName")}</TableHead>
                  <TableHead>{t("peopleJobPosition")}</TableHead>
                  <TableHead>{t("peopleJobLevel")}</TableHead>
                  <TableHead>{t("peopleNetPay")}</TableHead>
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
                      className="touch-target-text font-medium text-primary hover:underline"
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
                    {t("peopleLevelLabel")}{" "}
                    <DataValue
                      value={employee.level}
                      locale={localeTag(locale)}
                    />
                  </TableCell>
                  <TableCell>
                    {pay ? (
                      <DataValue
                        value={pay.netPay}
                        locale={localeTag(locale)}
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
                {t("peopleAddEmployee")}
              </CardTitle>
            </CardHeader>
            <CardContent className="px-0">
              <form
                onSubmit={submit}
                className="touch-target-field grid gap-3 sm:grid-cols-4 sm:items-end"
              >
                <div className="space-y-1.5">
                  <Label htmlFor="employee-name">{t("peopleName")}</Label>
                  <Input
                    id="employee-name"
                    value={name}
                    onChange={(event) => {
                      setName(event.target.value);
                      saved.clear();
                    }}
                    required
                  />
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="employee-position">
                    {t("peopleJobPosition")}
                  </Label>
                  <Input
                    id="employee-position"
                    value={position}
                    onChange={(event) => {
                      setPosition(event.target.value);
                      saved.clear();
                    }}
                  />
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="employee-level">{t("peopleJobLevel")}</Label>
                  <DecimalInput
                    id="employee-level"
                    integer
                    min="1"
                    value={level}
                    locale={localeTag(locale)}
                    onValueChange={(next) => {
                      setLevel(next);
                      saved.clear();
                    }}
                  />
                </div>
                <Button
                  type="submit"
                  className="touch-target"
                  disabled={!ready || !state || !name.trim()}
                >
                  {t("peopleAddEmployee")}
                </Button>
              </form>
              <p
                role="status"
                aria-live="polite"
                className="mt-3 min-h-5 text-xs font-medium text-success-ink"
              >
                {saved.notice ? (
                  <span className="inline-flex items-center gap-1.5">
                    <Icon name="check" className="size-4" />
                    {saved.notice.message}
                  </span>
                ) : null}
              </p>
            </CardContent>
          </Card>
        </EntityBrowser>
      )}
    </>
  );
}
