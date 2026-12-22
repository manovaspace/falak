"use client";

import {
  Button,
  EmptyState,
  Field,
  FieldMessage,
  Row,
  RowList,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
  Skeleton,
} from "@manovaspace/ui";
import { useDelayedLoading } from "@manovaspace/ui/loading";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
import Icon from "../../../components/Icon";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { SKELETON_DELAY_MS } from "../../../components/loading/min-skeleton";
import NotAllowed from "../../../components/NotAllowed";
import { AppListPage } from "../../../components/page/AppListPage";
import ResponsiveSheet from "../../../components/Sheet";
import { ToneBadge } from "../../../components/ui";
import { useI18n } from "../../../lib/i18n";
import { singleField } from "../../../lib/list/filter-fields";
import { useCan } from "../../../shared/capabilities";
import { apiErrorMessageKey } from "../../../shared/errors";
import { formatDateTime } from "../../../shared/format-date";
import { useSiteOptions } from "../../org";
import { useAssetCounts, useOpenAssetCount } from "../api/counts";
import { countStatusLabelKey, countStatusTone } from "../model/assets";
import { CountDetailSheet } from "./CountDetailSheet";

export default function AssetCountsPage() {
  const { t, locale, localizeDigits } = useI18n();
  const can = useCan();
  const allowed = can("assets.read");
  const canManageAny = can("assets.counts.manage");
  const canReadSites = can("structure.sites.read");

  const searchParams = useSearchParams();
  const openParam = searchParams.get("open");
  const [siteFilter, setSiteFilter] = useState("");
  const [search, setSearch] = useState("");
  const [openModal, setOpenModal] = useState(false);
  const [selectedCountId, setSelectedCountId] = useState<string | null>(
    openParam,
  );

  useEffect(() => {
    if (openParam) setSelectedCountId(openParam);
  }, [openParam]);

  const sitesQuery = useSiteOptions(allowed && canReadSites);
  const countsQuery = useAssetCounts(siteFilter || undefined, allowed);

  const sites = sitesQuery.sites;
  const siteNames = useMemo(
    () => new Map(sites.map((s) => [s.id, s.name] as const)),
    [sites],
  );

  const items = useMemo(() => {
    const list = countsQuery.data ?? [];
    const q = search.trim().toLowerCase();
    if (!q) return list;
    return list.filter((cnt) => {
      const siteName = (
        siteNames.get(cnt.site_id) ?? cnt.site_id
      ).toLowerCase();
      return siteName.includes(q) || cnt.status.toLowerCase().includes(q);
    });
  }, [countsQuery.data, search, siteNames]);

  const loading = countsQuery.isPending;
  const showSkeleton = useDelayedLoading(loading, SKELETON_DELAY_MS);

  if (!allowed) return <NotAllowed />;

  const chips = siteFilter
    ? [
        {
          id: "site",
          label: `${t("assetsFilterSite")}: ${siteNames.get(siteFilter) ?? siteFilter}`,
          onRemove: () => setSiteFilter(""),
        },
      ]
    : [];

  return (
    <>
      <AppListPage
        aria-label={t("assetsCountsTitle")}
        lead={
          <div className="flex flex-wrap items-center justify-between gap-2">
            <Button asChild variant="outline" size="touch">
              <Link href="/assets">
                <Icon name="back" className="size-4 rtl:-scale-x-100" />
                <span>{t("assetsBackToList")}</span>
              </Link>
            </Button>
          </div>
        }
        search={{
          id: "asset-counts-search",
          placeholder: t("assetsCountsSearchPlaceholder").replace(
            "{count}",
            localizeDigits(String((countsQuery.data ?? []).length)),
          ),
          value: search,
          onValueChange: setSearch,
        }}
        addAction={
          canManageAny
            ? {
                label: t("assetsCountsNewAction"),
                icon: <Icon name="plus" className="size-5 shrink-0" />,
                onClick: () => setOpenModal(true),
              }
            : undefined
        }
        filters={
          sites.length > 0
            ? {
                chips,
                activeCount: chips.length,
                onClearChips: () => setSiteFilter(""),
                resultCount: items.length,
                sheet: {
                  fields: [
                    singleField<string>({
                      id: "site",
                      label: t("assetsFilterSite"),
                      options: [
                        { value: "", label: t("assetsCountsSiteFilterAll") },
                        ...sites.map((site) => ({
                          value: site.id,
                          label: site.name,
                        })),
                      ],
                      value: siteFilter,
                      allValue: "",
                      onChange: setSiteFilter,
                    }),
                  ],
                  onReset: () => setSiteFilter(""),
                  resetDisabled: chips.length === 0,
                },
              }
            : undefined
        }
      >
        {showSkeleton ? (
          <div className="space-y-3" aria-busy="true">
            <div className="flex h-16 w-full">
              <Skeleton className="w-full" />
            </div>
            <div className="flex h-16 w-full">
              <Skeleton className="w-full" />
            </div>
          </div>
        ) : countsQuery.isError ? (
          <InlineLoadError
            message={t("assetsCountsLoadError")}
            onRetry={() => void countsQuery.refetch()}
          />
        ) : loading ? null : items.length === 0 ? (
          <EmptyState
            icon={<Icon name="list" className="size-7" />}
            title={t("assetsCountsEmptyTitle")}
            description={t("assetsCountsEmptyHint")}
            action={
              canManageAny ? (
                <Button
                  type="button"
                  size="touch"
                  onClick={() => setOpenModal(true)}
                >
                  {t("assetsCountsNewAction")}
                </Button>
              ) : undefined
            }
          />
        ) : (
          <RowList variant="inset">
            {items.map((cnt) => (
              <Row
                key={cnt.id}
                onPress={() => setSelectedCountId(cnt.id)}
                trailing={
                  <ToneBadge tone={countStatusTone(cnt.status)}>
                    {t(countStatusLabelKey(cnt.status))}
                  </ToneBadge>
                }
              >
                <div className="flex min-h-11 min-w-0 flex-col justify-center gap-1 py-1.5 text-start">
                  <span className="font-semibold text-foreground">
                    {siteNames.get(cnt.site_id) ?? cnt.site_id}
                  </span>
                  <span className="text-xs text-muted-foreground">
                    {t("assetsCountsOpenedAt")}:{" "}
                    {formatDateTime(cnt.opened_at, locale)}
                    {cnt.closed_at
                      ? ` · ${t("assetsCountsClosedAt")}: ${formatDateTime(cnt.closed_at, locale)}`
                      : ""}
                  </span>
                </div>
              </Row>
            ))}
          </RowList>
        )}
      </AppListPage>

      {openModal && (
        <OpenCountSheet
          sites={sites.filter(
            (s) => s.active && can("assets.counts.manage", { siteId: s.id }),
          )}
          onClose={() => setOpenModal(false)}
          onOpened={(id) => {
            setOpenModal(false);
            setSelectedCountId(id);
          }}
        />
      )}

      <CountDetailSheet
        countId={selectedCountId}
        siteNames={siteNames}
        onClose={() => setSelectedCountId(null)}
      />
    </>
  );
}

function OpenCountSheet({
  sites,
  onClose,
  onOpened,
}: {
  sites: readonly { id: string; name: string }[];
  onClose: () => void;
  onOpened: (id: string) => void;
}) {
  const { t } = useI18n();
  const [siteId, setSiteId] = useState(
    sites.length === 1 ? (sites[0]?.id ?? "") : "",
  );
  const [attempted, setAttempted] = useState(false);
  const [saveError, setSaveError] = useState<string | null>(null);
  const openCount = useOpenAssetCount();

  const submit = () => {
    setAttempted(true);
    if (!siteId || openCount.isPending) return;
    setSaveError(null);
    openCount.mutate(siteId, {
      onSuccess: (created) => onOpened(created.id),
      onError: (err) => setSaveError(t(apiErrorMessageKey(err))),
    });
  };

  return (
    <ResponsiveSheet
      variant="bottom"
      title={t("assetsCountsOpenTitle")}
      onClose={onClose}
      footer={
        <>
          <Button
            type="button"
            variant="outline"
            size="touch"
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            size="touch"
            disabled={openCount.isPending}
            onClick={submit}
          >
            {t("assetsCountsNewAction")}
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        {saveError && (
          <p role="alert" className="m-0 text-sm text-destructive">
            {saveError}
          </p>
        )}
        <Field label={t("assetsFieldSite")} htmlFor="open-count-site" required>
          <Select value={siteId || undefined} onValueChange={setSiteId}>
            <SelectTrigger id="open-count-site">
              <SelectValue placeholder={t("assetsFieldSite")} />
            </SelectTrigger>
            <SelectContent>
              {sites.map((site) => (
                <SelectItem key={site.id} value={site.id}>
                  {site.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          {attempted && !siteId && (
            <FieldMessage variant="error">
              {t("assetsValidationRequired")}
            </FieldMessage>
          )}
        </Field>
      </div>
    </ResponsiveSheet>
  );
}
