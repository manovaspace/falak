"use client";

import { DEMO_PERSONAS, type DemoPersona } from "@fryto/ops-core";
import type { KeyboardEvent } from "react";
import { useAuth } from "@/components/auth/auth-provider";
import { PersonaCard } from "@/components/auth/persona-card";
import { useT } from "@/components/i18n/locale-provider";

interface StaffPickerModalProps {
  isOpen: boolean;
  onClose: () => void;
  activeOperatorName?: string;
  onSelectOperator?: (persona: DemoPersona) => void;
}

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

  const handleBackdropKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    if (event.key === "Escape" || event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      onClose();
    }
  };

  return (
    <div
      className="fixed inset-0 z-50 flex items-end sm:items-center justify-center bg-black/60 backdrop-blur-xs p-0 sm:p-4 transition-opacity animate-in fade-in duration-200"
      onClick={onClose}
      onKeyDown={handleBackdropKeyDown}
      aria-modal="true"
      role="dialog"
      tabIndex={-1}
    >
      <div
        className="w-full max-w-md bg-white dark:bg-slate-900 rounded-t-2xl sm:rounded-2xl shadow-2xl border border-slate-200 dark:border-slate-800 p-5 space-y-4 max-h-[85vh] overflow-y-auto"
        onClick={(e) => e.stopPropagation()}
        onKeyDown={(event) => event.stopPropagation()}
      >
        <div className="flex items-center justify-between pb-3 border-b border-slate-100 dark:border-slate-800">
          <div>
            <h3 className="text-lg font-bold text-slate-900 dark:text-slate-100">
              {t("login.title")}
            </h3>
            <p className="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
              {t("login.hint")}
            </p>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="w-8 h-8 rounded-full bg-slate-100 dark:bg-slate-800 text-slate-500 flex items-center justify-center text-sm hover:bg-slate-200 dark:hover:bg-slate-700 transition-colors"
            aria-label={t("common.cancel")}
          >
            ✕
          </button>
        </div>

        <div className="space-y-3 py-1">
          {DEMO_PERSONAS[0] ? (
            <PersonaCard
              persona={DEMO_PERSONAS[0]}
              isActive={DEMO_PERSONAS[0].id === currentPersonaId}
              activeLabel={t("common.active")}
              onSelect={handleSelect}
              wide
            />
          ) : null}
          <div className="grid grid-cols-2 gap-3">
            {DEMO_PERSONAS.slice(1).map((staff) => {
              const isActive =
                staff.id === currentPersonaId ||
                Boolean(
                  activeOperatorName && staff.name === activeOperatorName,
                );

              return (
                <PersonaCard
                  key={staff.id}
                  persona={staff}
                  isActive={isActive}
                  activeLabel={t("common.active")}
                  onSelect={handleSelect}
                />
              );
            })}
          </div>
        </div>
      </div>
    </div>
  );
}
