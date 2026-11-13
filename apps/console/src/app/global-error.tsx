"use client";

import { Badge, Button } from "@manovaspace/ui";
import { useEffect } from "react";

export default function GlobalError({
  error,
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  useEffect(() => {
    console.error("Global console uncaught error:", error);
  }, [error]);

  // lang="fa" and dir="rtl" are hardcoded because at the root global-error boundary,
  // Next.js unmounts all providers including the i18n context; this is safe and
  // intentional while the staff console is exclusively for Persian-speaking platform operators.
  return (
    <html lang="fa" dir="rtl">
      <body className="flex min-h-dvh flex-col items-center justify-center bg-background px-6 py-16 font-sans text-foreground">
        <main
          role="alert"
          className="flex w-full max-w-xl flex-col items-center gap-8 text-center sm:gap-10"
        >
          <div className="flex items-center gap-2">
            <span className="text-sm font-bold tracking-tight text-foreground">
              کنسول مدیریت فلک
            </span>
            <Badge variant="outline" className="text-xs font-medium">
              پرسنل پلتفرم
            </Badge>
          </div>

          <div className="flex flex-col items-center gap-3 sm:gap-4">
            <h1 className="text-2xl font-bold tracking-tight text-foreground sm:text-3xl">
              خطایی در بارگذاری کنسول مدیریت رخ داد
            </h1>
            <p className="max-w-md text-sm text-muted-foreground">
              سیستم با یک خطای غیرمنتظره مواجه شد. لطفاً دوباره تلاش کنید یا به
              صفحه اصلی بازگردید.
            </p>
            {error.digest && (
              <p className="mt-1 font-mono text-xs text-muted-foreground/80">
                کد رهگیری: {error.digest}
              </p>
            )}
          </div>

          <div className="flex w-full flex-col gap-3 sm:w-auto sm:flex-row sm:items-center sm:gap-4">
            <Button type="button" className="min-h-11" onClick={() => reset()}>
              تلاش دوباره
            </Button>
            <Button
              type="button"
              variant="secondary"
              className="min-h-11"
              onClick={() => {
                window.location.href = "/";
              }}
            >
              بازگشت به خانه
            </Button>
          </div>
        </main>
      </body>
    </html>
  );
}
