"use client";

import { Badge, cn } from "@manovaspace/ui";
import { useI18n } from "../../lib/i18n";
import type { StockStatus } from "../../lib/store";

export function StockStatusBadge({ status }: { status: StockStatus }) {
  const { t } = useI18n();
  const labels = { ok: "inStock", low: "lowStock", out: "outOfStock" } as const;
  const variants = {
    ok: "outline",
    low: "outline",
    out: "destructive",
  } as const;
  const toneClasses = {
    ok: "border-status-success/30 text-success-ink bg-status-success/10",
    low: "border-amber-500/30 text-amber-700 bg-amber-50 dark:text-amber-400 dark:bg-amber-950/40 dark:border-amber-800",
    out: "",
  } as const;

  return (
    <Badge
      variant={variants[status]}
      className={cn("text-xs font-medium", toneClasses[status])}
    >
      {t(labels[status])}
    </Badge>
  );
}
