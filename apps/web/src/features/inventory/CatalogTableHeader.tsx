"use client";

import { TableHead, TableHeader, TableRow } from "@manovaspace/ui";
import { useI18n } from "../../lib/i18n";
import type { CatalogKind } from "../../lib/store";

const headCell = "px-4 py-3 text-xs font-semibold text-muted-foreground";

export function CatalogTableHeader({ catalog }: { catalog: CatalogKind }) {
  const { t } = useI18n();
  return (
    <TableHeader>
      <TableRow className="border-b border-border bg-surface-sunken/40">
        <TableHead className={headCell}>{t("name")}</TableHead>
        <TableHead className={headCell}>
          {catalog === "items"
            ? t("categories")
            : catalog === "reasons"
              ? t("reasonType")
              : t(catalog)}
        </TableHead>
        {catalog === "items" && (
          <TableHead className={headCell}>
            {t("unit")} / {t("conditions")}
          </TableHead>
        )}
        <TableHead className={`${headCell} w-28 text-center`}>
          {t("status")}
        </TableHead>
        <TableHead className={`${headCell} w-12`}>
          <span className="sr-only">{t("tableActions")}</span>
        </TableHead>
      </TableRow>
    </TableHeader>
  );
}
