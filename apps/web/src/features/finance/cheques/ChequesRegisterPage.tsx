"use client";

import type { Cheque, ChequeDirection } from "@falak/core/api/generated";
import {
  Button,
  EmptyState,
  InfiniteScrollTrigger,
  SegmentedControl,
} from "@manovaspace/ui";
import { useDelayedLoading } from "@manovaspace/ui/loading";
import { useSearchParams } from "next/navigation";
import { useState } from "react";
import Icon from "../../../components/Icon";
import { SKELETON_DELAY_MS } from "../../../components/loading/min-skeleton";
import NotAllowed from "../../../components/NotAllowed";
import { AppListPage } from "../../../components/page/AppListPage";
import { useI18n } from "../../../lib/i18n";
import { useSheetUrlParam } from "../../../lib/list";
import { useCan } from "../../../shared/capabilities";
import { useMoneyAccounts } from "../api/money-accounts";
import { useChequeRegister } from "./api/cheques";
import { ChequeCreateSheet } from "./ChequeCreateSheet";
import { ChequeDetailSheet } from "./ChequeDetailSheet";
import { ChequeEditDialog } from "./ChequeEditDialog";
import { buildChequeFilters } from "./ChequeFilters";
import { ChequeRows } from "./ChequeRows";
import { ChequeSectionNav } from "./ChequeSectionNav";
import { ChequeTransitionDialog } from "./ChequeTransitionDialog";
import {
  activeFilterCount,
  clearFilters,
  DEFAULT_FILTERS,
  type RegisterFilters,
  switchDirection,
} from "./model/register-query";

/** The cheque register at `/finance/cheques`: a payable or receivable switch, filters and the sheet. */
export default function ChequesRegisterPage() {
  const { t, locale } = useI18n();
  const can = useCan();
  const params = useSearchParams();
  const [filters, setFilters] = useState<RegisterFilters>(() => ({
    ...DEFAULT_FILTERS,
    bookId: params.get("book"),
    search: params.get("q") ?? "",
  }));
  const [openId, setOpenId] = useSheetUrlParam("open");
  const [createOpen, setCreateOpen] = useState(false);
  const [replaceTarget, setReplaceTarget] = useState<Cheque | null>(null);
  const [editTarget, setEditTarget] = useState<Cheque | null>(null);
  const [transitionTarget, setTransitionTarget] = useState<{
    kind: string;
    cheque: Cheque;
  } | null>(null);
  // Queries wait for the page gate, so a reader without access sends no cheque request.
  const allowed = can("finance.cheques.read");
  const register = useChequeRegister(filters, allowed);
  const accounts = useMoneyAccounts({ enabled: allowed });

  const items = register.items;
  const loading = register.query.isPending;
  const showSkeleton = useDelayedLoading(loading, SKELETON_DELAY_MS);
  const failed = register.query.isError && items.length === 0;
  const filtered = activeFilterCount(filters) > 0;
  // Every hook runs above this line; the page gate comes after them.
  if (!allowed) return <NotAllowed />;

  const canCreate = filters.direction === "received";
  const resetFilters = () => setFilters((prev) => clearFilters(prev));

  const emptyContent = (
    <EmptyState
      icon={<Icon name="receipt" className="size-7" />}
      title={
        filtered
          ? t("chequesNoMatch")
          : t(
              filters.direction === "received"
                ? "chequesEmptyReceived"
                : "chequesEmptyIssued",
            )
      }
      action={
        filtered ? (
          <Button type="button" variant="outline" onClick={resetFilters}>
            {t("resetFilters")}
          </Button>
        ) : canCreate ? (
          <Button type="button" onClick={() => setCreateOpen(true)}>
            {t("chequesNewReceived")}
          </Button>
        ) : undefined
      }
    />
  );

  return (
    <>
      <AppListPage
        aria-label={t("chequesTitle")}
        search={{
          id: "cheques-search",
          placeholder: t("chequesSearchPlaceholder"),
          value: filters.search,
          onValueChange: (search) =>
            setFilters((prev) => ({ ...prev, search })),
        }}
        lead={
          <div className="flex flex-wrap items-center justify-between gap-2">
            <SegmentedControl
              size="lg"
              aria-label={t("chequesTabsLabel")}
              value={filters.direction}
              onChange={(value) =>
                setFilters((prev) =>
                  switchDirection(prev, value as ChequeDirection),
                )
              }
              options={[
                { value: "issued", label: t("chequesTabIssued") },
                { value: "received", label: t("chequesTabReceived") },
              ]}
            />
            <ChequeSectionNav active="register" />
          </div>
        }
        addAction={
          canCreate
            ? {
                label: t("chequesNewReceived"),
                icon: <Icon name="plus" className="size-5 shrink-0" />,
                onClick: () => setCreateOpen(true),
              }
            : undefined
        }
        filters={buildChequeFilters({
          filters,
          setFilters,
          accounts: accounts.data ?? [],
          t,
          locale,
          resultCount: items.length,
        })}
        footer={
          <InfiniteScrollTrigger
            hasMore={register.hasMore}
            loading={register.query.isFetchingNextPage}
            failed={register.query.isFetchNextPageError}
            onLoadMore={register.loadMore}
            loadMoreLabel={t("chequesShowMore")}
            loadingLabel={t("commonLoading")}
          />
        }
      >
        <ChequeRows
          items={items}
          selectedId={openId}
          onOpen={setOpenId}
          state={{
            isLoading: showSkeleton,
            isError: failed,
            isEmpty: !loading && !showSkeleton && !failed && items.length === 0,
            loadErrorMessage: t("chequesLoadError"),
            emptyMessage: t("chequesNoMatch"),
            emptyContent,
            onRetry: () => void register.query.refetch(),
            retryLabel: t("retry"),
          }}
        />
      </AppListPage>
      <ChequeDetailSheet
        chequeId={openId}
        onClose={() => setOpenId(null)}
        onAction={(kind, cheque) => {
          if (kind === "replace") {
            setReplaceTarget(cheque);
          } else if (kind === "edit") {
            setEditTarget(cheque);
          } else {
            setTransitionTarget({ kind, cheque });
          }
        }}
      />
      <ChequeEditDialog
        cheque={editTarget}
        onClose={() => setEditTarget(null)}
      />
      <ChequeTransitionDialog
        cheque={transitionTarget?.cheque ?? null}
        kind={transitionTarget?.kind ?? null}
        onClose={() => setTransitionTarget(null)}
      />
      {(createOpen || replaceTarget) && (
        <ChequeCreateSheet
          replacesCheque={replaceTarget}
          onClose={() => {
            setCreateOpen(false);
            setReplaceTarget(null);
          }}
          onCreated={(id) => {
            setCreateOpen(false);
            setReplaceTarget(null);
            setOpenId(id);
          }}
        />
      )}
    </>
  );
}
