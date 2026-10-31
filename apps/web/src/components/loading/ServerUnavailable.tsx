"use client";

import { Button } from "@manovaspace/ui";
import { retry, type UnavailableReason } from "../../lib/auth-client";
import { useI18n } from "../../lib/i18n";

/** Terminal boot state: the server could not be asked, so offer a real retry. */
export function ServerUnavailable({ reason }: { reason: UnavailableReason }) {
  const { t } = useI18n();

  return (
    <main className="flex min-h-dvh flex-col items-center justify-center gap-3 bg-background px-6 text-center">
      <img
        src="/brand/fryto-app-icon.svg"
        alt=""
        className="size-14 rounded-xl shadow-sm"
      />
      <p role="alert" className="text-[15px] font-bold text-destructive">
        {t("cannotReachServer")}
      </p>
      {reason === "timeout" && (
        <p className="text-xs text-muted-foreground">{t("bootTimeout")}</p>
      )}
      <Button
        type="button"
        variant="secondary"
        size="sm"
        onClick={() => void retry()}
      >
        {t("retry")}
      </Button>
    </main>
  );
}

export default ServerUnavailable;
