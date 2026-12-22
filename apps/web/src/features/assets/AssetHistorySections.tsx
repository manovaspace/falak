"use client";

import type {
  AssetEvent,
  AssetLink,
  AssetRevision,
} from "@falak/core/api/generated";
import {
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  Row,
  RowList,
  SegmentedControl,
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
import { formatDateTime } from "../../shared/format-date";
import {
  eventKindLabelKey,
  formatAssetDate,
  linkRelationLabelKey,
} from "./model/assets";

export function AssetLinksCard({
  links,
  isPending,
  isError,
  onRetry,
  siteId,
}: {
  links: readonly AssetLink[];
  isPending: boolean;
  isError: boolean;
  onRetry: () => void;
  siteId: string;
}) {
  const { t, locale } = useI18n();
  const can = useCan();
  const canCost = can("assets.cost.read", { siteId });
  const canReadFinance = can("finance.entries.read");

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t("assetsSectionLinks")}</CardTitle>
      </CardHeader>
      <CardContent>
        {isPending ? (
          <div className="flex h-16 w-full">
            <Skeleton className="w-full" />
          </div>
        ) : isError ? (
          <InlineLoadError
            message={t("assetsLinksLoadError")}
            onRetry={onRetry}
          />
        ) : links.length === 0 ? (
          <p className="m-0 text-sm text-muted-foreground">
            {t("assetsLinksEmpty")}
          </p>
        ) : (
          <RowList variant="flush">
            {links.map((link) => (
              <Row
                key={link.id}
                trailing={
                  <div className="flex items-center gap-2">
                    {link.cost_masked || !canCost ? (
                      <span className="inline-flex items-center gap-1 text-xs text-muted-foreground">
                        <Icon name="lock" className="size-3.5" />
                        {t("assetsCostMaskedBadge")}
                      </span>
                    ) : link.amount_minor_units != null ? (
                      <span className="text-sm font-semibold tabular-nums">
                        <PriceValue
                          amount={minorUnitsToToman(link.amount_minor_units)}
                          locale={locale}
                        />{" "}
                        {t("toman")}
                      </span>
                    ) : null}
                    {canReadFinance && (
                      <Button asChild variant="outline" size="touch">
                        <Link
                          href={`/finance/transactions?open=${link.remote_expense_id}`}
                        >
                          {t("assetsLinkOpenBill")}
                        </Link>
                      </Button>
                    )}
                  </div>
                }
              >
                <div className="flex min-w-0 flex-col gap-1 py-1 text-start">
                  <div className="flex flex-wrap items-center gap-1.5">
                    <ToneBadge tone={link.unlinked_at ? "danger" : "neutral"}>
                      {t(linkRelationLabelKey(link.relation))}
                    </ToneBadge>
                    {link.warranty_covered && (
                      <ToneBadge tone="success">
                        {t("assetsLinkWarrantyCovered")}
                      </ToneBadge>
                    )}
                    {link.unlinked_at && (
                      <ToneBadge tone="danger">
                        {t("assetsLinkUnlinked")}
                      </ToneBadge>
                    )}
                  </div>
                  <p className="m-0 text-xs text-muted-foreground">
                    {formatAssetDate(link.occurred_on, locale)}
                    {link.unlinked_reason ? ` · ${link.unlinked_reason}` : ""}
                  </p>
                </div>
              </Row>
            ))}
          </RowList>
        )}
      </CardContent>
    </Card>
  );
}

export function AssetHistoryCard({
  events,
  revisions,
  isPending,
  isError,
  onRetry,
  siteNames,
}: {
  events: readonly AssetEvent[];
  revisions: readonly AssetRevision[];
  isPending: boolean;
  isError: boolean;
  onRetry: () => void;
  siteNames: ReadonlyMap<string, string>;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const [mode, setMode] = useState<"events" | "revisions">("events");

  return (
    <Card>
      <CardHeader>
        <div className="flex flex-wrap items-center justify-between gap-2">
          <CardTitle>{t("assetsSectionHistory")}</CardTitle>
          <SegmentedControl
            aria-label={t("assetsSectionHistory")}
            value={mode}
            onChange={(val) => setMode(val as "events" | "revisions")}
            options={[
              { value: "events", label: t("assetsHistoryEventsTab") },
              { value: "revisions", label: t("assetsHistoryRevisionsTab") },
            ]}
          />
        </div>
      </CardHeader>
      <CardContent>
        {isPending ? (
          <div className="flex h-20 w-full">
            <Skeleton className="w-full" />
          </div>
        ) : isError ? (
          <InlineLoadError
            message={t("assetsHistoryLoadError")}
            onRetry={onRetry}
          />
        ) : mode === "events" ? (
          events.length === 0 ? (
            <p className="m-0 text-sm text-muted-foreground">
              {t("assetsHistoryEmpty")}
            </p>
          ) : (
            <RowList variant="flush">
              {events.map((ev) => {
                const siteMove =
                  ev.from_site_id || ev.to_site_id
                    ? `${siteNames.get(ev.from_site_id ?? "") ?? ev.from_site_id ?? "—"} → ${siteNames.get(ev.to_site_id ?? "") ?? ev.to_site_id ?? "—"}`
                    : null;
                return (
                  <Row key={ev.id}>
                    <div className="flex min-w-0 flex-col gap-1 py-1 text-start">
                      <div className="flex flex-wrap items-center justify-between gap-2">
                        <span className="text-sm font-semibold text-foreground">
                          {t(eventKindLabelKey(ev.kind))}
                        </span>
                        <span className="text-xs text-muted-foreground">
                          {formatDateTime(ev.occurred_at, locale)}
                        </span>
                      </div>
                      {(siteMove ||
                        ev.from_status ||
                        ev.to_status ||
                        ev.note) && (
                        <p className="m-0 text-xs text-muted-foreground">
                          {[
                            siteMove,
                            ev.to_status ? `→ ${ev.to_status}` : null,
                            ev.note,
                          ]
                            .filter(Boolean)
                            .join(" · ")}
                        </p>
                      )}
                    </div>
                  </Row>
                );
              })}
            </RowList>
          )
        ) : revisions.length === 0 ? (
          <p className="m-0 text-sm text-muted-foreground">
            {t("assetsHistoryEmpty")}
          </p>
        ) : (
          <RowList variant="flush">
            {revisions.map((rev) => (
              <Row key={rev.id}>
                <div className="flex min-w-0 flex-col gap-1 py-1 text-start">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <span className="text-sm font-semibold text-foreground">
                      #{localizeDigits(String(rev.revision))} ·{" "}
                      {t(
                        rev.action === "created"
                          ? "assetsRevisionCreated"
                          : "assetsRevisionUpdated",
                      )}
                    </span>
                    <span className="text-xs text-muted-foreground">
                      {formatDateTime(rev.created_at, locale)}
                    </span>
                  </div>
                  {rev.changes.length > 0 && (
                    <p className="m-0 text-xs text-muted-foreground">
                      {rev.changes.map((c) => c.field).join(", ")}
                    </p>
                  )}
                </div>
              </Row>
            ))}
          </RowList>
        )}
      </CardContent>
    </Card>
  );
}
