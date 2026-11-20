"use client";

import {
  AlertDialog,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  Button,
} from "@manovaspace/ui";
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

  const contentClassName = className
    ? `text-foreground ${className}`
    : "text-foreground";

  return (
    <AlertDialog
      open={isOpen}
      onOpenChange={(nextOpen) => {
        if (!nextOpen) dismissUpdate();
      }}
    >
      <AlertDialogContent className={contentClassName}>
        <AlertDialogHeader>
          <AlertDialogTitle>{resolvedLabels.updateAvailable}</AlertDialogTitle>
          <AlertDialogDescription>
            {resolvedLabels.description}
          </AlertDialogDescription>
          {showVersion ? (
            <span className="text-xs text-muted-foreground">
              {resolvedLabels.versionLabel}{" "}
              <bdi dir="ltr" className="tabular-nums">
                {formattedVersion}
              </bdi>
            </span>
          ) : null}
        </AlertDialogHeader>
        <AlertDialogFooter>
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
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
