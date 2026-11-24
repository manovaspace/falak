"use client";

import { EntityPagination } from "@manovaspace/ui";
import { useI18n } from "../lib/i18n";

/** Previous and next controls with "page x of y", for paged pickers and filter options. */
export function PickerPagination({
  page,
  total,
  pageSize,
  onPageChange,
}: {
  page: number;
  total: number;
  pageSize: number;
  onPageChange: (page: number) => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const totalPages = Math.max(1, Math.ceil(total / pageSize));
  if (totalPages <= 1) return null;
  return (
    <EntityPagination
      page={Math.min(Math.max(1, page), totalPages)}
      totalPages={totalPages}
      prevLabel={t("paginationPrevious")}
      nextLabel={t("paginationNext")}
      pageOf={({ page: p, total: tot }) =>
        t("pageOf")
          .replace("{page}", localizeDigits(String(p)))
          .replace("{total}", localizeDigits(String(tot)))
      }
      onPageChange={onPageChange}
      locale={locale === "fa" ? "fa-IR" : "en-US"}
    />
  );
}
