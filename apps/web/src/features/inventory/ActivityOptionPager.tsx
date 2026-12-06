"use client";

import { Button } from "@manovaspace/ui";
import type { MessageKey } from "../../lib/i18n";

/** Options per page in the location and operator filters. */
export const OPTION_PAGE_SIZE = 20;

/** Previous/next over one server page; hidden while everything fits on one. */
export function renderOptionPager(
  page: number,
  total: number,
  onPage: (next: number) => void,
  t: (key: MessageKey) => string,
  localizeDigits: (value: string) => string,
) {
  const pageCount = Math.max(1, Math.ceil(total / OPTION_PAGE_SIZE));
  if (pageCount <= 1) return null;
  return (
    <div className="mt-2 flex items-center justify-between gap-2">
      <Button
        variant="outline"
        size="sm"
        className="min-h-11"
        disabled={page <= 1}
        onClick={() => onPage(page - 1)}
      >
        {t("paginationPrevious")}
      </Button>
      <span className="text-xs tabular-nums text-muted-foreground">
        {t("pageOf")
          .replace("{page}", localizeDigits(String(page)))
          .replace("{total}", localizeDigits(String(pageCount)))}
      </span>
      <Button
        variant="outline"
        size="sm"
        className="min-h-11"
        disabled={page >= pageCount}
        onClick={() => onPage(page + 1)}
      >
        {t("paginationNext")}
      </Button>
    </div>
  );
}
