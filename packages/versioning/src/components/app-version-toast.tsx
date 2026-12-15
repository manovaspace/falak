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

  const isOpen = isUpdateAvailable && !isDismissed;

  if (!isOpen) return null;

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

  const alertClassName = className
    ? `mb-3 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between ${className}`
    : "mb-3 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between";

  return (
    <Alert role="status" className={alertClassName}>
      <div className="min-w-0 flex-1 space-y-1">
        <AlertTitle>{resolvedLabels.updateAvailable}</AlertTitle>
        <AlertDescription>
          {resolvedLabels.description}
          {showVersion ? (
            <span className="ms-2 inline-block text-xs text-muted-foreground">
              {resolvedLabels.versionLabel}{" "}
              <bdi dir="ltr" className="tabular-nums">
                {formattedVersion}
              </bdi>
            </span>
          ) : null}
        </AlertDescription>
      </div>
      <div className="flex flex-col gap-2 sm:flex-row sm:shrink-0">
        <Button
          type="button"
          variant="default"
          className="min-h-11 w-full sm:w-auto"
          onClick={reloadApp}
        >
          {resolvedLabels.reloadNow}
        </Button>
        <Button
          type="button"
          variant="ghost"
          className="min-h-11 w-full sm:w-auto"
          onClick={dismissUpdate}
        >
          {resolvedLabels.dismiss}
        </Button>
      </div>
    </Alert>
  );
}
