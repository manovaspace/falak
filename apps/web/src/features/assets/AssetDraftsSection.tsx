"use client";

import type { AssetClass, AssetDraft } from "@falak/core/api/generated";
import {
  Button,
  ConfirmDialog,
  EmptyState,
  Row,
  RowList,
  Skeleton,
} from "@manovaspace/ui";
import Link from "next/link";
import { useState } from "react";
import Icon from "../../components/Icon";
import { InlineLoadError } from "../../components/InlineLoadError";
import { PriceValue } from "../../components/PriceValue";
import { ToneBadge } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import { minorUnitsToToman } from "../../lib/payment-rules";
import { useCan } from "../../shared/capabilities";
import { apiErrorMessageKey } from "../../shared/errors";
import type { PartyOption } from "../finance";
import type { SiteOption } from "../org";
import { useAssetDrafts, useDismissAssetDraft } from "./api/assets";
import { CompleteDraftSheet } from "./CompleteDraftSheet";
import {
  draftStatusLabelKey,
  draftStatusTone,
  formatAssetDate,
} from "./model/assets";

export function AssetDraftsSection({
  classes,
  sites,
  parties,
  onCompleted,
}: {
  classes: readonly AssetClass[];
  sites: readonly SiteOption[];
  parties: readonly PartyOption[];
  onCompleted: (assetId: string) => void;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const can = useCan();
  const draftsQuery = useAssetDrafts(true);
  const dismiss = useDismissAssetDraft();
  const [completing, setCompleting] = useState<AssetDraft | null>(null);
  const [dismissTarget, setDismissTarget] = useState<AssetDraft | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);

  const siteNames = new Map(sites.map((s) => [s.id, s.name] as const));
  const partyNames = new Map(
    parties.map((p) => [p.id, p.displayName] as const),
  );

  if (draftsQuery.isPending) {
    return (
      <div className="space-y-3" aria-busy="true">
        <div className="flex h-20 w-full">
          <Skeleton className="w-full" />
        </div>
        <div className="flex h-20 w-full">
          <Skeleton className="w-full" />
        </div>
      </div>
    );
  }

  if (draftsQuery.isError) {
    return (
      <InlineLoadError
        message={t("assetsDraftsLoadError")}
        onRetry={() => void draftsQuery.refetch()}
      />
    );
  }

  const drafts = draftsQuery.data ?? [];
  if (drafts.length === 0) {
    return (
      <EmptyState
        icon={<Icon name="receipt" className="size-7" />}
        title={t("assetsDraftsEmptyTitle")}
        description={t("assetsDraftsEmptyHint")}
      />
    );
  }

  const canReadFinance = can("finance.entries.read");

  return (
    <div className="space-y-3">
      {actionError && (
        <p role="alert" className="m-0 text-sm text-destructive">
          {actionError}
        </p>
      )}
      <RowList variant="inset">
        {drafts.map((draft) => {
          const canWrite =
            draft.status === "open" &&
            can("assets.write", { siteId: draft.site_id });
          const site = siteNames.get(draft.site_id) ?? draft.site_id;
          const seller = draft.seller_party_id
            ? partyNames.get(draft.seller_party_id)
            : null;
          return (
            <Row
              key={draft.id}
              trailing={
                <div className="flex flex-wrap items-center gap-2">
                  {canWrite && (
                    <>
                      <Button
                        type="button"
                        variant="outline"
                        size="touch"
                        onClick={() => setDismissTarget(draft)}
                      >
                        {t("assetsDraftDismissAction")}
                      </Button>
                      <Button
                        type="button"
                        size="touch"
                        onClick={() => setCompleting(draft)}
                      >
                        {t("assetsDraftCompleteAction")}
                      </Button>
                    </>
                  )}
                  {draft.asset_id && (
                    <Button asChild variant="outline" size="touch">
                      <Link href={`/assets/${draft.asset_id}`}>
                        {t("assetsScanOpenDetail")}
                      </Link>
                    </Button>
                  )}
                </div>
              }
            >
              <div className="flex min-w-0 flex-col gap-1 py-1 text-start">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="font-semibold text-foreground">
                    {draft.description}
                  </span>
                  <ToneBadge tone={draftStatusTone(draft.status)}>
                    {t(draftStatusLabelKey(draft.status))}
                  </ToneBadge>
                </div>
                <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                  <span>{site}</span>
                  <span>·</span>
                  <span>{formatAssetDate(draft.acquired_on, locale)}</span>
                  <span>·</span>
                  <span>
                    {localizeDigits(String(draft.quantity))} (
                    {t(
                      draft.split === "per_unit"
                        ? "assetsDraftSplitPerUnit"
                        : "assetsDraftSplitGroup",
                    )}
                    )
                  </span>
                  {seller && (
                    <>
                      <span>·</span>
                      <span>{seller}</span>
                    </>
                  )}
                  <span>·</span>
                  {draft.cost_masked ? (
                    <span className="inline-flex items-center gap-1">
                      <Icon name="lock" className="size-3.5" />
                      {t("assetsCostMaskedBadge")}
                    </span>
                  ) : draft.cost_minor_units != null ? (
                    <span className="inline-flex items-baseline gap-1 font-medium text-foreground">
                      <PriceValue
                        amount={minorUnitsToToman(draft.cost_minor_units)}
                        locale={locale}
                      />
                      <span>{t("toman")}</span>
                    </span>
                  ) : null}
                  {canReadFinance && (
                    <>
                      <span>·</span>
                      <Link
                        href={`/finance/transactions?open=${draft.source_expense_id}`}
                        className="text-primary underline underline-offset-2"
                      >
                        {t("assetsDraftSourceBill")}
                      </Link>
                    </>
                  )}
                </div>
              </div>
            </Row>
          );
        })}
      </RowList>

      {completing && (
        <CompleteDraftSheet
          draft={completing}
          classes={classes}
          parties={parties}
          onClose={() => setCompleting(null)}
          onCompleted={(assetId) => {
            setCompleting(null);
            onCompleted(assetId);
          }}
        />
      )}

      {dismissTarget && (
        <ConfirmDialog
          open
          onOpenChange={(next) => {
            if (!next) setDismissTarget(null);
          }}
          title={t("assetsDraftDismissQuestion")}
          description={t("assetsDraftDismissBody")}
          confirmLabel={t("assetsDraftDismissAction")}
          cancelLabel={t("cancel")}
          variant="destructive"
          onConfirm={() => {
            const target = dismissTarget;
            setDismissTarget(null);
            setActionError(null);
            dismiss.mutate(target.id, {
              onError: (err) => setActionError(t(apiErrorMessageKey(err))),
            });
          }}
        />
      )}
    </div>
  );
}
