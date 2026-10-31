"use client";

import { Button, LockIcon } from "@manovaspace/ui";
import Link from "next/link";
import { useI18n } from "../lib/i18n";

/** Shared denial screen when the access manifest blocks a route. */
export function NotAllowed() {
  const { t } = useI18n();

  return (
    <section
      role="alert"
      aria-labelledby="not-allowed-title"
      className="mx-auto flex min-h-[52vh] w-full max-w-md flex-col items-center justify-center gap-4 text-center"
    >
      <span className="flex size-14 items-center justify-center rounded-full bg-muted text-muted-foreground">
        <LockIcon className="size-7" aria-hidden="true" />
      </span>
      <div className="space-y-2">
        <h1
          id="not-allowed-title"
          className="text-xl font-bold tracking-tight text-foreground sm:text-2xl"
        >
          {t("noAccess")}
        </h1>
        <p className="text-sm text-muted-foreground">{t("noAccessHint")}</p>
      </div>
      <Button asChild variant="secondary" className="min-h-11">
        <Link href="/">{t("returnHome")}</Link>
      </Button>
    </section>
  );
}

export default NotAllowed;
