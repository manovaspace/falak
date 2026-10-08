"use client";

import { MOVEMENT_TYPES, type MovementType } from "@fryto/ops-core";
import {
  cn,
  DataValue,
  EntityBrowser,
  EntityDataTable,
  EntityFilterBar,
  type EntityFilterChip,
  EntitySearchField,
  entityTableCellClass,
  entityTableEndEdgeCellClass,
  entityTableHeaderRowClass,
  entityTableStartEdgeCellClass,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import { useMemo, useState } from "react";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import { useOps } from "@/components/ops/ops-provider";
import { displayItemName, type MessageKey } from "@/i18n";
import { localeToBcp47 } from "@/lib/locale-tag";

const MOVEMENT_KEYS: Record<MovementType, MessageKey> = {
  receive: "movement.receive",
  intake: "movement.intake",
  transfer: "movement.transfer",
  waste: "movement.waste",
  adjust: "movement.adjust",
  issue: "movement.issue",
  usage: "movement.usage",
};

function movementTypeBadgeClass(type: MovementType): string {
  switch (type) {
    case "receive":
    case "intake":
      return "bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-300";
    case "transfer":
      return "bg-blue-100 text-blue-800 dark:bg-blue-900/30 dark:text-blue-300";
    case "waste":
      return "bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-300";
    case "usage":
    case "issue":
      return "bg-orange-100 text-orange-800 dark:bg-orange-900/30 dark:text-orange-300";
    case "adjust":
      return "bg-gray-100 text-gray-700 dark:bg-gray-800 dark:text-gray-300";
  }
}

function localCalendarDateKey(date: Date): string {
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

export default function AuditPage() {
  const { state, ready } = useOps();
  const t = useT();
  const { locale } = useLocale();
  const intlLocale = localeToBcp47(locale);
  const dateTimeFormatter = useMemo(
    () =>
      new Intl.DateTimeFormat(intlLocale, {
        dateStyle: "short",
        timeStyle: "short",
      }),
    [intlLocale],
  );
  const dateFormatter = useMemo(
    () => new Intl.DateTimeFormat(intlLocale, { dateStyle: "medium" }),
    [intlLocale],
  );

  const [dateFrom, setDateFrom] = useState("");
  const [dateTo, setDateTo] = useState("");
  const [type, setType] = useState<"" | MovementType>("");
  const [itemId, setItemId] = useState("");
  const [actor, setActor] = useState("");

  const items = useMemo(
    () =>
      [...state.items].sort((a, b) =>
        displayItemName(a, locale).localeCompare(
          displayItemName(b, locale),
          locale,
        ),
      ),
    [state.items, locale],
  );
  const itemName = useMemo(
    () => new Map(state.items.map((i) => [i.id, displayItemName(i, locale)])),
    [state.items, locale],
  );
  const locName = useMemo(
    () => new Map(state.locations.map((l) => [l.id, l.name])),
    [state.locations],
  );

  const filtered = useMemo(() => {
    return [...state.movements]
      .filter((m) => {
        if (type && m.type !== type) return false;
        if (itemId && m.itemId !== itemId) return false;
        if (actor) {
          const q = actor.toLowerCase();
          if (
            !m.actorLabel.toLowerCase().includes(q) &&
            !m.actorRole.toLowerCase().includes(q)
          ) {
            return false;
          }
        }
        const movementDate = localCalendarDateKey(new Date(m.createdAt));
        if (dateFrom && movementDate < dateFrom) return false;
        if (dateTo && movementDate > dateTo) return false;
        return true;
      })
      .sort((a, b) => b.createdAt.localeCompare(a.createdAt));
  }, [state.movements, type, itemId, actor, dateFrom, dateTo]);

  const hasActiveFilters =
    type !== "" ||
    itemId !== "" ||
    actor !== "" ||
    dateFrom !== "" ||
    dateTo !== "";

  const activeChips: EntityFilterChip[] = [
    ...(type
      ? [
          {
            key: "type",
            label: t(MOVEMENT_KEYS[type]),
            onRemove: () => setType(""),
          },
        ]
      : []),
    ...(itemId
      ? [
          {
            key: "item",
            label: itemName.get(itemId) ?? itemId,
            onRemove: () => setItemId(""),
          },
        ]
      : []),
    ...(actor
      ? [
          {
            key: "q",
            label: actor,
            onRemove: () => setActor(""),
          },
        ]
      : []),
    ...(dateFrom
      ? [
          {
            key: "from",
            label: `${t("audit.fromDate")}: ${dateFormatter.format(
              new Date(`${dateFrom}T00:00:00`),
            )}`,
            onRemove: () => setDateFrom(""),
          },
        ]
      : []),
    ...(dateTo
      ? [
          {
            key: "to",
            label: `${t("audit.toDate")}: ${dateFormatter.format(
              new Date(`${dateTo}T00:00:00`),
            )}`,
            onRemove: () => setDateTo(""),
          },
        ]
      : []),
  ];

  const listState = {
    isLoading: !ready,
    isError: false,
    isEmpty: filtered.length === 0,
    hasActiveFilters,
    loadErrorMessage: "",
    emptyMessage: t("audit.empty"),
    emptyFilteredMessage: t("audit.noMatch"),
    clearFiltersLabel: t("common.all"),
    onClearFilters: () => {
      setType("");
      setItemId("");
      setActor("");
      setDateFrom("");
      setDateTo("");
    },
  };

  const mobileList = (
    <ul className="divide-y divide-border">
      {filtered.map((m) => (
        <li key={m.id} className="space-y-1 px-4 py-3">
          <div className="flex items-start justify-between gap-2">
            <span
              className={cn(
                "inline-flex items-center rounded px-2 py-0.5 text-xs font-semibold",
                movementTypeBadgeClass(m.type),
              )}
            >
              {t(MOVEMENT_KEYS[m.type])}
            </span>
            <span className="text-xs text-muted-foreground">
              {dateTimeFormatter.format(new Date(m.createdAt))}
            </span>
          </div>
          <p className="font-medium text-foreground">
            {itemName.get(m.itemId) ?? m.itemId} · {t("move.quantity")}:{" "}
            <DataValue
              value={m.qty}
              locale={intlLocale}
              format={{ maximumFractionDigits: 10 }}
            />
          </p>
          <p className="text-sm text-muted-foreground">
            {m.fromLocationId
              ? t("audit.from", {
                  name: locName.get(m.fromLocationId) ?? m.fromLocationId,
                })
              : null}
            {m.fromLocationId && m.toLocationId ? " → " : null}
            {m.toLocationId
              ? t("audit.to", {
                  name: locName.get(m.toLocationId) ?? m.toLocationId,
                })
              : null}
            {m.reasonCode ? ` · ${m.reasonCode}` : ""}
          </p>
          <p className="text-xs text-muted-foreground">
            {m.actorLabel} ({m.actorRole})
          </p>
        </li>
      ))}
    </ul>
  );

  return (
    <AppShell>
      <EntityBrowser
        title={t("audit.title")}
        description={t("audit.subtitle")}
        toolbar={
          <EntityFilterBar
            chips={activeChips}
            clearAllLabel={t("common.all")}
            removeChipLabel={t("common.all")}
            onClearAll={() => {
              setType("");
              setItemId("");
              setActor("");
              setDateFrom("");
              setDateTo("");
            }}
          >
            <EntitySearchField
              id="audit-actor-search"
              label={t("audit.actor")}
              placeholder={t("audit.actorPlaceholder")}
              value={actor}
              onValueChange={setActor}
              onClear={() => setActor("")}
              clearLabel={t("common.all")}
            />
            <div className="space-y-1.5">
              <label
                htmlFor="audit-type"
                className="block text-sm font-medium text-foreground"
              >
                {t("audit.type")}
              </label>
              <select
                id="audit-type"
                className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground outline-none ring-offset-background focus:ring-2 focus:ring-ring focus:ring-offset-2"
                value={type}
                onChange={(e) => setType(e.target.value as "" | MovementType)}
              >
                <option value="">{t("common.all")}</option>
                {MOVEMENT_TYPES.map((mt) => (
                  <option key={mt} value={mt}>
                    {t(MOVEMENT_KEYS[mt])}
                  </option>
                ))}
              </select>
            </div>
            <div className="space-y-1.5">
              <label
                htmlFor="audit-item"
                className="block text-sm font-medium text-foreground"
              >
                {t("audit.item")}
              </label>
              <select
                id="audit-item"
                className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground outline-none ring-offset-background focus:ring-2 focus:ring-ring focus:ring-offset-2"
                value={itemId}
                onChange={(e) => setItemId(e.target.value)}
              >
                <option value="">{t("common.all")}</option>
                {items.map((i) => (
                  <option key={i.id} value={i.id}>
                    {displayItemName(i, locale)}
                  </option>
                ))}
              </select>
            </div>
            <div className="space-y-1.5">
              <label
                htmlFor="audit-from"
                className="block text-sm font-medium text-foreground"
              >
                {t("audit.fromDate")}
              </label>
              <input
                id="audit-from"
                type="date"
                className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground outline-none ring-offset-background focus:ring-2 focus:ring-ring focus:ring-offset-2"
                value={dateFrom}
                onChange={(e) => setDateFrom(e.target.value)}
              />
            </div>
            <div className="space-y-1.5">
              <label
                htmlFor="audit-to"
                className="block text-sm font-medium text-foreground"
              >
                {t("audit.toDate")}
              </label>
              <input
                id="audit-to"
                type="date"
                className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground outline-none ring-offset-background focus:ring-2 focus:ring-ring focus:ring-offset-2"
                value={dateTo}
                onChange={(e) => setDateTo(e.target.value)}
              />
            </div>
          </EntityFilterBar>
        }
        resultMeta={
          <span className="text-sm text-muted-foreground">
            <DataValue value={filtered.length} locale={intlLocale} />{" "}
            {t(
              filtered.length === 1
                ? "audit.recordCountSingular"
                : "audit.recordCountPlural",
            )}
          </span>
        }
      >
        <EntityDataTable
          colSpan={6}
          state={listState}
          mobile={mobileList}
          header={
            <TableHeader>
              <TableRow className={entityTableHeaderRowClass}>
                <TableHead
                  className={`${entityTableCellClass} ${entityTableStartEdgeCellClass}`}
                >
                  {t("audit.fromDate")}
                </TableHead>
                <TableHead className={entityTableCellClass}>
                  {t("audit.type")}
                </TableHead>
                <TableHead className={entityTableCellClass}>
                  {t("audit.item")}
                </TableHead>
                <TableHead className={entityTableCellClass}>
                  {t("move.quantity")}
                </TableHead>
                <TableHead className={entityTableCellClass}>
                  {t("audit.fromDate")} / {t("audit.toDate")}
                </TableHead>
                <TableHead
                  className={`${entityTableCellClass} ${entityTableEndEdgeCellClass}`}
                >
                  {t("audit.actor")}
                </TableHead>
              </TableRow>
            </TableHeader>
          }
        >
          {filtered.map((m) => (
            <TableRow key={m.id}>
              <TableCell
                className={`${entityTableCellClass} ${entityTableStartEdgeCellClass} text-sm text-muted-foreground`}
              >
                {dateTimeFormatter.format(new Date(m.createdAt))}
              </TableCell>
              <TableCell className={entityTableCellClass}>
                <span
                  className={cn(
                    "inline-flex items-center rounded px-2 py-0.5 text-xs font-semibold",
                    movementTypeBadgeClass(m.type),
                  )}
                >
                  {t(MOVEMENT_KEYS[m.type])}
                </span>
              </TableCell>
              <TableCell
                className={`${entityTableCellClass} font-medium text-foreground`}
              >
                {itemName.get(m.itemId) ?? m.itemId}
              </TableCell>
              <TableCell className={`${entityTableCellClass} text-foreground`}>
                <DataValue
                  value={m.qty}
                  locale={intlLocale}
                  format={{ maximumFractionDigits: 10 }}
                />
              </TableCell>
              <TableCell
                className={`${entityTableCellClass} text-sm text-muted-foreground`}
              >
                {m.fromLocationId
                  ? t("audit.from", {
                      name: locName.get(m.fromLocationId) ?? m.fromLocationId,
                    })
                  : null}
                {m.fromLocationId && m.toLocationId ? " → " : null}
                {m.toLocationId
                  ? t("audit.to", {
                      name: locName.get(m.toLocationId) ?? m.toLocationId,
                    })
                  : null}
              </TableCell>
              <TableCell
                className={`${entityTableCellClass} ${entityTableEndEdgeCellClass} text-sm text-muted-foreground`}
              >
                {m.actorLabel}
              </TableCell>
            </TableRow>
          ))}
        </EntityDataTable>
      </EntityBrowser>
    </AppShell>
  );
}
