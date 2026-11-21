"use client";

import { calculatePay } from "@falak/people";
import {
  Button,
  DataValue,
  DecimalInput,
  EntityDataTable,
  FloatingActionButton,
  Input,
  Label,
  Row,
  RowList,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import Link from "next/link";
import { useMemo, useState } from "react";
import Icon from "../../../../components/Icon";
import ListToolbar from "../../../../components/ListToolbar";
import { ListPage, PageAddButton } from "../../../../components/page/ListPage";
import {
  localeTag,
  useCanManagePeople,
  usePeople,
} from "../../../../components/people/people-provider";
import { useSavedNotice } from "../../../../components/people/saved-notice";
import ResponsiveSheet from "../../../../components/Sheet";
import { ToneBadge } from "../../../../components/ui";
import { useI18n } from "../../../../lib/i18n";
import { singleField } from "../../../../lib/list/filter-fields";

type StatusFilter = "active" | "all";

export default function PeoplePage() {
  const canManagePeople = useCanManagePeople();
  const { state, ready, period, setPeriod, evaluationFor, addEmployee } =
    usePeople();
  const { locale, t, localizeDigits } = useI18n();
  const saved = useSavedNotice();
  const [adding, setAdding] = useState(false);
  const [name, setName] = useState("");
  const [position, setPosition] = useState("");
  const [level, setLevel] = useState("1");
  const [query, setQuery] = useState("");
  const [status, setStatus] = useState<StatusFilter>("active");

  const employees = useMemo(
    () =>
      (state?.employees ?? []).filter((employee) => {
        if (status === "active" && !employee.active) return false;
        const normalizedQuery = query.trim().toLocaleLowerCase();
        if (!normalizedQuery) return true;
        return `${employee.name} ${employee.nameFa} ${employee.position} ${employee.positionFa}`
          .toLocaleLowerCase()
          .includes(normalizedQuery);
      }),
    [state, status, query],
  );

  const activeCount = status === "all" ? 1 : 0;
  const resetFilters = () => setStatus("active");
  const chips =
    status === "all"
      ? [
          {
            id: "status",
            label: t("peopleShowInactive"),
            onRemove: () => setStatus("active"),
          },
        ]
      : [];

  const placeholder =
    ready && state
      ? t("searchPeopleCount").replace(
          "{n}",
          localizeDigits(String(employees.length)),
        )
      : t("peopleSearchPlaceholder");

  const listState = {
    isLoading: !ready,
    isError: false,
    isEmpty: employees.length === 0,
    hasActiveFilters: activeCount > 0 || query.trim() !== "",
    loadErrorMessage: "",
    emptyMessage: t("peopleEmpty"),
    emptyContent: (
      // The kit renders this inside a paragraph, so it may only hold phrasing
      // content: spans laid out as blocks, and a button.
      <span className="flex flex-col items-center gap-2 py-4 text-center">
        <span className="text-sm font-semibold text-foreground">
          {t("peopleEmpty")}
        </span>
        <span className="text-sm text-muted-foreground">
          {t("peopleEmptyHint")}
        </span>
        {canManagePeople ? (
          <Button
            type="button"
            className="touch-target mt-2"
            onClick={() => setAdding(true)}
          >
            {t("peopleAddEmployee")}
          </Button>
        ) : null}
      </span>
    ),
    emptyFilteredMessage: t("peopleNoMatch"),
    clearFiltersLabel: t("clearAllFilters"),
    onClearFilters: () => {
      setStatus("active");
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
    setAdding(false);
  };

  return !canManagePeople ? (
    <p className="mx-auto max-w-3xl rounded-lg border border-border bg-card p-4 text-sm text-muted-foreground">
      {t("peopleStaffDenied")}
    </p>
  ) : (
    <>
      <ListPage
        aria-label={t("peopleTitle")}
        description={t("staffPageDescription")}
        primaryAction={
          <PageAddButton
            label={t("peopleAddEmployee")}
            onClick={() => setAdding(true)}
          />
        }
        toolbar={
          <ListToolbar
            id="people"
            search={{
              value: query,
              onChange: setQuery,
              placeholder,
            }}
            filter={{
              activeCount,
              onReset: resetFilters,
              fields: [
                singleField<StatusFilter>({
                  id: "status",
                  label: t("status"),
                  options: [
                    { value: "active", label: t("active") },
                    { value: "all", label: t("allStatuses") },
                  ],
                  value: status,
                  onChange: setStatus,
                }),
                {
                  kind: "page",
                  id: "period",
                  label: t("peoplePayPeriod"),
                  summary: localizeDigits(period),
                  active: false,
                  children: (
                    <div className="w-full max-w-64 space-y-1.5">
                      <Label htmlFor="people-period">
                        {t("peoplePayPeriod")}
                      </Label>
                      <Input
                        id="people-period"
                        type="month"
                        lang={localeTag(locale)}
                        value={period}
                        onChange={(event) => setPeriod(event.target.value)}
                      />
                    </div>
                  ),
                },
              ],
            }}
            chips={chips}
            onClearChips={resetFilters}
          />
        }
      >
        <EntityDataTable
          colSpan={4}
          state={listState}
          mobile={
            <RowList variant="flush">
              {employees.map((employee) => {
                const evaluation = evaluationFor(employee.id);
                const pay = state
                  ? calculatePay(employee, state.categories, evaluation, period)
                  : null;
                return (
                  <Row
                    key={employee.id}
                    asChild
                    chevron
                    className="cursor-pointer"
                  >
                    <Link
                      href={`/people/staff/${employee.id}`}
                      className="focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                    >
                      <div className="flex min-w-0 flex-1 items-start justify-between gap-3">
                        <div className="min-w-0">
                          <p className="flex min-w-0 items-center gap-2 font-semibold">
                            <span className="min-w-0 truncate">
                              {locale === "fa"
                                ? employee.nameFa || employee.name
                                : employee.name}
                            </span>
                            {pay?.status === "inactive" ? (
                              <ToneBadge>{t("inactive")}</ToneBadge>
                            ) : null}
                            {pay?.warnings.includes("negative_net_pay") ? (
                              <ToneBadge tone="warning">
                                {t("payrollNegativeNet")}
                              </ToneBadge>
                            ) : null}
                          </p>
                          <p className="text-sm text-muted-foreground truncate">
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
                            className="font-semibold shrink-0"
                          />
                        ) : null}
                      </div>
                    </Link>
                  </Row>
                );
              })}
            </RowList>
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
              ? calculatePay(employee, state.categories, evaluation, period)
              : null;
            return (
              <TableRow key={employee.id}>
                <TableCell>
                  <span className="flex min-w-0 items-center gap-2">
                    <Link
                      className="touch-target-text font-medium text-primary hover:underline"
                      href={`/people/staff/${employee.id}`}
                    >
                      {locale === "fa"
                        ? employee.nameFa || employee.name
                        : employee.name}
                    </Link>
                    {pay?.status === "inactive" ? (
                      <ToneBadge>{t("inactive")}</ToneBadge>
                    ) : null}
                    {pay?.warnings.includes("negative_net_pay") ? (
                      <ToneBadge tone="warning">
                        {t("payrollNegativeNet")}
                      </ToneBadge>
                    ) : null}
                  </span>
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
                    <DataValue value={pay.netPay} locale={localeTag(locale)} />
                  ) : (
                    "—"
                  )}
                </TableCell>
              </TableRow>
            );
          })}
        </EntityDataTable>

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
      </ListPage>

      {ready && (
        <FloatingActionButton
          className="lg:hidden"
          label={t("peopleAddEmployee")}
          icon={<Icon name="plus" className="size-6" />}
          onClick={() => setAdding(true)}
        />
      )}

      {adding ? (
        <ResponsiveSheet
          variant="full"
          title={t("peopleAddEmployee")}
          onClose={() => setAdding(false)}
          footer={
            <>
              <Button
                type="button"
                variant="secondary"
                onClick={() => setAdding(false)}
              >
                {t("cancel")}
              </Button>
              <Button
                type="submit"
                form="employee-form"
                disabled={!ready || !state || !name.trim()}
              >
                {t("peopleAddEmployee")}
              </Button>
            </>
          }
        >
          <form id="employee-form" onSubmit={submit} className="grid gap-4">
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
          </form>
        </ResponsiveSheet>
      ) : null}
    </>
  );
}
