"use client";

import type { DiscrepancyHistoryEventKind } from "@falak/core/api/generated";
import { Row, RowList, Skeleton } from "@manovaspace/ui";
import { InlineLoadError } from "../../components/InlineLoadError";
import { type MessageKey, useI18n } from "../../lib/i18n";
import { formatDateTime } from "../../shared/format-date";
import { useDiscrepancyHistory } from "./api/discrepancies";

const historyEventLabelKeys = {
  opened: "discrepancyHistoryOpened",
  reassigned: "discrepancyHistoryReassigned",
  due_on_changed: "discrepancyHistoryDueChanged",
  resolved: "discrepancyHistoryResolved",
  dismissed: "discrepancyHistoryDismissed",
  auto_closed: "discrepancyHistoryAutoClosed",
} as const satisfies Record<DiscrepancyHistoryEventKind, MessageKey>;

/** The history of one discrepancy, oldest first as the API returns it. */
export function DiscrepancyHistory({ id }: { id: string }) {
  const { t, locale } = useI18n();
  const history = useDiscrepancyHistory(id);

  if (history.isPending) {
    return (
      <div className="space-y-2" aria-busy="true">
        <div className="flex h-10 w-full">
          <Skeleton className="w-full" />
        </div>
        <div className="flex h-10 w-full">
          <Skeleton className="w-full" />
        </div>
      </div>
    );
  }

  if (history.isError) {
    return (
      <InlineLoadError
        message={t("discrepancyLoadFailed")}
        onRetry={() => void history.refetch()}
      />
    );
  }

  const entries = history.data?.items ?? [];
  if (entries.length === 0) return null;

  return (
    <section className="space-y-2">
      <h3 className="text-sm font-semibold">
        {t("discrepancyHistorySection")}
      </h3>
      <RowList variant="inset">
        {entries.map((entry) => (
          <Row key={entry.id}>
            <div className="flex min-w-0 flex-1 flex-wrap items-baseline justify-between gap-2">
              <span className="font-medium">
                {t(historyEventLabelKeys[entry.event_kind])}
              </span>
              <span className="text-xs text-muted-foreground">
                {formatDateTime(entry.created_at, locale)}
                {entry.actor_subject ? ` · ${entry.actor_subject}` : ""}
              </span>
            </div>
          </Row>
        ))}
      </RowList>
    </section>
  );
}
