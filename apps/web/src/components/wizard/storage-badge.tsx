"use client";

import type { StorageRequirement } from "@fryto/ops-core";
import {
  AlertTriangleIcon,
  Badge,
  cn,
  PackageIcon,
  RefrigeratorIcon,
  SnowflakeIcon,
} from "@manovaspace/ui";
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
        <Badge
          variant="outline"
          className={cn(
            "font-semibold border-sky-500/30 bg-sky-500/10 text-sky-700 dark:text-sky-300",
            sizeClasses,
            className,
          )}
        >
          <SnowflakeIcon className="size-3.5 shrink-0" />
          <span>{t("wizard.storageIcebox")}</span>
        </Badge>
      );
    case "fridge":
      return (
        <Badge
          variant="outline"
          className={cn(
            "font-semibold border-teal-500/30 bg-teal-500/10 text-teal-700 dark:text-teal-300",
            sizeClasses,
            className,
          )}
        >
          <RefrigeratorIcon className="size-3.5 shrink-0" />
          <span>{t("wizard.storageFridge")}</span>
        </Badge>
      );
    default:
      return (
        <Badge
          variant="outline"
          className={cn(
            "font-semibold border-border bg-muted/60 text-muted-foreground",
            sizeClasses,
            className,
          )}
        >
          <PackageIcon className="size-3.5 shrink-0" />
          <span>{t("wizard.storageAmbient")}</span>
        </Badge>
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
    <div className="flex items-start gap-2.5 rounded-xl border border-destructive/30 bg-destructive/10 p-3 text-destructive text-xs">
      <AlertTriangleIcon className="size-4 shrink-0 mt-0.5" />
      <p className="font-medium leading-relaxed">
        {t("wizard.storageMismatchWarning", {
          required: getLabel(required),
          actual: getLabel(actual),
        })}
      </p>
    </div>
  );
}
