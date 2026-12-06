"use client";

import { Badge } from "@manovaspace/ui";
import { useI18n } from "../../lib/i18n";

export function StatusBadge({ active }: { active: boolean }) {
  const { t } = useI18n();
  return (
    <Badge
      variant={active ? "default" : "secondary"}
      className={
        active
          ? "border-status-success/20 bg-status-success/15 text-xs text-success-ink"
          : "text-xs"
      }
    >
      {active ? t("active") : t("inactive")}
    </Badge>
  );
}
