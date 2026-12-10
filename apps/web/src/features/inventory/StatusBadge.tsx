"use client";

import { ToneBadge } from "../../components/ui";
import { useI18n } from "../../lib/i18n";

export function StatusBadge({ active }: { active: boolean }) {
  const { t } = useI18n();
  return (
    <ToneBadge tone={active ? "success" : "neutral"}>
      {active ? t("active") : t("inactive")}
    </ToneBadge>
  );
}
