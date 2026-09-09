"use client";

import { useLocale } from "@/components/i18n/locale-provider";

export type WizardActionType = "intake" | "transfer" | "waste" | "usage";

export interface ActionHubProps {
  onSelectAction: (action: WizardActionType) => void;
  branchName?: string;
  operatorName?: string;
  isStaffRole?: boolean;
}

export function ActionHub({
  onSelectAction,
  branchName,
  operatorName,
  isStaffRole: _isStaffRole = true,
}: ActionHubProps) {
  const { t } = useLocale();

  return (
    <div className="space-y-4">
      {/* Branch & Operator Subhead */}
      <div className="flex items-center justify-between px-1">
        <div>
          <h1 className="text-lg font-black text-slate-900 dark:text-slate-100 tracking-tight">
            {t("wizard.hubTitle")}
          </h1>
          <p className="text-xs text-slate-500 dark:text-slate-400">
            {branchName || "شعبه مرکزی (تهران)"}
          </p>
        </div>
        {operatorName && (
          <div className="flex items-center gap-1.5 px-3 py-1 bg-slate-100 dark:bg-slate-800 rounded-full text-xs font-semibold text-slate-700 dark:text-slate-300">
            <span className="w-2 h-2 rounded-full bg-emerald-500" />
            <span>{operatorName}</span>
          </div>
        )}
      </div>

      {/* 2x2 Action Cards Grid */}
      <div className="grid grid-cols-2 gap-3">
        {/* 1. INTAKE */}
        <button
          type="button"
          onClick={() => onSelectAction("intake")}
          className="group flex flex-col justify-between p-4 rounded-3xl border-2 border-emerald-200 hover:border-emerald-400 dark:border-emerald-800/80 dark:hover:border-emerald-600 bg-emerald-50/70 hover:bg-emerald-100/60 dark:bg-emerald-950/30 dark:hover:bg-emerald-950/50 text-start min-h-[140px] shadow-xs active:scale-[0.98] transition-all"
        >
          <div className="flex items-center justify-between w-full">
            <div className="w-12 h-12 rounded-2xl bg-emerald-500/10 dark:bg-emerald-500/20 text-emerald-600 dark:text-emerald-400 flex items-center justify-center text-2xl shadow-xs group-hover:scale-110 transition-transform">
              📥
            </div>
            <span className="text-xs font-bold text-emerald-600 dark:text-emerald-400 group-hover:translate-x-1 transition-transform rtl:group-hover:-translate-x-1">
              →
            </span>
          </div>
          <div className="mt-3">
            <h3 className="text-sm font-black text-slate-900 dark:text-slate-100 leading-tight">
              {t("wizard.intakeTitle")}
            </h3>
            <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5 leading-snug line-clamp-2">
              {t("wizard.intakeDesc")}
            </p>
          </div>
        </button>

        {/* 2. TRANSFER */}
        <button
          type="button"
          onClick={() => onSelectAction("transfer")}
          className="group flex flex-col justify-between p-4 rounded-3xl border-2 border-purple-200 hover:border-purple-400 dark:border-purple-800/80 dark:hover:border-purple-600 bg-purple-50/70 hover:bg-purple-100/60 dark:bg-purple-950/30 dark:hover:bg-purple-950/50 text-start min-h-[140px] shadow-xs active:scale-[0.98] transition-all"
        >
          <div className="flex items-center justify-between w-full">
            <div className="w-12 h-12 rounded-2xl bg-purple-500/10 dark:bg-purple-500/20 text-purple-600 dark:text-purple-400 flex items-center justify-center text-2xl shadow-xs group-hover:scale-110 transition-transform">
              🔄
            </div>
            <span className="text-xs font-bold text-purple-600 dark:text-purple-400 group-hover:translate-x-1 transition-transform rtl:group-hover:-translate-x-1">
              →
            </span>
          </div>
          <div className="mt-3">
            <h3 className="text-sm font-black text-slate-900 dark:text-slate-100 leading-tight">
              {t("wizard.transferTitle")}
            </h3>
            <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5 leading-snug line-clamp-2">
              {t("wizard.transferDesc")}
            </p>
          </div>
        </button>

        {/* 3. WASTE */}
        <button
          type="button"
          onClick={() => onSelectAction("waste")}
          className="group flex flex-col justify-between p-4 rounded-3xl border-2 border-amber-200 hover:border-amber-400 dark:border-amber-800/80 dark:hover:border-amber-600 bg-amber-50/70 hover:bg-amber-100/60 dark:bg-amber-950/30 dark:hover:bg-amber-950/50 text-start min-h-[140px] shadow-xs active:scale-[0.98] transition-all"
        >
          <div className="flex items-center justify-between w-full">
            <div className="w-12 h-12 rounded-2xl bg-amber-500/10 dark:bg-amber-500/20 text-amber-600 dark:text-amber-400 flex items-center justify-center text-2xl shadow-xs group-hover:scale-110 transition-transform">
              🗑️
            </div>
            <span className="text-xs font-bold text-amber-600 dark:text-amber-400 group-hover:translate-x-1 transition-transform rtl:group-hover:-translate-x-1">
              →
            </span>
          </div>
          <div className="mt-3">
            <h3 className="text-sm font-black text-slate-900 dark:text-slate-100 leading-tight">
              {t("wizard.wasteTitle")}
            </h3>
            <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5 leading-snug line-clamp-2">
              {t("wizard.wasteDesc")}
            </p>
          </div>
        </button>

        {/* 4. USAGE */}
        <button
          type="button"
          onClick={() => onSelectAction("usage")}
          className="group flex flex-col justify-between p-4 rounded-3xl border-2 border-blue-200 hover:border-blue-400 dark:border-blue-800/80 dark:hover:border-blue-600 bg-blue-50/70 hover:bg-blue-100/60 dark:bg-blue-950/30 dark:hover:bg-blue-950/50 text-start min-h-[140px] shadow-xs active:scale-[0.98] transition-all"
        >
          <div className="flex items-center justify-between w-full">
            <div className="w-12 h-12 rounded-2xl bg-blue-500/10 dark:bg-blue-500/20 text-blue-600 dark:text-blue-400 flex items-center justify-center text-2xl shadow-xs group-hover:scale-110 transition-transform">
              🍳
            </div>
            <span className="text-xs font-bold text-blue-600 dark:text-blue-400 group-hover:translate-x-1 transition-transform rtl:group-hover:-translate-x-1">
              →
            </span>
          </div>
          <div className="mt-3">
            <h3 className="text-sm font-black text-slate-900 dark:text-slate-100 leading-tight">
              {t("wizard.usageTitle")}
            </h3>
            <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5 leading-snug line-clamp-2">
              {t("wizard.usageDesc")}
            </p>
          </div>
        </button>
      </div>
    </div>
  );
}
