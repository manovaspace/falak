"use client";

import { Badge, Row, RowList } from "@manovaspace/ui";
import Link from "next/link";
import { type AttentionEntry, visibleAttentionEntries } from "../lib/attention";
import { useI18n } from "../lib/i18n";

/**
 * The «needs attention» strip under a module home's tiles. One tappable row
 * per entry with a count above zero, each linking to its filtered list. With
 * no such entry the strip renders nothing, not an empty box.
 */
export default function AttentionStrip({
  entries,
}: {
  entries: readonly AttentionEntry[];
}) {
  const { localizeDigits, t } = useI18n();
  const rows = visibleAttentionEntries(entries);
  if (rows.length === 0) return null;

  return (
    <section aria-labelledby="attention-title" className="grid gap-2">
      <h2
        id="attention-title"
        className="text-sm font-semibold text-foreground"
      >
        {t("needsAttention")}
      </h2>
      <RowList variant="inset">
        {rows.map((entry) => (
          <Row
            key={entry.key}
            asChild
            chevron
            className="cursor-pointer"
            trailing={
              <Badge variant="secondary" className="text-xs">
                {localizeDigits(String(entry.count))}
              </Badge>
            }
          >
            <Link href={entry.href}>
              <span className="min-w-0 flex-1 truncate text-sm font-medium text-foreground">
                {t(entry.labelKey)}
              </span>
            </Link>
          </Row>
        ))}
      </RowList>
    </section>
  );
}

export { AttentionStrip };
