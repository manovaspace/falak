"use client";

import {
  Button,
  EmptyState,
  InfiniteScrollTrigger,
  SegmentedControl,
} from "@manovaspace/ui";
import { useDelayedLoading } from "@manovaspace/ui/loading";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useMemo, useState } from "react";
import AttentionStrip from "../../components/AttentionStrip";
import Icon from "../../components/Icon";
import { SKELETON_DELAY_MS } from "../../components/loading/min-skeleton";
import NotAllowed from "../../components/NotAllowed";
import { AppListPage } from "../../components/page/AppListPage";
import { useI18n } from "../../lib/i18n";
import { useCan } from "../../shared/capabilities";
import { useAttention } from "../attention";
import { usePartyOptions } from "../finance";
import { useSiteOptions } from "../org";
import { AssetClassesSection } from "./AssetClassesSection";
import { AssetCreateSheet } from "./AssetCreateSheet";
import { AssetDraftsSection } from "./AssetDraftsSection";
import { type AssetListFilters, buildAssetFilters } from "./AssetFilters";
import { AssetRemindersSection } from "./AssetRemindersSection";
import { AssetRows } from "./AssetRows";
import { AssetScanSheet } from "./AssetScanSheet";
import { useAssetClasses, useAssetDrafts, useAssetsList } from "./api/assets";
import {
  type AssetsTab,
  parseAssetStatus,
  parseAssetsTab,
} from "./model/patch";

/** Main assets screen at `/assets`: asset list, drafts, classes, reminders, and QR scan. */
export default function AssetsPage() {
  const { t, localizeDigits } = useI18n();
  const can = useCan();
  const router = useRouter();
  const params = useSearchParams();

  const allowed = can("assets.read");
  const attention = useAttention("assets");
  const canWriteAny = can("assets.write");
  const canReadSites = can("structure.sites.read");
  const canReadParties = can("parties.read");

  const [tab, setTab] = useState<AssetsTab>(() =>
    parseAssetsTab(params.get("tab")),
  );
  const [search, setSearch] = useState("");
  const [filters, setFilters] = useState<AssetListFilters>(() => ({
    siteId: params.get("site") ?? "",
    classId: params.get("class") ?? "",
    status: parseAssetStatus(params.get("status")),
  }));
  const [createOpen, setCreateOpen] = useState(false);
  const [scanOpen, setScanOpen] = useState(false);

  const sitesQuery = useSiteOptions(allowed && canReadSites);
  const partiesQuery = usePartyOptions({ enabled: allowed && canReadParties });
  const classesQuery = useAssetClasses(false, allowed);
  const draftsQuery = useAssetDrafts(allowed);
  const assets = useAssetsList(
    {
      siteId: filters.siteId || undefined,
      classId: filters.classId || undefined,
      status: filters.status || undefined,
    },
    allowed && tab === "assets",
  );

  const classes = classesQuery.data ?? [];
  const sites = sitesQuery.sites;
  const classNames = useMemo(
    () => new Map(classes.map((c) => [c.id, c.name] as const)),
    [classes],
  );
  const siteNames = useMemo(
    () => new Map(sites.map((s) => [s.id, s.name] as const)),
    [sites],
  );

  const filteredItems = useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return assets.items;
    return assets.items.filter(
      (item) =>
        item.code.toLowerCase().includes(q) ||
        item.name.toLowerCase().includes(q) ||
        (item.serial ?? "").toLowerCase().includes(q) ||
        (item.brand ?? "").toLowerCase().includes(q) ||
        (item.location_label ?? "").toLowerCase().includes(q),
    );
  }, [assets.items, search]);

  const loading = assets.query.isPending;
  const showSkeleton = useDelayedLoading(loading, SKELETON_DELAY_MS);

  if (!allowed) return <NotAllowed />;

  const openDraftCount = (draftsQuery.data ?? []).filter(
    (d) => d.status === "open",
  ).length;
  const hasFilters = Boolean(
    filters.siteId || filters.classId || filters.status || search.trim(),
  );
  const resetFilters = () => {
    setSearch("");
    setFilters({ siteId: "", classId: "", status: "" });
  };

  const leadBar = (
    <div className="space-y-3">
      <AttentionStrip
        entries={attention.entries}
        loadFailed={attention.loadFailed}
        onRetry={attention.retry}
      />
      <div className="flex flex-wrap items-center justify-between gap-2">
        <SegmentedControl
          aria-label={t("assetsTabsLabel")}
          value={tab}
          onChange={(value) => setTab(value as AssetsTab)}
          options={[
            { value: "assets", label: t("assetsTabList") },
            {
              value: "drafts",
              label:
                openDraftCount > 0
                  ? `${t("assetsTabDrafts")} (${localizeDigits(String(openDraftCount))})`
                  : t("assetsTabDrafts"),
            },
            { value: "classes", label: t("assetsTabClasses") },
            { value: "reminders", label: t("assetsTabReminders") },
          ]}
        />
        <div className="flex flex-wrap items-center gap-2">
          <Button
            type="button"
            variant="outline"
            size="touch"
            onClick={() => setScanOpen(true)}
          >
            <Icon name="search" className="size-4" />
            <span>{t("assetsScanAction")}</span>
          </Button>
          <Button asChild variant="outline" size="touch">
            <Link href="/assets/counts">
              <Icon name="list" className="size-4" />
              <span>{t("assetsCountsLink")}</span>
            </Link>
          </Button>
        </div>
      </div>
    </div>
  );

  const emptyContent = (
    <EmptyState
      icon={<Icon name="box" className="size-7" />}
      title={hasFilters ? t("assetsNoMatch") : t("assetsEmptyTitle")}
      description={hasFilters ? undefined : t("assetsEmptyHint")}
      action={
        hasFilters ? (
          <Button
            type="button"
            variant="outline"
            size="touch"
            onClick={resetFilters}
          >
            {t("resetFilters")}
          </Button>
        ) : canWriteAny ? (
          <Button
            type="button"
            size="touch"
            onClick={() => setCreateOpen(true)}
          >
            {t("assetsNewAction")}
          </Button>
        ) : undefined
      }
    />
  );

  const isAssetsTab = tab === "assets";

  return (
    <>
      <AppListPage
        aria-label={t("assetsListTitle")}
        lead={leadBar}
        searchHidden={!isAssetsTab}
        search={{
          id: "assets-search",
          placeholder: t("assetsSearchPlaceholder").replace(
            "{count}",
            localizeDigits(String(assets.total)),
          ),
          value: search,
          onValueChange: setSearch,
        }}
        addAction={
          isAssetsTab && canWriteAny
            ? {
                label: t("assetsNewAction"),
                icon: <Icon name="plus" className="size-5 shrink-0" />,
                onClick: () => setCreateOpen(true),
              }
            : undefined
        }
        filters={
          isAssetsTab
            ? buildAssetFilters({
                filters,
                onChange: setFilters,
                sites,
                classes,
                t,
                resultCount: filteredItems.length,
              })
            : undefined
        }
        footer={
          isAssetsTab ? (
            <InfiniteScrollTrigger
              hasMore={assets.hasMore}
              loading={assets.query.isFetchingNextPage}
              failed={assets.query.isFetchNextPageError}
              onLoadMore={assets.loadMore}
              loadMoreLabel={t("paginationLoadMore")}
              loadingLabel={t("commonLoading")}
            />
          ) : undefined
        }
      >
        {tab === "assets" ? (
          <AssetRows
            items={filteredItems}
            classNames={classNames}
            siteNames={siteNames}
            onOpen={(id) => router.push(`/assets/${id}`)}
            state={{
              isLoading: showSkeleton,
              isError: assets.query.isError && assets.items.length === 0,
              isEmpty:
                !loading &&
                !showSkeleton &&
                !assets.query.isError &&
                filteredItems.length === 0,
              loadErrorMessage: t("assetsLoadError"),
              emptyMessage: t("assetsNoMatch"),
              emptyContent,
              onRetry: () => void assets.query.refetch(),
              retryLabel: t("retry"),
            }}
          />
        ) : tab === "drafts" ? (
          <AssetDraftsSection
            classes={classes}
            sites={sites}
            parties={partiesQuery.parties}
            onCompleted={(id) => router.push(`/assets/${id}`)}
          />
        ) : tab === "classes" ? (
          <AssetClassesSection />
        ) : (
          <AssetRemindersSection sites={sites} />
        )}
      </AppListPage>

      <AssetScanSheet
        open={scanOpen}
        onClose={() => setScanOpen(false)}
        onNavigate={(id) => {
          setScanOpen(false);
          router.push(`/assets/${id}`);
        }}
      />

      {createOpen && (
        <AssetCreateSheet
          open={createOpen}
          onClose={() => setCreateOpen(false)}
          onCreated={(id) => {
            setCreateOpen(false);
            router.push(`/assets/${id}`);
          }}
          classes={classes}
          sites={sites}
          parties={partiesQuery.parties}
        />
      )}
    </>
  );
}
