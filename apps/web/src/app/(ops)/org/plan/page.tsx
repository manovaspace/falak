"use client";

import { useSessionPlan } from "../../../../lib/auth";
import { useI18n } from "../../../../lib/i18n";
import { planName } from "../../../../lib/plan";

/** Placeholder until plan limits and changes arrive; it names the current plan. */
export default function OrgPlanRoute() {
  const { locale, t } = useI18n();
  const name = planName(useSessionPlan(), locale);

  return (
    <section className="mx-auto max-w-2xl space-y-3">
      <p className="text-base font-medium text-foreground">
        {name ? t("planCurrent").replace("{plan}", name) : t("planNone")}
      </p>
      <p className="text-sm text-muted-foreground">{t("planPlaceholder")}</p>
    </section>
  );
}
