"use client";

import { Alert, AlertDescription, AlertTitle, Button } from "@manovaspace/ui";
import { useAppVersionUpdate } from "../use-app-version-update";
import { toPersianDigits } from "../version-info";

export interface AppVersionToastLabels {
  updateAvailable?: string;
  description?: string;
  reloadNow?: string;
  dismiss?: string;
  versionLabel?: string;
}

export interface AppVersionToastProps {
  endpoint?: string;
  pollIntervalMs?: number;
  packageVersion?: string;
  locale?: "fa" | "en" | string;
  labels?: AppVersionToastLabels;
  className?: string;
}

export const DEFAULT_TOAST_LABELS_FA: Required<AppVersionToastLabels> = {
  updateAvailable: "نسخه‌ی جدید آماده است",
  description:
    "برای دیدن تازه‌ترین تغییرات، صفحه را دوباره بارگذاری کنید. کارهای ثبت‌نشده از بین می‌رود.",
  reloadNow: "بارگذاری مجدد",
  dismiss: "بعداً",
  versionLabel: "نسخه",
};

export const DEFAULT_TOAST_LABELS_EN: Required<AppVersionToastLabels> = {
  updateAvailable: "A new version is ready",
  description:
    "Reload to get the latest changes. Anything not saved will be lost.",
  reloadNow: "Reload now",
  dismiss: "Later",
  versionLabel: "Version",
};

export function formatToastVersionLabel(
  version: string,
  locale?: string,
): string {
  if (!version) return "";
  const isEnglish = locale === "en" || locale?.startsWith("en-");
  return isEnglish ? version : toPersianDigits(version);
}

export function AppVersionToast({
  endpoint,
  pollIntervalMs,
  packageVersion,
  locale = "fa",
  labels,
  className,
}: AppVersionToastProps) {
  const {
    isUpdateAvailable,
    isDismissed,
    currentVersion,
    newVersion,
    reloadApp,
    dismissUpdate,
  } = useAppVersionUpdate({
    endpoint,
    pollIntervalMs,
    packageVersion,
  });

  if (!isUpdateAvailable || isDismissed) {
    return null;
  }

  const isEnglish = locale === "en" || locale?.startsWith("en-");
  const defaultLabels = isEnglish
    ? DEFAULT_TOAST_LABELS_EN
    : DEFAULT_TOAST_LABELS_FA;
  const resolvedLabels = {
    ...defaultLabels,
    ...labels,
  };

  const showVersion = Boolean(newVersion) && newVersion !== currentVersion;
  const formattedVersion = newVersion
    ? formatToastVersionLabel(newVersion, locale)
    : "";

  const rootClassName = className
    ? `mb-3 border-border bg-muted/40 text-foreground ${className}`
    : "mb-3 border-border bg-muted/40 text-foreground";

  return (
    <Alert role="status" className={rootClassName}>
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex min-w-0 flex-col gap-0.5">
          <AlertTitle>{resolvedLabels.updateAvailable}</AlertTitle>
          <AlertDescription>{resolvedLabels.description}</AlertDescription>
          {showVersion ? (
            <span className="text-xs text-muted-foreground">
              {resolvedLabels.versionLabel}{" "}
              <bdi dir="ltr" className="tabular-nums">
                {formattedVersion}
              </bdi>
            </span>
          ) : null}
        </div>
        <div className="flex gap-2">
          <Button
            type="button"
            variant="default"
            size="sm"
            className="min-h-11 flex-1 sm:flex-none"
            onClick={reloadApp}
          >
            {resolvedLabels.reloadNow}
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="sm"
            className="min-h-11 flex-1 sm:flex-none"
            onClick={dismissUpdate}
          >
            {resolvedLabels.dismiss}
          </Button>
        </div>
      </div>
    </Alert>
  );
}
