"use client";

import { Badge, Button } from "@manovaspace/ui";
import { useEffect } from "react";
import { useI18n } from "../lib/i18n";

export default function ErrorBoundary({
  error,
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  const { t } = useI18n();

  useEffect(() => {
    console.error("Console segment uncaught error:", error);
  }, [error]);

  return (
    <div
      role="alert"
      className="flex min-h-[50vh] flex-col items-center justify-center gap-6 px-6 py-12 text-center"
    >
      <div className="flex items-center gap-2">
        <span className="text-sm font-bold tracking-tight text-foreground">
          {t("app_title")}
        </span>
        <Badge variant="outline" className="text-xs font-medium">
          {t("app_badge")}
        </Badge>
      </div>

      <div className="flex flex-col items-center gap-2">
        <h2 className="text-xl font-bold tracking-tight text-foreground sm:text-2xl">
          {t("error_title")}
        </h2>
        <p className="max-w-md text-sm text-muted-foreground">
          {t("error_desc")}
        </p>
        {error.digest && (
          <p className="mt-1 font-mono text-xs text-muted-foreground/80">
            {t("error_digest")}: {error.digest}
          </p>
        )}
      </div>

      <div className="flex flex-wrap items-center justify-center gap-3">
        <Button variant="default" className="min-h-11" onClick={() => reset()}>
          {t("retry")}
        </Button>
        <Button
          variant="secondary"
          className="min-h-11"
          onClick={() => {
            window.location.href = "/";
          }}
        >
          {t("home")}
        </Button>
      </div>
    </div>
  );
}
