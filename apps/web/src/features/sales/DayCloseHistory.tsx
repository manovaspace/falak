"use client";

import { Row, RowList } from "@manovaspace/ui";
import { InlineLoadError } from "../../components/InlineLoadError";
import { type MessageKey, useI18n } from "../../lib/i18n";
import { formatDateTime } from "../../shared/format-date";
import { useDayCloseRevisions } from "./api/day-closes";

const ACTION_KEYS: Record<string, MessageKey> = {
  open: "dayCloseRevisionOpen",
  opened: "dayCloseRevisionOpen",
  edited: "dayCloseRevisionEdited",
  closed: "dayCloseRevisionClosed",
  reopened: "dayCloseRevisionReopened",
};

/** Revision timeline of one day close, newest first, in the business time zone. */
export default function DayCloseHistory({
  dayCloseId,
}: {
  dayCloseId: string;
}) {
  const { t, locale } = useI18n();
  const revisions = useDayCloseRevisions(dayCloseId, true);
  if (revisions.isError) {
    return (
      <InlineLoadError
        message={t("dayCloseLoadFailed")}
        onRetry={() => void revisions.refetch()}
      />
    );
  }
  const items = [...(revisions.data ?? [])].sort(
    (a, b) => b.revision - a.revision,
  );
  if (!revisions.isPending && items.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">
        {t("dayCloseHistoryEmpty")}
      </p>
    );
  }
  return (
    <RowList variant="inset">
      {items.map((revision) => (
        <Row key={revision.revision} data-revision={revision.revision}>
          <div className="flex min-w-0 flex-col gap-0.5">
            <span className="text-sm font-semibold">
              {t(ACTION_KEYS[revision.action] ?? "dayCloseRevisionOther")}
            </span>
            <span className="text-xs text-muted-foreground tabular-nums">
              {formatDateTime(revision.created_at, locale)} ·{" "}
              {revision.actor_subject}
            </span>
          </div>
        </Row>
      ))}
    </RowList>
  );
}
