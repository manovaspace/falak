"use client";

import { useI18n } from "../../lib/i18n";
import { LoadingSpinner } from "./LoadingSpinner";

/** Shown while the session is restored, so the first paint is never blank. */
export function BootScreen() {
  const { t } = useI18n();
  return (
    <main className="flex min-h-dvh flex-col items-center justify-center gap-5 bg-background">
      <p className="text-sm font-bold tracking-tight text-primary">
        {t("appName")}
      </p>
      <LoadingSpinner size="lg" />
    </main>
  );
}

export default BootScreen;
