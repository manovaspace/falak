"use client";

import { useAuth } from "@/components/auth/auth-provider";
import { useT } from "@/components/i18n/locale-provider";
import { useState } from "react";

interface TopHeaderProps {
  lowStockCount: number;
  onOpenStaffPicker: () => void;
  onOpenAlerts?: () => void;
}

const BRANCHES = [
  "شعبه مرکزی - خیابان فرشته",
  "شعبه ۲ - بلوار اندرزگو",
  "شعبه ۳ - میدان کاج (سعادت‌آباد)",
];

export function TopHeader({
  lowStockCount,
  onOpenStaffPicker,
  onOpenAlerts,
}: TopHeaderProps) {
  const { session } = useAuth();
  const t = useT();
  const [selectedBranch, setSelectedBranch] = useState(BRANCHES[0]);

  const operatorName = session?.label || "علیرضا جعفری‌تاش";
  const operatorInitial = operatorName.slice(0, 1).toUpperCase();

  return (
    <header className="sticky top-0 z-40 bg-white/95 dark:bg-slate-900/95 backdrop-blur-md border-b border-slate-200 dark:border-slate-800 px-4 py-3 shadow-xs">
      <div className="flex items-center justify-between gap-2">
        {/* Branch Switcher & Status */}
        <div className="flex flex-col gap-0.5">
          <div className="flex items-center gap-1.5">
            <span className="text-[#B82132] font-black text-base">FRYTO</span>
            <span className="text-slate-300 dark:text-slate-700">|</span>
            <select
              value={selectedBranch}
              onChange={(e) => setSelectedBranch(e.target.value)}
              className="bg-transparent text-xs font-bold text-slate-800 dark:text-slate-200 focus:outline-none cursor-pointer max-w-[170px] truncate"
            >
              {BRANCHES.map((b) => (
                <option key={b} value={b} className="bg-white dark:bg-slate-900 text-slate-800 dark:text-slate-200">
                  {b}
                </option>
              ))}
            </select>
          </div>

          {/* Connection Status Pill */}
          <div className="flex items-center gap-1.5">
            <span className="inline-flex items-center gap-1 bg-emerald-50 dark:bg-emerald-950/60 text-emerald-700 dark:text-emerald-400 text-[10px] font-bold px-2 py-0.5 rounded-full border border-emerald-200/60 dark:border-emerald-800/60">
              <span className="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse" />
              ⚡ متصل - Go Fiber API
            </span>
          </div>
        </div>

        {/* Right side: Low Stock Alert Badge + Staff Avatar Button */}
        <div className="flex items-center gap-2">
          {/* Low Stock Alert Counter */}
          <button
            type="button"
            onClick={onOpenAlerts}
            className={`flex items-center gap-1 text-xs font-bold px-2.5 py-1.5 rounded-xl border transition-all active:scale-95 ${
              lowStockCount > 0
                ? "bg-amber-50 dark:bg-amber-950/60 text-amber-700 dark:text-amber-400 border-amber-300 dark:border-amber-800 shadow-xs"
                : "bg-slate-50 dark:bg-slate-800 text-slate-500 border-slate-200 dark:border-slate-700"
            }`}
          >
            <span>⚠️</span>
            <span>{lowStockCount}</span>
          </button>

          {/* Staff Avatar Tap Button */}
          <button
            type="button"
            onClick={onOpenStaffPicker}
            className="flex items-center gap-2 p-1 pl-2.5 bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 border border-slate-200 dark:border-slate-700 rounded-full transition-all active:scale-95 shadow-xs"
            title="تغییر اپراتور (Staff Avatar Tap)"
          >
            <div className="w-7 h-7 rounded-full bg-[#B82132] text-white flex items-center justify-center font-bold text-xs shadow-xs">
              {operatorInitial}
            </div>
            <div className="text-right hidden xs:block sm:block">
              <span className="text-[11px] font-bold text-slate-800 dark:text-slate-200 block leading-tight max-w-[80px] truncate">
                {operatorName.replace(/\s*\(Manager\)/i, "")}
              </span>
            </div>
          </button>
        </div>
      </div>
    </header>
  );
}
