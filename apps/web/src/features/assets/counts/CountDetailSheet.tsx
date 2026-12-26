"use client";

import {
  Alert,
  AlertDescription,
  Button,
  ConfirmDialog,
  Row,
  RowList,
  Skeleton,
} from "@manovaspace/ui";
import Link from "next/link";
import { useState } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import ResponsiveSheet from "../../../components/Sheet";
import { ToneBadge } from "../../../components/ui";
import { useI18n } from "../../../lib/i18n";
import { useCan } from "../../../shared/capabilities";
import { apiErrorMessageKey } from "../../../shared/errors";
import { formatDateTime } from "../../../shared/format-date";
import { useAssetsList } from "../api/assets";
import { useAssetCount, useCloseAssetCount } from "../api/counts";
import {
  countResultLabelKey,
  countResultTone,
  countStatusLabelKey,
  countStatusTone,
  proposedResolutionLabelKey,
} from "../model/assets";
import { CountLineForm } from "./CountLineForm";

export function CountDetailSheet({
  countId,
  siteNames,
  onClose,
}: {
  countId: string | null;
  siteNames: ReadonlyMap<string, string>;
  onClose: () => void;
}) {
  if (countId === null) return null;
  return (
    <CountDetailBody
      countId={countId}
      siteNames={siteNames}
      onClose={onClose}
    />
  );
}

function CountDetailBody({
  countId,
  siteNames,
  onClose,
}: {
  countId: string;
  siteNames: ReadonlyMap<string, string>;
  onClose: () => void;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const can = useCan();
  const countQuery = useAssetCount(countId, true);
  const count = countQuery.data;

  const assetsQuery = useAssetsList(
    { siteId: count?.site_id },
    Boolean(count?.site_id),
  );
  const closeCount = useCloseAssetCount(countId);

  const [actionError, setActionError] = useState<string | null>(null);
  const [closedCountDiscrepancies, setClosedCountDiscrepancies] = useState<
    number | null
  >(null);
  const [confirmCloseOpen, setConfirmCloseOpen] = useState(false);

  const canManage = count
    ? can("assets.counts.manage", { siteId: count.site_id })
    : false;
  const canReadDiscrepancies = can("discrepancies.read");
  const assetById = new Map(assetsQuery.items.map((a) => [a.id, a] as const));

  const handleCloseCount = () => {
    setConfirmCloseOpen(false);
    setActionError(null);
    closeCount.mutate(undefined, {
      onSuccess: (res) => {
        setClosedCountDiscrepancies(res.opened_discrepancies);
      },
      onError: (err) => setActionError(t(apiErrorMessageKey(err))),
    });
  };

  return (
    <>
      <ResponsiveSheet
        variant="full"
        title={t("assetsCountsDetailTitle")}
        onClose={onClose}
        footer={
          count && count.status === "open" && canManage ? (
            <>
              <Button
                type="button"
                variant="outline"
                size="touch"
                onClick={onClose}
              >
                {t("close")}
              </Button>
              <Button
                type="button"
                variant="destructive"
                size="touch"
                disabled={closeCount.isPending}
                onClick={() => setConfirmCloseOpen(true)}
              >
                {t("assetsCountsCloseAction")}
              </Button>
            </>
          ) : (
            <Button
              type="button"
              variant="outline"
              size="touch"
              onClick={onClose}
            >
              {t("close")}
            </Button>
          )
        }
      >
        {countQuery.isPending ? (
          <div className="space-y-3" aria-busy="true">
            <div className="flex h-20 w-full">
              <Skeleton className="w-full" />
            </div>
            <div className="flex h-36 w-full">
              <Skeleton className="w-full" />
            </div>
          </div>
        ) : countQuery.isError || !count ? (
          <InlineLoadError
            message={t("assetsCountsLoadError")}
            onRetry={() => void countQuery.refetch()}
          />
        ) : (
          <div className="flex flex-col gap-5">
            {closedCountDiscrepancies !== null && (
              <Alert>
                <AlertDescription>
                  {t("assetsCountsClosedBanner").replace(
                    "{count}",
                    localizeDigits(String(closedCountDiscrepancies)),
                  )}
                </AlertDescription>
              </Alert>
            )}

            {actionError && (
              <p role="alert" className="m-0 text-sm text-destructive">
                {actionError}
              </p>
            )}

            <div className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-border bg-card p-3">
              <div>
                <p className="m-0 text-sm font-semibold text-foreground">
                  {siteNames.get(count.site_id) ?? count.site_id}
                </p>
                <p className="mt-0.5 mb-0 text-xs text-muted-foreground">
                  {t("assetsCountsOpenedAt")}:{" "}
                  {formatDateTime(count.opened_at, locale)}
                  {count.closed_at
                    ? ` · ${t("assetsCountsClosedAt")}: ${formatDateTime(count.closed_at, locale)}`
                    : ""}
                </p>
              </div>
              <ToneBadge tone={countStatusTone(count.status)}>
                {t(countStatusLabelKey(count.status))}
              </ToneBadge>
            </div>

            {count.status === "open" && canManage && (
              <CountLineForm
                countId={countId}
                assets={assetsQuery.items}
                onError={setActionError}
              />
            )}

            <section className="space-y-2">
              <h3 className="m-0 text-sm font-semibold text-foreground">
                {t("assetsCountsLinesTitle")} (
                {localizeDigits(String(count.lines.length))})
              </h3>
              {count.lines.length === 0 ? (
                <p className="m-0 text-sm text-muted-foreground">
                  {t("assetsCountsLinesEmpty")}
                </p>
              ) : (
                <RowList variant="inset">
                  {count.lines.map((line) => {
                    const matched = assetById.get(line.asset_id);
                    return (
                      <Row
                        key={line.id}
                        trailing={
                          <div className="flex flex-wrap items-center gap-2">
                            <ToneBadge tone={countResultTone(line.result)}>
                              {t(countResultLabelKey(line.result))}
                            </ToneBadge>
                            {line.discrepancy_id && canReadDiscrepancies && (
                              <Button asChild variant="outline" size="touch">
                                <Link
                                  href={`/assets/discrepancies?open=${line.discrepancy_id}`}
                                >
                                  {t("assetsCountsOpenDiscrepancy")}
                                </Link>
                              </Button>
                            )}
                          </div>
                        }
                      >
                        <div className="flex min-w-0 flex-col gap-1 py-1 text-start">
                          <span className="font-semibold text-foreground">
                            {matched
                              ? `${localizeDigits(matched.code)} · ${matched.name}`
                              : line.asset_id}
                          </span>
                          <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                            {line.result !== "found" && (
                              <span>
                                {t(
                                  proposedResolutionLabelKey(
                                    line.proposed_resolution,
                                  ),
                                )}
                              </span>
                            )}
                            {line.found_location_label && (
                              <span>· {line.found_location_label}</span>
                            )}
                            {line.note && <span>· {line.note}</span>}
                          </div>
                        </div>
                      </Row>
                    );
                  })}
                </RowList>
              )}
            </section>
          </div>
        )}
      </ResponsiveSheet>

      {confirmCloseOpen && (
        <ConfirmDialog
          open
          onOpenChange={setConfirmCloseOpen}
          title={t("assetsCountsCloseQuestion")}
          description={t("assetsCountsCloseBody")}
          confirmLabel={t("assetsCountsCloseAction")}
          cancelLabel={t("cancel")}
          variant="destructive"
          onConfirm={handleCloseCount}
        />
      )}
    </>
  );
}
