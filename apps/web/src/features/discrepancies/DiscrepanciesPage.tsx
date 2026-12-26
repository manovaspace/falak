"use client";

import { Button, EmptyState } from "@manovaspace/ui";
import { useDelayedLoading } from "@manovaspace/ui/loading";
import Icon from "../../components/Icon";
import { InlineLoadError } from "../../components/InlineLoadError";
import { SKELETON_DELAY_MS } from "../../components/loading/min-skeleton";
import NotAllowed from "../../components/NotAllowed";
import { AppListPage } from "../../components/page/AppListPage";
import { useI18n } from "../../lib/i18n";
import { useCan } from "../../shared/capabilities";
import { useSiteOptions } from "../org";
import {
  useDiscrepancyPages,
  useDiscrepancySummary,
} from "./api/discrepancies";
import { DiscrepancyDetailSheet } from "./DiscrepancyDetailSheet";
import { buildInboxFilters } from "./DiscrepancyFilters";
import { DiscrepancyRowsList } from "./DiscrepancyRows";
import {
  buildInboxSearchParams,
  businessToday,
  type InboxState,
  inboxSorts,
} from "./model/inbox-query";
import type { DiscrepancyModule } from "./model/kinds";
import { pageQueries, uniqueById } from "./model/paging";
import { useInboxState } from "./use-inbox-state";

const sortLabelKeys = {
  oldest: "discrepancySortOldest",
  newest: "discrepancySortNewest",
  due_asc: "discrepancySortDueAsc",
  difference_desc: "discrepancySortDifferenceDesc",
} as const;

/** The discrepancy inbox: list, filters, search and the detail sheet. */
export default function DiscrepanciesPage({
  lockedModule,
}: {
  lockedModule?: DiscrepancyModule;
} = {}) {
  const { t, localizeDigits } = useI18n();
  const can = useCan();
  const {
    state,
    pageCount,
    showMore,
    searchDraft,
    setSearchDraft,
    assigneeDraft,
    setAssigneeDraft,
    openRecord,
    update,
    resetAll,
  } = useInboxState(lockedModule);
  const sitesQuery = useSiteOptions(can("structure.sites.read"));
  const summary = useDiscrepancySummary();
  // One query per loaded page. Invalidation after a write refetches all of them.
  const pages = useDiscrepancyPages(pageQueries(state, pageCount));
  const firstPage = pages[0];
  const firstData = firstPage?.data;

  const rows = uniqueById(pages.flatMap((page) => page.data?.items ?? []));
  const total = firstData?.total ?? 0;
  const hasMore = rows.length < total;
  const queueIds = rows.map((row) => row.id);
  const fetching = pages.some((page) => page.isFetching);
  const anyError = pages.some((page) => page.isError);

  const loading = Boolean(firstPage?.isPending) && rows.length === 0;
  const showSkeleton = useDelayedLoading(loading, SKELETON_DELAY_MS);
  // Every hook runs above this line; the permission gate comes after them.
  if (!can("discrepancies.read")) return <NotAllowed />;

  const retry = () => {
    for (const page of pages) if (page.isError) void page.refetch();
  };
  const failed = anyError && rows.length === 0;
  const empty =
    !loading && !failed && firstData !== undefined && rows.length === 0;
  const filtered =
    buildInboxSearchParams({
      ...state,
      ...(lockedModule ? { module: null } : {}),
      open: null,
    }).toString() !== "";

  const sites = sitesQuery.sites;
  const openSiteIds = (summary.data?.by_site ?? []).flatMap((row) =>
    row.site_id ? [row.site_id] : [],
  );
  const siteIds = [
    ...new Set([
      ...openSiteIds,
      ...(state.status !== "open" ? sites.map((site) => site.id) : []),
      ...(state.siteId ? [state.siteId] : []),
    ]),
  ];
  const multiSite = siteIds.length > 1;
  const siteName = (id: string | null | undefined): string | null =>
    sites.find((site) => site.id === id)?.name ?? null;

  const moduleNames = [
    ...new Set([
      ...(summary.data?.by_module.map((row) => row.module) ?? []),
      ...(state.module ? [state.module] : []),
    ]),
  ];

  const { fields, chips } = buildInboxFilters({
    state,
    t,
    localizeDigits,
    siteIds,
    siteName,
    moduleNames,
    multiSite,
    assigneeDraft,
    setAssigneeDraft,
    update,
    lockedModule,
  });

  const today = businessToday();
  const count = firstData?.total ?? summary.data?.total_open ?? 0;

  const renderBody = () => {
    if (failed) {
      return (
        <InlineLoadError message={t("discrepancyLoadFailed")} onRetry={retry} />
      );
    }
    if (empty) {
      return filtered ? (
        <EmptyState
          icon={<Icon name="list" className="size-7" />}
          title={t("discrepancyNoMatch")}
          action={
            <Button
              type="button"
              variant="outline"
              size="touch"
              onClick={resetAll}
            >
              {t("resetFilters")}
            </Button>
          }
        />
      ) : (
        <EmptyState
          icon={<Icon name="list" className="size-7" />}
          title={t("discrepancyEmptyTitle")}
          description={t("discrepancyEmptyHint")}
        />
      );
    }
    return (
      <>
        <DiscrepancyRowsList
          rows={rows}
          showSite={multiSite}
          siteName={siteName}
          today={today}
          selectedId={state.open}
          loading={showSkeleton}
          onOpen={openRecord}
        />
        {rows.length > 0 && anyError && (
          <InlineLoadError
            message={t("discrepancyLoadFailed")}
            onRetry={retry}
          />
        )}
        {hasMore && (
          <Button
            type="button"
            variant="outline"
            className="mt-3 w-full"
            disabled={fetching}
            onClick={showMore}
          >
            {t("paginationLoadMore")}
          </Button>
        )}
      </>
    );
  };

  return (
    <>
      <AppListPage
        aria-label={t("discrepancyTitle")}
        search={{
          id: "discrepancies-search",
          placeholder: t("discrepancySearchPlaceholder").replace(
            "{n}",
            localizeDigits(String(count)),
          ),
          value: searchDraft,
          onValueChange: setSearchDraft,
        }}
        sort={{
          options: inboxSorts.map((sort) => ({
            value: sort,
            label: t(sortLabelKeys[sort]),
          })),
          value: state.sort,
          onValueChange: (sort) => update({ sort: sort as InboxState["sort"] }),
        }}
        filters={{
          activeCount: chips.length,
          chips,
          resultCount: firstData ? total : undefined,
          onClearChips: resetAll,
          sheet: {
            fields,
            onReset: resetAll,
            resetDisabled: chips.length === 0 && state.q === "",
          },
        }}
      >
        {renderBody()}
      </AppListPage>

      <DiscrepancyDetailSheet
        id={state.open}
        queueIds={queueIds}
        onOpen={openRecord}
        onClose={() => update({ open: null })}
      />
    </>
  );
}
