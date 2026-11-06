"use client";

import { Button } from "@manovaspace/ui";
import { useEffect } from "react";
import ClocheMascot from "../../components/ClocheMascot";
import { useI18n } from "../../lib/i18n";

export default function OpsErrorBoundary({
  error,
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  const { t } = useI18n();

  useEffect(() => {
    console.error("Ops segment uncaught error:", error);
  }, [error]);

  return (
    <div
      role="alert"
      className="flex min-h-[50vh] flex-col items-center justify-center gap-4 px-6 py-12 text-center"
    >
      <ClocheMascot mood="sad" className="size-20 text-destructive" />
      <div className="flex flex-col items-center gap-1.5">
        <h2 className="text-xl font-bold tracking-tight text-foreground">
          خطایی در نمایش این بخش رخ داد
        </h2>
        <p className="max-w-md text-sm text-muted-foreground">
          در پردازش اطلاعات مشکلی پیش آمده است. می‌توانید دوباره تلاش کنید یا به
          صفحه اصلی بازگردید.
        </p>
        {error.digest && (
          <p className="mt-1 font-mono text-xs text-muted-foreground/80">
            کد رهگیری: {error.digest}
          </p>
        )}
      </div>
      <div className="flex flex-wrap items-center justify-center gap-3">
        <Button variant="default" onClick={() => reset()}>
          {t("retry")}
        </Button>
        <Button
          variant="secondary"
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
