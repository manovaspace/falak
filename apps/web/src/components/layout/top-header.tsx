"use client";

import { useAuth } from "@/components/auth/auth-provider";

interface TopHeaderProps {
  lowStockCount: number;
  onOpenStaffPicker: () => void;
  onOpenAlerts?: () => void;
}

export function TopHeader({
  lowStockCount,
  onOpenStaffPicker,
  onOpenAlerts,
}: TopHeaderProps) {
  const { session } = useAuth();
  const operatorName = session?.label || "علیرضا جعفری‌تاش";

  return (
    <header className="sticky top-0 z-30 bg-white/95 dark:bg-slate-900/95 backdrop-blur-md border-b border-slate-200 dark:border-slate-800 px-4 py-3 flex items-center justify-between shadow-xs">
      {/* Left: Active Operator Avatar Button */}
      <button
        type="button"
        onClick={onOpenStaffPicker}
        className="flex items-center gap-2 px-2.5 py-1.5 bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 rounded-xl transition-all border border-slate-200/60 dark:border-slate-700/60 text-xs font-bold text-slate-800 dark:text-slate-200 active:scale-95"
      >
        <div className="w-6 h-6 rounded-full bg-[#B82132] text-white flex items-center justify-center font-bold text-[11px]">
          {operatorName.charAt(0)}
        </div>
        <span className="truncate max-w-[100px]">{operatorName.split(" ")[0]}</span>
      </button>

      {/* Center: Branch Selector */}
      <div className="flex items-center gap-1 text-slate-900 dark:text-slate-100 font-bold text-xs sm:text-sm">
        <span>شعبه مرکزی - خیابان فرشته</span>
        <span className="text-[#B82132] text-xs">˅</span>
      </div>

      {/* Right: Low Stock Counter Badge */}
      <button
        type="button"
        onClick={onOpenAlerts}
        className={`px-2.5 py-1 rounded-full text-xs font-bold transition-all border ${
          lowStockCount > 0
            ? "bg-amber-50 dark:bg-amber-950/80 text-amber-700 dark:text-amber-400 border-amber-200 dark:border-amber-900"
            : "bg-emerald-50 dark:bg-emerald-950/80 text-emerald-700 dark:text-emerald-400 border-emerald-200 dark:border-emerald-900"
        }`}
      >
        {lowStockCount > 0 ? `⚠️ ${lowStockCount}` : "✓ آنلاین"}
      </button>
    </header>
  );
}
