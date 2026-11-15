"use client";

import { Alert, AlertDescription, AlertTitle } from "@manovaspace/ui";
import Link from "next/link";
import { useSessionPlan } from "../lib/auth";
import { useI18n } from "../lib/i18n";
import { readOnlyNotice } from "../lib/plan";

/**
 * Persistent read-only notice for a suspended or expired subscription. Reads
 * keep working, so the notice only explains why writes are refused. Renders
 * nothing until the session names a plan, so it never shifts the page on load.
 */
export function SubscriptionNotice() {
  const { t } = useI18n();
  const notice = readOnlyNotice(useSessionPlan());
  if (!notice) return null;

  return (
    <Alert
      role="status"
      className="mb-3 border-status-warning bg-status-warning/10 text-foreground"
    >
      <AlertTitle>{t("subscriptionReadOnlyTitle")}</AlertTitle>
      <AlertDescription>
        {t(
          notice === "suspended"
            ? "subscriptionSuspendedBody"
            : "subscriptionExpiredBody",
        )}{" "}
        <Link href="/org/plan" className="font-medium underline">
          {t("subscriptionViewPlan")}
        </Link>
      </AlertDescription>
    </Alert>
  );
}
