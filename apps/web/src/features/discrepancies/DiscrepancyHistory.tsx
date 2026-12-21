"use client";

import type { DiscrepancyHistoryEventKind } from "@falak/core/api/generated";
import { Row, RowList, Skeleton } from "@manovaspace/ui";
import { useMemo } from "react";
import { InlineLoadError } from "../../components/InlineLoadError";
import { type MessageKey, useI18n } from "../../lib/i18n";
import { formatDateTime } from "../../shared/format-date";
import {
  useDiscrepancyHistory,
  useDiscrepancyMembers,
} from "./api/discrepancies";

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
  const members = useDiscrepancyMembers();
  const memberNames = useMemo(() => {
    const map = new Map<string, string>();
    for (const member of members.data?.items ?? []) {
      if (member.display_name) map.set(member.subject, member.display_name);
    }
    return map;
  }, [members.data?.items]);
  const resolveName = (subject: string | null | undefined) =>
    subject ? (memberNames.get(subject) ?? subject) : "—";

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
        {entries.map((entry) => {
          const details: string[] = [];
          if (entry.previous_assigned_role || entry.new_assigned_role) {
            details.push(
              `${entry.previous_assigned_role ?? "—"} → ${entry.new_assigned_role ?? "—"}`,
            );
          }
          if (entry.previous_assignee_subject || entry.new_assignee_subject) {
            details.push(
              `${resolveName(entry.previous_assignee_subject)} → ${resolveName(entry.new_assignee_subject)}`,
            );
          }
          if (entry.previous_due_on || entry.new_due_on) {
            details.push(
              `${entry.previous_due_on ?? "—"} → ${entry.new_due_on ?? "—"}`,
            );
          }
          if (entry.resolution_kind) {
            details.push(entry.resolution_kind);
          }
          return (
            <Row key={entry.id}>
              <div className="min-w-0 flex-1 space-y-0.5">
                <div className="flex min-w-0 flex-wrap items-baseline justify-between gap-2">
                  <span className="font-medium">
                    {t(historyEventLabelKeys[entry.event_kind])}
                  </span>
                  <span className="text-xs text-muted-foreground">
                    {formatDateTime(entry.created_at, locale)}
                    {entry.actor_subject
                      ? ` · ${resolveName(entry.actor_subject)}`
                      : ""}
                  </span>
                </div>
                {(details.length > 0 || entry.note) && (
                  <p className="text-xs text-muted-foreground">
                    {[...details, entry.note].filter(Boolean).join(" · ")}
                  </p>
                )}
              </div>
            </Row>
          );
        })}
      </RowList>
    </section>
  );
}
