"use client";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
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
  /** Controlled open override (e.g. for Storybook previews). */
  open?: boolean;
  /** Explicit new version string when `open` is controlled. */
  version?: string;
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
  open,
  version,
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
    enabled: open === undefined,
  });

  const isOpen = open ?? (isUpdateAvailable && !isDismissed);
  const resolvedNewVersion = version ?? newVersion;

  const isEnglish = locale === "en" || locale?.startsWith("en-");
  const dir = isEnglish ? "ltr" : "rtl";
  const defaultLabels = isEnglish
    ? DEFAULT_TOAST_LABELS_EN
    : DEFAULT_TOAST_LABELS_FA;
  const resolvedLabels = {
    ...defaultLabels,
    ...labels,
  };

  const showVersion =
    Boolean(resolvedNewVersion) && resolvedNewVersion !== currentVersion;
  const formattedVersion = resolvedNewVersion
    ? formatToastVersionLabel(resolvedNewVersion, locale)
    : "";

  // Intentional AlertDialog modal per Orbit UI rules and Falak decisions.md (2026-11-20),
  // with cancel first and primary reload action last.
  return (
    <AlertDialog
      open={isOpen}
      onOpenChange={(nextOpen) => {
        if (!nextOpen) dismissUpdate();
      }}
    >
      <AlertDialogContent dir={dir} lang={locale} className={className}>
        <AlertDialogHeader>
          <AlertDialogTitle>{resolvedLabels.updateAvailable}</AlertDialogTitle>
          <AlertDialogDescription>
            {resolvedLabels.description}
            {showVersion ? (
              <span className="mt-1 block text-xs text-muted-foreground">
                {resolvedLabels.versionLabel}{" "}
                <bdi dir="ltr" className="tabular-nums">
                  {formattedVersion}
                </bdi>
              </span>
            ) : null}
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel
            className="min-h-11 w-full sm:w-auto"
            onClick={dismissUpdate}
          >
            {resolvedLabels.dismiss}
          </AlertDialogCancel>
          <AlertDialogAction
            className="min-h-11 w-full sm:w-auto"
            onClick={reloadApp}
          >
            {resolvedLabels.reloadNow}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
