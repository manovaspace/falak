"use client";

import Image from "next/image";
import { useAuth } from "@/components/auth/auth-provider";
import { useT } from "@/components/i18n/locale-provider";

interface TopHeaderProps {
  lowStockCount?: number;
  onOpenStaffPicker?: () => void;
  onOpenAlerts?: () => void;
}

export function TopHeader({
  lowStockCount: _lowStockCount,
  onOpenStaffPicker: _onOpenStaffPicker,
  onOpenAlerts: _onOpenAlerts,
}: TopHeaderProps = {}) {
  const { session } = useAuth();
  const t = useT();
  const operatorName = session?.label || t("audit.defaultActor");

  return (
    <header className="sticky top-0 z-30 bg-white/95 dark:bg-slate-900/95 backdrop-blur-md border-b border-slate-200 dark:border-slate-800 px-4 py-3 flex items-center justify-between shadow-xs">
      {/* Left: Profile Name */}
      <div className="flex items-center gap-2 text-sm font-medium text-foreground">
        <span>{operatorName}</span>
      </div>

      {/* Middle: Fryto Logo and Branch Name */}
      <div className="flex flex-col items-center gap-1">
        <Image
          src="/brand/fryto-mark.webp"
          alt="Fryto Logo"
          width={32}
          height={32}
          className="object-contain"
          priority
        />
        <span className="text-xs text-slate-900 dark:text-slate-100 font-bold">
          {t("shell.branch")}
        </span>
      </div>

      {/* Right: Brand Logo */}
      <div className="flex items-center">
        <Image
          src="/brand/fryto-mark.webp"
          alt="Brand Logo"
          width={24}
          height={24}
          className="object-contain"
          priority
        />
      </div>
    </header>
  );
}
