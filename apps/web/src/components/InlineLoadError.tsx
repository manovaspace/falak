"use client";

import { Button } from "@manovaspace/ui";
import { useI18n } from "../lib/i18n";

/** One list-level failure with the real retry action, matching the Reports banner. */
export function InlineLoadError({
  message,
  onRetry,
}: {
  message: string;
  onRetry: () => void;
}) {
  const { t } = useI18n();
  return (
    <div
      role="alert"
      className="flex items-center justify-between gap-3 rounded-xl border border-border bg-card p-3 text-sm"
    >
      <span>{message}</span>
      <Button variant="outline" size="touch" onClick={onRetry}>
        {t("retry")}
      </Button>
    </div>
  );
}

export default InlineLoadError;
