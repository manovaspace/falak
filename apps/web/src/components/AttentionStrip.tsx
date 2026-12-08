"use client";

import { Badge, Row, RowList } from "@manovaspace/ui";
import Link from "next/link";
import { type AttentionEntry, visibleAttentionEntries } from "../lib/attention";
import { useI18n } from "../lib/i18n";
import { InlineLoadError } from "./InlineLoadError";

/**
 * The «needs attention» strip above a module home's tiles. One tappable row
 * per entry with a count above zero, each linking to its filtered list. With
 * no rows and no failed summary it renders nothing, not an empty box. A failed
 * summary shows an inline retry notice; the other rows still render.
 */
export default function AttentionStrip({
  entries,
  loadFailed = false,
  onRetry,
}: {
  entries: readonly AttentionEntry[];
  loadFailed?: boolean;
  onRetry?: () => void;
}) {
  const { localizeDigits, t } = useI18n();
  const rows = visibleAttentionEntries(entries);
  if (rows.length === 0 && !loadFailed) return null;

  return (
    <section aria-labelledby="attention-title" className="grid gap-2">
      <h2
        id="attention-title"
        className="text-sm font-semibold text-foreground"
      >
        {t("needsAttention")}
      </h2>
      {rows.length > 0 && (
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
      )}
      {loadFailed && (
        <InlineLoadError
          message={t("needsAttentionLoadError")}
          onRetry={onRetry ?? (() => undefined)}
        />
      )}
    </section>
  );
}

export { AttentionStrip };
