"use client";

import {
  Button,
  RowList,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useCallback, useMemo, useState } from "react";
import AdaptiveEntityTable from "../../components/AdaptiveEntityTable";
import AttentionStrip from "../../components/AttentionStrip";
import Icon from "../../components/Icon";
import { InlineLoadError } from "../../components/InlineLoadError";
import { AppListPage } from "../../components/page/AppListPage";
import { useI18n } from "../../lib/i18n";
import { useDebouncedValue } from "../../lib/use-debounced-value";
import { useCan } from "../../shared/capabilities";
import { useAttention } from "../attention";
import { useDayCloseList, useSalesSites } from "./api/day-closes";
import { useDayCloseListControls } from "./DayCloseListControls";
import { DayCloseMobileRow, DayCloseTableRow } from "./DayCloseRow";
import DayCloseSheet from "./DayCloseSheet";
import {
  type DayCloseUrlState,
  dayCloseSearchFromState,
  dayCloseStateFromSearch,
} from "./day-close-url";
import { TipsSheet } from "./tips/TipsSheet";

/** Day closes of the sites the caller may read: list, filters and the full sheet. */
export default function DayClosesPage() {
  const { t } = useI18n();
  const can = useCan();
  const router = useRouter();
  const pathname = usePathname();
  const searchParams = useSearchParams();
  const urlState = dayCloseStateFromSearch(searchParams);
  const attention = useAttention("sales");
  const canRead = can("sales.day_close.read");
  const canWrite = can("sales.day_close.write");
  const canPayTips = can("sales.tips.payout");
  const canListSites = can("structure.sites.read");

  const setState = useCallback(
    (next: DayCloseUrlState) => {
      router.replace(`${pathname}${dayCloseSearchFromState(next)}`, {
        scroll: false,
      });
    },
    [pathname, router],
  );

  // The search field types freely; the URL and the server get the settled value.
  const [searchInput, setSearchInput] = useState(urlState.search);
  const settledSearch = useDebouncedValue(searchInput, 300);
  const filters = useMemo(
    () => ({
      siteId: urlState.siteId,
      from: urlState.from,
      to: urlState.to,
      status: urlState.status,
      search: settledSearch,
    }),
    [
      urlState.siteId,
      urlState.from,
      urlState.to,
      urlState.status,
      settledSearch,
    ],
  );
  const list = useDayCloseList(filters);
  const rows = useMemo(
    () => list.data?.pages.flatMap((page) => page.items) ?? [],
    [list.data],
  );
  const total = list.data?.pages[0]?.total ?? null;

  const sitesQuery = useSalesSites(canListSites);
  const sites = useMemo(
    () =>
      (sitesQuery.data ?? []).map((site) => ({
        id: site.id,
        name: site.name,
        active: site.active,
      })),
    [sitesQuery.data],
  );
  const siteNames = useMemo(
    () => new Map(sites.map((site) => [site.id, site.name])),
    [sites],
  );
  const showSiteFilter = canListSites && sites.length > 1;

  const controls = useDayCloseListControls({
    state: urlState,
    setState,
    search: searchInput,
    setSearch: setSearchInput,
    sites,
    showSiteFilter,
    total,
  });

  const [creating, setCreating] = useState(false);
  const [tipsOpen, setTipsOpen] = useState(false);
  const openId = urlState.open;
  const openRecord = useCallback(
    (id: string) => setState({ ...urlState, open: id }),
    [setState, urlState],
  );
  // A saved new day close becomes an open record, so the sheet reloads it by id.
  const openCreated = useCallback(
    (id: string) => {
      setCreating(false);
      setState({ ...urlState, open: id });
    },
    [setState, urlState],
  );
  const closeRecord = useCallback(() => {
    setCreating(false);
    setState({ ...urlState, open: "" });
  }, [setState, urlState]);

  const loadFailed = list.isError && rows.length === 0;
  const hasFilter =
    urlState.siteId !== "" ||
    urlState.status !== "" ||
    urlState.from !== "" ||
    urlState.to !== "" ||
    settledSearch.trim() !== "";
  const state = {
    isLoading: list.isPending && rows.length === 0,
    isError: loadFailed,
    isEmpty: !list.isPending && !loadFailed && rows.length === 0,
    loadErrorMessage: t("dayCloseLoadFailed"),
    emptyMessage: hasFilter ? t("dayCloseNoMatch") : t("dayCloseEmptyTitle"),
  };

  return (
    <>
      <AppListPage
        aria-label={t("salesDayClosesTitle")}
        lead={
          <div className="flex flex-col gap-2">
            <AttentionStrip
              entries={attention.entries}
              loadFailed={attention.loadFailed}
              onRetry={attention.retry}
            />
            {canPayTips && (
              <div className="flex justify-end">
                <Button
                  type="button"
                  size="touch"
                  variant="outline"
                  onClick={() => setTipsOpen(true)}
                >
                  <Icon name="wallet" className="size-4 shrink-0" />
                  {t("tipsOpenButton")}
                </Button>
              </div>
            )}
          </div>
        }
        addAction={
          canWrite
            ? {
                label: t("dayCloseNew"),
                icon: <Icon name="plus" className="size-5 shrink-0" />,
                onClick: () => setCreating(true),
              }
            : undefined
        }
        {...controls}
      >
        {loadFailed && (
          <InlineLoadError
            message={t("dayCloseLoadFailed")}
            onRetry={() => void list.refetch()}
          />
        )}
        {!loadFailed && (
          <AdaptiveEntityTable
            colSpan={5}
            state={state}
            header={
              <TableHeader>
                <TableRow>
                  <TableHead>{t("dayCloseColumnDate")}</TableHead>
                  <TableHead>{t("dayCloseColumnSite")}</TableHead>
                  <TableHead>{t("status")}</TableHead>
                  <TableHead>{t("dayCloseColumnTotal")}</TableHead>
                  <TableHead>{t("dayCloseColumnOverShort")}</TableHead>
                </TableRow>
              </TableHeader>
            }
            mobile={
              <RowList variant="flush">
                {rows.map((dayClose) => (
                  <DayCloseMobileRow
                    key={dayClose.id}
                    dayClose={dayClose}
                    siteName={siteNames.get(dayClose.site_id) ?? ""}
                    onOpen={openRecord}
                  />
                ))}
              </RowList>
            }
          >
            {rows.map((dayClose) => (
              <DayCloseTableRow
                key={dayClose.id}
                dayClose={dayClose}
                siteName={siteNames.get(dayClose.site_id) ?? ""}
                onOpen={openRecord}
              />
            ))}
          </AdaptiveEntityTable>
        )}
        {list.hasNextPage && (
          <div className="flex justify-center pt-4">
            <Button
              type="button"
              variant="secondary"
              size="touch"
              disabled={list.isFetchingNextPage}
              onClick={() => void list.fetchNextPage()}
            >
              {t("showMore")}
            </Button>
          </div>
        )}
      </AppListPage>

      {(creating || openId !== "") && canRead && (
        <DayCloseSheet
          key={creating ? "new" : openId}
          dayCloseId={creating ? null : openId}
          onCreated={openCreated}
          onClose={closeRecord}
        />
      )}

      {canPayTips && (
        <TipsSheet
          open={tipsOpen}
          onClose={() => setTipsOpen(false)}
          sites={sites}
          defaultSiteId={urlState.siteId}
        />
      )}
    </>
  );
}
