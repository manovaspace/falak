"use client";

import { Button, Skeleton } from "@manovaspace/ui";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { InlineLoadError } from "../../components/InlineLoadError";
import NotAllowed from "../../components/NotAllowed";
import { BackButton, ToneBadge } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import { useShellTitle } from "../../lib/shell-title";
import { useCan } from "../../shared/capabilities";
import { isNotFound } from "../../shared/errors";
import { usePartyOptions } from "../finance";
import { useSiteOptions } from "../org";
import { AssetMoveSheet, AssetStatusSheet } from "./AssetActionSheets";
import { AssetIdentityCard } from "./AssetDetailSections";
import { AssetEditSheet } from "./AssetEditSheet";
import { AssetHistoryCard, AssetLinksCard } from "./AssetHistorySections";
import {
  useAsset,
  useAssetClasses,
  useAssetEvents,
  useAssetLinks,
  useAssetRevisions,
} from "./api/assets";
import {
  allowedNextStatuses,
  assetStatusLabelKey,
  assetStatusTone,
} from "./model/assets";

export default function AssetDetailPage({ id }: { id: string }) {
  const { t } = useI18n();
  const can = useCan();
  const router = useRouter();
  const allowed = can("assets.read");

  const assetQuery = useAsset(id, allowed);
  const asset = assetQuery.data;
  useShellTitle(
    asset ? `${asset.code} · ${asset.name}` : t("assetsDetailTitle"),
  );

  const canHistory = asset
    ? can("assets.history.read", { siteId: asset.site_id })
    : false;

  const classesQuery = useAssetClasses(true, allowed);
  const sitesQuery = useSiteOptions(allowed && can("structure.sites.read"));
  const partiesQuery = usePartyOptions({
    enabled: allowed && can("parties.read"),
  });
  const linksQuery = useAssetLinks(id, allowed && Boolean(asset));
  const eventsQuery = useAssetEvents(id, allowed && canHistory);
  const revisionsQuery = useAssetRevisions(id, allowed && canHistory);

  const [editOpen, setEditOpen] = useState(false);
  const [moveOpen, setMoveOpen] = useState(false);
  const [statusOpen, setStatusOpen] = useState(false);

  if (!allowed) return <NotAllowed />;

  if (assetQuery.isPending) {
    return (
      <div className="mx-auto max-w-6xl space-y-4" aria-busy="true">
        <div className="flex h-12 w-48">
          <Skeleton className="w-full" />
        </div>
        <div className="flex h-48 w-full">
          <Skeleton className="w-full" />
        </div>
      </div>
    );
  }

  if (assetQuery.isError || !asset) {
    return (
      <div className="mx-auto max-w-6xl space-y-4">
        <BackButton
          label={t("assetsBackToList")}
          onClick={() => router.push("/assets")}
        />
        <InlineLoadError
          message={
            isNotFound(assetQuery.error)
              ? t("assetsNotFound")
              : t("assetsDetailLoadError")
          }
          onRetry={() => void assetQuery.refetch()}
        />
      </div>
    );
  }

  const classes = classesQuery.data ?? [];
  const sites = sitesQuery.sites;
  const parties = partiesQuery.parties;
  const siteNames = new Map(sites.map((s) => [s.id, s.name] as const));
  const classNameLabel =
    classes.find((c) => c.id === asset.class_id)?.name ?? asset.class_id;
  const siteName = siteNames.get(asset.site_id) ?? asset.site_id;
  const custodianName = asset.custodian_party_id
    ? (parties.find((p) => p.id === asset.custodian_party_id)?.displayName ??
      asset.custodian_party_id)
    : null;

  const canWrite = can("assets.write", { siteId: asset.site_id });
  const canMove =
    asset.status !== "disposed" &&
    can("assets.move", { siteId: asset.site_id });
  const canDispose = can("assets.dispose", { siteId: asset.site_id });
  const canChangeStatus =
    allowedNextStatuses(asset.status, canWrite, canDispose).length > 0;

  return (
    <div className="mx-auto flex w-full max-w-6xl flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-2">
          <BackButton
            label={t("assetsBackToList")}
            onClick={() => router.push("/assets")}
          />
          <ToneBadge tone={assetStatusTone(asset.status)}>
            {t(assetStatusLabelKey(asset.status))}
          </ToneBadge>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {canMove && (
            <Button
              type="button"
              variant="outline"
              size="touch"
              onClick={() => setMoveOpen(true)}
            >
              {t("assetsMoveAction")}
            </Button>
          )}
          {canChangeStatus && (
            <Button
              type="button"
              variant="outline"
              size="touch"
              onClick={() => setStatusOpen(true)}
            >
              {t("assetsStatusAction")}
            </Button>
          )}
          {canWrite && (
            <Button
              type="button"
              size="touch"
              onClick={() => setEditOpen(true)}
            >
              {t("assetsEditAction")}
            </Button>
          )}
        </div>
      </div>

      <AssetIdentityCard
        asset={asset}
        classNameLabel={classNameLabel}
        siteName={siteName}
        custodianName={custodianName}
      />

      <AssetLinksCard
        links={linksQuery.data ?? []}
        isPending={linksQuery.isPending}
        isError={linksQuery.isError}
        onRetry={() => void linksQuery.refetch()}
        siteId={asset.site_id}
      />

      {canHistory && (
        <AssetHistoryCard
          events={eventsQuery.data ?? []}
          revisions={revisionsQuery.data ?? []}
          isPending={eventsQuery.isPending || revisionsQuery.isPending}
          isError={eventsQuery.isError || revisionsQuery.isError}
          onRetry={() => {
            void eventsQuery.refetch();
            void revisionsQuery.refetch();
          }}
          siteNames={siteNames}
        />
      )}

      {editOpen && (
        <AssetEditSheet
          asset={asset}
          classes={classes}
          onClose={() => setEditOpen(false)}
        />
      )}

      {moveOpen && (
        <AssetMoveSheet
          asset={asset}
          sites={sites}
          parties={parties}
          onClose={() => setMoveOpen(false)}
        />
      )}

      {statusOpen && (
        <AssetStatusSheet
          asset={asset}
          parties={parties}
          onClose={() => setStatusOpen(false)}
        />
      )}
    </div>
  );
}
