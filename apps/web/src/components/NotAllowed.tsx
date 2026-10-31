"use client";

import { Button } from "@manovaspace/ui";
import Link from "next/link";
import { useI18n } from "../lib/i18n";

/** Shared denial screen when the access manifest blocks a route. */
export function NotAllowed() {
  const { t } = useI18n();

  return (
    <section
      role="alert"
      className="mx-auto flex min-h-[52vh] w-full max-w-md flex-col items-center justify-center gap-4 text-center"
    >
      <p className="text-base font-semibold text-foreground">{t("noAccess")}</p>
      <Button asChild variant="secondary" className="min-h-11">
        <Link href="/">{t("returnHome")}</Link>
      </Button>
    </section>
  );
}

export default NotAllowed;
