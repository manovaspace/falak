"use client";

import { DEMO_PERSONAS, type DemoPersona } from "@fryto/ops-core";
import { useAuth } from "@/components/auth/auth-provider";
import { useT } from "@/components/i18n/locale-provider";

interface StaffPickerModalProps {
  isOpen: boolean;
  onClose: () => void;
  activeOperatorName?: string;
  onSelectOperator?: (persona: DemoPersona) => void;
}

// Avatar color map for visual clarity
const AVATAR_COLORS: Record<string, { bg: string; text: string; border: string }> = {
  "mgr-alireza": { bg: "bg-red-100 dark:bg-red-950", text: "text-[#B82132]", border: "border-[#B82132]" },
  "staff-reza": { bg: "bg-blue-100 dark:bg-blue-950", text: "text-blue-600 dark:text-blue-400", border: "border-blue-500" },
  "staff-sara": { bg: "bg-amber-100 dark:bg-amber-950", text: "text-amber-600 dark:text-amber-400", border: "border-amber-500" },
  "staff-neda": { bg: "bg-emerald-100 dark:bg-emerald-950", text: "text-emerald-600 dark:text-emerald-400", border: "border-emerald-500" },
  "staff-amir": { bg: "bg-purple-100 dark:bg-purple-950", text: "text-purple-600 dark:text-purple-400", border: "border-purple-500" },
  "staff-maryam": { bg: "bg-rose-100 dark:bg-rose-950", text: "text-rose-600 dark:text-rose-400", border: "border-rose-500" },
};

export function StaffPickerModal({
  isOpen,
  onClose,
  activeOperatorName,
  onSelectOperator,
}: StaffPickerModalProps) {
  const { session, unlockPersona } = useAuth();
  const t = useT();

  if (!isOpen) return null;

  const currentPersonaId = session?.personaId ?? "mgr-alireza";

  const handleSelect = (persona: DemoPersona) => {
    unlockPersona(persona.id);
    if (onSelectOperator) {
      onSelectOperator(persona);
    }
    onClose();
  };

  return (
    <div
      className="fixed inset-0 z-50 flex items-end sm:items-center justify-center bg-black/60 backdrop-blur-xs p-0 sm:p-4 transition-opacity animate-in fade-in duration-200"
      onClick={onClose}
      aria-modal="true"
      role="dialog"
    >
      <div
        className="w-full max-w-md bg-white dark:bg-slate-900 rounded-t-2xl sm:rounded-2xl shadow-2xl border border-slate-200 dark:border-slate-800 p-5 space-y-4 max-h-[85vh] overflow-y-auto"
        onClick={(e) => e.stopPropagation()}
      >
        {/* Header */}
        <div className="flex items-center justify-between pb-3 border-b border-slate-100 dark:border-slate-800">
          <div>
            <h3 className="text-lg font-bold text-slate-900 dark:text-slate-100 flex items-center gap-2">
              <span>👥</span>
              <span>انتخاب اپراتور شیفت (Staff Avatar Tap)</span>
            </h3>
            <p className="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
              تپ سریع بدون نیاز به رمز یا پین (Zero Passwords / PINs)
            </p>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="w-8 h-8 rounded-full bg-slate-100 dark:bg-slate-800 text-slate-500 flex items-center justify-center text-sm hover:bg-slate-200 dark:hover:bg-slate-700 transition-colors"
            aria-label="بستن"
          >
            ✕
          </button>
        </div>

        {/* Staff Grid */}
        <div className="grid grid-cols-2 gap-3 py-1">
          {DEMO_PERSONAS.map((staff) => {
            const isActive =
              staff.id === currentPersonaId ||
              (activeOperatorName && staff.name.includes(activeOperatorName));

            const colors = AVATAR_COLORS[staff.id] ?? {
              bg: "bg-slate-100 dark:bg-slate-800",
              text: "text-slate-700 dark:text-slate-300",
              border: "border-slate-300",
            };

            const initial = staff.name.slice(0, 1).toUpperCase();

            return (
              <button
                key={staff.id}
                type="button"
                onClick={() => handleSelect(staff)}
                className={`relative flex flex-col items-center justify-center p-4 rounded-xl border-2 transition-all duration-150 active:scale-95 ${
                  isActive
                    ? `${colors.border} bg-red-50/50 dark:bg-red-950/20 shadow-md ring-2 ring-[#B82132]/30`
                    : "border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-800/50 hover:border-slate-300 dark:hover:border-slate-700"
                }`}
              >
                {/* Active Indicator Badge */}
                {isActive && (
                  <span className="absolute top-2 left-2 bg-[#B82132] text-white text-[10px] font-bold px-2 py-0.5 rounded-full flex items-center gap-1 shadow-xs">
                    <span className="w-1.5 h-1.5 rounded-full bg-white animate-pulse" />
                    فعال
                  </span>
                )}

                {/* Avatar Badge */}
                <div
                  className={`w-14 h-14 rounded-full flex items-center justify-center text-xl font-bold ${colors.bg} ${colors.text} border-2 ${colors.border} shadow-xs mb-2`}
                >
                  {initial}
                </div>

                {/* Name */}
                <span className="text-sm font-bold text-slate-800 dark:text-slate-100 text-center line-clamp-1">
                  {staff.name.replace(/\s*\(Manager\)/i, "")}
                </span>

                {/* Role Tag */}
                <span className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
                  {staff.role === "manager" ? "مدیر شیفت" : "اپراتور انبار"}
                </span>
              </button>
            );
          })}
        </div>

        {/* Footnote */}
        <div className="pt-2 border-t border-slate-100 dark:border-slate-800 text-center">
          <p className="text-[11px] text-slate-400 dark:text-slate-500">
            شناسه اپراتور به‌صورت خودکار در هدر <code className="text-[#B82132]">X-Operator-Name</code> ارسال می‌شود.
          </p>
        </div>
      </div>
    </div>
  );
}
