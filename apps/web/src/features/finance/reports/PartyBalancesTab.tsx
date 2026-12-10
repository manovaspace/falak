"use client";

import type { PartyBalance } from "@falak/core/api/generated";
import {
  Badge,
  Button,
  DataValue,
  EmptyState,
  type EntityListQueryState,
  entityTableCellClass,
  entityTableEndEdgeCellClass,
  entityTableHeaderRowClass,
  entityTableStartEdgeCellClass,
  Row,
  RowList,
  SearchInput,
  Skeleton,
  TableCell,
  TableHead,
  TableRow,
} from "@manovaspace/ui";
import { useMemo, useState } from "react";
import { AdaptiveEntityTable } from "../../../components/AdaptiveEntityTable";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { PriceValue } from "../../../components/PriceValue";
import { useI18n } from "../../../lib/i18n";
import { minorUnitsToToman } from "../../../lib/payment-rules";
import { filterPartyBalances } from "./model/report-query";

function TomanCell({
  minorUnits,
  dashIfZero = false,
  className,
}: {
  minorUnits: string;
  dashIfZero?: boolean;
  className?: string;
}) {
  const { locale } = useI18n();
  const amount = minorUnitsToToman(minorUnits);
  if (dashIfZero && amount === 0) {
    return <span className="text-muted-foreground">—</span>;
  }
  return <PriceValue amount={amount} locale={locale} className={className} />;
}

export function PartyBalancesTab({
  items,
  isLoading,
  isError,
  onRetry,
}: {
  items: readonly PartyBalance[] | undefined;
  isLoading: boolean;
  isError: boolean;
  onRetry: () => void;
}) {
  const { t, locale } = useI18n();
  const [search, setSearch] = useState("");

  const filtered = useMemo(
    () => filterPartyBalances(items ?? [], search),
    [items, search],
  );

  if (isLoading) {
    return (
      <div className="space-y-4">
        <div className="h-10 w-full max-w-sm">
          <Skeleton className="w-full" />
        </div>
        <div className="h-48 w-full">
          <Skeleton className="w-full" />
        </div>
      </div>
    );
  }

  if (isError || !items) {
    return <InlineLoadError message={t("listLoadFailed")} onRetry={onRetry} />;
  }

  if (items.length === 0) {
    return <EmptyState title={t("reportsEmptyPartyBalances")} />;
  }

  const hasSearch = search.trim().length > 0;
  const tableState: EntityListQueryState = {
    isLoading: false,
    isError: false,
    isEmpty: false,
    hasActiveFilters: hasSearch,
    loadErrorMessage: t("listLoadFailed"),
    emptyMessage: t("reportsEmptyPartyBalances"),
  };

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="w-full max-w-sm">
          <SearchInput
            value={search}
            onChange={(event) => setSearch(event.target.value)}
            placeholder={t("reportsPartyBalancesSearch")}
            aria-label={t("reportsPartyBalancesSearch")}
          />
        </div>
        <div className="flex items-center gap-1.5 text-xs text-muted-foreground">
          <span>{t("reportsPartyCount")}:</span>
          <DataValue locale={locale === "fa" ? "fa-IR" : "en-US"}>
            {String(filtered.length)}
          </DataValue>
        </div>
      </div>

      {filtered.length === 0 ? (
        <EmptyState
          title={t("reportsPartyBalancesNoMatch")}
          action={
            <Button
              type="button"
              variant="outline"
              onClick={() => setSearch("")}
            >
              {t("clearAllFilters")}
            </Button>
          }
        />
      ) : (
        <AdaptiveEntityTable
          colSpan={9}
          state={tableState}
          header={
            <TableRow className={entityTableHeaderRowClass}>
              <TableHead className={entityTableStartEdgeCellClass}>
                {t("reportsPartyColumn")}
              </TableHead>
              <TableHead className={entityTableCellClass}>
                {t("reportsPayableColumn")}
              </TableHead>
              <TableHead className={entityTableCellClass}>
                {t("reportsReceivableColumn")}
              </TableHead>
              <TableHead className={entityTableCellClass}>
                {t("reportsUnappliedCreditColumn")}
              </TableHead>
              <TableHead className={entityTableCellClass}>
                {t("reportsAgingCurrent")}
              </TableHead>
              <TableHead className={entityTableCellClass}>
                {t("reportsAging1To30")}
              </TableHead>
              <TableHead className={entityTableCellClass}>
                {t("reportsAging31To60")}
              </TableHead>
              <TableHead className={entityTableCellClass}>
                {t("reportsAging61To90")}
              </TableHead>
              <TableHead className={entityTableEndEdgeCellClass}>
                {t("reportsAging90Plus")}
              </TableHead>
            </TableRow>
          }
          mobile={
            <RowList
              variant="flush"
              className="grid grid-cols-1 gap-0 md:grid-cols-2"
            >
              {filtered.map((row) => {
                const name = row.counterparty_name || t("reportsUnnamedParty");
                const hasCredit =
                  minorUnitsToToman(row.unapplied_credit_minor_units) > 0;
                const hasOverdue90 =
                  minorUnitsToToman(row.days_90_plus_minor_units) > 0;
                return (
                  <Row key={row.counterparty_party_id}>
                    <div className="w-full min-w-0 space-y-2">
                      <div className="flex flex-wrap items-center justify-between gap-1.5">
                        <span className="font-medium">{name}</span>
                        <div className="flex flex-wrap items-center gap-1">
                          {hasCredit && (
                            <Badge variant="secondary">
                              {t("reportsUnappliedCreditColumn")}
                            </Badge>
                          )}
                          {hasOverdue90 && (
                            <Badge variant="destructive">
                              {t("reportsAging90Plus")}
                            </Badge>
                          )}
                        </div>
                      </div>
                      <div className="grid grid-cols-3 gap-2 text-xs">
                        <div>
                          <div className="text-muted-foreground">
                            {t("reportsPayableColumn")}
                          </div>
                          <div className="font-medium">
                            <TomanCell minorUnits={row.payable_minor_units} />
                          </div>
                        </div>
                        <div>
                          <div className="text-muted-foreground">
                            {t("reportsReceivableColumn")}
                          </div>
                          <div className="font-medium">
                            <TomanCell
                              minorUnits={row.receivable_minor_units}
                            />
                          </div>
                        </div>
                        <div>
                          <div className="text-muted-foreground">
                            {t("reportsUnappliedCreditColumn")}
                          </div>
                          <div className="font-medium">
                            <TomanCell
                              minorUnits={row.unapplied_credit_minor_units}
                            />
                          </div>
                        </div>
                      </div>
                      <div className="grid grid-cols-5 gap-1.5 border-t border-border/60 pt-2 text-xs">
                        <div>
                          <div className="text-muted-foreground">
                            {t("reportsAgingCurrent")}
                          </div>
                          <TomanCell
                            minorUnits={row.current_minor_units}
                            dashIfZero
                          />
                        </div>
                        <div>
                          <div className="text-muted-foreground">
                            {t("reportsAging1To30")}
                          </div>
                          <TomanCell
                            minorUnits={row.days_1_30_minor_units}
                            dashIfZero
                          />
                        </div>
                        <div>
                          <div className="text-muted-foreground">
                            {t("reportsAging31To60")}
                          </div>
                          <TomanCell
                            minorUnits={row.days_31_60_minor_units}
                            dashIfZero
                          />
                        </div>
                        <div>
                          <div className="text-muted-foreground">
                            {t("reportsAging61To90")}
                          </div>
                          <TomanCell
                            minorUnits={row.days_61_90_minor_units}
                            dashIfZero
                          />
                        </div>
                        <div>
                          <div className="text-muted-foreground">
                            {t("reportsAging90Plus")}
                          </div>
                          <TomanCell
                            minorUnits={row.days_90_plus_minor_units}
                            dashIfZero
                          />
                        </div>
                      </div>
                    </div>
                  </Row>
                );
              })}
            </RowList>
          }
        >
          {filtered.map((row) => {
            const name = row.counterparty_name || t("reportsUnnamedParty");
            const hasOverdue90 =
              minorUnitsToToman(row.days_90_plus_minor_units) > 0;
            return (
              <TableRow key={row.counterparty_party_id}>
                <TableCell className={entityTableStartEdgeCellClass}>
                  <span className="font-medium">{name}</span>
                </TableCell>
                <TableCell className={entityTableCellClass}>
                  <TomanCell minorUnits={row.payable_minor_units} />
                </TableCell>
                <TableCell className={entityTableCellClass}>
                  <TomanCell minorUnits={row.receivable_minor_units} />
                </TableCell>
                <TableCell className={entityTableCellClass}>
                  <TomanCell minorUnits={row.unapplied_credit_minor_units} />
                </TableCell>
                <TableCell className={entityTableCellClass}>
                  <TomanCell minorUnits={row.current_minor_units} dashIfZero />
                </TableCell>
                <TableCell className={entityTableCellClass}>
                  <TomanCell
                    minorUnits={row.days_1_30_minor_units}
                    dashIfZero
                  />
                </TableCell>
                <TableCell className={entityTableCellClass}>
                  <TomanCell
                    minorUnits={row.days_31_60_minor_units}
                    dashIfZero
                  />
                </TableCell>
                <TableCell className={entityTableCellClass}>
                  <TomanCell
                    minorUnits={row.days_61_90_minor_units}
                    dashIfZero
                  />
                </TableCell>
                <TableCell className={entityTableEndEdgeCellClass}>
                  <TomanCell
                    minorUnits={row.days_90_plus_minor_units}
                    dashIfZero
                    className={hasOverdue90 ? "text-destructive" : undefined}
                  />
                </TableCell>
              </TableRow>
            );
          })}
        </AdaptiveEntityTable>
      )}
    </div>
  );
}
