"use client";

import { Badge, cn } from "@manovaspace/ui";
import { useI18n } from "../../lib/i18n";
import type { StockStatus } from "../../lib/store";

export interface StockStatusBadgeProps {
  status: StockStatus;
  variant?: "badge" | "dot";
  className?: string;
}

export function StockStatusBadge({
  status,
  variant = "badge",
  className,
}: StockStatusBadgeProps) {
  const { t } = useI18n();
  const labels = { ok: "inStock", low: "lowStock", out: "outOfStock" } as const;

  if (variant === "dot") {
    const dotColors = {
      ok: "bg-emerald-500",
      low: "bg-amber-500",
      out: "bg-destructive",
    } as const;

    return (
      <span className={cn("inline-flex items-center gap-1.5", className)}>
        <span
          className={cn("size-2 rounded-full shrink-0", dotColors[status])}
        />
        <span className="text-xs text-muted-foreground">
          {t(labels[status])}
        </span>
      </span>
    );
  }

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
      className={cn("text-xs font-medium", toneClasses[status], className)}
    >
      {t(labels[status])}
    </Badge>
  );
}
