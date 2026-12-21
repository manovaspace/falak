"use client";

import { Alert, AlertDescription, Button } from "@manovaspace/ui";
import Link from "next/link";
import Icon from "../../components/Icon";
import { type MessageKey, useI18n } from "../../lib/i18n";

export type DayCloseSheetAlertProps = {
  error: MessageKey | null;
  unmappedTarget: string | null;
  conflict: boolean;
  canFixMapping: boolean;
  siteId: string;
  savedNotice: MessageKey | null;
  onReloadConflict: () => void;
  onOpenExisting: () => void;
};

/** Inline error and saved notice banner inside the day-close sheet. */
export default function DayCloseSheetAlert({
  error,
  unmappedTarget,
  conflict,
  canFixMapping,
  siteId,
  savedNotice,
  onReloadConflict,
  onOpenExisting,
}: DayCloseSheetAlertProps) {
  const { t } = useI18n();
  const settingsHref = siteId
    ? `/sales/settings?site=${encodeURIComponent(siteId)}`
    : "/sales/settings";

  const errorText =
    error === "dayCloseMissingMapping" && unmappedTarget
      ? t("dayCloseMissingMappingNamed").replace("{name}", unmappedTarget)
      : error
        ? t(error)
        : null;

  return (
    <>
      {error && errorText && (
        <Alert variant="destructive">
          <AlertDescription className="flex flex-wrap items-center gap-x-2 gap-y-1">
            <span>{errorText}</span>
            {conflict && (
              <Button
                type="button"
                variant="link"
                size="touch"
                onClick={onReloadConflict}
              >
                {t("dayCloseReload")}
              </Button>
            )}
            {error === "dayCloseDuplicate" && (
              <Button
                type="button"
                variant="link"
                size="touch"
                onClick={onOpenExisting}
              >
                {t("dayCloseOpenExisting")}
              </Button>
            )}
            {error === "dayCloseMissingMapping" && canFixMapping && (
              <Link
                href={settingsHref}
                className="inline-flex min-h-11 items-center font-semibold underline"
              >
                {t("dayCloseFixMapping")}
              </Link>
            )}
          </AlertDescription>
        </Alert>
      )}
      {savedNotice && (
        <Alert>
          <AlertDescription>
            <Icon name="check" className="me-1 inline size-4" />
            {t(savedNotice)}
          </AlertDescription>
        </Alert>
      )}
    </>
  );
}
