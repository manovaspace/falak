"use client";

import * as React from "react";
import { useLocale } from "@/components/i18n/locale-provider";

export interface WizardContainerProps {
  title: string;
  icon: string;
  currentStep: number;
  totalSteps: number;
  stepTitle: string;
  canGoNext: boolean;
  onNext: () => void;
  onBack: () => void;
  onClose: () => void;
  isLastStep?: boolean;
  nextLabel?: string;
  isLoading?: boolean;
  children: React.ReactNode;
}

export function WizardContainer({
  title,
  icon,
  currentStep,
  totalSteps,
  stepTitle,
  canGoNext,
  onNext,
  onBack,
  onClose,
  isLastStep = false,
  nextLabel,
  isLoading = false,
  children,
}: WizardContainerProps) {
  const { t, locale } = useLocale();

  // Keyboard shortcut support (Escape to back/close)
  React.useEffect(() => {
    function handleKeyDown(e: KeyboardEvent) {
      if (e.key === "Escape") {
        if (currentStep > 1) {
          onBack();
        } else {
          onClose();
        }
      }
    }
    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [currentStep, onBack, onClose]);

  const defaultNextLabel = isLastStep
    ? t("wizard.stepReview")
    : t("wizard.next");
  const finalNextLabel = nextLabel || defaultNextLabel;

  return (
    <div className="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-xs flex flex-col justify-end sm:justify-center sm:items-center sm:p-4">
      {/* Container - Bottom Sheet on Mobile, Centered Modal on Tablet/Desktop */}
      <div
        className="w-full sm:max-w-lg bg-white dark:bg-slate-950 sm:rounded-3xl rounded-t-3xl border border-slate-200 dark:border-slate-800 shadow-2xl flex flex-col max-h-[92vh] sm:max-h-[85vh] overflow-hidden animate-in slide-in-from-bottom duration-200"
        role="dialog"
        aria-modal="true"
        aria-label={title}
      >
        {/* Top Header */}
        <header className="px-5 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between shrink-0 bg-slate-50/70 dark:bg-slate-900/70">
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 rounded-2xl bg-[#B82132]/10 dark:bg-[#B82132]/20 text-[#B82132] flex items-center justify-center text-xl shrink-0">
              {icon}
            </div>
            <div>
              <h2 className="text-base font-bold text-slate-900 dark:text-slate-100 leading-tight">
                {title}
              </h2>
              <p className="text-xs text-slate-500 dark:text-slate-400">
                {stepTitle}
              </p>
            </div>
          </div>

          <button
            type="button"
            onClick={onClose}
            className="w-9 h-9 rounded-full bg-slate-200/60 hover:bg-slate-300 dark:bg-slate-800 dark:hover:bg-slate-700 text-slate-500 hover:text-slate-800 dark:hover:text-slate-200 flex items-center justify-center text-sm font-bold transition-all"
            aria-label={t("wizard.cancel")}
          >
            ✕
          </button>
        </header>

        {/* Step Progress Dots */}
        <div className="px-5 py-2.5 bg-slate-100/50 dark:bg-slate-900/40 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between text-xs font-semibold text-slate-500">
          <div className="flex items-center gap-1.5 flex-1 me-4">
            {Array.from({ length: totalSteps }).map((_, idx) => {
              const stepNum = idx + 1;
              const isPassed = stepNum < currentStep;
              const isCurrent = stepNum === currentStep;

              return (
                <div
                  key={stepNum}
                  className={`h-1.5 rounded-full transition-all duration-300 ${
                    isPassed
                      ? "bg-emerald-500 flex-1"
                      : isCurrent
                        ? "bg-[#B82132] flex-2"
                        : "bg-slate-200 dark:bg-slate-800 flex-1"
                  }`}
                />
              );
            })}
          </div>
          <span className="text-[11px] font-mono shrink-0">
            {locale === "fa"
              ? `${currentStep} از ${totalSteps}`
              : `${currentStep} / ${totalSteps}`}
          </span>
        </div>

        {/* Scrollable Content Body */}
        <main className="p-5 flex-1 overflow-y-auto space-y-4">{children}</main>

        {/* Sticky Bottom Action Bar */}
        <footer className="p-4 border-t border-slate-100 dark:border-slate-800 bg-white dark:bg-slate-950 flex items-center gap-3 shrink-0">
          {currentStep > 1 && (
            <button
              type="button"
              onClick={onBack}
              disabled={isLoading}
              className="px-4 py-3 min-h-[48px] rounded-xl border border-slate-300 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 font-bold text-sm transition-all"
            >
              {t("wizard.back")}
            </button>
          )}

          <button
            type="button"
            onClick={onNext}
            disabled={!canGoNext || isLoading}
            className={`flex-1 min-h-[48px] px-6 py-3 rounded-xl font-bold text-sm shadow-md flex items-center justify-center gap-2 transition-all ${
              isLastStep
                ? "bg-emerald-600 hover:bg-emerald-700 text-white shadow-emerald-700/20"
                : "bg-[#B82132] hover:bg-[#9E1B2B] text-white shadow-red-900/20"
            } disabled:opacity-50 disabled:cursor-not-allowed disabled:shadow-none`}
          >
            {isLoading ? (
              <span className="w-5 h-5 border-2 border-white border-t-transparent rounded-full animate-spin" />
            ) : (
              <span>{finalNextLabel}</span>
            )}
          </button>
        </footer>
      </div>
    </div>
  );
}
