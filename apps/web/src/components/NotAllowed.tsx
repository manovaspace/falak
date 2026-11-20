"use client";

import { Button, LockIcon } from "@manovaspace/ui";
import Link from "next/link";
import { useI18n } from "../lib/i18n";
import { GateScreen } from "./GateScreen";

/** Shared denial screen when the access manifest blocks a route. */
export function NotAllowed() {
  const { t } = useI18n();

  return (
    <section
      role="alert"
      aria-labelledby="not-allowed-title"
      className="flex min-h-[52vh] w-full flex-col justify-center"
    >
      <GateScreen
        icon={<LockIcon className="size-7" aria-hidden="true" />}
        titleId="not-allowed-title"
        title={t("noAccess")}
        description={t("noAccessHint")}
        actions={
          <Button asChild variant="secondary" className="min-h-11 w-full">
            <Link href="/">{t("returnHome")}</Link>
          </Button>
        }
      />
    </section>
  );
}

export default NotAllowed;
