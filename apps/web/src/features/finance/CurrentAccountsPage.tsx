"use client";

import type { CurrentAccountDirection } from "@falak/core/api/generated";
import { Badge, Button, EmptyState, Row, RowList } from "@manovaspace/ui";
import { useMinimumVisible } from "@manovaspace/ui/loading";
import { useQueryClient } from "@tanstack/react-query";
import { useSearchParams } from "next/navigation";
import {
  type ReactNode,
  useCallback,
  useEffect,
  useMemo,
  useState,
} from "react";
import { InlineLoadError } from "../../components/InlineLoadError";
import { MIN_SKELETON_MS } from "../../components/loading/min-skeleton";
import NotAllowed from "../../components/NotAllowed";
import { PriceValue } from "../../components/PriceValue";
import {
  AppListPage,
  type AppListPageFilters,
} from "../../components/page/AppListPage";
import { usePermissions } from "../../lib/auth";
import {
  type CurrentAccountDirectionFilter,
  currentAccountDetailQueryOptions,
  useCurrentAccounts,
} from "../../lib/data/current-accounts";
import { useI18n } from "../../lib/i18n";
import { replaceListSearch } from "../../lib/list";
import { singleField } from "../../lib/list/filter-fields";
import {
  CURRENT_ACCOUNT_DIRECTIONS,
  canReadCurrentAccounts,
  currentAccountBalanceToman,
  currentAccountDirectionLabelKey,
} from "../../lib/party-rules";
import { CurrentAccountDetailSheet } from "./CurrentAccountDetailSheet";
import { PartyRowsSkeleton } from "./PartyRows";
import { usePartyListState } from "./use-party-list-state";

function directionFromParam(
  value: string | null,
): CurrentAccountDirectionFilter {
  return value === "business_owes" ||
    value === "party_owes" ||
    value === "settled"
    ? value
    : "all";
}

function directionBadgeVariant(
  direction: CurrentAccountDirection,
): "default" | "secondary" | "destructive" {
  if (direction === "business_owes") return "destructive";
  if (direction === "party_owes") return "default";
  return "secondary";
}

/**
 * Per-person derived current accounts directory: read-only balances derived from
 * entries and personal-account movements.
 */
export default function CurrentAccountsPage() {
  const { t, locale } = useI18n();
  const permissions = usePermissions();
  const canRead = canReadCurrentAccounts(permissions);
  const queryClient = useQueryClient();
  const searchParams = useSearchParams();
  const state = usePartyListState();
  const { setOpenId } = state;

  const [direction, setDirection] = useState<CurrentAccountDirectionFilter>(
    () => directionFromParam(searchParams.get("direction")),
  );

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    if (direction === "all") params.delete("direction");
    else params.set("direction", direction);
    replaceListSearch(params);
  }, [direction]);

  const list = useCurrentAccounts({
    ...(state.q ? { q: state.q } : {}),
    ...(direction !== "all" ? { direction } : {}),
  });

  const rows = useMemo(() => list.data?.items ?? [], [list.data?.items]);
  const loading = list.isPending;
  const showSkeleton = useMinimumVisible(loading, MIN_SKELETON_MS) || loading;
  const openRow = rows.find((item) => item.party_id === state.openId);

  const prefetch = useCallback(
    (partyId: string) => {
      void queryClient.prefetchQuery(currentAccountDetailQueryOptions(partyId));
    },
    [queryClient],
  );

  if (!canRead) return <NotAllowed />;

  const clearAll = () => {
    state.clearFilters();
    setDirection("all");
  };

  const hasFilters = state.hasFilters || direction !== "all";

  const chips: AppListPageFilters["chips"] = [];
  if (direction !== "all") {
    chips.push({
      id: "direction",
      label: t(currentAccountDirectionLabelKey(direction)),
      onRemove: () => setDirection("all"),
    });
  }

  const filterFields = [
    singleField<CurrentAccountDirectionFilter>({
      id: "direction",
      label: t("status"),
      options: [
        { value: "all", label: t("currentAccountAllDirections") },
        ...CURRENT_ACCOUNT_DIRECTIONS.map((item) => ({
          value: item,
          label: t(currentAccountDirectionLabelKey(item)),
        })),
      ],
      value: direction,
      allValue: "all",
      onChange: setDirection,
    }),
  ];

  let body: ReactNode;
  if (showSkeleton) {
    body = <PartyRowsSkeleton rows={5} />;
  } else if (list.isError) {
    body = (
      <InlineLoadError
        message={t("partyLoadFailed")}
        onRetry={() => void list.refetch()}
      />
    );
  } else if (rows.length === 0) {
    body = !hasFilters ? (
      <EmptyState
        title={t("currentAccountsEmpty")}
        description={t("currentAccountsSubtitle")}
      />
    ) : (
      <EmptyState
        title={t("currentAccountsNoMatch")}
        action={
          <Button
            type="button"
            variant="outline"
            size="touch"
            onClick={clearAll}
          >
            {t("clearAllFilters")}
          </Button>
        }
      />
    );
  } else {
    body = (
      <RowList variant="flush">
        {rows.map((row) => (
          <Row
            key={row.party_id}
            data-row-id={row.party_id}
            chevron
            onPress={() => setOpenId(row.party_id)}
            onPointerEnter={(event) => {
              if (event.pointerType === "mouse") prefetch(row.party_id);
            }}
            onPointerDown={() => prefetch(row.party_id)}
          >
            <div className="flex w-full min-w-0 items-center justify-between gap-3 py-3 text-start">
              <div className="flex min-w-0 flex-col gap-1">
                <span className="min-w-0 break-words text-sm font-semibold text-foreground">
                  {row.display_name}
                </span>
                <span className="text-xs text-muted-foreground">
                  {t(currentAccountDirectionLabelKey(row.direction))}
                </span>
              </div>
              <div className="flex shrink-0 items-center gap-2">
                <Badge variant={directionBadgeVariant(row.direction)}>
                  <span className="tabular-nums">
                    <PriceValue
                      amount={currentAccountBalanceToman(
                        row.balance_minor_units,
                      )}
                      locale={locale}
                    />{" "}
                    {t("toman")}
                  </span>
                </Badge>
              </div>
            </div>
          </Row>
        ))}
      </RowList>
    );
  }

  return (
    <>
      <AppListPage
        aria-label={t("currentAccountsTitle")}
        search={{
          id: "current-accounts-search",
          placeholder: t("currentAccountsSearchPlaceholder"),
          value: state.searchInput,
          onValueChange: state.setSearchInput,
        }}
        filters={{
          activeCount: direction === "all" ? 0 : 1,
          chips,
          resultCount: rows.length,
          onClearChips: clearAll,
          sheet: {
            fields: filterFields,
            onReset: clearAll,
            resetDisabled: !hasFilters,
          },
        }}
      >
        {body}
      </AppListPage>

      <CurrentAccountDetailSheet
        partyId={state.openId}
        row={openRow}
        onClose={() => setOpenId(null)}
        onMissing={() => setOpenId(null)}
      />
    </>
  );
}
