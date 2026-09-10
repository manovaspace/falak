"use client";

import {
  ArrowDownTrayIcon,
  ArrowsRightLeftIcon,
  ArrowUpTrayIcon,
  ChevronRightIcon,
  cn,
  TrashIcon,
} from "@manovaspace/ui";
import { useLocale } from "@/components/i18n/locale-provider";

export type WizardActionType = "intake" | "transfer" | "waste" | "usage";

export interface ActionHubProps {
  onSelectAction: (action: WizardActionType) => void;
  branchName?: string;
  operatorName?: string;
  isStaffRole?: boolean;
  className?: string;
  hideHeader?: boolean;
  showHeader?: boolean;
}

export function ActionHub({
  onSelectAction,
  branchName,
  operatorName,
  isStaffRole: _isStaffRole = true,
  className,
  hideHeader = false,
  showHeader,
}: ActionHubProps) {
  const { t, locale } = useLocale();

  const shouldShowHeader = showHeader !== undefined ? showHeader : !hideHeader;

  const actions = [
    {
      id: "intake" as const,
      title: t("wizard.intakeTitle"),
      desc: t("wizard.intakeDesc"),
      icon: ArrowDownTrayIcon,
      iconColor:
        "bg-emerald-500/10 text-emerald-600 dark:bg-emerald-500/20 dark:text-emerald-400",
    },
    {
      id: "transfer" as const,
      title: t("wizard.transferTitle"),
      desc: t("wizard.transferDesc"),
      icon: ArrowsRightLeftIcon,
      iconColor:
        "bg-blue-500/10 text-blue-600 dark:bg-blue-500/20 dark:text-blue-400",
    },
    {
      id: "waste" as const,
      title: t("wizard.wasteTitle"),
      desc: t("wizard.wasteDesc"),
      icon: TrashIcon,
      iconColor:
        "bg-destructive/10 text-destructive dark:bg-destructive/20 dark:text-destructive",
    },
    {
      id: "usage" as const,
      title: t("wizard.usageTitle"),
      desc: t("wizard.usageDesc"),
      icon: ArrowUpTrayIcon,
      iconColor:
        "bg-amber-500/10 text-amber-600 dark:bg-amber-500/20 dark:text-amber-400",
    },
  ];

  return (
    <div className={cn("space-y-4", className)}>
      {/* Optional Branch & Operator Subhead */}
      {shouldShowHeader && (
        <div className="flex items-center justify-between px-1">
          <div>
            <h2 className="text-lg font-bold text-foreground tracking-tight">
              {t("wizard.hubTitle")}
            </h2>
            <p className="text-xs text-muted-foreground">
              {branchName ||
                (locale === "fa" ? "شعبه مرکزی (تهران)" : "Central Branch")}
            </p>
          </div>
          {operatorName && (
            <div className="flex items-center gap-1.5 px-3 py-1 bg-muted rounded-full text-xs font-semibold text-muted-foreground">
              <span className="w-2 h-2 rounded-full bg-emerald-500" />
              <span>{operatorName}</span>
            </div>
          )}
        </div>
      )}

      {/* 4 Elevated Action Cards Grid */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3 sm:gap-4">
        {actions.map((action) => {
          const Icon = action.icon;
          return (
            <button
              key={action.id}
              type="button"
              onClick={() => onSelectAction(action.id)}
              className="group flex flex-col justify-between p-4 rounded-xl border border-border bg-card hover:bg-muted/50 text-start min-h-[130px] shadow-xs active:scale-[0.98] transition-all cursor-pointer"
            >
              <div className="flex items-center justify-between w-full">
                <div
                  className={cn(
                    "w-10 h-10 rounded-lg flex items-center justify-center transition-transform group-hover:scale-105",
                    action.iconColor,
                  )}
                >
                  <Icon className="size-5" />
                </div>
                <ChevronRightIcon className="size-4 text-muted-foreground group-hover:text-foreground transition-transform group-hover:translate-x-0.5 rtl:group-hover:-translate-x-0.5 rtl:rotate-180" />
              </div>
              <div className="mt-3">
                <h3 className="text-sm font-semibold text-foreground leading-tight">
                  {action.title}
                </h3>
                <p className="text-xs text-muted-foreground mt-1 leading-snug line-clamp-2">
                  {action.desc}
                </p>
              </div>
            </button>
          );
        })}
      </div>
    </div>
  );
}
