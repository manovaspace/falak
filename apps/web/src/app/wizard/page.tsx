"use client";

import { applyMovement, computeBalances, type Movement } from "@fryto/ops-core";
import { toast } from "@manovaspace/ui";
import { useRouter, useSearchParams } from "next/navigation";
import * as React from "react";
import { useAuth } from "@/components/auth/auth-provider";
import { useLocale } from "@/components/i18n/locale-provider";
import { useOps } from "@/components/ops/ops-provider";
import {
  ActionHub,
  IntakeWizard,
  TransferWizard,
  UsageWizard,
  WasteWizard,
  type WizardActionType,
} from "@/components/wizard";

function WizardContent() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const actionParam = searchParams.get("action") as WizardActionType | null;

  const { state, ready, setState } = useOps();
  const { session } = useAuth();
  const { t } = useLocale();

  const balances = React.useMemo(() => {
    return computeBalances(state);
  }, [state]);

  const handleSelectAction = (action: WizardActionType) => {
    router.push(`/wizard?action=${action}`);
  };

  const handleCloseWizard = () => {
    router.push("/wizard");
  };

  const handleSuccess = (movement: Movement) => {
    try {
      const next = applyMovement(state, movement);
      setState(next);
      toast({
        title: t("wizard.successRecorded"),
        variant: "success",
      });
      router.push("/wizard");
    } catch (err) {
      toast({
        title: err instanceof Error ? err.message : "Error saving movement",
        variant: "destructive",
      });
    }
  };

  if (!ready) {
    return (
      <div className="flex items-center justify-center py-20">
        <span className="w-8 h-8 border-4 border-[#B82132] border-t-transparent rounded-full animate-spin" />
      </div>
    );
  }

  const actorRole = session?.role || "staff";
  const actorLabel = session?.label || t("audit.defaultActor");

  return (
    <div className="min-h-screen bg-slate-100 dark:bg-slate-900 flex justify-center py-6 px-4 font-estedad">
      <div className="w-full max-w-md bg-slate-50 dark:bg-slate-950 rounded-3xl p-5 border border-slate-200 dark:border-slate-800 shadow-xl min-h-[80vh] flex flex-col justify-between">
        {/* Hub Screen when no action selected */}
        {!actionParam && (
          <div className="space-y-6">
            <ActionHub
              onSelectAction={handleSelectAction}
              operatorName={actorLabel}
              isStaffRole={actorRole === "staff"}
            />

            <div className="p-4 bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-800 text-xs text-slate-500 space-y-1">
              <span className="font-bold text-slate-700 dark:text-slate-300 block">
                {t("shell.stats", {
                  items: state.items.length,
                  locations: state.locations.length,
                  movements: state.movements.length,
                })}
              </span>
              <p>{t("wizard.hubSubtitle")}</p>
            </div>
          </div>
        )}

        {/* Action 1: Intake */}
        {actionParam === "intake" && (
          <IntakeWizard
            items={state.items}
            locations={state.locations}
            actorRole={actorRole}
            actorLabel={actorLabel}
            onSuccess={handleSuccess}
            onClose={handleCloseWizard}
          />
        )}

        {/* Action 2: Transfer */}
        {actionParam === "transfer" && (
          <TransferWizard
            items={state.items}
            locations={state.locations}
            balances={balances}
            actorRole={actorRole}
            actorLabel={actorLabel}
            onSuccess={handleSuccess}
            onClose={handleCloseWizard}
          />
        )}

        {/* Action 3: Waste */}
        {actionParam === "waste" && (
          <WasteWizard
            items={state.items}
            locations={state.locations}
            balances={balances}
            actorRole={actorRole}
            actorLabel={actorLabel}
            onSuccess={handleSuccess}
            onClose={handleCloseWizard}
          />
        )}

        {/* Action 4: Usage */}
        {actionParam === "usage" && (
          <UsageWizard
            items={state.items}
            locations={state.locations}
            balances={balances}
            actorRole={actorRole}
            actorLabel={actorLabel}
            onSuccess={handleSuccess}
            onClose={handleCloseWizard}
          />
        )}

        {/* Bottom Back to App */}
        <div className="pt-4 mt-auto border-t border-slate-200 dark:border-slate-800 flex justify-center">
          <button
            type="button"
            onClick={() => router.push("/")}
            className="text-xs font-bold text-slate-500 hover:text-slate-800 dark:hover:text-slate-200 py-2 px-4 rounded-xl hover:bg-slate-200/50 dark:hover:bg-slate-800/50 transition-all"
          >
            ← {t("nav.home")}
          </button>
        </div>
      </div>
    </div>
  );
}

export default function WizardPage() {
  return (
    <React.Suspense
      fallback={
        <div className="flex items-center justify-center min-h-screen">
          <span className="w-8 h-8 border-4 border-[#B82132] border-t-transparent rounded-full animate-spin" />
        </div>
      }
    >
      <WizardContent />
    </React.Suspense>
  );
}
