"use client";

import { SegmentedControl } from "@manovaspace/ui";
import { usePathname, useRouter } from "next/navigation";
import type { ReactNode } from "react";
import { CATALOG_KINDS } from "../../../../components/CatalogPage";
import { useI18n } from "../../../../lib/i18n";
import type { CatalogKind } from "../../../../lib/store";

/** The four catalog kinds share one route prefix; this row moves between them. */
export default function CatalogLayout({ children }: { children: ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();
  const { t } = useI18n();
  const active: CatalogKind =
    CATALOG_KINDS.find((kind) =>
      pathname.startsWith(`/inventory/catalog/${kind}`),
    ) ?? "items";

  return (
    <div className="space-y-4">
      <SegmentedControl
        aria-label={t("catalog")}
        options={CATALOG_KINDS.map((kind) => ({ value: kind, label: t(kind) }))}
        value={active}
        onChange={(value) => router.push(`/inventory/catalog/${value}`)}
      />
      {children}
    </div>
  );
}
