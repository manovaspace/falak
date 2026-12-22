"use client";

import type {
  GuaranteeReason,
  GuaranteeStatus,
} from "@falak/core/api/generated";
import {
  Button,
  EmptyState,
  entityTableCellClass,
  InfiniteScrollTrigger,
  Row,
  RowList,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
  TableRowAction,
} from "@manovaspace/ui";
import { useSearchParams } from "next/navigation";
import { useState } from "react";
import AdaptiveEntityTable from "../../../../components/AdaptiveEntityTable";
import Icon from "../../../../components/Icon";
import NotAllowed from "../../../../components/NotAllowed";
import { PriceValue } from "../../../../components/PriceValue";
import {
  AppListPage,
  type AppListPageFilters,
} from "../../../../components/page/AppListPage";
import { ToneBadge } from "../../../../components/ui";
import { useI18n } from "../../../../lib/i18n";
import { useSheetUrlParam } from "../../../../lib/list";
import { singleField } from "../../../../lib/list/filter-fields";
import { useCan } from "../../../../shared/capabilities";
import { formatChequeDate } from "../model/format";
import { useGuarantees } from "./api/guarantees";
import type { GuaranteeFilters } from "./api/keys";
import { GuaranteeCreateSheet } from "./GuaranteeCreateSheet";
import { GuaranteeDetailSheet } from "./GuaranteeDetailSheet";
import {
  guaranteeReasonLabelKey,
  guaranteeStatusLabelKey,
  guaranteeStatusTone,
} from "./model/guarantee-helpers";

const DEFAULT_FILTERS: GuaranteeFilters = {
  reason: "",
  status: "",
  overdue: false,
  partyId: "",
};

/** Guarantee cheques register at `/finance/cheques/guarantees`. */
export default function GuaranteesPage() {
  const { locale, t, localizeDigits } = useI18n();
  const can = useCan();
  const params = useSearchParams();
  const [filters, setFilters] = useState<GuaranteeFilters>(() => ({
    ...DEFAULT_FILTERS,
    partyId: params.get("party") ?? "",
  }));
  const [openId, setOpenId] = useSheetUrlParam("open");
  const [createOpen, setCreateOpen] = useState(false);

  const allowed = can("finance.guarantees.manage");
  const list = useGuarantees(filters, allowed);

  if (!allowed) return <NotAllowed />;

  const hasFilters =
    Boolean(filters.reason) ||
    Boolean(filters.status) ||
    filters.overdue ||
    Boolean(filters.partyId);

  const clearAll = () => setFilters(DEFAULT_FILTERS);

  const chips: AppListPageFilters["chips"] = [];
  if (filters.reason) {
    chips.push({
      id: "reason",
      label: t(guaranteeReasonLabelKey(filters.reason)),
      onRemove: () => setFilters((prev) => ({ ...prev, reason: "" })),
    });
  }
  if (filters.status) {
    chips.push({
      id: "status",
      label: t(guaranteeStatusLabelKey(filters.status)),
      onRemove: () => setFilters((prev) => ({ ...prev, status: "" })),
    });
  }
  if (filters.overdue) {
    chips.push({
      id: "overdue",
      label: t("guaranteesOverdueOnly"),
      onRemove: () => setFilters((prev) => ({ ...prev, overdue: false })),
    });
  }
  if (filters.partyId) {
    chips.push({
      id: "party",
      label: t("guaranteesFilteredByParty"),
      onRemove: () => setFilters((prev) => ({ ...prev, partyId: "" })),
    });
  }

  const filterConfig: AppListPageFilters = {
    chips,
    activeCount: chips.length,
    onClearChips: clearAll,
    resultCount: list.items.length,
    sheet: {
      onReset: clearAll,
      fields: [
        singleField<GuaranteeReason | "">({
          id: "reason",
          label: t("guaranteesReason"),
          options: (["rent_deposit", "employment", "contract"] as const).map(
            (r) => ({
              value: r,
              label: t(guaranteeReasonLabelKey(r)),
            }),
          ),
          value: filters.reason,
          allValue: "",
          onChange: (reason) => setFilters((prev) => ({ ...prev, reason })),
        }),
        singleField<GuaranteeStatus | "">({
          id: "status",
          label: t("guaranteesStatus"),
          options: (["held", "returned", "enforced"] as const).map((s) => ({
            value: s,
            label: t(guaranteeStatusLabelKey(s)),
          })),
          value: filters.status,
          allValue: "",
          onChange: (status) => setFilters((prev) => ({ ...prev, status })),
        }),
        {
          kind: "toggle",
          id: "overdue",
          label: t("guaranteesOverdueOnly"),
          checked: filters.overdue,
          onCheckedChange: (overdue) =>
            setFilters((prev) => ({ ...prev, overdue })),
        },
      ],
    },
  };

  const tableState = {
    isLoading: list.query.isLoading,
    isError: list.query.isError,
    isEmpty: list.items.length === 0,
    hasActiveFilters: hasFilters,
    loadErrorMessage: t("guaranteesLoadError"),
    retryLabel: t("retry"),
    onRetry: () => void list.query.refetch(),
    emptyMessage: t("guaranteesEmpty"),
    emptyFilteredMessage: t("guaranteesNoMatch"),
    clearFiltersLabel: t("clearAllFilters"),
    onClearFilters: clearAll,
    emptyContent: (
      <EmptyState
        icon={<Icon name="receipt" className="size-7" />}
        title={hasFilters ? t("guaranteesNoMatch") : t("guaranteesEmpty")}
        action={
          hasFilters ? (
            <Button type="button" variant="outline" onClick={clearAll}>
              {t("clearAllFilters")}
            </Button>
          ) : (
            <Button type="button" onClick={() => setCreateOpen(true)}>
              {t("guaranteesNew")}
            </Button>
          )
        }
      />
    ),
  };

  return (
    <>
      <AppListPage
        aria-label={t("guaranteesTitle")}
        searchHidden
        search={{
          id: "guarantees-search",
          placeholder: t("guaranteesCount").replace(
            "{count}",
            localizeDigits(String(list.total)),
          ),
          value: "",
          onValueChange: () => undefined,
        }}
        addAction={{
          label: t("guaranteesNew"),
          icon: <Icon name="plus" className="size-5 shrink-0" />,
          onClick: () => setCreateOpen(true),
        }}
        filters={filterConfig}
        footer={
          <InfiniteScrollTrigger
            hasMore={list.hasMore}
            loading={list.query.isFetchingNextPage}
            failed={list.query.isFetchNextPageError}
            onLoadMore={list.loadMore}
            loadMoreLabel={t("guaranteesShowMore")}
            loadingLabel={t("commonLoading")}
          />
        }
      >
        <AdaptiveEntityTable
          colSpan={6}
          state={tableState}
          header={
            <TableHeader>
              <TableRow>
                <TableHead className={entityTableCellClass}>
                  {t("guaranteesParty")}
                </TableHead>
                <TableHead className={entityTableCellClass}>
                  {t("guaranteesReason")}
                </TableHead>
                <TableHead className={entityTableCellClass}>
                  {t("guaranteesDirection")}
                </TableHead>
                <TableHead className={entityTableCellClass}>
                  {t("guaranteesAmount")}
                </TableHead>
                <TableHead className={entityTableCellClass}>
                  {t("guaranteesExpectedReturn")}
                </TableHead>
                <TableHead className={entityTableCellClass}>
                  {t("guaranteesStatus")}
                </TableHead>
              </TableRow>
            </TableHeader>
          }
          mobile={
            <RowList variant="flush">
              {list.items.map((g) => {
                const toman = Math.round(Number(g.amount_minor_units) / 10);
                const partyLabel =
                  g.party_name ??
                  g.drawer_party_name ??
                  g.payee_party_name ??
                  "—";
                return (
                  <Row key={g.id} onPress={() => setOpenId(g.id)}>
                    <div className="flex min-h-11 w-full items-center justify-between gap-2 py-1.5">
                      <div className="min-w-0">
                        <p className="text-sm font-semibold">{partyLabel}</p>
                        <p className="text-xs text-muted-foreground">
                          {t(guaranteeReasonLabelKey(g.reason))} ·{" "}
                          {formatChequeDate(g.expected_return_on, locale)}
                        </p>
                      </div>
                      <div className="flex flex-col items-end gap-1">
                        <span className="text-sm font-semibold">
                          <PriceValue amount={toman} locale={locale} />{" "}
                          {t("toman")}
                        </span>
                        <div className="flex items-center gap-1">
                          <ToneBadge tone={guaranteeStatusTone(g.status)}>
                            {t(guaranteeStatusLabelKey(g.status))}
                          </ToneBadge>
                          {g.is_overdue && (
                            <ToneBadge tone="warning">
                              {t("guaranteesOverdue")}
                            </ToneBadge>
                          )}
                        </div>
                      </div>
                    </div>
                  </Row>
                );
              })}
            </RowList>
          }
        >
          {list.items.map((g) => {
            const toman = Math.round(Number(g.amount_minor_units) / 10);
            const partyLabel =
              g.party_name ?? g.drawer_party_name ?? g.payee_party_name ?? "—";
            return (
              <TableRow key={g.id} interactive>
                <TableCell className={entityTableCellClass}>
                  <TableRowAction onClick={() => setOpenId(g.id)}>
                    {partyLabel}
                  </TableRowAction>
                </TableCell>
                <TableCell className={entityTableCellClass}>
                  {t(guaranteeReasonLabelKey(g.reason))}
                </TableCell>
                <TableCell className={entityTableCellClass}>
                  {t(
                    g.direction === "issued"
                      ? "guaranteesDirectionIssued"
                      : "guaranteesDirectionReceived",
                  )}
                </TableCell>
                <TableCell className={entityTableCellClass}>
                  <PriceValue amount={toman} locale={locale} /> {t("toman")}
                </TableCell>
                <TableCell className={entityTableCellClass}>
                  {formatChequeDate(g.expected_return_on, locale)}
                </TableCell>
                <TableCell className={entityTableCellClass}>
                  <div className="flex items-center gap-1">
                    <ToneBadge tone={guaranteeStatusTone(g.status)}>
                      {t(guaranteeStatusLabelKey(g.status))}
                    </ToneBadge>
                    {g.is_overdue && (
                      <ToneBadge tone="warning">
                        {t("guaranteesOverdue")}
                      </ToneBadge>
                    )}
                  </div>
                </TableCell>
              </TableRow>
            );
          })}
        </AdaptiveEntityTable>
      </AppListPage>

      <GuaranteeCreateSheet
        open={createOpen}
        onClose={() => setCreateOpen(false)}
        onCreated={(id) => {
          setCreateOpen(false);
          setOpenId(id);
        }}
      />

      <GuaranteeDetailSheet
        guaranteeId={openId}
        onClose={() => setOpenId(null)}
      />
    </>
  );
}
