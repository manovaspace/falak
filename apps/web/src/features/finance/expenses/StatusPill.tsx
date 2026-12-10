"use client";

import { Badge, cn } from "@manovaspace/ui";
import Icon from "../../../components/Icon";
import { ENTRY_STATUS_PILL_META } from "../../../lib/expense-status";
import { useI18n } from "../../../lib/i18n";
import type { EntryRowStatus } from "../model/entry-row";

/** Shared status pill with redundant icon + label for expense rows and detail sheets. */
export function StatusPill({
  status,
  className,
}: {
  status: EntryRowStatus;
  className?: string;
}) {
  const { t } = useI18n();
  const meta = ENTRY_STATUS_PILL_META[status];
  return (
    <Badge
      variant={meta.variant}
      className={cn(
        "h-5.5 gap-1 px-2 text-xs font-semibold",
        meta.className,
        className,
      )}
    >
      <Icon name={meta.icon} className="size-3.5 shrink-0" />
      {t(meta.labelKey)}
    </Badge>
  );
}
