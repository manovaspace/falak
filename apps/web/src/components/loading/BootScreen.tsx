"use client";

import { Button } from "@manovaspace/ui";
import { useEffect, useState } from "react";
import { retry } from "../../lib/auth-client";
import { useI18n } from "../../lib/i18n";
import { LoadingSpinner } from "./LoadingSpinner";

const SLOW_CONNECTION_MS = 10_000;

/** Shown while the session is restored, so the first paint is never blank. */
export function BootScreen() {
  const { t } = useI18n();
  const [slow, setSlow] = useState(false);

  useEffect(() => {
    const timer = window.setTimeout(() => setSlow(true), SLOW_CONNECTION_MS);
    return () => window.clearTimeout(timer);
  }, []);

  return (
    <main className="relative flex min-h-dvh items-center justify-center bg-background">
      <div className="flex flex-col items-center gap-4">
        <img
          src="/brand/fryto-app-icon.svg"
          alt=""
          className="size-14 rounded-xl shadow-sm"
        />
        <p className="text-[15px] font-bold tracking-tight text-primary">
          {t("appName")}
        </p>
        <LoadingSpinner size="lg" />
      </div>
      {slow && (
        <div className="absolute inset-x-0 bottom-8 flex flex-col items-center gap-2 px-6 text-center">
          <p className="text-xs text-muted-foreground">{t("bootSlow")}</p>
          <Button
            type="button"
            variant="secondary"
            size="sm"
            onClick={() => void retry()}
          >
            {t("retry")}
          </Button>
        </div>
      )}
    </main>
  );
}

export default BootScreen;
