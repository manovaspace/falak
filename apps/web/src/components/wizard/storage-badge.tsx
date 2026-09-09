"use client";

import type { StorageRequirement } from "@fryto/ops-core";
import { useLocale } from "@/components/i18n/locale-provider";

interface StorageBadgeProps {
  requirement?: StorageRequirement;
  className?: string;
  size?: "sm" | "md";
}

export function StorageBadge({
  requirement,
  className = "",
  size = "md",
}: StorageBadgeProps) {
  const { t } = useLocale();

  if (!requirement) return null;

  const sizeClasses =
    size === "sm"
      ? "px-2 py-0.5 text-[10px] gap-1"
      : "px-2.5 py-1 text-xs gap-1.5";

  switch (requirement) {
    case "icebox":
      return (
        <span
          className={`inline-flex items-center rounded-full font-semibold border bg-sky-50 text-sky-700 border-sky-200 dark:bg-sky-950/70 dark:text-sky-300 dark:border-sky-800 ${sizeClasses} ${className}`}
        >
          <span>❄️</span>
          <span>{t("wizard.storageIcebox")}</span>
        </span>
      );
    case "fridge":
      return (
        <span
          className={`inline-flex items-center rounded-full font-semibold border bg-teal-50 text-teal-700 border-teal-200 dark:bg-teal-950/70 dark:text-teal-300 dark:border-teal-800 ${sizeClasses} ${className}`}
        >
          <span>🧊</span>
          <span>{t("wizard.storageFridge")}</span>
        </span>
      );
    default:
      return (
        <span
          className={`inline-flex items-center rounded-full font-semibold border bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-950/70 dark:text-amber-300 dark:border-amber-800 ${sizeClasses} ${className}`}
        >
          <span>📦</span>
          <span>{t("wizard.storageAmbient")}</span>
        </span>
      );
  }
}

export function StorageMismatchNotice({
  required,
  actual,
}: {
  required: StorageRequirement;
  actual?: StorageRequirement;
}) {
  const { t } = useLocale();

  if (!actual || required === actual) return null;

  const getLabel = (req: StorageRequirement) => {
    switch (req) {
      case "icebox":
        return t("wizard.storageIcebox");
      case "fridge":
        return t("wizard.storageFridge");
      default:
        return t("wizard.storageAmbient");
    }
  };

  const isViolation =
    (required === "icebox" && actual !== "icebox") ||
    (required === "fridge" && actual === "ambient");

  if (!isViolation) return null;

  return (
    <div className="p-3 bg-amber-50 dark:bg-amber-950/40 border-2 border-amber-300 dark:border-amber-700 rounded-xl text-amber-900 dark:text-amber-200 text-xs flex items-start gap-2.5">
      <span className="text-base shrink-0">⚠️</span>
      <p className="leading-relaxed font-medium">
        {t("wizard.storageMismatchWarning", {
          required: getLabel(required),
          actual: getLabel(actual),
        })}
      </p>
    </div>
  );
}
