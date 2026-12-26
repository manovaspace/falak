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
import { useCallback, useEffect, useRef, useState } from "react";
import Icon from "../../../components/Icon";
import { SKELETON_DELAY_MS } from "../../../components/loading/min-skeleton";
import NotAllowed from "../../../components/NotAllowed";
import { AppListPage } from "../../../components/page/AppListPage";
import { useI18n } from "../../../lib/i18n";
import { replaceListSearch, useSheetUrlParam } from "../../../lib/list";
import { useCan } from "../../../shared/capabilities";
import { useMoneyAccounts } from "../api/money-accounts";
import { TRANSACTION_SEARCH_DEBOUNCE_MS } from "../model/transaction-list";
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
  type RegisterFilters,
  registerFiltersFromSearch,
  registerFiltersToSearch,
  switchDirection,
} from "./model/register-query";

function readWindowOpenParam(): string | null {
  if (typeof window === "undefined") return null;
  return (
    new URLSearchParams(window.location.search).get("open")?.trim() || null
  );
}

function pushRegisterSearch(params: URLSearchParams): void {
  if (typeof window === "undefined") return;
  try {
    const url = new URL(window.location.href);
    url.search = params.toString();
    const current = window.history.state;
    const nextState =
      current && typeof current === "object" && !Array.isArray(current)
        ? { ...(current as Record<string, unknown>) }
        : {};
    delete nextState.__falakSheetParam;
    window.history.pushState(nextState, "", url);
  } catch {
    // Sandboxed iframes and locked-down browsers can reject history writes.
  }
}

/** The cheque register at `/finance/cheques`: section nav, URL-synced payable/receivable tab, filters and detail sheet. */
export default function ChequesRegisterPage() {
  const { t, locale, localizeDigits } = useI18n();
  const can = useCan();
  const params = useSearchParams();
  const searchKey = params.toString();
  const [filters, setFilters] = useState<RegisterFilters>(() =>
    registerFiltersFromSearch(searchKey),
  );
  const [searchInput, setSearchInput] = useState(filters.search);
  const filtersRef = useRef(filters);
  const prevSearchKeyRef = useRef(searchKey);
  filtersRef.current = filters;

  // Keep state aligned with Next.js soft navigation (e.g. reminders or section nav links).
  useEffect(() => {
    if (prevSearchKeyRef.current === searchKey) return;
    prevSearchKeyRef.current = searchKey;
    const parsed = registerFiltersFromSearch(searchKey);
    const current = filtersRef.current;
    if (
      registerFiltersToSearch(parsed).toString() ===
      registerFiltersToSearch(current).toString()
    ) {
      return;
    }
    setFilters(parsed);
    setSearchInput(parsed.search);
  }, [searchKey]);

  // Keep tab and filters aligned with browser Back/Forward.
  useEffect(() => {
    const onPopState = () => {
      const parsed = registerFiltersFromSearch(window.location.search);
      setFilters(parsed);
      setSearchInput(parsed.search);
    };
    window.addEventListener("popstate", onPopState);
    return () => window.removeEventListener("popstate", onPopState);
  }, []);

  const applyFilters = useCallback((next: RegisterFilters) => {
    filtersRef.current = next;
    setFilters(next);
    replaceListSearch(registerFiltersToSearch(next, readWindowOpenParam()));
  }, []);

  const switchTab = useCallback((direction: ChequeDirection) => {
    const next = switchDirection(filtersRef.current, direction);
    if (next === filtersRef.current) return;
    filtersRef.current = next;
    setFilters(next);
    pushRegisterSearch(registerFiltersToSearch(next, readWindowOpenParam()));
  }, []);

  // Wait for a pause in typing before updating the URL and querying the server.
  useEffect(() => {
    const trimmed = searchInput.trim();
    const timer = setTimeout(() => {
      const current = filtersRef.current;
      if (current.search === trimmed) return;
      applyFilters({ ...current, search: trimmed });
    }, TRANSACTION_SEARCH_DEBOUNCE_MS);
    return () => clearTimeout(timer);
  }, [searchInput, applyFilters]);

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
  const canWrite = can("finance.cheques.write");
  const canReadAccounts = can("finance.accounts.read");
  const register = useChequeRegister(filters, allowed);
  const accounts = useMoneyAccounts({ enabled: allowed && canReadAccounts });

  const items = register.items;
  const loading = register.query.isPending;
  const showSkeleton = useDelayedLoading(loading, SKELETON_DELAY_MS);
  const failed = register.query.isError && items.length === 0;
  const filtered = activeFilterCount(filters) > 0;
  // Every hook runs above this line; the page gate comes after them.
  if (!allowed) return <NotAllowed />;

  const canCreate = canWrite && filters.direction === "received";
  const resetFilters = () => {
    setSearchInput("");
    applyFilters(clearFilters(filtersRef.current));
  };
  const handleFilterChange = (next: RegisterFilters) => {
    if (next.search !== filtersRef.current.search) {
      setSearchInput(next.search);
    }
    applyFilters(next);
  };

  const searchPlaceholder = loading
    ? t("chequesSearchPlaceholder")
    : t("chequesSearchPlaceholderCount").replace(
        "{count}",
        localizeDigits(String(register.total)),
      );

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
          placeholder: searchPlaceholder,
          value: searchInput,
          onValueChange: setSearchInput,
        }}
        lead={
          <div className="flex flex-col gap-3">
            <ChequeSectionNav active="register" />
            <SegmentedControl
              size="md"
              className="w-full sm:w-auto sm:self-start"
              aria-label={t("chequesTabsLabel")}
              value={filters.direction}
              onChange={(value) => switchTab(value as ChequeDirection)}
              options={[
                { value: "issued", label: t("chequesTabIssued") },
                { value: "received", label: t("chequesTabReceived") },
              ]}
            />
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
          setFilters: handleFilterChange,
          accounts: accounts.data ?? [],
          showAccountFilter: canReadAccounts,
          t,
          locale,
          resultCount: loading ? undefined : register.total,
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
