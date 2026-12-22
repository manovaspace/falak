"use client";

import {
  EmptyState,
  Row,
  RowList,
  SegmentedControl,
  Skeleton,
} from "@manovaspace/ui";
import Link from "next/link";
import { useState } from "react";
import Icon from "../../components/Icon";
import { InlineLoadError } from "../../components/InlineLoadError";
import { ToneBadge } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import type { SiteOption } from "../org";
import { useAssetReminders } from "./api/assets";
import { formatAssetDate, reminderKindLabelKey } from "./model/assets";

const HORIZON_OPTIONS = [30, 60, 90] as const;

export function AssetRemindersSection({
  sites,
}: {
  sites: readonly SiteOption[];
}) {
  const { t, locale, localizeDigits } = useI18n();
  const [withinDays, setWithinDays] = useState<number>(30);
  const remindersQuery = useAssetReminders(withinDays, true);
  const siteNames = new Map(sites.map((s) => [s.id, s.name] as const));

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <span className="text-sm font-medium text-muted-foreground">
          {t("assetsRemindersHorizon")}
        </span>
        <SegmentedControl
          aria-label={t("assetsRemindersHorizon")}
          value={String(withinDays)}
          onChange={(val) => setWithinDays(Number(val))}
          options={HORIZON_OPTIONS.map((days) => ({
            value: String(days),
            label: t("assetsRemindersDaysOption").replace(
              "{days}",
              localizeDigits(String(days)),
            ),
          }))}
        />
      </div>

      {remindersQuery.isPending ? (
        <div className="space-y-3" aria-busy="true">
          <div className="flex h-16 w-full">
            <Skeleton className="w-full" />
          </div>
          <div className="flex h-16 w-full">
            <Skeleton className="w-full" />
          </div>
        </div>
      ) : remindersQuery.isError ? (
        <InlineLoadError
          message={t("assetsRemindersLoadError")}
          onRetry={() => void remindersQuery.refetch()}
        />
      ) : (remindersQuery.data ?? []).length === 0 ? (
        <EmptyState
          icon={<Icon name="bell" className="size-7" />}
          title={t("assetsRemindersEmptyTitle")}
          description={t("assetsRemindersEmptyHint")}
        />
      ) : (
        <RowList variant="inset">
          {(remindersQuery.data ?? []).map((item) => {
            const tone =
              item.days_left <= 0
                ? "danger"
                : item.days_left <= 7
                  ? "warning"
                  : "neutral";
            const daysText =
              item.days_left === 0
                ? t("assetsReminderToday")
                : item.days_left < 0
                  ? t("assetsReminderOverdue").replace(
                      "{days}",
                      localizeDigits(String(Math.abs(item.days_left))),
                    )
                  : t("assetsReminderDaysLeft").replace(
                      "{days}",
                      localizeDigits(String(item.days_left)),
                    );

            return (
              <Row
                key={`${item.asset_id}:${item.kind}:${item.due_on}`}
                asChild
                trailing={<ToneBadge tone={tone}>{daysText}</ToneBadge>}
              >
                <Link href={`/assets/${item.asset_id}`}>
                  <div className="flex min-h-11 min-w-0 flex-col justify-center gap-1 py-1.5 text-start">
                    <div className="flex flex-wrap items-center gap-2">
                      <code
                        dir="ltr"
                        className="rounded bg-muted px-1.5 py-0.5 text-xs"
                      >
                        {localizeDigits(item.code)}
                      </code>
                      <span className="truncate font-semibold text-foreground">
                        {item.name}
                      </span>
                    </div>
                    <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                      <span>{t(reminderKindLabelKey(item.kind))}</span>
                      <span>·</span>
                      <span>{formatAssetDate(item.due_on, locale)}</span>
                      {siteNames.get(item.site_id) && (
                        <>
                          <span>·</span>
                          <span>{siteNames.get(item.site_id)}</span>
                        </>
                      )}
                    </div>
                  </div>
                </Link>
              </Row>
            );
          })}
        </RowList>
      )}
    </div>
  );
}
