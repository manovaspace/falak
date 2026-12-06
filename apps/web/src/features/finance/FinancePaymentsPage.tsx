"use client";

import type {
  ClosedPaymentMethod,
  FinancePayment,
} from "@falak/core/api/generated";
import { Badge, Button, EmptyState, Row, RowList } from "@manovaspace/ui";
import { useMinimumVisible } from "@manovaspace/ui/loading";
import { useQueryClient } from "@tanstack/react-query";
import { useCallback, useMemo, useState } from "react";
import Icon from "../../components/Icon";
import { InlineLoadError } from "../../components/InlineLoadError";
import type { SortOption } from "../../components/ListToolbar";
import { MIN_SKELETON_MS } from "../../components/loading/min-skeleton";
import { PriceValue } from "../../components/PriceValue";
import {
  AppListPage,
  type AppListPageFilters,
} from "../../components/page/AppListPage";
import { usePermissions } from "../../lib/auth";
import {
  financePaymentDetailQueryOptions,
  useFinancePayments,
} from "../../lib/data/payments";
import {
  formatExpenseDate,
  paymentMethodLabelKeys,
} from "../../lib/expense-payments";
import { useI18n } from "../../lib/i18n";
import { singleField } from "../../lib/list/filter-fields";
import {
  CLOSED_PAYMENT_METHODS,
  canRecordPayments,
  minorUnitsToToman,
} from "../../lib/payment-rules";
import { FinancePaymentDetailSheet } from "./FinancePaymentDetailSheet";
import { PartyRowsSkeleton } from "./PartyRows";
import { RecordFinancePaymentSheet } from "./RecordFinancePaymentSheet";
import { usePartyListState } from "./use-party-list-state";

type DirectionFilter = "all" | "out" | "in";
type MethodFilter = "all" | ClosedPaymentMethod;
type AllocationFilter = "all" | "unallocated";
type VoidedFilter = "active" | "all";

export default function FinancePaymentsPage() {
  const { locale, t } = useI18n();
  const permissions = usePermissions();
  const canRecord = canRecordPayments(permissions);
  const queryClient = useQueryClient();
  const state = usePartyListState();

  const [direction, setDirection] = useState<DirectionFilter>("all");
  const [method, setMethod] = useState<MethodFilter>("all");
  const [allocation, setAllocation] = useState<AllocationFilter>("all");
  const [voided, setVoided] = useState<VoidedFilter>("active");
  const [recordOpen, setRecordOpen] = useState(false);

  const listQuery = useFinancePayments({
    ...(direction !== "all" ? { direction } : {}),
    ...(method !== "all" ? { method } : {}),
    ...(allocation === "unallocated" ? { unallocated: true } : {}),
    ...(voided === "all" ? { include_voided: true } : {}),
  });

  const allItems = useMemo(
    () => listQuery.data?.items ?? [],
    [listQuery.data?.items],
  );
  const normalizedQ = state.q.trim().toLowerCase();
  const rows = useMemo(() => {
    if (!normalizedQ) return allItems;
    return allItems.filter((item) => {
      const hay =
        `${item.counterparty_name ?? ""} ${item.money_account_label ?? ""} ${item.reference ?? ""} ${item.note ?? ""}`.toLowerCase();
      return hay.includes(normalizedQ);
    });
  }, [allItems, normalizedQ]);

  const loading = listQuery.isPending;
  const showSkeleton = useMinimumVisible(loading, MIN_SKELETON_MS) || loading;
  const openRow = allItems.find((item) => item.id === state.openId);

  const prefetch = useCallback(
    (id: string) => {
      void queryClient.prefetchQuery(financePaymentDetailQueryOptions(id));
    },
    [queryClient],
  );

  const directionOptions: SortOption<DirectionFilter>[] = [
    { value: "all", label: t("allDirections") },
    { value: "out", label: t("paymentDirectionOut") },
    { value: "in", label: t("paymentDirectionIn") },
  ];
  const methodOptions: SortOption<MethodFilter>[] = [
    { value: "all", label: t("allPaymentMethods") },
    ...CLOSED_PAYMENT_METHODS.map((m) => ({
      value: m,
      label: t(paymentMethodLabelKeys[m]),
    })),
  ];
  const allocationOptions: SortOption<AllocationFilter>[] = [
    { value: "all", label: t("allPaymentAllocations") },
    { value: "unallocated", label: t("unallocatedOnly") },
  ];
  const voidedOptions: SortOption<VoidedFilter>[] = [
    { value: "active", label: t("active") },
    { value: "all", label: t("includeVoidedPayments") },
  ];

  const chips: AppListPageFilters["chips"] = [];
  if (direction !== "all") {
    chips.push({
      id: "direction",
      label:
        direction === "in" ? t("paymentDirectionIn") : t("paymentDirectionOut"),
      onRemove: () => setDirection("all"),
    });
  }
  if (method !== "all") {
    chips.push({
      id: "method",
      label: t(paymentMethodLabelKeys[method]),
      onRemove: () => setMethod("all"),
    });
  }
  if (allocation !== "all") {
    chips.push({
      id: "allocation",
      label: t("unallocatedOnly"),
      onRemove: () => setAllocation("all"),
    });
  }
  if (voided !== "active") {
    chips.push({
      id: "voided",
      label: t("includeVoidedPayments"),
      onRemove: () => setVoided("active"),
    });
  }

  const clearAllFilters = () => {
    state.clearFilters();
    setDirection("all");
    setMethod("all");
    setAllocation("all");
    setVoided("active");
  };

  return (
    <>
      <AppListPage
        aria-label={t("financePaymentsTitle")}
        addAction={
          canRecord
            ? {
                label: t("recordStandalonePayment"),
                icon: <Icon name="plus" className="size-5 shrink-0" />,
                onClick: () => setRecordOpen(true),
              }
            : undefined
        }
        search={{
          id: "finance-payments-search",
          placeholder: t("searchPayments"),
          value: state.searchInput,
          onValueChange: state.setSearchInput,
        }}
        filters={{
          activeCount: chips.length,
          chips,
          resultCount: rows.length,
          onClearChips: clearAllFilters,
          sheet: {
            fields: [
              singleField<DirectionFilter>({
                id: "direction",
                label: t("paymentDirectionLabel"),
                options: directionOptions,
                value: direction,
                allValue: "all",
                onChange: setDirection,
              }),
              singleField<MethodFilter>({
                id: "method",
                label: t("paymentMethod"),
                options: methodOptions,
                value: method,
                allValue: "all",
                onChange: setMethod,
              }),
              singleField<AllocationFilter>({
                id: "allocation",
                label: t("paymentAllocationFilter"),
                options: allocationOptions,
                value: allocation,
                allValue: "all",
                onChange: setAllocation,
              }),
              singleField<VoidedFilter>({
                id: "voided",
                label: t("status"),
                options: voidedOptions,
                value: voided,
                allValue: "active",
                onChange: setVoided,
              }),
            ],
            onReset: clearAllFilters,
            resetDisabled: chips.length === 0,
          },
        }}
      >
        {showSkeleton ? (
          <PartyRowsSkeleton />
        ) : listQuery.isError ? (
          <InlineLoadError
            message={t("paymentsLoadFailed")}
            onRetry={() => void listQuery.refetch()}
          />
        ) : rows.length === 0 ? (
          <EmptyState
            icon={<Icon name="wallet" className="size-7" />}
            title={
              normalizedQ || chips.length > 0
                ? t("noResults")
                : t("financePaymentsEmptyTitle")
            }
            description={
              normalizedQ || chips.length > 0
                ? undefined
                : canRecord
                  ? t("financePaymentsEmptyHint")
                  : t("financePaymentsEmptyHintReadOnly")
            }
            action={
              normalizedQ || chips.length > 0 ? (
                <Button
                  type="button"
                  variant="outline"
                  onClick={clearAllFilters}
                >
                  {t("resetFilters")}
                </Button>
              ) : canRecord ? (
                <Button type="button" onClick={() => setRecordOpen(true)}>
                  {t("recordStandalonePayment")}
                </Button>
              ) : undefined
            }
          />
        ) : (
          <RowList variant="flush">
            {rows.map((payment: FinancePayment) => {
              const isVoided = Boolean(payment.voided_at);
              const totalToman = minorUnitsToToman(payment.amount_minor_units);
              const unallocatedToman = minorUnitsToToman(
                payment.unallocated_minor_units,
              );
              return (
                <Row
                  key={payment.id}
                  data-row-id={payment.id}
                  selected={state.openId === payment.id}
                  onPress={() => state.setOpenId(payment.id)}
                  onPointerEnter={(event) => {
                    if (event.pointerType === "mouse") prefetch(payment.id);
                  }}
                  onPointerDown={() => prefetch(payment.id)}
                  trailing={
                    <span
                      className={
                        isVoided
                          ? "shrink-0 text-sm font-bold text-muted-foreground line-through tabular-nums"
                          : "shrink-0 text-sm font-bold text-foreground tabular-nums"
                      }
                    >
                      <PriceValue amount={totalToman} locale={locale} />
                    </span>
                  }
                >
                  <div className="flex w-full min-w-0 flex-col gap-1 py-3 text-start">
                    <p className="m-0 truncate text-sm font-semibold text-foreground">
                      {payment.counterparty_name || t("paymentNoCounterparty")}
                    </p>
                    <div className="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground tabular-nums">
                      <Badge variant="secondary">
                        {payment.direction === "in"
                          ? t("paymentDirectionIn")
                          : t("paymentDirectionOut")}
                      </Badge>
                      <Badge variant="outline">
                        {t(paymentMethodLabelKeys[payment.method])}
                      </Badge>
                      {isVoided && (
                        <Badge variant="destructive">
                          {t("voidedPayment")}
                        </Badge>
                      )}
                      {!isVoided && unallocatedToman > 0 && (
                        <Badge variant="outline">
                          {t("unallocatedPrepaymentBadge")}
                        </Badge>
                      )}
                      {payment.money_account_label && (
                        <span>{payment.money_account_label}</span>
                      )}
                      <span>{formatExpenseDate(payment.paid_at, locale)}</span>
                    </div>
                  </div>
                </Row>
              );
            })}
          </RowList>
        )}
      </AppListPage>

      <RecordFinancePaymentSheet
        open={recordOpen}
        onOpenChange={setRecordOpen}
        onRecorded={(id) => state.setOpenId(id)}
      />

      <FinancePaymentDetailSheet
        paymentId={state.openId}
        row={openRow}
        onClose={() => state.setOpenId(null)}
        onMissing={() => state.setOpenId(null)}
      />
    </>
  );
}
