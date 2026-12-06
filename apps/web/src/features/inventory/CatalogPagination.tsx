"use client";

import { EntityPagination } from "@manovaspace/ui";
import { useI18n } from "../../lib/i18n";

export function CatalogPagination({
  page,
  totalPages,
  onPageChange,
}: {
  page: number;
  totalPages: number;
  onPageChange: (page: number) => void;
}) {
  const { locale, t } = useI18n();
  return (
    <div className="touch-target-group">
      <EntityPagination
        page={page}
        totalPages={totalPages}
        prevLabel={t("paginationPrevious")}
        nextLabel={t("paginationNext")}
        pageOf={({ page: p, total: tot }) =>
          t("expensesPageOf")
            .replace("{page}", String(p))
            .replace("{of}", String(tot))
        }
        onPageChange={onPageChange}
        locale={locale === "fa" ? "fa-IR" : "en-US"}
      />
    </div>
  );
}
