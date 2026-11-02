"use client";

import { Button } from "@manovaspace/ui";
import { useI18n } from "../../lib/i18n";
import type { ListEmptyState } from "../../lib/list";

/** Empty, filtered-empty and emptied-page copy for the receipts directory. */
export function useReceiptEmptyStates(
  clearFilters: () => void,
  goFirstPage: () => void,
): ListEmptyState {
  const { locale, t } = useI18n();

  return {
    none: (
      <div className="flex flex-col items-center gap-1 rounded-xl border border-border bg-card px-4 py-8 text-center">
        <p className="m-0 text-sm font-semibold text-foreground">
          {locale === "fa" ? "هنوز فاکتوری ثبت نشده." : "No receipts yet."}
        </p>
        <p className="m-0 text-sm text-muted-foreground">
          {t("noReceiptsHint")}
        </p>
      </div>
    ),
    noMatch: (
      <div className="flex flex-col items-center gap-3 rounded-xl border border-border bg-card px-4 py-8 text-center">
        <p className="m-0 text-sm font-semibold text-foreground">
          {t("noReceiptsFound")}
        </p>
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={clearFilters}
        >
          {t("clearAllFilters")}
        </Button>
      </div>
    ),
    pageEmpty: (
      <div className="flex flex-col items-center gap-3 rounded-xl border border-border bg-card px-4 py-8 text-center">
        <p className="m-0 text-sm font-semibold text-foreground">
          {locale === "fa"
            ? "این صفحه خالی است؛ شاید فاکتورهایش حذف شده‌اند."
            : "This page is empty; its receipts may have been deleted."}
        </p>
        <Button type="button" variant="outline" size="sm" onClick={goFirstPage}>
          {locale === "fa" ? "رفتن به صفحه اول" : "Go to the first page"}
        </Button>
      </div>
    ),
  };
}
